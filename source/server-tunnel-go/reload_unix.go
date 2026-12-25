//go:build !windows

package main

import (
	"os"
	"strconv"
	"strings"
	"syscall"
)

// reloadPolicy signals the running coordination, from itself or from a command next to it.
func reloadPolicy() error {
	data, err := os.ReadFile(pidFile())
	if err != nil {
		return err
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return err
	}
	return syscall.Kill(pid, syscall.SIGHUP)
}
