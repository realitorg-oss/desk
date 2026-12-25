package client

import (
	"context"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"github.com/tailscale/wireguard-go/tun"
	"html"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"tailscale.com/ipn"
	"tailscale.com/ipn/ipnstate"
	"tailscale.com/tailcfg"
	"tailscale.com/tsnet"
)

var ErrUnlinked = errors.New("this device was unlinked from desk")

type Device struct {
	ID       int64     `json:"id"`
	Name     string    `json:"name"`
	Network  string    `json:"network"`
	Online   bool      `json:"online"`
	LastSeen time.Time `json:"lastSeen"`
	Self     bool      `json:"self"`
	Machine  bool      `json:"machine"`
}

type Session struct {
	base      string
	node      *tsnet.Server
	server    string
	http      *http.Client
	closeOnce sync.Once
	Unlinked  chan struct{}
}

func Configured(base string) bool {
	_, err := os.Stat(filepath.Join(base, "server-url"))
	return err == nil
}

func Forget(base string) error {
	for _, name := range []string{"server-url", "server-key", "tunnel"} {
		if err := os.RemoveAll(filepath.Join(base, name)); err != nil {
			return err
		}
	}
	return nil
}

// Start joins the relay; cancelling ctx (a disconnection while it waits for the relay) gives up at once.
func Start(ctx context.Context, base, hostname, code string, device tun.Device) (*Session, error) {
	dir := filepath.Join(base, "tunnel")
	serverFile := filepath.Join(base, "server-url")
	authKey := ""
	if code != "" {
		i := strings.LastIndex(code, "/")
		if i < 0 || !strings.HasPrefix(code, "https://") || !strings.HasPrefix(code[i+1:], "hskey-") {
			return nil, errors.New("a device code looks like https://desk.example.com/hskey-auth-...")
		}
		if err := Forget(base); err != nil {
			return nil, err
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, err
		}
		authKey = code[i+1:]
		if err := os.WriteFile(serverFile, []byte(code[:i]), 0o600); err != nil {
			return nil, err
		}
	}
	controlURL, err := os.ReadFile(serverFile)
	if err != nil {
		return nil, errors.New("first connection: a device code is needed")
	}
	node := &tsnet.Server{
		Hostname:   hostname,
		Dir:        dir,
		AuthKey:    authKey,
		ControlURL: string(controlURL),
		Logf:       func(string, ...any) {},
		Tun:        device,
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	if err := up(ctx, node, authKey == ""); err != nil {
		node.Close()
		if errors.Is(err, ErrUnlinked) {
			Forget(base)
		}
		return nil, err
	}
	if device != nil {
		local, err := node.LocalClient()
		if err == nil {
			_, err = local.EditPrefs(ctx, &ipn.MaskedPrefs{Prefs: ipn.Prefs{ShieldsUp: true}, ShieldsUpSet: true})
		}
		if err != nil {
			node.Close()
			return nil, err
		}
	}
	ip, err := peer(ctx, node, "desk", filepath.Join(base, "server-key"))
	if err != nil {
		node.Close()
		return nil, err
	}
	s := &Session{base: base, node: node, server: ip, Unlinked: make(chan struct{})}
	s.http = &http.Client{
		Timeout:   15 * time.Second,
		Transport: &http.Transport{DialContext: node.Dial},
	}
	go s.watch()
	return s, nil
}

func up(ctx context.Context, node *tsnet.Server, existing bool) error {
	if err := node.Start(); err != nil {
		return err
	}
	lc, err := node.LocalClient()
	if err != nil {
		return err
	}
	var since time.Time
	for {
		status, err := lc.StatusWithoutPeers(ctx)
		if err != nil {
			return err
		}
		switch {
		case status.BackendState == ipn.Running.String():
			return nil
		case existing && status.BackendState == ipn.NeedsLogin.String():
			if since.IsZero() {
				since = time.Now()
			} else if time.Since(since) > 2*time.Second {
				return ErrUnlinked
			}
		default:
			since = time.Time{}
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("the server did not answer: %w", ctx.Err())
		case <-time.After(300 * time.Millisecond):
		}
	}
}

func (s *Session) watch() {
	lc, err := s.node.LocalClient()
	if err != nil {
		return
	}
	for {
		time.Sleep(2 * time.Second)
		status, err := lc.StatusWithoutPeers(context.Background())
		if err != nil {
			return
		}
		if status.BackendState == ipn.NeedsLogin.String() {
			s.Close()
			Forget(s.base)
			close(s.Unlinked)
			return
		}
	}
}

func (s *Session) Base() string { return s.base }

func (s *Session) Address() string {
	v4, _ := s.node.TailscaleIPs()
	return v4.String()
}

func (s *Session) Server() string { return s.server }

func (s *Session) Close() {
	s.closeOnce.Do(func() {
		s.node.Close()
	})
}

func (s *Session) api(method, path string) (*http.Response, error) {
	req, err := http.NewRequest(method, "http://"+net.JoinHostPort(s.server, "80")+path, nil)
	if err != nil {
		return nil, err
	}
	res, err := s.http.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 300 {
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		return nil, fmt.Errorf("desk answered %d: %s", res.StatusCode, strings.TrimSpace(string(body)))
	}
	return res, nil
}

func (s *Session) Devices() ([]Device, error) {
	res, err := s.api(http.MethodGet, "/devices")
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var devices []Device
	return devices, json.NewDecoder(res.Body).Decode(&devices)
}

func (s *Session) Code() (string, error) {
	res, err := s.api(http.MethodPost, "/code")
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	var body struct {
		Code string `json:"code"`
	}
	return body.Code, json.NewDecoder(res.Body).Decode(&body)
}

type Exit struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
}

