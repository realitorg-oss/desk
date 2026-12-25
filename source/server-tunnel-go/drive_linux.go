package main

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Linux shares the folder through Samba (usershares); access takes a Samba account (sudo smbpasswd -a <user>).
func shareFolder(name, path string) error {
	if _, err := exec.LookPath("net"); err != nil {
		return errors.New("Samba is missing: install it (sudo apt install samba), then run again")
	}
	if out, err := exec.Command("net", "usershare", "add", name, path, "Desk", "Everyone:F", "guest_ok=n").CombinedOutput(); err != nil {
		return fmt.Errorf("net usershare: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

func unshareFolder(name string) error {
	if out, err := exec.Command("net", "usershare", "delete", name).CombinedOutput(); err != nil {
		return fmt.Errorf("net usershare: %s", strings.TrimSpace(string(out)))
	}
	return nil
}
