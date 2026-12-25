package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

var logHint = filepath.Join(defaultStateDir(), "desk.log")

func isAdmin() bool { return windows.GetCurrentProcessToken().IsElevated() }

// restartDesk installs the service the first time, restarts it after.
func restartDesk() error {
	manager, err := mgr.Connect()
	if err != nil {
		return err
	}
	service, err := manager.OpenService(serviceName)
	manager.Disconnect()
	if err != nil {
		return installService()
	}
	defer service.Close()
	if status, err := service.Control(svc.Stop); err == nil {
		for range 30 {
			if status.State == svc.Stopped {
				break
			}
			time.Sleep(time.Second)
			if status, err = service.Query(); err != nil {
				return err
			}
		}
	}
	// A newer desk, downloaded and opened, takes the place of the service's.
	if err := copyExecutable(); err != nil {
		return err
	}
	return service.Start()
}

func asService(self string, args ...string) *exec.Cmd { return exec.Command(self, args...) }

// openFirewall lets 443/tcp and 3478/udp in, through Windows' firewall, once.
func openFirewall() error {
	for _, rule := range [][2]string{{"TCP", "443"}, {"UDP", "3478"}} {
		name := "Desk " + rule[1] + "/" + rule[0]
		if exec.Command("netsh", "advfirewall", "firewall", "show", "rule", "name="+name).Run() == nil {
			continue
		}
		out, err := exec.Command("netsh", "advfirewall", "firewall", "add", "rule", "name="+name, "dir=in", "action=allow",
			"protocol="+rule[0], "localport="+rule[1]).CombinedOutput()
		if err != nil {
			return fmt.Errorf("netsh %s: %v %s", name, err, out)
		}
	}
	return nil
}

func restartAfterUpdate() error { return restartDesk() }

// uninstall removes the service, the firewall rules, %ProgramData%\desk and %ProgramFiles%\Desk (the running
// executable last, by cmd once this process has ended).
func uninstall() error {
	unshareAll()
	uninstallService()
	for _, name := range []string{"Desk 443/TCP", "Desk 3478/UDP"} {
		exec.Command("netsh", "advfirewall", "firewall", "delete", "rule", "name="+name).Run()
	}
	if err := os.RemoveAll(defaultStateDir()); err != nil {
		return err
	}
	folder := filepath.Join(os.Getenv("ProgramFiles"), "Desk")
	return exec.Command("cmd", "/c", "start", "/min", "cmd", "/c", "timeout /t 3 /nobreak >nul & rmdir /s /q \""+folder+"\"").Start()
}

func logText() (string, error) {
	data, err := os.ReadFile(logHint)
	if err != nil {
		return "", err
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(lines) > 200 {
		lines = lines[len(lines)-200:]
	}
	return strings.Join(lines, "\n"), nil
}

// copyExecutable puts this desk at %ProgramFiles%\Desk\desk.exe, unless it runs from there.
func copyExecutable() error {
	source, err := os.Executable()
	if err != nil {
		return err
	}
	target := filepath.Join(os.Getenv("ProgramFiles"), "Desk", "desk.exe")
	if strings.EqualFold(filepath.Clean(source), target) {
		return nil
	}
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, data, 0o755)
}
