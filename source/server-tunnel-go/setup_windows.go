package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"

	"golang.org/x/sys/windows"
)

// On Windows the desktop setup runs as administrator from the start: one consent, then every action in-process.
func init() {
	if len(os.Args) == 1 && !isAdmin() {
		self, err := os.Executable()
		if err != nil {
			log.Fatal(err)
		}
		verb, _ := windows.UTF16PtrFromString("runas")
		file, _ := windows.UTF16PtrFromString(self)
		if err := windows.ShellExecute(0, verb, file, nil, nil, windows.SW_NORMAL); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}
}

func desktopHost(address, network string) (string, error) { return hostSetup(address, network) }

func desktopJoin(code string) (string, error) {
	if err := joinCode(code); err != nil {
		return "", err
	}
	return "", restartDesk()
}

func desktopCode(machine bool) (string, error) { return newCode(machine) }

// desktopRun runs this desk with checked arguments; the setup runs as administrator already.
func desktopRun(_ bool, args ...string) (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	out, err := exec.Command(self, args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s", strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// desktopUpdate installs this executable, a newer desk downloaded and opened, in place of the service's.
func desktopUpdate() (string, error) { return version, restartDesk() }

func openBrowser(page string) {
	exec.Command("rundll32", "url.dll,FileProtocolHandler", page).Start()
}
