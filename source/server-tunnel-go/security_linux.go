package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/crypto/ssh"
	"tailscale.com/tsnet"
)

// securityReport writes a few lines in the journal at the start, then every day: what is open to the network, how
// SSH lets people in, who reaches this machine through the tunnel, and the certificate of its router. It looks from
// inside: the firewall in front stays the real barrier. journalctl -u desk | grep security
func securityReport(node *tsnet.Server, router string) {
	for {
		for _, line := range securityLines(node, router) {
			log.Print("security: " + line)
		}
		time.Sleep(24 * time.Hour)
	}
}

func securityLines(node *tsnet.Server, router string) []string {
	return []string{openPorts(router != ""), sshAccess(), tunnelAccess(node), certificate(router)}
}

func verdict(text string, alerts []string) string {
	if len(alerts) == 0 {
		return text + " - ok"
	}
	return text + " - alert: " + strings.Join(alerts, "; ")
}

type socket struct {
	port     int
	proto    string
	mine     bool
	loopback bool
	v6       bool
	owner    int
}

// listening reads /proc/net: TCP sockets that listen and UDP sockets bound.
func listening() []socket {
	var list []socket
	uid := os.Getuid()
	for _, proto := range []string{"tcp", "tcp6", "udp", "udp6"} {
		file, err := os.Open(filepath.Join("/proc/net", proto))
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(file)
		scanner.Scan()
		for scanner.Scan() {
			fields := strings.Fields(scanner.Text())
			if len(fields) < 8 {
				continue
			}
			if strings.HasPrefix(proto, "tcp") && fields[3] != "0A" {
				continue
			}
			if strings.HasPrefix(proto, "udp") && fields[3] != "07" {
				continue
			}
			address, portHex, _ := strings.Cut(fields[1], ":")
			port, _ := strconv.ParseInt(portHex, 16, 32)
			owner, _ := strconv.Atoi(fields[7])
			list = append(list, socket{port: int(port), proto: strings.TrimSuffix(proto, "6"), mine: owner == uid, loopback: loopback(address), v6: strings.HasSuffix(proto, "6"), owner: owner})
		}
		file.Close()
	}
	return list
}

func loopback(hexAddress string) bool {
	switch len(hexAddress) {
	case 8:
		return strings.HasSuffix(hexAddress, "7F")
	case 32:
		return hexAddress == "00000000000000000000000001000000" || strings.HasPrefix(hexAddress, "0000000000000000FFFF0000") && strings.HasSuffix(hexAddress, "7F")
	}
	return false
}

// openPorts: desk's own sockets are its tunnel (UDP, and TCP bound to the loopback device, which /proc shows as
// 0.0.0.0) and, with a router, 443/tcp and 3478/udp; SSH is judged on its own line. Everything else listening on the
// network is an alert.
func openPorts(router bool) string {
	var network []socket
	for _, s := range listening() {
		if !s.loopback {
			network = append(network, s)
		}
	}
	return judgePorts(network, router)
}

// userPorts: the TCP ports people of this computer listen on (uid 1000 and up), loopback included: a development
// server, published at /ports and reached through the tunnel, at the loopback of the family it listens on. A port
// that desk, nobody or a system account (databases, mDNS) also listens on stays out, so a dial never lands on theirs;
// so do 22, 80 and 443 of the tunnel and the debuggers (Node, Chrome, debugpy, Delve), which run any code.
func userPorts() map[int]string {
	ports := map[int]string{}
	refused := map[int]bool{22: true, 80: true, 443: true, 9229: true, 9222: true, 5678: true, 2345: true}
	for _, s := range listening() {
		if s.proto != "tcp" {
			continue
		}
		if s.mine || s.owner < 1000 || s.owner == 65534 {
			refused[s.port] = true
			continue
		}
		if _, seen := ports[s.port]; !seen || ports[s.port] == "::1" && !s.v6 {
			ports[s.port] = map[bool]string{false: "127.0.0.1", true: "::1"}[s.v6]
		}
	}
	for port := range refused {
		delete(ports, port)
	}
	return ports
}

