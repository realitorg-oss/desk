package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"runtime/debug"
	"sync"

	"github.com/tailscale/wireguard-go/tun"
	_ "golang.org/x/mobile/bind"

	"realitorg-desk/server/client"
)

var (
	// starting cancels the Start under way: Stop must not wait for it, Start holds mu up to a minute.
	startLock sync.Mutex
	starting  context.CancelFunc

	mu       sync.Mutex
	session  *client.Session
	unlinked bool
)

func Configured(dir string) bool {
	return client.Configured(dir)
}

func Start(dir, hostname, code string) error {
	return start(dir, hostname, code, utun)
}

func start(dir, hostname, code string, open func() (tun.Device, error)) error {
	logsDir(dir)
	ctx, cancel := context.WithCancel(context.Background())
	startLock.Lock()
	starting = cancel
	startLock.Unlock()
	defer func() {
		startLock.Lock()
		starting = nil
		startLock.Unlock()
		cancel()
	}()
	mu.Lock()
	defer mu.Unlock()
	if session != nil {
		session.Close()
		session = nil
	}
	debug.SetMemoryLimit(32 << 20)
	device, err := open()
	if err != nil {
		return err
	}
	s, err := client.Start(ctx, dir, hostname, code, device)
	if errors.Is(err, client.ErrUnlinked) {
		unlinked = true
	}
	if err != nil {
		return err
	}
	unlinked = false
	session = s
	go func() {
		<-s.Unlinked
		mu.Lock()
		defer mu.Unlock()
		if session == s {
			session = nil
			unlinked = true
		}
	}()
	return nil
}

func Address() string {
	mu.Lock()
	defer mu.Unlock()
	if session == nil {
		return ""
	}
	return session.Address()
}

func Server() string {
	mu.Lock()
	defer mu.Unlock()
	if session == nil {
		return ""
	}
	return session.Server()
}

func Stop() {
	startLock.Lock()
	if starting != nil {
		starting()
	}
	startLock.Unlock()
	mu.Lock()
	defer mu.Unlock()
	if session != nil {
		session.Close()
		session = nil
	}
}

func State() string {
	mu.Lock()
	defer mu.Unlock()
	switch {
	case session != nil:
		return "connected"
	case unlinked:
		return "unlinked"
	default:
		return "disconnected"
	}
}

func current() (*client.Session, error) {
	mu.Lock()
	defer mu.Unlock()
	if session == nil {
		return nil, errors.New("not connected")
	}
	return session, nil
}

func Devices() (string, error) {
	s, err := current()
	if err != nil {
		return "", err
	}
	devices, err := s.Devices()
	if err != nil {
		return "", err
	}
	out, err := json.Marshal(devices)
	return string(out), err
}

func Code() (string, error) {
	s, err := current()
	if err != nil {
		return "", err
	}
	return s.Code()
}

func Exits() (string, error) {
	s, err := current()
	if err != nil {
		return "", err
	}
	exits, err := s.Exits()
	if err != nil {
		return "", err
	}
	out, err := json.Marshal(exits)
	return string(out), err
}

func Configure(exit string) error {
	s, err := current()
	if err != nil {
		return err
	}
	return s.Configure(exit)
}

func Profile() ([]byte, error) {
	s, err := current()
	if err != nil {
		return nil, err
	}
	return s.Profile()
}

func Unlink(id int64) error {
	s, err := current()
	if err != nil {
		return err
	}
	if err := s.Unlink(id); err != nil {
		return err
	}
	if !client.Configured(s.Base()) {
		mu.Lock()
		session = nil
		unlinked = true
		mu.Unlock()
	}
	return nil
}

func Forget(dir string) error {
	Stop()
	return client.Forget(dir)
}

// Login brings this device up once without a tunnel interface, to learn its address and the server's (its DNS), as
// "address server": on Android the interface is made with them, before the tunnel runs (StartFD). The node keeps its
// key, so StartFD gets the same address.
func Login(dir, hostname, code string) (string, error) {
	logsDir(dir)
	mu.Lock()
	defer mu.Unlock()
	if session != nil {
		session.Close()
		session = nil
	}
	s, err := client.Start(context.Background(), dir, hostname, code, nil)
	if errors.Is(err, client.ErrUnlinked) {
		unlinked = true
	}
	if err != nil {
		return "", err
	}
	defer s.Close()
	unlinked = false
	return s.Address() + " " + s.Server(), nil
}

// StartFD runs the tunnel on the interface Android's VpnService made (its file descriptor).
func StartFD(dir, hostname string, fd int) error {
	return start(dir, hostname, "", func() (tun.Device, error) { return fdTUN(fd) })
}

// Tailscale keeps its log state in a folder of the system's it cannot find in an Android app: the app's own.
func logsDir(dir string) {
	if os.Getenv("TS_LOGS_DIR") == "" {
		os.Setenv("TS_LOGS_DIR", dir)
	}
}
