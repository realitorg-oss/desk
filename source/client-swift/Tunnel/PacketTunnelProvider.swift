import Desk
import NetworkExtension

final class PacketTunnelProvider: NEPacketTunnelProvider {
    static let unlinked = 3
    private let defaults = UserDefaults.standard
    private var watcher: Timer?
    private var server: String?
    private var exit: String { defaults.string(forKey: "exit") ?? "" }

    private var directory: String {
        let url = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask)[0]
            .appendingPathComponent("desk", isDirectory: true)
        try? FileManager.default.createDirectory(at: url, withIntermediateDirectories: true)
        return url.path
    }

    override func startTunnel(options: [String: NSObject]?, completionHandler: @escaping (Error?) -> Void) {
        let code = options?["code"] as? String ?? ""
        if let hostname = options?["hostname"] as? String {
            defaults.set(hostname, forKey: "hostname")
        }
        let hostname = defaults.string(forKey: "hostname") ?? "desk-device"
        setTunnelNetworkSettings(settings(address: defaults.string(forKey: "address") ?? "100.127.255.254", server: nil)) { error in
            if let error {
                completionHandler(error)
                return
            }
            DispatchQueue.global().async {
                var failure: NSError?
                MobileStart(self.directory, hostname, code, &failure)
                if let failure {
                    let unlinked = MobileState() == "unlinked"
                    completionHandler(unlinked ? Self.error(Self.unlinked, "Cet appareil a été délié de desk.") : failure)
                    return
                }
                let address = MobileAddress()
                self.defaults.set(address, forKey: "address")
                self.server = MobileServer()
                MobileConfigure(self.exit, nil)
                self.setTunnelNetworkSettings(self.settings(address: address, server: self.server)) { error in
                    self.watch()
                    completionHandler(error)
                }
            }
        }
    }

    override func stopTunnel(with reason: NEProviderStopReason, completionHandler: @escaping () -> Void) {
        watcher?.invalidate()
        DispatchQueue.global().async {
            MobileStop()
            completionHandler()
        }
    }

    override func handleAppMessage(_ messageData: Data, completionHandler: ((Data?) -> Void)?) {
        guard let message = try? JSONSerialization.jsonObject(with: messageData) as? [String: Any],
              let name = message["name"] as? String else {
            completionHandler?(nil)
            return
        }
        DispatchQueue.global().async {
            var failure: NSError?
            var reply: [String: Any] = [:]
            switch name {
            case "devices":
                reply["devices"] = MobileDevices(&failure)
            case "code":
                reply["code"] = MobileCode(&failure)
            case "options":
                reply["exit"] = self.exit
                reply["exits"] = MobileExits(&failure)
            case "configure":
                self.defaults.set(message["exit"] as? String ?? "", forKey: "exit")
                MobileConfigure(self.exit, &failure)
                let semaphore = DispatchSemaphore(value: 0)
                self.setTunnelNetworkSettings(self.settings(address: self.defaults.string(forKey: "address") ?? "100.127.255.254", server: self.server)) { _ in semaphore.signal() }
                semaphore.wait()
            case "profile":
                reply["profile"] = MobileProfile(&failure)?.base64EncodedString()
            case "unlink":
                MobileUnlink(Int64(message["id"] as? Int ?? 0), &failure)
            default:
                break
            }
            if let failure {
                reply["error"] = failure.localizedDescription
            }
            completionHandler?(try? JSONSerialization.data(withJSONObject: reply))
        }
    }

    private func watch() {
        DispatchQueue.main.async {
            self.watcher = Timer.scheduledTimer(withTimeInterval: 2, repeats: true) { [weak self] _ in
                guard MobileState() == "unlinked" else { return }
                self?.watcher?.invalidate()
                self?.defaults.removeObject(forKey: "address")
                self?.cancelTunnelWithError(Self.error(Self.unlinked, "Cet appareil a été délié de desk."))
            }
        }
    }

    private func settings(address: String, server: String?) -> NEPacketTunnelNetworkSettings {
        let settings = NEPacketTunnelNetworkSettings(tunnelRemoteAddress: server ?? "127.0.0.1")
        let ipv4 = NEIPv4Settings(addresses: [address], subnetMasks: ["255.255.255.255"])
        let through = server != nil && !exit.isEmpty
        if server != nil {
            ipv4.includedRoutes = [NEIPv4Route(destinationAddress: "100.127.0.0", subnetMask: "255.255.0.0")] + (through ? [.default()] : [])
        }
        settings.ipv4Settings = ipv4
        if through {
            let ipv6 = NEIPv6Settings(addresses: ["fd7a:115c:a1e0::1"], networkPrefixLengths: [128])
            ipv6.includedRoutes = [.default()]
            settings.ipv6Settings = ipv6
        }
        if let server {
            let dns = NEDNSSettings(servers: [server])
            dns.matchDomains = through ? [""] : ["desk"]
            settings.dnsSettings = dns
        }
        settings.mtu = 1280
        return settings
    }

    private static func error(_ code: Int, _ message: String) -> NSError {
        NSError(domain: "org.realit.desk", code: code, userInfo: [NSLocalizedDescriptionKey: message])
    }
}
