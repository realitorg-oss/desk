package main

import (
	"encoding/json"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strconv"

	"tailscale.com/tsnet"
)

// The ports people open on this computer (userPorts): listed at GET /ports on :80, every few seconds by the apps,
// and reached at <machine>:<port>, piped to the loopback the port listens on (localhost may be ::1 only).

func forwardUserPorts(node *tsnet.Server) {
	node.RegisterFallbackTCPHandler(func(_, dst netip.AddrPort) (func(net.Conn), bool) {
		v4, v6 := node.TailscaleIPs()
		if dst.Addr() != v4 && dst.Addr() != v6 {
			return nil, false
		}
		loopback, ok := userPorts()[int(dst.Port())]
		if !ok {
			return nil, false
		}
		target := net.JoinHostPort(loopback, strconv.Itoa(int(dst.Port())))
		return func(conn net.Conn) {
			pipe(conn, func() (net.Conn, error) { return net.Dial("tcp", target) })
		}, true
	})
}

func servePorts(w http.ResponseWriter, _ *http.Request) {
	ports := []int{}
	for port := range userPorts() {
		ports = append(ports, port)
	}
	slices.Sort(ports)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(ports)
}
