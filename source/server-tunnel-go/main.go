package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"tailscale.com/tsnet"
)

const coordination = "127.0.0.1:8081"

// What Real-IT.org adds to desk for its own service, in cloud_*.go; nil in the open source edition.
var (
	cloudCommand func(args []string) bool           // true: the command was one of the service
	cloudPages   func(public *url.URL) http.Handler // the site and the accounts
)

//go:embed devices.html headscale.yaml
var files embed.FS

var usage = `usage:
  desk                       with no arguments, as by a double click: the desktop setup, in the browser
  desk server                     run the cloud coordination: networks of several owners
  desk router                     run the coordination of one network, DESK_NETWORK, on this computer
  desk network add <name>         on the server: add a network
  desk network migrate <name>     on the server, once: make the network of before networks the network <name>
  desk network rename <old> <new> on the server: rename a network, its machines take their new address
  desk code [network] [machine]   on the server or router: print a device code, or a machine code
  desk join <machine code>   on a machine: join the relay (then start the machine)
  desk host <address> <network> as root or administrator: this machine is the main node of its network, prints a first device code
  desk devices               on the main node: list the devices and machines of its network
  desk remove <name>         on the main node: take a device or a machine out of its network
  desk drive [add <name> <folder>|remove <name>]
                             as root or administrator: the folders of this machine shared with the network (SMB)
  desk exit [on|off]         as root or administrator: whether the devices may go out to the internet through this machine
  desk log                   as root or administrator: the last lines of the log of desk
  desk uninstall             as root or administrator: remove desk, its service and its state from this machine
  desk version               print the version of this desk
  desk update                on Linux and macOS, as root: install a newer signed version (done every six hours)
  desk serve                 run the machine; with DESK_NETWORK and DESK_URL, it also runs that network (its router)
  desk service install       on Windows, as administrator: run the machine as the service desk
  desk service uninstall     on Windows: remove the service desk`

func main() {
	log.SetFlags(0)
	args := os.Args[1:]
	if len(args) > 0 && (args[0] == "serve" || args[0] == "code" || args[0] == "network" || args[0] == "devices" || args[0] == "remove") {
		loadHost()
	}
	if len(args) > 0 && (args[0] == "code" || args[0] == "network" || args[0] == "devices" || args[0] == "remove") {
		useRouterState()
	}
	if cloudCommand != nil && cloudCommand(args) {
		return
	}
	switch {
	case len(args) == 0:
		desktopSetup()
	case len(args) == 1 && (args[0] == "help" || args[0] == "-h" || args[0] == "--help"):
		fmt.Println(usage)
	case len(args) == 1 && args[0] == "server":
		coordinator("100.127.0.0/16")
	case len(args) == 1 && args[0] == "router":
		router()
	case len(args) == 3 && args[0] == "network" && args[1] == "add":
		connectControl()
		if err := addNetwork(args[2], ""); err != nil {
			log.Fatal(err)
		}
	case len(args) == 3 && args[0] == "network" && args[1] == "migrate":
		connectControl()
		if err := migrateNetwork(args[2]); err != nil {
			log.Fatal(err)
		}
	case len(args) == 4 && args[0] == "network" && args[1] == "rename":
		connectControl()
		if err := renameNetwork(args[2], args[3]); err != nil {
			log.Fatal(err)
		}
	case len(args) >= 1 && len(args) <= 3 && args[0] == "code":
		printCode(args[1:])
	case len(args) == 2 && args[0] == "join":
		joinRelay(args[1])
	case len(args) == 1 && args[0] == "serve":
		runService(serve)
	case len(args) == 3 && args[0] == "host":
		hostCommand(args[1], args[2])
	case len(args) == 1 && args[0] == "devices":
		text, err := devicesText()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Print(text)
	case len(args) == 2 && args[0] == "remove":
		if err := removeDevice(args[1]); err != nil {
			log.Fatal(err)
		}
	case len(args) >= 1 && args[0] == "drive":
		if err := driveCommand(args[1:]); err != nil {
			log.Fatal(err)
		}
	case len(args) >= 1 && len(args) <= 2 && args[0] == "exit":
		if err := exitCommand(args[1:]); err != nil {
			log.Fatal(err)
		}
	case len(args) == 1 && args[0] == "log":
		text, err := logText()
		fmt.Print(text)
		if err != nil {
			log.Fatal(err)
		}
	case len(args) == 1 && args[0] == "uninstall":
		if !isAdmin() {
			log.Fatal("as root (sudo desk uninstall) on Linux and macOS, as administrator on Windows")
		}
		if err := uninstall(); err != nil {
			log.Fatal(err)
		}
		fmt.Println("desk is uninstalled, its state with it")
	case len(args) == 1 && args[0] == "version":
		fmt.Println(version)
	case len(args) == 1 && args[0] == "update":
		if err := update(); err != nil {
			log.Fatal(err)
		}
	case len(args) == 2 && args[0] == "service" && args[1] == "install":
		if err := installService(); err != nil {
			log.Fatal(err)
		}
	case len(args) == 2 && args[0] == "service" && args[1] == "uninstall":
		if err := uninstallService(); err != nil {
			log.Fatal(err)
		}
	default:
		log.Fatal(usage)
	}
}

