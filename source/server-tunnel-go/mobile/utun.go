package mobile

import (
	"errors"
	"os"
	"strings"

	"github.com/tailscale/wireguard-go/tun"
	"golang.org/x/sys/unix"
)

func utun() (tun.Device, error) {
	for fd := 0; fd < 1024; fd++ {
		name, err := unix.GetsockoptString(fd, 2, 2)
		if err == nil && strings.HasPrefix(name, "utun") {
			return tun.CreateTUNFromFile(os.NewFile(uintptr(fd), name), 0)
		}
	}
	return nil, errors.New("no tunnel interface: set the network settings first")
}
