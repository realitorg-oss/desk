//go:build !linux

package main

import "tailscale.com/tsnet"

// securityReport looks at a Linux machine only.
func securityReport(*tsnet.Server, string) {}

// userPorts lists nothing outside Linux.
func userPorts() map[int]string { return nil }
