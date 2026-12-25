package main

import (
	"os/exec"
	"strings"
)

const serviceUser = "runuser -u desk --"

// privileged runs a script as root through polkit: the desktop asks for the password in its own window.
func privileged(script string) (string, error) {
	out, err := exec.Command("pkexec", "sh", "-c", script).CombinedOutput()
	if err != nil {
		return "", privilegedError(out, err)
	}
	return strings.TrimSpace(string(out)), nil
}

func openBrowser(page string) { exec.Command("xdg-open", page).Start() }
