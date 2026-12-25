import SwiftUI
import UIKit

@main
struct DeskIOS: App {
    @StateObject private var tunnel = Tunnel(hostname: DeskIOS.hostname)
    @Environment(\.scenePhase) private var phase

    var body: some Scene {
        WindowGroup {
            Group {
                if tunnel.linked {
                    HomeView(tunnel: tunnel)
                } else {
                    LinkView(tunnel: tunnel)
                }
            }
            .tint(Color("Accent"))
            .task { await tunnel.load() }
            .onChange(of: phase) { _, phase in
                if phase == .active { Task { await tunnel.refresh(); if tunnel.connected { await tunnel.loadOptions(); await tunnel.checkTrust() } } }
            }
        }
    }

    private static var hostname: String {
        let model = UIDevice.current.userInterfaceIdiom == .pad ? "ipad" : "iphone"
        let suffix = UIDevice.current.identifierForVendor?.uuidString.prefix(4).lowercased() ?? "0000"
        return "desk-\(model)-\(suffix)"
    }
}

struct Mark: View {
    var body: some View {
        RoundedRectangle(cornerRadius: 17, style: .continuous)
            .fill(Color("Accent"))
            .frame(width: 72, height: 72)
            .overlay {
                Canvas { context, size in
                    let scale = size.width / 64
                    for rect in [CGRect(x: 12, y: 23, width: 40, height: 7), CGRect(x: 16, y: 30, width: 5, height: 18), CGRect(x: 43, y: 30, width: 5, height: 18)] {
                        let scaled = CGRect(x: rect.minX * scale, y: rect.minY * scale, width: rect.width * scale, height: rect.height * scale)
                        context.fill(Path(roundedRect: scaled, cornerRadius: 2 * scale), with: .color(.white))
                    }
                }
                .frame(width: 52, height: 52)
            }
            .shadow(color: Color("Accent").opacity(0.5), radius: 12, y: 8)
    }
}

struct LinkView: View {
    @ObservedObject var tunnel: Tunnel
    @State private var code = ""

    var body: some View {
        VStack(spacing: 12) {
            Spacer()
            Mark().padding(.bottom, 12)
            Text("Relier cet appareil").font(.largeTitle.bold())
            Text("Collez le code de liaison de votre réseau.")
                .multilineTextAlignment(.center)
                .foregroundStyle(.secondary)
                .frame(maxWidth: 320)
                .padding(.bottom, 16)
            ZStack(alignment: .bottomTrailing) {
                TextField("Code de liaison", text: $code, axis: .vertical)
                    .lineLimit(3...4)
                    .font(.system(.subheadline, design: .monospaced))
                    .textInputAutocapitalization(.never)
                    .autocorrectionDisabled()
                    .padding(14)
                    .background(Color(.secondarySystemGroupedBackground), in: RoundedRectangle(cornerRadius: 14, style: .continuous))
                if code.isEmpty {
                    Button("Coller") { code = UIPasteboard.general.string ?? "" }
                        .buttonStyle(.bordered)
                        .buttonBorderShape(.capsule)
                        .padding(10)
                }
            }
            if let message = tunnel.message {
                Text(message).font(.callout).foregroundStyle(.red).frame(maxWidth: .infinity, alignment: .leading)
            }
            Button {
                Task { await tunnel.link(code: code) }
            } label: {
                Text(tunnel.busy ? "Connexion…" : "Relier").font(.headline).frame(maxWidth: .infinity).padding(.vertical, 6)
            }
            .buttonStyle(.borderedProminent)
            .buttonBorderShape(.roundedRectangle(radius: 14))
            .disabled(code.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty || tunnel.busy)
            Spacer()
            Spacer()
        }
        .padding(20)
        .background(Color(.systemGroupedBackground))
    }
}

struct HomeView: View {
    @ObservedObject var tunnel: Tunnel
    @Environment(\.openURL) private var openURL
    @State private var confirming: Int?
    @State private var newCode: String?
    @State private var copied = false

