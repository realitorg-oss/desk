package main

import (
	"fmt"
	"os"
	"os/exec"
)

const logHint = "journalctl -u desk"

func isAdmin() bool { return os.Geteuid() == 0 }

func restartDesk() error {
	if out, err := exec.Command("systemctl", "restart", "desk.service").CombinedOutput(); err != nil {
		return fmt.Errorf("systemctl restart desk: %v %s", err, out)
	}
	return nil
}

// asService runs a desk command as the user of the service, so that what it writes stays desk's.
func asService(self string, args ...string) *exec.Cmd {
	return exec.Command("runuser", append([]string{"-u", "desk", "--", self}, args...)...)
}

// openFirewall opens the ports of the main node in ufw or firewalld when one of them runs; without, Linux lets
// them in already.
func openFirewall() error {
	if exec.Command("ufw", "status").Run() == nil {
		for _, port := range []string{"443/tcp", "3478/udp"} {
			if out, err := exec.Command("ufw", "allow", port).CombinedOutput(); err != nil {
				return fmt.Errorf("ufw allow %s: %v %s", port, err, out)
			}
		}
		return nil
	}
	if exec.Command("firewall-cmd", "--state").Run() == nil {
		for _, port := range []string{"443/tcp", "3478/udp"} {
			if out, err := exec.Command("firewall-cmd", "--permanent", "--add-port="+port).CombinedOutput(); err != nil {
				return fmt.Errorf("firewall-cmd %s: %v %s", port, err, out)
			}
		}
		return exec.Command("firewall-cmd", "--reload").Run()
	}
	return nil
}

func restartAfterUpdate() error {
	return exec.Command("systemctl", "try-restart", "desk.service").Run()
}

// uninstall removes what install.sh installed, and the state of desk.
func uninstall() error {
	unshareAll()
	exec.Command("systemctl", "disable", "--now", "desk.service", "desk-update.timer").Run()
	for _, path := range []string{"/etc/systemd/system/desk.service", "/etc/systemd/system/desk-update.service",
		"/etc/systemd/system/desk-update.timer", "/usr/local/bin/desk", "/opt/desk", "/var/lib/desk"} {
		if err := os.RemoveAll(path); err != nil {
			return err
		}
	}
	exec.Command("systemctl", "daemon-reload").Run()
	exec.Command("userdel", "desk").Run()
	return nil
}

func logText() (string, error) {
	out, err := exec.Command("journalctl", "-u", "desk", "-n", "200", "--no-pager").CombinedOutput()
	return string(out), err
}