func publicURL() *url.URL {
	u, err := url.Parse(os.Getenv("DESK_URL"))
	if err != nil || u.Host == "" {
		log.Fatal("set DESK_URL: the public address of the relay, such as https://desk.example.com")
	}
	return u
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// coordinator runs Headscale and its DERP relay, served in plain HTTP on 8080 behind the TLS proxy of the
// host, and joins it as the node desk (tag:relay): the devices' API and the DNS of .desk.
func coordinator(prefix string) {
	public := publicURL()
	stun := os.Getenv("DESK_STUN_PORT")
	if stun == "" {
		stun = "3478"
	}
	if err := os.WriteFile(pidFile(), []byte(strconv.Itoa(os.Getpid())), 0o600); err != nil {
		log.Fatal(err)
	}
	startCoordination(public.String(), stun, prefix)
	key := ""
	if !exists(tunnelDir()) {
		var err error
		if key, err = createKey("desk", []string{"tag:relay"}); err != nil {
			log.Fatal(err)
		}
	}
	node, err := up("desk", key)
	if err != nil {
		log.Fatal(err)
	}
	v4, _ := node.TailscaleIPs()
	listener, err := node.Listen("tcp", ":80")
	if err != nil {
		log.Fatal(err)
	}
	go func() { log.Fatal(http.Serve(listener, relayAPI(node, v4.String()))) }()
	conn, err := node.ListenPacket("udp", net.JoinHostPort(v4.String(), "53"))
	if err != nil {
		log.Fatal(err)
	}
	go resolve(conn, v4.As4())
	log.Print("relay node desk listening on 53 and 80")
	proxy := httputil.NewSingleHostReverseProxy(&url.URL{Scheme: "http", Host: coordination})
	files := downloadFiles()
	pages := http.NotFoundHandler()
	if cloudPages != nil {
		pages = cloudPages(public)
	}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, prefix := range []string{"/ts2021", "/key", "/derp", "/bootstrap-dns", "/machine/", "/health"} {
			if strings.HasPrefix(r.URL.Path, prefix) {
				proxy.ServeHTTP(w, r)
				return
			}
		}
		if strings.HasPrefix(r.URL.Path, "/download/") {
			files.ServeHTTP(w, r)
			return
		}
		pages.ServeHTTP(w, r)
	})
	log.Fatal(listenPublic(public.Hostname(), handler))
}

// printCode takes [network] [machine]; the network may be left out where there is only one.
func printCode(args []string) {
	connectControl()
	machine := len(args) > 0 && args[len(args)-1] == "machine"
	if machine {
		args = args[:len(args)-1]
	}
	name := ""
	if len(args) == 1 {
		name = args[0]
	} else if list, err := loadNetworks(); err == nil && len(list) == 1 {
		name = list[0].Name
	} else {
		log.Fatal("which network? desk code <network> [machine]")
	}
	code, err := networkCode(name, "", machine)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(code)
}

func networkCode(name, memberName string, machine bool) (string, error) {
	key, err := networkKey(name, memberName, machine)
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(publicURL().String(), "/") + "/" + key, nil
}

