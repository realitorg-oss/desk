# Desk

## 1. Summary

Reach your computers from anywhere, through an encrypted tunnel, in a network of your own.

- **Main node**: one of your machines runs the network. It hands out the keys and relays encrypted packets.
- **Machines**: Linux, macOS or Windows, each reached at `<name>.<network>.desk`: SSH, remote desktop, shared folders,
  development servers, and a way out to the internet. Nothing listens outside the tunnel.
- **Devices**: the iPhone, iPad, Mac and Android apps. They reach the machines of their network, never each other.

Desk is built on [Headscale](https://github.com/juanfont/headscale), [tsnet](https://github.com/tailscale/tailscale) and
WireGuard. It is not affiliated with Tailscale.

This repository holds the server, the machine and the apps: all it takes to run your own network. Real-IT.org also runs
Desk as a service at [desk.real-it.org](https://desk.real-it.org); its website, accounts and cloud drives are not open source.

## 2. How to

### 2.1. Run your own network

On the machine that will be the main node, Linux with systemd or macOS:

```bash
curl -fsSL https://desk.real-it.org/download/install.sh | sudo sh
sudo desk host desk.example.com home
```

`desk.example.com` is a public address that leads to this machine, `home` the name of your network. Forward 443/tcp and
3478/udp to the machine on your router. `desk host` opens them in the machine's firewall and prints the code of a first
device; the certificate comes from Let's Encrypt.

On Windows, in PowerShell as administrator, install with `irm https://desk.real-it.org/download/install.ps1 | iex`, then
run the same `desk host`.

### 2.2. Add machines and devices

On the main node:

```bash
sudo -u desk desk code            # a device: paste the code in the app
sudo -u desk desk code machine    # a machine
```

The account is `_desk` on macOS. On Windows, run `desk code` as administrator.

On the new Linux or macOS machine:

```bash
curl -fsSL https://desk.real-it.org/download/install.sh | sudo sh -s <machine code>
```

`desk help` lists the other commands.

### 2.3. Updates

On Linux and macOS, desk looks for a newer version every six hours at `desk.real-it.org/download` and checks its
signature before installing it. `sudo systemctl disable --now desk-update.timer` stops it on Linux: a self-hosted network
then never calls Real-IT.org.

A build of your own is not signed with our key: change `releaseKey` in `source/server-tunnel-go/update.go` and set
`DESK_DOWNLOADS_URL`, or turn the updates off.

### 2.4. Build

The server and the machine, with the Go version of `go.mod`:

```bash
cd source/server-tunnel-go
go build -o desk .
go test .
```

As a container that runs one network, behind a proxy that serves `DESK_URL` over TLS:

```bash
docker build -t desk .
docker run -e DESK_URL=https://desk.example.com -e DESK_NETWORK=home -p 8080:8080 -p 3478:3478/udp -v desk:/var/lib/desk desk
```

The apps embed the tunnel, built with [gomobile](https://pkg.go.dev/golang.org/x/mobile/cmd/gomobile):

```bash
cd source/server-tunnel-go
gomobile bind -target=ios,macos -iosversion=17.0 -o ../client-swift/Desk.xcframework ./mobile
mkdir -p ../client-android/app/libs
gomobile bind -target=android -androidapi 26 -javapkg org.realit.desk -o ../client-android/app/libs/desk.aar ./mobile
```

- iOS and macOS: `DESK_APPLE_TEAM=<your Apple team> xcodegen generate` in `source/client-swift`, then open
  `Desk.xcodeproj` and set your own bundle identifiers.
- Android: `./gradlew assembleDebug` in `source/client-android`, with Java 17.

## 3. Contributing

Bug reports and ideas are welcome in the issues. We do not take pull requests for now. Report a security problem
privately to contact@real-it.org, not in an issue.

Each commit here is a release: development happens in a private repository.

## 4. License

Copyright (C) 2026 Real-IT.org. [GNU Affero General Public License v3.0](LICENSE) only.

The license covers the code, not the name "Desk by Real-IT.org" nor its logo: a modified version that you distribute needs
its own name and logo.
