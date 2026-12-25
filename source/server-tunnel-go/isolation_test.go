//go:build !windows

package main

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/netip"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"

	"tailscale.com/tsnet"
)

// TestIsolation is the promise of the cloud: two networks on one coordination, and a device of one neither sees,
// reaches nor resolves anything of the other.
func TestIsolation(t *testing.T) {
	startTestCoordination(t, "")
	for _, name := range []string{"alpha", "beta"} {
		if err := addNetwork(name, name+"-owner"); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(time.Second)

	join := func(name, network string, machine bool) *tsnet.Server {
		key, err := networkKey(network, "", machine)
		if err != nil {
			t.Fatal(err)
		}
		return joinWith(t, name, key)
	}
	alphaMachine := join("ws0", "alpha", true)
	betaMachine := join("ws0", "beta", true)
	alphaDevice := join("phone", "alpha", false)
	join("phone", "beta", false)

	serveSSH(t, alphaMachine)
	serveSSH(t, betaMachine)
	for _, m := range []*tsnet.Server{alphaMachine, betaMachine} {
		if err := exitNode(m, "http://"+coordination, true); err != nil {
			t.Fatal(err)
		}
	}
	alphaAddress, _ := alphaMachine.TailscaleIPs()
	betaAddress, _ := betaMachine.TailscaleIPs()
	deviceAddress, _ := alphaDevice.TailscaleIPs()

	// Peers: the device of alpha sees the machine of alpha, never anything of beta.
	local, err := alphaDevice.LocalClient()
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(30 * time.Second)
	for {
		status, err := local.Status(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		seen := map[netip.Addr]bool{}
		for _, peer := range status.Peer {
			for _, a := range peer.TailscaleIPs {
				seen[a] = true
			}
		}
		if seen[betaAddress] {
			t.Fatal("the device of alpha sees the machine of beta")
		}
		alphaExit := false
		for _, peer := range status.Peer {
			if peer.ExitNodeOption && slices.Contains(peer.TailscaleIPs, betaAddress) {
				t.Fatal("the device of alpha may leave through the machine of beta")
			}
			alphaExit = alphaExit || peer.ExitNodeOption && slices.Contains(peer.TailscaleIPs, alphaAddress)
		}
		if seen[alphaAddress] && alphaExit {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the device of alpha never saw the machine of alpha as its exit")
		}
		time.Sleep(500 * time.Millisecond)
	}

	// Reach: alpha's machine answers, beta's does not.
	dial := func(to netip.Addr) error { return reach(alphaDevice, to) }
	if err := eventually(func() error { return dial(alphaAddress) }); err != nil {
		t.Fatalf("alpha's device cannot reach alpha's machine: %v", err)
	}
	if err := dial(betaAddress); err == nil {
		t.Fatal("alpha's device reaches beta's machine")
	}

	// Names: alpha's device resolves ws0.alpha.desk, and nothing of beta.
	if a, ok := lookup("ws0.alpha.desk.", deviceAddress, [4]byte{}); !ok || netip.AddrFrom4(a) != alphaAddress {
		t.Fatalf("ws0.alpha.desk: %v %v", a, ok)
	}
	for _, name := range []string{"ws0.beta.desk.", "ws0.desk."} {
		if _, ok := lookup(name, deviceAddress, [4]byte{}); ok {
			t.Fatalf("alpha's device resolves %s", name)
		}
	}

	// Both networks have their ws0: beta's device resolves its own.
	betaDevice := join("tablet", "beta", false)
	betaDeviceAddress, _ := betaDevice.TailscaleIPs()
	if a, ok := lookup("ws0.beta.desk.", betaDeviceAddress, [4]byte{}); !ok || netip.AddrFrom4(a) != betaAddress {
		t.Fatalf("ws0.beta.desk: %v %v", a, ok)
	}
}

var coordinationState string

// startTestCoordination starts the coordination of the tests once (Headscale keeps its port): each test then works
// on its own networks.
func startTestCoordination(t *testing.T, before string) {
	t.Helper()
	if testing.Short() {
		t.Skip("starts a coordination")
	}
	if coordinationState != "" {
		t.Setenv("DESK_STATE", coordinationState)
		return
	}
	state, err := os.MkdirTemp("", "desk-coordination-")
	if err != nil {
		t.Fatal(err)
	}
	coordinationState = state
	os.Setenv("DESK_STATE", coordinationState)
	if err := os.WriteFile(pidFile(), []byte(strconv.Itoa(os.Getpid())), 0o600); err != nil {
		t.Fatal(err)
	}
	startCoordination("http://"+coordination, "0", "100.127.0.0/16")
}

func joinWith(t *testing.T, name, key string) *tsnet.Server {
	t.Helper()
	node := &tsnet.Server{Hostname: name, Dir: t.TempDir(), AuthKey: key, ControlURL: "http://" + coordination, Logf: func(string, ...any) {}}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if _, err := node.Up(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { node.Close() })
	return node
}

func serveSSH(t *testing.T, machine *tsnet.Server) {
	listener, err := machine.Listen("tcp", ":22")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			c, err := listener.Accept()
			if err != nil {
				return
			}
			c.Write([]byte("ok"))
			c.Close()
		}
	}()
}

