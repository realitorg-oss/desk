package main

import (
	"fmt"
	"os"
	"os/exec"
)

// launchd runs desk on macOS as _desk, a system account of its own: /Library/LaunchDaemons/org.real-it.desk.plist,
// by install.sh.
const (
	daemon  = "system/org.real-it.desk"
	logHint = "/var/log/desk.log"
)

func isAdmin() bool { return os.Geteuid() == 0 }

func restartDesk() error {
	if out, err := exec.Command("launchctl", "kickstart", "-k", daemon).CombinedOutput(); err != nil {
		return fmt.Errorf("launchctl kickstart %s: %v %s", daemon, err, out)
	}
	return nil
}

func restartAfterUpdate() error { return restartDesk() }

// asService runs a desk command as _desk, so that what it writes stays desk's.
func asService(self string, args ...string) *exec.Cmd {
	return exec.Command("sudo", append([]string{"-u", "_desk", self}, args...)...)
}

// openFirewall lets desk receive connections through the firewall of macOS, when it is on.
func openFirewall() error {
	const tool = "/usr/libexec/ApplicationFirewall/socketfilterfw"
	for _, args := range [][]string{{"--add", installed}, {"--unblockapp", installed}} {
		if out, err := exec.Command(tool, args...).CombinedOutput(); err != nil {
			return fmt.Errorf("socketfilterfw %v: %v %s", args, err, out)
		}
	}
	return nil
}

// uninstall removes what install.sh installed, the account _desk and the state of desk.
func uninstall() error {
	unshareAll()
	for _, daemon := range []string{"org.real-it.desk", "org.real-it.desk-update"} {
		exec.Command("launchctl", "bootout", "system/"+daemon).Run()
		os.Remove("/Library/LaunchDaemons/" + daemon + ".plist")
	}
	for _, path := range []string{"/usr/local/bin/desk", "/opt/desk", "/var/lib/desk"} {
		if err := os.RemoveAll(path); err != nil {
			return err
		}
	}
	exec.Command("dscl", ".", "-delete", "/Users/_desk").Run()
	exec.Command("dscl", ".", "-delete", "/Groups/_desk").Run()
	return nil
}

func logText() (string, error) {
	out, err := exec.Command("tail", "-n", "200", logHint).CombinedOutput()
	return string(out), err
}