// up starts the relay's own node on the local coordination. authKey is needed the first time only.
func up(hostname, authKey string) (*tsnet.Server, error) {
	node := &tsnet.Server{
		Hostname:   hostname,
		Dir:        tunnelDir(),
		AuthKey:    authKey,
		ControlURL: "http://" + coordination,
		Logf:       func(string, ...any) {},
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if _, err := node.Up(ctx); err != nil {
		node.Close()
		return nil, fmt.Errorf("joining the tunnel failed: %w", err)
	}
	return node, nil
}

func joinRelay(code string) {
	if err := joinCode(code); err != nil {
		log.Fatal(err)
	}
	log.Printf("this machine joins %s at the next start: %s", code[:strings.LastIndex(code, "/")], startHint)
}

func joinCode(code string) error {
	i := strings.LastIndex(code, "/")
	if i < 0 || !strings.HasPrefix(code, "https://") || !strings.HasPrefix(code[i+1:], "hskey-") {
		return errors.New("a machine code looks like https://desk.example.com/hskey-auth-...")
	}
	if exists(tunnelDir()) {
		return fmt.Errorf("this machine already joined a relay: remove %s to join again", tunnelDir())
	}
	c := loadConfiguration()
	c.URL, c.Key = code[:i], code[i+1:]
	if c.Name == "" {
		c.Name = machineName()
	}
	return saveConfiguration(c)
}

func machineName() string {
	name, err := os.Hostname()
	if err != nil {
		log.Fatal(err)
	}
	name, _, _ = strings.Cut(strings.ToLower(name), ".")
	return name
}

var forwards = []struct{ tunnel, local string }{
	{":22", "127.0.0.1:22"},
	{":3001", "127.0.0.1:3001"},
	{":3389", "127.0.0.1:3389"},
}

// serve runs a machine: the node <name>.<network>.desk (tag:<network>) on the relay, with the services of this
// computer, its exit route and HTTPS under its own authority. Nothing listens outside the tunnel.
func serve() {
	c := loadConfiguration()
	if c.Name == "" {
		c.Name = machineName()
	}
	if os.Getenv("DESK_NETWORK") != "" {
		hostNetwork(&c)
		c = loadConfiguration()
	}
	if c.URL == "" {
		log.Fatal("no relay yet: desk join <machine code>, from desk code machine on the relay")
	}
	if c.Name == "" {
		c.Name = machineName()
	}
	node := &tsnet.Server{
		Hostname:   c.Name,
		Dir:        tunnelDir(),
		AuthKey:    c.Key,
		ControlURL: c.URL,
		Logf:       func(string, ...any) {},
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	if _, err := node.Up(ctx); err != nil {
		log.Fatalf("joining %s failed: %v", c.URL, err)
	}
	cancel()
	if c.Key != "" {
		c.Key = ""
		if err := saveConfiguration(c); err != nil {
			log.Print(err)
		}
	}
	if err := exitNode(node, c.URL, !c.NoExit); err != nil {
		log.Print(err)
	}
	shares := forwards
	if len(c.Drives) > 0 {
		shares = append(shares, struct{ tunnel, local string }{":445", "127.0.0.1:445"})
	}
	for _, f := range shares {
		listener, err := node.Listen("tcp", f.tunnel)
		if err != nil {
			log.Fatal(err)
		}
		go accept(listener, f.local)
	}
	if err := forwardMosh(node); err != nil {
		log.Fatal(err)
	}
	forwardUserPorts(node)
	network, err := networkOfSelf(node)
	if err != nil {
		log.Fatal(err)
	}
	address := c.Name + "." + network + "." + domain
	authority, err := loadAuthority(address)
	if err != nil {
		log.Fatal(err)
	}
	if err := web(node, authority); err != nil {
		log.Fatal(err)
	}
	log.Printf("machine %s listening on 22, 80, 443, 3001, 3389, udp %d-%d (mosh) and the ports opened by its users", address, moshFirst, moshLast)
	router := ""
	if os.Getenv("DESK_NETWORK") != "" {
		router = publicURL().Hostname()
	}
	go securityReport(node, router)
	select {}
}

func accept(listener net.Listener, target string) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal(err)
		}
		go pipe(conn, func() (net.Conn, error) { return net.Dial("tcp", target) })
	}
}

func pipe(conn net.Conn, dial func() (net.Conn, error)) {
	defer conn.Close()
	upstream, err := dial()
	if err != nil {
		if !errors.Is(err, net.ErrClosed) {
			log.Print(err)
		}
		return
	}
	defer upstream.Close()
	done := make(chan struct{}, 2)
	go func() { io.Copy(upstream, conn); done <- struct{}{} }()
	go func() { io.Copy(conn, upstream); done <- struct{}{} }()
	<-done
}

// networkOfSelf is the network the code of this machine gave it: its tag.
func networkOfSelf(node *tsnet.Server) (string, error) {
	local, err := node.LocalClient()
	if err != nil {
		return "", err
	}
	status, err := local.StatusWithoutPeers(context.Background())
	if err != nil {
		return "", err
	}
	if status.Self != nil && status.Self.Tags != nil {
		for _, t := range status.Self.Tags.All() {
			if name, ok := strings.CutPrefix(t, "tag:"); ok && label.MatchString(name) {
				return name, nil
			}
		}
	}
	return "", errors.New("this machine has no network: join again with a machine code")
}
