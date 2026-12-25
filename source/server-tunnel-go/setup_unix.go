//go:build !windows

package main

import (
	"fmt"

	"strings"
)

// The desktop setup runs as the user; each action asks for the administrator's password (privileged) and runs
// install.sh and desk, as in a terminal. Every value in a script was checked against validAddress, validNetwork or
// validCode first.
func desktopHost(address, network string) (string, error) {
	out, err := privileged(fmt.Sprintf("curl -fsSL %s/install.sh | sh && %s host %s %s", downloads(), installed, address, network))
	if err != nil {
		return "", err
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	return strings.TrimSpace(lines[len(lines)-1]), nil
}

func desktopJoin(code string) (string, error) {
	_, err := privileged(fmt.Sprintf("curl -fsSL %s/install.sh | sh -s %s", downloads(), code))
	return "", err
}

func desktopCode(machine bool) (string, error) {
	if machine {
		return desktopRun(true, "code", "machine")
	}
	return desktopRun(true, "code")
}

// desktopRun runs the installed desk with checked arguments, as root or as the account of desk.
func desktopRun(asDesk bool, args ...string) (string, error) {
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
	}
	script := installed + " " + strings.Join(quoted, " ")
	if asDesk {
		script = serviceUser + " " + script
	}
	return privileged(script)
}

func desktopUpdate() (string, error) { return desktopRun(false, "update") }

func privilegedError(out []byte, err error) error {
	if text := strings.TrimSpace(string(out)); text != "" {
		return fmt.Errorf("%s", text)
	}
	return err
}
