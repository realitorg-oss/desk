package main

import (
	"os"
	"strconv"
	"testing"
)

// DESK_TEST_USER_PORT: a port another user (uid 1000 and up) listens on, on loopback.
func TestUserPorts(t *testing.T) {
	port := os.Getenv("DESK_TEST_USER_PORT")
	if port == "" {
		t.Skip("DESK_TEST_USER_PORT unset")
	}
	ports := userPorts()
	t.Log(ports)
	if ports[atoi(port)] != "127.0.0.1" {
		t.Errorf("%s missing from %v", port, ports)
	}
	// DESK_TEST_SHARED_PORT: a port a user listens on, on IPv6, and a system account on IPv4.
	if shared := os.Getenv("DESK_TEST_SHARED_PORT"); shared != "" {
		if _, ok := ports[atoi(shared)]; ok {
			t.Errorf("shared port %s listed", shared)
		}
	}
}

func atoi(text string) int {
	n, _ := strconv.Atoi(text)
	return n
}
