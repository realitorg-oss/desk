package main

import (
	"fmt"
	"os/exec"
	"strings"
)

// macOS shares the folder over SMB and starts its file server; access takes an account of this Mac (System
// Settings > General > Sharing > File Sharing > Options: the account turned on for Windows file sharing).
func shareRun(name string, args ...string) error {
	if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %s", name, strings.TrimSpace(string(out)))
	}
	return nil
}

func shareFolder(name, path string) error {
	_ = exec.Command("launchctl", "enable", "system/com.apple.smbd").Run()
	_ = exec.Command("launchctl", "load", "-w", "/System/Library/LaunchDaemons/com.apple.smbd.plist").Run()
	return shareRun("sharing", "-a", path, "-S", name, "-s", "001", "-g", "000")
}

func unshareFolder(name string) error {
	return shareRun("sharing", "-r", name)
}