func (s *Session) Exits() ([]Exit, error) {
	local, err := s.node.LocalClient()
	if err != nil {
		return nil, err
	}
	status, err := local.Status(context.Background())
	if err != nil {
		return nil, err
	}
	exits := []Exit{}
	for _, peer := range status.Peer {
		if peer.ExitNodeOption {
			if address := machineAddress(peer); address != "" {
				exits = append(exits, Exit{ID: string(peer.ID), Name: peer.HostName, Address: address})
			}
		}
	}
	return exits, nil
}

// Configure picks the exit machine ("" for none). The device always refuses incoming connections:
// only the machines have a name and are reached.
func (s *Session) Configure(exit string) error {
	local, err := s.node.LocalClient()
	if err != nil {
		return err
	}
	_, err = local.EditPrefs(context.Background(), &ipn.MaskedPrefs{
		Prefs:         ipn.Prefs{ShieldsUp: true, ExitNodeID: tailcfg.StableNodeID(exit)},
		ShieldsUpSet:  true,
		ExitNodeIDSet: true,
		ExitNodeIPSet: true,
	})
	return err
}

// Profile is one configuration profile with the authority of every machine, each limited to its
// own <name>.<network>.desk.
func (s *Session) Profile() ([]byte, error) {
	local, err := s.node.LocalClient()
	if err != nil {
		return nil, err
	}
	status, err := local.Status(context.Background())
	if err != nil {
		return nil, err
	}
	var certificates [][]byte
	names := map[string]int{}
	for _, peer := range status.Peer {
		if name := machineAddress(peer); name != "" {
			names[name]++
		}
	}
	for _, peer := range status.Peer {
		// The address the relay's DNS answers for, from the network the coordination gave the machine (its tag):
		// <host name>.<network>.desk, unique in the network, else not trusted at all.
		name := machineAddress(peer)
		if name == "" || names[name] != 1 || len(peer.TailscaleIPs) == 0 {
			continue
		}
		res, err := s.http.Get("http://" + net.JoinHostPort(peer.TailscaleIPs[0].String(), "80") + "/authority.pem")
		if err != nil {
			continue
		}
		body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<16))
		res.Body.Close()
		if block, _ := pem.Decode(body); res.StatusCode == http.StatusOK && block != nil {
			// An authority is trusted for its own machine only: limited to its address, and to nothing else.
			if certificate, err := x509.ParseCertificate(block.Bytes); err == nil && certificate.IsCA && certificate.MaxPathLenZero &&
				certificate.PermittedDNSDomainsCritical && len(certificate.PermittedDNSDomains) == 1 && certificate.PermittedDNSDomains[0] == name &&
				len(certificate.PermittedIPRanges) == 0 && excludesAllIPs(certificate) && len(certificate.PermittedEmailAddresses) == 0 && len(certificate.PermittedURIDomains) == 0 {
				certificates = append(certificates, certificate.Raw)
			}
		}
	}
	if len(certificates) == 0 {
		return nil, errors.New("no machine answered")
	}
	return ProfileOf(certificates), nil
}

