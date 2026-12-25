package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"sync"
	"syscall"
	"time"

	"tailscale.com/ipn"
	"tailscale.com/tsnet"
)

// exitNode lets the devices go out to the internet through this machine, or not (desk exit off); the relay approves
// the route (autoApprovers).
func exitNode(node *tsnet.Server, relayURL string, on bool) error {
	relayHost = relayURL
	local, err := node.LocalClient()
	if err != nil {
		return err
	}
	if !on {
		_, err = local.EditPrefs(context.Background(), &ipn.MaskedPrefs{AdvertiseRoutesSet: true})
		return err
	}
	node.RegisterFallbackTCPHandler(func(_, dst netip.AddrPort) (func(net.Conn), bool) {
		if !public(dst.Addr()) {
			return nil, false
		}
		return func(conn net.Conn) {
			pipe(conn, func() (net.Conn, error) {
				return outbound.Dial("tcp", dst.String())
			})
		}, true
	})
	routes := []netip.Prefix{netip.MustParsePrefix("0.0.0.0/0"), netip.MustParsePrefix("::/0")}
	_, err = local.EditPrefs(context.Background(), &ipn.MaskedPrefs{
		Prefs:              ipn.Prefs{AdvertiseRoutes: routes},
		AdvertiseRoutesSet: true,
	})
	return err
}

var relayHost string

var denied = func() []netip.Prefix {
	var list []netip.Prefix
	for _, p := range []string{
		"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "198.18.0.0/15",
		"198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4",
		"64:ff9b::/96", "64:ff9b:1::/48", "2001::/32", "2001:db8::/32", "2002::/16", "fec0::/10",
	} {
		list = append(list, netip.MustParsePrefix(p))
	}
	return list
}()

var own = func() map[netip.Addr]bool {
	addresses := map[netip.Addr]bool{}
	if interfaces, err := net.InterfaceAddrs(); err == nil {
		for _, a := range interfaces {
			if prefix, err := netip.ParsePrefix(a.String()); err == nil {
				addresses[prefix.Addr().Unmap()] = true
			}
		}
	}
	if u, err := url.Parse(relayHost); err == nil {
		if ips, err := net.LookupIP(u.Hostname()); err == nil {
			for _, ip := range ips {
				if a, ok := netip.AddrFromSlice(ip); ok {
					addresses[a.Unmap()] = true
				}
			}
		}
	}
	return addresses
}

var outbound = &net.Dialer{
	Timeout: 15 * time.Second,
	Control: func(_, address string, _ syscall.RawConn) error {
		target, err := netip.ParseAddrPort(address)
		if err != nil || !public(target.Addr()) {
			return errors.New("destination not allowed through the exit node")
		}
		return nil
	},
}

var ownAddresses = sync.OnceValue(own)

func public(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ownAddresses()[ip] {
		return false
	}
	for _, prefix := range denied {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}

// exitCommand is desk exit on|off, as root or administrator: it writes the configuration as the account of desk, then
// restarts desk. Without on or off, it says whether this machine is an exit.
func exitCommand(args []string) error {
	if len(args) == 0 {
		if loadConfiguration().NoExit {
			fmt.Println("off: the devices do not go out to the internet through this machine")
		} else {
			fmt.Println("on: the devices of the network may go out to the internet through this machine")
		}
		return nil
	}
	if args[0] != "on" && args[0] != "off" {
		return errors.New("desk exit on|off")
	}
	if os.Getenv("DESK_CONFIGURE_ONLY") == "" && isAdmin() {
		self, err := os.Executable()
		if err != nil {
			return err
		}
		cmd := asService(self, "exit", args[0])
		cmd.Env = append(os.Environ(), "DESK_CONFIGURE_ONLY=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("%s", strings.TrimSpace(string(out)))
		}
		return restartDesk()
	}
	c := loadConfiguration()
	c.NoExit = args[0] == "off"
	return saveConfiguration(c)
}
