#!/bin/sh
# Desk on a Linux machine with systemd (amd64 or arm64, any distribution) or on a Mac:
#   curl -fsSL https://desk.real-it.org/download/install.sh | sudo sh
# With a machine code of a network, the machine joins it at once:
#   curl -fsSL https://desk.real-it.org/download/install.sh | sudo sh -s <machine code>
# Again to repair. Every six hours, desk then installs each newer signed version (desk-update.timer on Linux, the
# daemon org.real-it.desk-update on macOS).
set -eu
base=${DESK_DOWNLOADS_URL:-https://desk.real-it.org/download}

[ "$(id -u)" = 0 ] || { echo "desk: run as root: curl -fsSL $base/install.sh | sudo sh" >&2; exit 1; }
case $(uname -m) in
  x86_64 | amd64) arch=amd64 ;;
  aarch64 | arm64) arch=arm64 ;;
  *) echo "desk: $(uname -m) is not supported (amd64 and arm64 only)" >&2; exit 1 ;;
esac
download=$(mktemp -d)
trap 'rm -rf "$download"' EXIT
install -d -m 755 /opt/desk

if [ "$(uname -s)" = Darwin ]; then
  for file in "desk-darwin-$arch" org.real-it.desk.plist org.real-it.desk-update.plist; do
    curl -fsSL "$base/$file" -o "$download/$file"
  done
  install -m 755 "$download/desk-darwin-$arch" /opt/desk/desk
  install -d -m 755 /usr/local/bin
  ln -sf /opt/desk/desk /usr/local/bin/desk
  # desk runs as _desk, a hidden system account of its own; only the update daemon runs as root.
  if ! id _desk >/dev/null 2>&1; then
    id=300
    while dscl . -search /Users UniqueID "$id" | grep -q . || dscl . -search /Groups PrimaryGroupID "$id" | grep -q .; do
      id=$((id + 1))
    done
    dscl . -create /Groups/_desk PrimaryGroupID "$id"
    dscl . -create /Users/_desk UniqueID "$id"
    dscl . -create /Users/_desk PrimaryGroupID "$id"
    dscl . -create /Users/_desk UserShell /usr/bin/false
    dscl . -create /Users/_desk NFSHomeDirectory /var/lib/desk
    dscl . -create /Users/_desk IsHidden 1
  fi
  install -d -o _desk -g _desk -m 700 /var/lib/desk
  # launchd opens the log as root: in /var/log, never in the account's own folder.
  install -m 644 -o root -g wheel /dev/null /var/log/desk.log 2>/dev/null || true
  for daemon in org.real-it.desk org.real-it.desk-update; do
    install -m 644 "$download/$daemon.plist" /Library/LaunchDaemons/
    launchctl bootout "system/$daemon" 2>/dev/null || true
  done
  if [ $# -gt 0 ]; then
    sudo -u _desk /opt/desk/desk join "$1"
  fi
  launchctl bootstrap system /Library/LaunchDaemons/org.real-it.desk-update.plist
  if [ -f /var/lib/desk/configuration.json ] || [ -f /var/lib/desk/host.json ]; then
    launchctl bootstrap system /Library/LaunchDaemons/org.real-it.desk.plist
    echo "desk $(/opt/desk/desk version): running, /var/log/desk.log"
  else
    launchctl bootstrap system /Library/LaunchDaemons/org.real-it.desk.plist 2>/dev/null || true
    echo "desk $(/opt/desk/desk version) installed. Then either:"
    echo "  this Mac is the main node:        sudo desk host <address> <network>"
    echo "  it joins a network:               sudo -u _desk desk join <machine code> && sudo launchctl kickstart -k system/org.real-it.desk"
  fi
  exit 0
fi

command -v systemctl >/dev/null || { echo "desk: needs systemd" >&2; exit 1; }
getent passwd desk >/dev/null || useradd --system --home-dir /var/lib/desk --no-create-home \
  --shell "$(command -v nologin || echo /bin/false)" desk
install -d -o desk -g desk -m 700 /var/lib/desk
for file in "desk-linux-$arch" desk.service desk-update.service desk-update.timer desk.default; do
  curl -fsSL "$base/$file" -o "$download/$file"
done
install -m 755 "$download/desk-linux-$arch" /opt/desk/desk
ln -sf /opt/desk/desk /usr/local/bin/desk
install -m 644 "$download/desk.service" "$download/desk-update.service" "$download/desk-update.timer" /etc/systemd/system/
[ -f /etc/default/desk ] || install -m 644 "$download/desk.default" /etc/default/desk
systemctl daemon-reload
systemctl enable desk.service >/dev/null
systemctl enable --now desk-update.timer >/dev/null

if [ $# -gt 0 ]; then
  runuser -u desk -- /opt/desk/desk join "$1"
fi
if [ -f /var/lib/desk/configuration.json ] || [ -f /var/lib/desk/host.json ]; then
  systemctl restart desk.service
  echo "desk $(/opt/desk/desk version): running, journalctl -u desk"
else
  echo "desk $(/opt/desk/desk version) installed. Then either:"
  echo "  this machine is the main node:    sudo desk host <address> <network>"
  echo "  it joins a network:               sudo -u desk desk join <machine code> && sudo systemctl restart desk"
fi
