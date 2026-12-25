import Foundation
import NetworkExtension

struct Device: Decodable, Identifiable {
    let id: Int
    let name: String
    let online: Bool
    let lastSeen: Date
    let current: Bool

    enum CodingKeys: String, CodingKey {
        case id, name, online, lastSeen, current = "self"
    }

    var displayName: String {
        let names = ["macbook": "MacBook", "imac": "iMac", "mac": "Mac", "iphone": "iPhone", "ipad": "iPad"]
        var words = name.replacingOccurrences(of: "desk-", with: "", options: .anchored)
            .split(separator: "-").map { names[String($0)] ?? String($0) }
        if let first = words.first, first == first.lowercased() {
            words[0] = first.prefix(1).uppercased() + first.dropFirst()
        }
        return words.joined(separator: " ")
    }
}

@MainActor
final class Tunnel: ObservableObject {
    private let hostname: String

    init(hostname: String) {
        self.hostname = hostname
    }

    @Published private(set) var status: NEVPNStatus = .invalid
    @Published private(set) var devices: [Device] = []
    @Published private(set) var message: String?
    @Published private(set) var linked = UserDefaults.standard.bool(forKey: "linked")
    @Published private(set) var trusted = true
    @Published private(set) var exit = ""
    @Published private(set) var exits: [Exit] = []
    // The ports opened on each machine (Exit.id), from its /ports.
    @Published private(set) var ports: [String: [Int]] = [:]

    struct Exit: Decodable, Identifiable, Hashable {
        let id: String
        let name: String
        // <machine>.<network>.desk
        let address: String
        var displayName: String { address }
        var web: URL { URL(string: "https://\(address)")! }
        var profile: URL { URL(string: "http://\(address)/authority.mobileconfig")! }
        // Remote desktop in Windows App (Microsoft), which opens rdp:// links.
        var remoteDesktop: URL { URL(string: "rdp://full%20address=s:\(address):3389")! }
        // The machine forwards UDP 60000 to 60010 only.
        var mosh: String { "mosh -p 60000:60010 utilisateur@\(address)" }
        var portsList: URL { URL(string: "http://\(address)/ports")! }
        func page(_ port: Int) -> URL { URL(string: "http://\(address):\(port)")! }
    }

    #if os(macOS)
    static let windowsApp = URL(string: "https://apps.apple.com/app/id1295203466")!
    #else
    static let windowsApp = URL(string: "https://apps.apple.com/app/id714464092")!
    #endif

    func loadOptions() async {
        guard let reply = await send(["name": "options"]) else { return }
        exit = reply["exit"] as? String ?? ""
        let data = (reply["exits"] as? String ?? "[]").data(using: .utf8) ?? Data()
        exits = ((try? JSONDecoder().decode([Exit].self, from: data)) ?? []).sorted { $0.name < $1.name }
    }

    func configure(exit: String) async {
        self.exit = exit
        let reply = await send(["name": "configure", "exit": exit])
        if let error = reply?["error"] as? String { message = error }
        await loadOptions()
    }

    private var manager: NETunnelProviderManager?
    private var observer: NSObjectProtocol?

    var connected: Bool { status == .connected }
    var busy: Bool { [.connecting, .reasserting, .disconnecting].contains(status) }

    func load() async {
        let managers = (try? await NETunnelProviderManager.loadAllFromPreferences()) ?? []
        manager = managers.first
        status = manager?.connection.status ?? .invalid
        observer = NotificationCenter.default.addObserver(forName: .NEVPNStatusDidChange, object: nil, queue: .main) { [weak self] _ in
            Task { @MainActor in await self?.statusChanged() }
        }
        if connected {
            await refresh()
        } else if linked, UserDefaults.standard.bool(forKey: "wanted"), !busy {
            await connect()
        }
    }

    // A new code replaces the link: the tunnel under way stops first.
    func link(code: String) async {
        message = nil
        if let connection = manager?.connection, ![.disconnected, .invalid].contains(connection.status) {
            connection.stopVPNTunnel()
            for _ in 0..<50 where connection.status != .disconnected {
                try? await Task.sleep(for: .milliseconds(200))
            }
        }
        let code = code.trimmingCharacters(in: .whitespacesAndNewlines)
        // The code is the address of its server followed by the key: the server shown for the VPN is that one.
        if let host = URL(string: code)?.host {
            UserDefaults.standard.set(host, forKey: "server")
        }
        await start(options: ["code": code as NSString])
    }

    func connect() async {
        message = nil
        await start(options: [:])
    }

    // Back to the link screen, for a new code: a dead relay otherwise leaves only connect and disconnect.
    func relink() async {
        await disconnect()
        linked = false
        UserDefaults.standard.set(false, forKey: "linked")
    }

    func disconnect() async {
        UserDefaults.standard.set(false, forKey: "wanted")
        manager?.connection.stopVPNTunnel()
    }

    func refresh() async {
        guard let reply = await send(["name": "devices"]), let json = reply["devices"] as? String,
              let data = json.data(using: .utf8) else { return }
        let decoder = JSONDecoder()
        decoder.dateDecodingStrategy = .custom { decoder in
            let text = try decoder.singleValueContainer().decode(String.self)
            let formatter = ISO8601DateFormatter()
            formatter.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
            return formatter.date(from: text) ?? ISO8601DateFormatter().date(from: text) ?? .distantPast
        }
        devices = ((try? decoder.decode([Device].self, from: data)) ?? [])
            .sorted { ($0.current ? 0 : 1, $0.displayName) < ($1.current ? 0 : 1, $1.displayName) }
    }

