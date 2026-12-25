import AppKit
import Combine
import NetworkExtension
import ServiceManagement
import SwiftUI

@main
struct DeskMac: App {
    @NSApplicationDelegateAdaptor(Delegate.self) private var delegate

    var body: some Scene {
        Settings { EmptyView() }
    }
}

@MainActor
final class Delegate: NSObject, NSApplicationDelegate, NSMenuDelegate {
    private let tunnel = Tunnel(hostname: "desk-" + Tunnel.slug(Host.current().localizedName ?? "mac"))
    private let item = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
    private var window: NSWindow?
    private var subscriptions = Set<AnyCancellable>()
    private var portsWatch: Task<Void, Never>?

    private lazy var header = row(SwitchRow(
        tunnel: tunnel, title: "Desk",
        detail: { $0.connected ? "Connecté" : $0.busy ? "Connexion…" : "Déconnecté" },
        isOn: { $0.connected || $0.busy },
        toggle: { [weak self] in self?.toggle() }))
    private lazy var vpnRow = row(SwitchRow(
        tunnel: tunnel, title: "VPN",
        detail: { tunnel in "Internet via \(tunnel.exits.first?.name ?? "une machine")" },
        isOn: { !$0.exit.isEmpty },
        toggle: { [weak self] in self?.toggleVPN() }))

    private func row(_ content: SwitchRow) -> NSMenuItem {
        let view = NSHostingView(rootView: content)
        view.frame = NSRect(x: 0, y: 0, width: 280, height: 44)
        let entry = NSMenuItem()
        entry.view = view
        return entry
    }

    func applicationDidFinishLaunching(_ notification: Notification) {
        let menu = NSMenu()
        menu.autoenablesItems = false
        menu.delegate = self
        item.menu = menu
        tunnel.objectWillChange
            .receive(on: DispatchQueue.main)
            .sink { [weak self] _ in DispatchQueue.main.async { self?.refreshIcon() } }
            .store(in: &subscriptions)
        refreshIcon()
        Task {
            await tunnel.load()
            if !tunnel.linked { showLink() }
        }
    }

    func menuNeedsUpdate(_ menu: NSMenu) {
        build(menu)
        if tunnel.connected { Task { await tunnel.loadOptions(); await tunnel.checkTrust() } }
    }

    func menuWillOpen(_ menu: NSMenu) {
        portsWatch?.cancel()
        portsWatch = Task { await tunnel.watchPorts() }
    }

    func menuDidClose(_ menu: NSMenu) {
        portsWatch?.cancel()
    }