func judgePorts(sockets []socket, router bool) string {
	var open, alerts []string
	seen := map[string]bool{}
	for _, s := range sockets {
		name := fmt.Sprintf("%d/%s", s.port, s.proto)
		if seen[name] {
			continue
		}
		seen[name] = true
		switch {
		case s.mine && router && (name == "443/tcp" || name == "3478/udp"):
			open = append(open, name)
		case s.mine:
		case name == "22/tcp":
			open = append(open, name+" (ssh)")
		case s.proto == "udp" && (s.port == 68 || s.port == 546):
		default:
			open = append(open, name)
			alerts = append(alerts, name+" listens on the network")
		}
	}
	slices.Sort(open)
	if len(open) == 0 {
		return verdict("ports open to the network: none", alerts)
	}
	return verdict("ports open to the network: "+strings.Join(open, ", "), alerts)
}

// sshAccess asks the SSH server of this machine which ways in it offers, as an attacker would, without sending any
// password: its configuration files may not be readable by desk, its answer is what counts. Root is read from
// sshd_config when it says so.
func sshAccess() string {
	var password, keyboard bool
	refuse := errors.New("probe only")
	conn, err := ssh.Dial("tcp", "127.0.0.1:22", &ssh.ClientConfig{
		User: "desk-security-check",
		Auth: []ssh.AuthMethod{
			ssh.PasswordCallback(func() (string, error) { password = true; return "", refuse }),
			ssh.KeyboardInteractive(func(string, string, []string, []bool) ([]string, error) { keyboard = true; return nil, refuse }),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	})
	if conn != nil {
		conn.Close()
	}
	if err != nil && errors.Is(err, syscall.ECONNREFUSED) {
		return "ssh: not listening - ok"
	}
	var alerts []string
	if password {
		alerts = append(alerts, "passwords accepted (PasswordAuthentication no)")
	}
	if keyboard {
		alerts = append(alerts, "keyboard-interactive accepted (KbdInteractiveAuthentication no)")
	}
	if rootLogin() == "yes" {
		alerts = append(alerts, "root with a password (PermitRootLogin prohibit-password)")
	}
	if password || keyboard {
		return verdict("ssh: passwords on", alerts)
	}
	return verdict("ssh: keys only", alerts)
}

func rootLogin() string {
	data, _ := os.ReadFile("/etc/ssh/sshd_config")
	for _, line := range strings.Split(string(data), "\n") {
		if fields := strings.Fields(strings.ToLower(line)); len(fields) == 2 && fields[0] == "permitrootlogin" {
			return fields[1]
		}
	}
	return ""
}

// tunnelAccess lists the devices the coordination lets reach this machine: an unknown one is seen at once.
func tunnelAccess(node *tsnet.Server) string {
	client, err := node.LocalClient()
	if err != nil {
		return verdict("tunnel", []string{err.Error()})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	status, err := client.Status(ctx)
	if err != nil {
		return verdict("tunnel", []string{err.Error()})
	}
	var names []string
	for _, peer := range status.Peer {
		if peer.Tags != nil && peer.Tags.Len() > 0 {
			continue
		}
		names = append(names, peer.HostName)
	}
	slices.Sort(names)
	return verdict(fmt.Sprintf("tunnel: %d devices may reach this machine (%s)", len(names), strings.Join(names, ", ")), nil)
}

// certificate of the router of this machine, read as a device reads it.
func certificate(router string) string {
	if router == "" {
		return "certificate: no router on this machine - ok"
	}
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 10 * time.Second}, "tcp", "127.0.0.1:443", &tls.Config{ServerName: router})
	if err != nil {
		return verdict("certificate "+router, []string{err.Error()})
	}
	defer conn.Close()
	until := conn.ConnectionState().PeerCertificates[0].NotAfter
	text := fmt.Sprintf("certificate %s valid until %s", router, until.Format("2006-01-02"))
	if time.Until(until) < 14*24*time.Hour {
		return verdict(text, []string{"renews within 14 days, or failed to"})
	}
	return verdict(text, nil)
}
