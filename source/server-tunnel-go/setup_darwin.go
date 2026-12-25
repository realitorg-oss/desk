package main

import (
	"os/exec"
	"strings"
)

const serviceUser = "sudo -u _desk"

// privileged runs a script as root through macOS, which asks for the password in its own window.
func privileged(script string) (string, error) {
	apple := `do shell script "` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(script) + `" with administrator privileges`
	out, err := exec.Command("osascript", "-e", apple).CombinedOutput()
	if err != nil {
		return "", privilegedError(out, err)
	}
	return strings.TrimSpace(string(out)), nil
}

func openBrowser(page string) { exec.Command("open", page).Start() }