    func code() async -> String? {
        let reply = await send(["name": "code"])
        if let error = reply?["error"] as? String { message = error }
        return reply?["code"] as? String
    }

    func unlink(_ device: Device) async {
        let reply = await send(["name": "unlink", "id": device.id])
        if let error = reply?["error"] as? String { message = error }
        await refresh()
    }

    func lastSeen(_ device: Device) -> String {
        if device.current { return "Cet appareil" }
        if device.online { return "En ligne" }
        let minutes = max(1, Int(-device.lastSeen.timeIntervalSinceNow / 60))
        if minutes < 60 { return "Vu il y a \(minutes) min" }
        if minutes < 1440 { return "Vu il y a \(minutes / 60) h" }
        return "Vu il y a \(minutes / 1440) j"
    }

    static func slug(_ name: String) -> String {
        name.folding(options: .diacriticInsensitive, locale: nil).lowercased()
            .map { $0.isLetter || $0.isNumber ? String($0) : "-" }.joined()
            .split(separator: "-").joined(separator: "-")
    }

    static let portal = URL(string: "http://portal.desk")!

    func checkTrust() async {
        var all = true
        for machine in exits {
            var request = URLRequest(url: machine.web, timeoutInterval: 5)
            request.httpMethod = "HEAD"
            do {
                _ = try await URLSession(configuration: .ephemeral).data(for: request)
            } catch let error as URLError where [.serverCertificateUntrusted, .serverCertificateHasUnknownRoot, .serverCertificateNotYetValid, .serverCertificateHasBadDate, .secureConnectionFailed].contains(error.code) {
                all = false
            } catch {}
        }
        trusted = all
    }

    func loadPorts() async {
        var all: [String: [Int]] = [:]
        for machine in exits {
            let request = URLRequest(url: machine.portsList, timeoutInterval: 3)
            if let (data, _) = try? await URLSession(configuration: .ephemeral).data(for: request),
               let list = try? JSONDecoder().decode([Int].self, from: data) {
                all[machine.id] = list
            }
        }
        if all != ports { ports = all }
    }

    // Every 5 seconds while shown: a development server started on a machine appears, a stopped one goes.
    func watchPorts() async {
        while !Task.isCancelled {
            if connected { await loadPorts() }
            try? await Task.sleep(for: .seconds(5))
        }
    }

    func profileFile() async -> URL? {
        guard let text = await send(["name": "profile"])?["profile"] as? String, let data = Data(base64Encoded: text) else { return nil }
        let file = FileManager.default.temporaryDirectory.appendingPathComponent("desk.mobileconfig")
        guard (try? data.write(to: file)) != nil else { return nil }
        return file
    }

    private func start(options: [String: NSObject]) async {
        do {
            let manager = manager ?? NETunnelProviderManager()
            let configuration = NETunnelProviderProtocol()
            configuration.providerBundleIdentifier = "org.realit.desk.tunnel"
            configuration.serverAddress = UserDefaults.standard.string(forKey: "server") ?? "Desk"
            manager.protocolConfiguration = configuration
            manager.localizedDescription = "Desk"
            manager.isEnabled = true
            manager.isOnDemandEnabled = false
            try await manager.saveToPreferences()
            try await manager.loadFromPreferences()
            self.manager = manager
            var options = options
            options["hostname"] = hostname as NSString
            try manager.connection.startVPNTunnel(options: options)
            UserDefaults.standard.set(true, forKey: "wanted")
        } catch {
            message = error.localizedDescription
        }
    }

    private func statusChanged() async {
        status = manager?.connection.status ?? .invalid
        switch status {
        case .connected:
            linked = true
            UserDefaults.standard.set(true, forKey: "linked")
            await refresh()
            await loadOptions()
            await checkTrust()
        case .disconnected:
            devices = []
            let last: Error?
            do {
                try await manager?.connection.fetchLastDisconnectError()
                last = nil
            } catch {
                last = error
            }
            guard let error = last as NSError? else { return }
            if error.domain == "org.realit.desk", error.code == 3 {
                linked = false
                UserDefaults.standard.set(false, forKey: "linked")
                UserDefaults.standard.set(false, forKey: "wanted")
                message = "Ce poste a été délié de desk. Collez un nouveau code pour le relier."
            } else if UserDefaults.standard.bool(forKey: "wanted") {
                // A connection given up by the user is no error.
                message = error.localizedDescription
            }
        default:
            break
        }
    }

    private func send(_ message: [String: Any]) async -> [String: Any]? {
        guard let session = manager?.connection as? NETunnelProviderSession, connected,
              let data = try? JSONSerialization.data(withJSONObject: message) else { return nil }
        return await withCheckedContinuation { continuation in
            do {
                try session.sendProviderMessage(data) { reply in
                    let object = reply.flatMap { try? JSONSerialization.jsonObject(with: $0) as? [String: Any] }
                    continuation.resume(returning: object)
                }
            } catch {
                continuation.resume(returning: nil)
            }
        }
    }
}
