package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Windows shares the folder itself; access takes an account of this computer. The values reach PowerShell as
// environment variables, never inside the script.
func powershell(script string, env ...string) error {
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.Env = append(os.Environ(), env...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s", strings.TrimSpace(string(out)))
	}
	return nil
}

func shareFolder(name, path string) error {
	return powershell(`New-SmbShare -Name $env:DESK_DRIVE -Path $env:DESK_FOLDER -FullAccess Everyone | Out-Null`,
		"DESK_DRIVE="+name, "DESK_FOLDER="+path)
}

func unshareFolder(name string) error {
	return powershell(`Remove-SmbShare -Name $env:DESK_DRIVE -Force`, "DESK_DRIVE="+name)
}
