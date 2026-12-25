//go:build !windows

package main

import "errors"

const startHint = "systemctl restart desk"

func defaultStateDir() string { return "/var/lib/desk" }
func secureStateDir() error   { return nil }
func runService(run func())   { run() }
func installService() error {
	return errors.New("desk service: Windows only; systemd runs desk elsewhere")
}
func uninstallService() error { return installService() }
