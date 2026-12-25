package mobile

import (
	"errors"
	"net"
	"time"

	"github.com/tailscale/wireguard-go/tun"
	"tailscale.com/net/netmon"
)

// fdTUN opens the interface VpnService made. Unmonitored: watching it takes a netlink socket, which Android
// denies apps.
func fdTUN(fd int) (tun.Device, error) {
	device, _, err := tun.CreateUnmonitoredTUNFromFD(fd)
	return device, err
}

// Android denies apps the netlink socket net.Interfaces reads, so the tunnel would not start ("netlinkrib:
// permission denied"). The interface list is one made-up interface carrying the addresses the kernel picks for
// outbound sockets; dialing UDP sends nothing. Same approach as tailscale.com/feature/androidbin, which is not
// registered in the cgo builds gomobile makes.
func init() {
	netmon.RegisterInterfaceGetter(func() ([]netmon.Interface, error) {
		var addrs []net.Addr
		for _, target := range [][2]string{{"udp4", "8.8.8.8:53"}, {"udp6", "[2001:4860:4860::8888]:53"}} {
			c, err := (&net.Dialer{Timeout: 2 * time.Second}).Dial(target[0], target[1])
			if err != nil {
				continue
			}
			ip := c.LocalAddr().(*net.UDPAddr).IP
			c.Close()
			if ip.IsLoopback() || ip.IsUnspecified() {
				continue
			}
			bits := 128
			if ip.To4() != nil {
				bits = 32
			}
			addrs = append(addrs, &net.IPNet{IP: ip, Mask: net.CIDRMask(bits, bits)})
		}
		if len(addrs) == 0 {
			return nil, errors.New("no outbound route")
		}
		return []netmon.Interface{{
			Interface: &net.Interface{MTU: 1500, Name: "android", Flags: net.FlagUp | net.FlagRunning},
			AltAddrs:  addrs,
		}}, nil
	})
}