func reach(from *tsnet.Server, to netip.Addr) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, err := from.Dial(ctx, "tcp", net.JoinHostPort(to.String(), "22"))
	if err != nil {
		return err
	}
	defer c.Close()
	c.SetReadDeadline(time.Now().Add(5 * time.Second))
	buffer := make([]byte, 2)
	_, err = c.Read(buffer)
	return err
}

func eventually(try func() error) error {
	var err error
	for range 7 {
		if err = try(); err == nil {
			return nil
		}
	}
	return err
}

// TestRelayAPI: the devices' API answers about the caller's network only.
func TestRelayAPI(t *testing.T) {
	startTestCoordination(t, "")
	for _, name := range []string{"gamma", "delta"} {
		if err := addNetwork(name, ""); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(time.Second)
	key, err := createKey("desk", []string{"tag:relay"})
	if err != nil {
		t.Fatal(err)
	}
	relayNode := joinWith(t, "desk", key)
	relayAddress, _ := relayNode.TailscaleIPs()
	listener, err := relayNode.Listen("tcp", ":80")
	if err != nil {
		t.Fatal(err)
	}
	go http.Serve(listener, relayAPI(relayNode, relayAddress.String()))

	join := func(name, network string, machine bool) *tsnet.Server {
		key, err := networkKey(network, "", machine)
		if err != nil {
			t.Fatal(err)
		}
		return joinWith(t, name, key)
	}
	gammaDevice := join("laptop", "gamma", false)
	deltaMachine := join("nas", "delta", true)
	deltaAddress, _ := deltaMachine.TailscaleIPs()
	var deltaID int64
	list, _ := nodes()
	for _, n := range list {
		if slices.Contains(n.Addresses, deltaAddress.String()) {
			deltaID = n.ID
		}
	}

	client := gammaDevice.HTTPClient()
	base := "http://" + relayAddress.String()
	var devices []struct {
		Name    string `json:"name"`
		Network string `json:"network"`
	}
	if err := eventually(func() error {
		res, err := client.Get(base + "/devices")
		if err != nil {
			return err
		}
		defer res.Body.Close()
		return json.NewDecoder(res.Body).Decode(&devices)
	}); err != nil {
		t.Fatal(err)
	}
	if len(devices) == 0 {
		t.Fatal("gamma's device sees no device")
	}
	for _, d := range devices {
		if d.Network != "gamma" {
			t.Fatalf("gamma's device sees %s of %s", d.Name, d.Network)
		}
	}
	request, _ := http.NewRequest(http.MethodDelete, base+"/devices/"+strconv.FormatInt(deltaID, 10), nil)
	res, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("gamma's device deleting delta's machine: %d", res.StatusCode)
	}
	if _, ok := nodeByID(deltaID); !ok {
		t.Fatal("delta's machine was deleted")
	}
}