    var body: some View {
        NavigationStack {
            List {
                Section {
                    Toggle(isOn: Binding(
                        get: { tunnel.connected || tunnel.busy },
                        set: { on in Task { on ? await tunnel.connect() : await tunnel.disconnect() } }
                    )) {
                        VStack(alignment: .leading, spacing: 2) {
                            Text("Connexion")
                            HStack(spacing: 6) {
                                // The lamp is on: connected, as on desk.real-it.org.
                                Circle().fill(tunnel.connected ? Color("Lamp") : Color.secondary.opacity(0.5)).frame(width: 8, height: 8)
                                Text(tunnel.connected ? "Connecté" : tunnel.busy ? "Connexion…" : "Déconnecté")
                            }
                            .font(.footnote).foregroundStyle(.secondary)
                        }
                    }
                } footer: {
                    if let message = tunnel.message, !tunnel.connected {
                        Text(message).foregroundStyle(.red)
                    }
                }
                if tunnel.connected && !tunnel.trusted {
                    Section {
                        ForEach(tunnel.exits) { machine in
                            Button {
                                openURL(machine.profile)
                            } label: {
                                Label("Installer le certificat de \(machine.displayName)", systemImage: "lock.shield")
                            }
                        }
                    } footer: {
                        Text("Autorisez le téléchargement, puis ouvrez Réglages > Profil téléchargé > Installer. Ensuite, Réglages > Général > Informations > Réglages des certificats : activez la confiance pour Desk.")
                    }
                }
                if tunnel.connected {
                    ForEach(tunnel.exits) { machine in
                        Section {
                            Button {
                                openURL(machine.remoteDesktop) { opened in if !opened { openURL(Tunnel.windowsApp) } }
                            } label: {
                                Label("Bureau à distance", systemImage: "display")
                            }
                            Button {
                                UIPasteboard.general.string = machine.mosh
                            } label: {
                                Label("Copier la commande mosh", systemImage: "terminal")
                            }
                            ForEach(tunnel.ports[machine.id] ?? [], id: \.self) { port in
                                Button {
                                    openURL(machine.page(port))
                                } label: {
                                    Label("Port \(port)", systemImage: "safari")
                                }
                            }
                        } header: {
                            Text(machine.displayName)
                        } footer: {
                            Text("Bureau à distance : Windows App (Microsoft). Terminal : Blink Shell, puis \(machine.mosh) ; mosh doit être installé sur la machine.")
                        }
                    }
                }
                Section {
                    Button {
                        openURL(Tunnel.portal)
                    } label: {
                        Text("Ouvrir le portail").font(.headline).frame(maxWidth: .infinity)
                    }
                    .disabled(!tunnel.connected)
                }
                if tunnel.connected {
                    Section {
                        Picker("Internet via", selection: Binding(
                            get: { tunnel.exit },
                            set: { id in Task { await tunnel.configure(exit: id) } }
                        )) {
                            Text("Connexion directe").tag("")
                            ForEach(tunnel.exits) { exit in Text(exit.displayName).tag(exit.id) }
                        }
                    } header: {
                        Text("Cet appareil")
                    }
                }
                if tunnel.connected {
                    Section {
                        ForEach(tunnel.devices) { device in
                            HStack(spacing: 12) {
                                Circle()
                                    .strokeBorder(device.online ? Color.green : Color.secondary, lineWidth: 1.5)
                                    .background(Circle().fill(device.online ? Color.green : Color.clear))
                                    .frame(width: 9, height: 9)
                                VStack(alignment: .leading, spacing: 2) {
                                    Text(device.displayName).lineLimit(1)
                                    Text(tunnel.lastSeen(device)).font(.footnote).foregroundStyle(.secondary)
                                }
                                Spacer()
                                if confirming == device.id {
                                    Button("Annuler") { confirming = nil }.buttonStyle(.borderless).foregroundStyle(.secondary)
                                    Button("Délier") {
                                        confirming = nil
                                        Task { await tunnel.unlink(device) }
                                    }
                                    .buttonStyle(.borderedProminent).tint(.red).buttonBorderShape(.capsule)
                                } else {
                                    Button("Délier") { confirming = device.id }.buttonStyle(.borderless).foregroundStyle(.red)
                                }
                            }
                        }
                        Button {
                            Task {
                                newCode = await tunnel.code()
                                copied = false
                            }
                        } label: {
                            Label("Ajouter un poste", systemImage: "plus.circle.fill")
                        }
                        if let newCode {
                            VStack(alignment: .leading, spacing: 8) {
                                HStack {
                                    Text(newCode).font(.system(.footnote, design: .monospaced)).textSelection(.enabled)
                                    Spacer()
                                    Button(copied ? "Copié" : "Copier") {
                                        UIPasteboard.general.string = newCode
                                        copied = true
                                    }
                                    .buttonStyle(.borderedProminent).buttonBorderShape(.capsule)
                                }
                                Text("À coller dans Desk sur l’autre appareil. Valable une heure.").font(.footnote).foregroundStyle(.secondary)
                            }
                        }
                    } header: {
                        Text("Postes")
                    } footer: {
                        Text("Délier un appareil le déconnecte et efface son accès. Il faudra un nouveau code pour le relier.")
                    }
                }
                Section {
                    Button("Relier avec un nouveau code") { Task { await tunnel.relink() } }
                }
            }
            .navigationTitle("Desk")
            .refreshable { await tunnel.refresh() }
            .task { await tunnel.watchPorts() }
        }
    }
}
