package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/crypto/acme/autocert"
)

// A machine with DESK_NETWORK also runs its network: desk serve starts desk router beside it, in its own state
// (<state>/router), on 443 with its own certificate (DESK_HTTPS=auto), and joins it. One service, one package: no
// proxy, no container.

func routerState() string { return filepath.Join(defaultStateDir(), "router") }

// useRouterState points desk code and desk network at the router of this machine, when there is one, and takes
// its address from the service's environment file when the shell has none.
func useRouterState() {
	if os.Getenv("DESK_STATE") != "" || !exists(filepath.Join(routerState(), "headscale")) {
		return
	}
	os.Setenv("DESK_STATE", routerState())
}

func self(args ...string) *exec.Cmd {
	path, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	cmd := exec.Command(path, args...)
	cmd.Env = append(os.Environ(), "DESK_STATE="+routerState(), "DESK_HTTPS=auto")
	return cmd
}

// hostNetwork starts the router of this machine and, the first time, takes a machine code from it.
func hostNetwork(c *configuration) {
	router := self("router")
	router.Stdout, router.Stderr = os.Stderr, os.Stderr
	if err := router.Start(); err != nil {
		log.Fatal(err)
	}
	go func() { log.Fatalf("router stopped: %v", router.Wait()) }()
	waitCoordination()
	if exists(tunnelDir()) || c.Key != "" {
		return
	}
	var out bytes.Buffer
	code := self("code", "machine")
	code.Stdout, code.Stderr = &out, os.Stderr
	if err := code.Run(); err != nil {
		log.Fatal(err)
	}
	value := strings.TrimSpace(out.String())
	i := strings.LastIndex(value, "/")
	if i < 0 {
		log.Fatalf("router gave no machine code")
	}
	c.URL, c.Key = value[:i], value[i+1:]
	if err := saveConfiguration(*c); err != nil {
		log.Fatal(err)
	}
	log.Printf("%s joins its own network at %s", c.Name, c.URL)
}

// listenPublic serves the coordination: plain HTTP on 8080 behind a proxy, or itself on 443 with a certificate of
// Let's Encrypt (TLS-ALPN, nothing on 80) when DESK_HTTPS=auto.
func listenPublic(host string, handler http.Handler) error {
	if os.Getenv("DESK_HTTPS") != "auto" {
		server := &http.Server{Addr: ":8080", Handler: handler, ReadHeaderTimeout: 10 * time.Second}
		return server.ListenAndServe()
	}
	certificates := &autocert.Manager{
		Prompt:     autocert.AcceptTOS,
		HostPolicy: autocert.HostWhitelist(host),
		Cache:      autocert.DirCache(filepath.Join(stateDir(), "certificates")),
	}
	listener, err := net.Listen("tcp", ":443")
	if err != nil {
		return err
	}
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second, TLSConfig: &tls.Config{GetCertificate: certificates.GetCertificate, NextProtos: []string{"h2", "http/1.1", "acme-tls/1"}}}
	return server.ServeTLS(listener, "", "")
}

// hostCommand: desk host <address> <network>, as root on Linux, as administrator on Windows. It puts the machine in
// main node mode (host.json in its state), opens 443/tcp and 3478/udp in its firewall, (re)starts desk and prints the
// code of a first device.
func hostCommand(address, network string) {
	if !isAdmin() {
		log.Fatal("as root (sudo desk host ...) on Linux and macOS, in a PowerShell run as administrator on Windows")
	}
	code, err := hostSetup(address, network)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s runs the network %s. Code of a first device, to paste in the Desk app (once, within an hour):\n%s\n", publicAddress(address), network, code)
}

func publicAddress(address string) string {
	if !strings.Contains(address, "://") {
		return "https://" + address
	}
	return address
}

// hostSetup makes this machine the main node of network at address, for desk host and the desktop setup.
func hostSetup(address, network string) (string, error) {
	address = publicAddress(address)
	if err := saveHost(host{URL: address, Network: network}); err != nil {
		return "", err
	}
	if err := openFirewall(); err != nil {
		log.Printf("firewall: %v; open 443/tcp and 3478/udp yourself", err)
	}
	if err := restartDesk(); err != nil {
		return "", err
	}
	// The router takes a few seconds to start, the first time a certificate too.
	for range 60 {
		if code, err := newCode(false); err == nil {
			return code, nil
		}
		time.Sleep(2 * time.Second)
	}
	return "", fmt.Errorf("the network did not start: %s", logHint)
}

// newCode asks the router of this machine for the code of a device, or of a machine.
func newCode(machine bool) (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	args := []string{"code"}
	if machine {
		args = append(args, "machine")
	}
	cmd := asService(self, args...)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// host is what makes a machine the main node of its network, written by desk host.
type host struct {
	URL     string `json:"url"`
	Network string `json:"network"`
}

func hostFile() string { return filepath.Join(defaultStateDir(), "host.json") }

func saveHost(h host) error {
	if err := secureStateDir(); err != nil {
		return err
	}
	if err := os.MkdirAll(defaultStateDir(), 0o755); err != nil {
		return err
	}
	return saveHostIn(defaultStateDir(), h)
}

func saveHostIn(dir string, h host) error {
	data, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return err
	}
	// The state belongs to the service's user, who could put a link at host.json: root writes a new file of a
	// random name (O_EXCL, never through a link) and renames it over, which replaces a link, not its target.
	file, err := os.CreateTemp(dir, ".host-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(append(data, '\n')); err != nil {
		file.Close()
		return err
	}
	if err := file.Chmod(0o644); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), filepath.Join(dir, "host.json"))
}

// loadHost gives DESK_URL and DESK_NETWORK of host.json to this process, unless they are set already.
func loadHost() {
	data, err := os.ReadFile(hostFile())
	if err != nil {
		return
	}
	var h host
	if json.Unmarshal(data, &h) != nil {
		return
	}
	if os.Getenv("DESK_URL") == "" && h.URL != "" {
		os.Setenv("DESK_URL", h.URL)
	}
	if os.Getenv("DESK_NETWORK") == "" && h.Network != "" {
		os.Setenv("DESK_NETWORK", h.Network)
	}
}