// TestMigration runs what production runs once: the network of before networks (user desk, tag:machine) becomes
// the network home in place, and stays reachable under its new name, without linking anything again.
func TestMigration(t *testing.T) {
	startTestCoordination(t, "")
	before := `{
  "tagOwners": { "tag:relay": [], "tag:machine": [] },
  "autoApprovers": { "exitNode": ["tag:machine"] },
  "acls": [
    { "action": "accept", "src": ["desk@"], "dst": ["tag:relay:53,80", "tag:machine:22,80,443,3001,3389,60000-60010", "autogroup:internet:*"] }
  ]
}`
	if err := os.WriteFile(policyFile(), []byte(before), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := reloadPolicy(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Second)
	machineKey, err := createKey("desk", []string{"tag:machine"})
	if err != nil {
		t.Fatal(err)
	}
	machine := joinWith(t, "legacy", machineKey)
	serveSSH(t, machine)
	deviceKey, err := createKey("desk", nil)
	if err != nil {
		t.Fatal(err)
	}
	device := joinWith(t, "legacy-phone", deviceKey)
	machineAddress, _ := machine.TailscaleIPs()
	deviceAddress, _ := device.TailscaleIPs()
	if err := eventually(func() error { return reach(device, machineAddress) }); err != nil {
		t.Fatalf("before: %v", err)
	}
	idsBefore := map[string]int64{}
	list, _ := nodes()
	for _, n := range list {
		idsBefore[n.Hostname] = n.ID
	}

	// The new binary starts: the policy of the networks, without home yet.
	current, err := loadNetworks()
	if err != nil {
		t.Fatal(err)
	}
	if err := writePolicy(current); err != nil {
		t.Fatal(err)
	}
	if err := reloadPolicy(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Second)
	n, ok := nodeByID(idsBefore["legacy"])
	if !ok || !tagged(n, "tag:machine") {
		t.Fatalf("legacy lost tag:machine before the migration: %+v", n)
	}
	if err := reach(device, machineAddress); err == nil {
		t.Fatal("between the new start and the migration, the device of before reaches its machine")
	}

	for range 2 {
		if err := migrateNetwork("home"); err != nil {
			t.Fatal(err)
		}
	}
	list, _ = nodes()
	for _, n := range list {
		if id, known := idsBefore[n.Hostname]; known && (n.Hostname == "legacy" || n.Hostname == "legacy-phone") {
			if id != n.ID || networkOf(n) != "home" {
				t.Fatalf("%s after the migration: id %d (before %d), network %q", n.Hostname, n.ID, id, networkOf(n))
			}
		}
	}
	if err := eventually(func() error { return reach(device, machineAddress) }); err != nil {
		t.Fatalf("after: %v", err)
	}
	if a, ok := lookup("legacy.home.desk.", deviceAddress, [4]byte{}); !ok || netip.AddrFrom4(a) != machineAddress {
		t.Fatalf("legacy.home.desk: %v %v", a, ok)
	}

	// Renamed: same nodes, new name, still reachable; the old name is gone.
	if err := renameNetwork("home", "acme"); err != nil {
		t.Fatal(err)
	}
	list, _ = nodes()
	for _, n := range list {
		if id, known := idsBefore[n.Hostname]; known && (n.Hostname == "legacy" || n.Hostname == "legacy-phone") {
			if id != n.ID || networkOf(n) != "acme" {
				t.Fatalf("%s after the rename: id %d (before %d), network %q", n.Hostname, n.ID, id, networkOf(n))
			}
		}
	}
	if _, ok := findNetwork("home"); ok {
		t.Fatal("the network home is still there")
	}
	if err := eventually(func() error { return reach(device, machineAddress) }); err != nil {
		t.Fatalf("after the rename: %v", err)
	}
	if a, ok := lookup("legacy.acme.desk.", deviceAddress, [4]byte{}); !ok || netip.AddrFrom4(a) != machineAddress {
		t.Fatalf("legacy.acme.desk: %v %v", a, ok)
	}
	if _, ok := lookup("legacy.home.desk.", deviceAddress, [4]byte{}); ok {
		t.Fatal("legacy.home.desk still resolves")
	}
}