// machineAddress is <host name>.<network>.desk for a machine of a network, empty for anything else.
func machineAddress(peer *ipnstate.PeerStatus) string {
	if peer.Tags == nil {
		return ""
	}
	network := ""
	for _, t := range peer.Tags.All() {
		if name, ok := strings.CutPrefix(t, "tag:"); ok && name != "relay" {
			network = name
		}
	}
	host := strings.ToLower(peer.HostName)
	if network == "" || !label.MatchString(network) || !label.MatchString(host) {
		return ""
	}
	return host + "." + network + ".desk"
}

var label = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}$`)

func excludesAllIPs(certificate *x509.Certificate) bool {
	v4, v6 := false, false
	for _, r := range certificate.ExcludedIPRanges {
		ones, bits := r.Mask.Size()
		if ones != 0 {
			continue
		}
		v4 = v4 || len(r.IP) == net.IPv4len && bits == 32
		v6 = v6 || len(r.IP) == net.IPv6len && bits == 128
	}
	return v4 && v6
}

// ProfileOf is an Apple configuration profile trusting these authorities.
func ProfileOf(certificates [][]byte) []byte {
	var payloads strings.Builder
	var seed []byte
	for i, der := range certificates {
		certificate, _ := x509.ParseCertificate(der)
		seed = append(seed, der...)
		payloads.WriteString(`
		<dict>
			<key>PayloadCertificateFileName</key>
			<string>desk.cer</string>
			<key>PayloadContent</key>
			<data>` + base64.StdEncoding.EncodeToString(der) + `</data>
			<key>PayloadDisplayName</key>
			<string>` + html.EscapeString(certificate.Subject.CommonName) + `</string>
			<key>PayloadIdentifier</key>
			<string>desk.authority.` + strconv.Itoa(i) + `</string>
			<key>PayloadType</key>
			<string>com.apple.security.root</string>
			<key>PayloadUUID</key>
			<string>` + uuid(der, 1) + `</string>
			<key>PayloadVersion</key>
			<integer>1</integer>
		</dict>`)
	}
	return []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>PayloadContent</key>
	<array>` + payloads.String() + `
	</array>
	<key>PayloadDisplayName</key>
	<string>Desk</string>
	<key>PayloadDescription</key>
	<string>Certificats de vos machines Desk, chacun limité à son adresse .desk.</string>
	<key>PayloadIdentifier</key>
	<string>desk.machines</string>
	<key>PayloadType</key>
	<string>Configuration</string>
	<key>PayloadUUID</key>
	<string>` + uuid(seed, 2) + `</string>
	<key>PayloadVersion</key>
	<integer>1</integer>
</dict>
</plist>
`)
}

func uuid(seed []byte, n byte) string {
	b := make([]byte, 16)
	for i, c := range seed {
		b[i%16] ^= c
	}
	b[0] ^= n
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%X-%X-%X-%X-%X", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func (s *Session) Unlink(id int64) error {
	devices, err := s.Devices()
	if err != nil {
		return err
	}
	self := false
	for _, d := range devices {
		if d.ID == id && d.Self {
			self = true
		}
	}
	res, err := s.api(http.MethodDelete, "/devices/"+strconv.FormatInt(id, 10))
	if err != nil {
		return err
	}
	res.Body.Close()
	if self {
		s.Close()
		return Forget(s.base)
	}
	return nil
}

func peer(ctx context.Context, node *tsnet.Server, hostname, pinFile string) (string, error) {
	client, err := node.LocalClient()
	if err != nil {
		return "", err
	}
	var matches []*ipnstate.PeerStatus
	pinned, _ := os.ReadFile(pinFile)
	for range 30 {
		status, err := client.Status(ctx)
		if err != nil {
			return "", err
		}
		matches = nil
		for _, p := range status.Peer {
			if len(p.TailscaleIPs) == 0 {
				continue
			}
			if len(pinned) > 0 && p.PublicKey.String() == string(pinned) {
				return p.TailscaleIPs[0].String(), nil
			}
			if len(pinned) == 0 && p.HostName == hostname {
				matches = append(matches, p)
			}
		}
		if len(matches) > 0 {
			break
		}
		time.Sleep(time.Second)
	}
	if len(pinned) > 0 {
		return "", fmt.Errorf("the pinned server is not in the tunnel; remove %s to pin another one", pinFile)
	}
	if len(matches) != 1 {
		return "", fmt.Errorf("%d tunnel nodes named %s, expected one", len(matches), hostname)
	}
	if err := os.WriteFile(pinFile, []byte(matches[0].PublicKey.String()), 0o600); err != nil {
		return "", err
	}
	return matches[0].TailscaleIPs[0].String(), nil
}