    private func build(_ menu: NSMenu) {
        menu.removeAllItems()
        if tunnel.linked {
            menu.addItem(header)
            if tunnel.connected {
                menu.addItem(vpnRow)
                menu.addItem(.separator())
                for machine in tunnel.exits {
                    let submenu = NSMenu()
                    for (title, action) in [("Ouvrir dans le navigateur", #selector(openMachine(_:))),
                                            ("Bureau à distance", #selector(remoteDesktop(_:))),
                                            ("Terminal (mosh)…", #selector(mosh(_:)))] {
                        add(submenu, title, action).representedObject = machine
                    }
                    submenu.addItem(.separator())
                    let ports = tunnel.ports[machine.id] ?? []
                    if ports.isEmpty {
                        add(submenu, "Aucun port ouvert", #selector(openPort(_:))).isEnabled = false
                    }
                    for port in ports {
                        add(submenu, "Port \(port)", #selector(openPort(_:))).representedObject = machine.page(port)
                    }
                    let item = NSMenuItem(title: machine.displayName, action: nil, keyEquivalent: "")
                    item.submenu = submenu
                    menu.addItem(item)
                }
                if !tunnel.trusted {
                    add(menu, "Installer les certificats de vos machines", #selector(installCertificate))
                }
                add(menu, "Ouvrir le portail", #selector(open), key: "o")
            }
            add(menu, "Relier avec un nouveau code…", #selector(relink))
        } else {
            add(menu, "Relier ce Mac…", #selector(showLink))
        }
        menu.addItem(.separator())
        let autostart = add(menu, "Lancer à l'ouverture de session", #selector(toggleAutostart))
        autostart.state = SMAppService.mainApp.status == .enabled ? .on : .off
        add(menu, "Quitter", #selector(quit), key: "q")
    }

    @discardableResult
    private func add(_ menu: NSMenu, _ title: String, _ action: Selector, key: String = "") -> NSMenuItem {
        let entry = NSMenuItem(title: title, action: action, keyEquivalent: key)
        entry.target = self
        menu.addItem(entry)
        return entry
    }

    private func refreshIcon() {
        if let menu = item.menu { build(menu) }
        let image = NSImage(named: tunnel.connected ? "tray-connected" : "tray-disconnected")
        image?.size = NSSize(width: 22, height: 22)
        image?.isTemplate = true
        item.button?.image = image
        if tunnel.connected { window?.close() }
    }

    private func toggle() {
        Task { tunnel.connected || tunnel.busy ? await tunnel.disconnect() : await tunnel.connect() }
    }

    private func toggleVPN() {
        let exit = tunnel.exit.isEmpty ? tunnel.exits.first?.id ?? "" : ""
        Task { await tunnel.configure(exit: exit) }
    }

    @objc private func open() {
        NSWorkspace.shared.open(Tunnel.portal)
    }

    @objc private func openMachine(_ item: NSMenuItem) {
        if let machine = item.representedObject as? Tunnel.Exit { NSWorkspace.shared.open(machine.web) }
    }

    @objc private func openPort(_ item: NSMenuItem) {
        if let page = item.representedObject as? URL { NSWorkspace.shared.open(page) }
    }

    // Windows App opens rdp:// links; without it, its page on the App Store.
    @objc private func remoteDesktop(_ item: NSMenuItem) {
        guard let machine = item.representedObject as? Tunnel.Exit else { return }
        if !NSWorkspace.shared.open(machine.remoteDesktop) { NSWorkspace.shared.open(Tunnel.windowsApp) }
    }

    @objc private func mosh(_ item: NSMenuItem) {
        guard let machine = item.representedObject as? Tunnel.Exit else { return }
        let alert = NSAlert()
        alert.messageText = "Terminal (mosh) sur \(machine.displayName)"
        alert.informativeText = """
        1. Sur ce Mac : brew install mosh
        2. Sur la machine : mosh installé (Linux : sudo apt install mosh).
        3. Dans le Terminal :
        \(machine.mosh)
        """
        alert.addButton(withTitle: "Copier la commande")
        alert.addButton(withTitle: "Fermer")
        NSApp.activate(ignoringOtherApps: true)
        if alert.runModal() == .alertFirstButtonReturn {
            NSPasteboard.general.clearContents()
            NSPasteboard.general.setString(machine.mosh, forType: .string)
        }
    }

    @objc private func installCertificate() {
        Task {
            guard let file = await tunnel.profileFile() else { return }
            NSWorkspace.shared.open(file)
            let alert = NSAlert()
            alert.messageText = "Installer le certificat"
            alert.informativeText = "Ouvrez Réglages Système, puis Général, puis Gestion des appareils, puis Desk : cliquez sur Installer et saisissez votre mot de passe."
            NSApp.activate(ignoringOtherApps: true)
            alert.runModal()
            NSWorkspace.shared.open(URL(string: "x-apple.systempreferences:com.apple.Profiles-Settings.extension")!)
        }
    }

    @objc private func relink() {
        Task {
            await tunnel.relink()
            showLink()
        }
    }

    @objc private func showLink() {
        if window == nil {
            let window = NSWindow(contentViewController: NSHostingController(rootView: LinkView(tunnel: tunnel)))
            window.title = "Relier ce Mac"
            window.styleMask = [.titled, .closable]
            window.isReleasedWhenClosed = false
            window.center()
            self.window = window
        }
        NSApp.activate(ignoringOtherApps: true)
        window?.makeKeyAndOrderFront(nil)
    }

    @objc private func toggleAutostart() {
        let service = SMAppService.mainApp
        try? service.status == .enabled ? service.unregister() : service.register()
    }

    @objc private func quit() {
        NSApp.terminate(nil)
    }
}

// A switch row of the menu. Drawn as in a key window: a menu never is one, so the switch would
// otherwise stay grey instead of taking the accent colour. Reads the tunnel itself, so it follows
// every change while the menu is open.
struct SwitchRow: View {
    @ObservedObject var tunnel: Tunnel
    let title: String
    let detail: (Tunnel) -> String
    let isOn: (Tunnel) -> Bool
    let toggle: () -> Void

    var body: some View {
        HStack {
            VStack(alignment: .leading, spacing: 1) {
                Text(title).bold()
                Text(detail(tunnel)).font(.caption).foregroundStyle(.secondary)
            }
            Spacer()
            Toggle(title, isOn: Binding(get: { isOn(tunnel) }, set: { _ in toggle() }))
                .toggleStyle(.switch)
                .tint(Color(red: 0x2F / 255, green: 0x4A / 255, blue: 0x6D / 255))
                .labelsHidden()
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 6)
        .frame(width: 280, height: 44)
        .environment(\.controlActiveState, .key)
    }
}

struct LinkView: View {
    @ObservedObject var tunnel: Tunnel
    @State private var code = ""

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            Text("Relier ce Mac").font(.title2.bold())
            Text("Collez le code de liaison de votre réseau.")
                .foregroundStyle(.secondary)
                .fixedSize(horizontal: false, vertical: true)
            TextField("Code de liaison", text: $code, axis: .vertical)
                .lineLimit(2...3)
                .textFieldStyle(.roundedBorder)
                .font(.system(.body, design: .monospaced))
            if let message = tunnel.message {
                Text(message).foregroundStyle(.red).font(.callout)
            }
            HStack {
                Button("Coller") { code = NSPasteboard.general.string(forType: .string) ?? code }
                Spacer()
                Button("Relier") { Task { await tunnel.link(code: code) } }
                    .keyboardShortcut(.defaultAction)
                    .disabled(code.isEmpty || tunnel.busy)
            }
        }
        .padding(20)
        .frame(width: 420)
    }
}
