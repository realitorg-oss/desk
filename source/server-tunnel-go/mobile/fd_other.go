//go:build !android

package mobile

import (
	"errors"

	"github.com/tailscale/wireguard-go/tun"
)

func fdTUN(int) (tun.Device, error) { return nil, errors.New("StartFD is for Android") }
