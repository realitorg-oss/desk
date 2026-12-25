package main

import (
	"net"
	"strings"
	"testing"
)

func TestLoopback(t *testing.T) {
	for address, want := range map[string]bool{
		"0100007F":                         true,
		"00000000":                         false,
		"00000000000000000000000001000000": true,
		"0000000000000000FFFF00000100007F": true,
		"00000000000000000000000000000000": false,
	} {
		if loopback(address) != want {
			t.Errorf("loopback %s: %v", address, !want)
		}
	}
}

func TestListening(t *testing.T) {
	listener, err := net.Listen("tcp", "0.0.0.0:47123")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	local, _ := net.Listen("tcp", "127.0.0.1:47124")
	defer local.Close()
	found := map[int]socket{}
	for _, s := range listening() {
		found[s.port] = s
	}
	if s, ok := found[47123]; !ok || !s.mine || s.loopback {
		t.Errorf("47123: %+v", s)
	}
	if s, ok := found[47124]; !ok || !s.loopback {
		t.Errorf("47124: %+v", s)
	}
	if line := openPorts(false); strings.Contains(line, "47124") {
		t.Errorf("loopback listed: %s", line)
	}
	t.Log(sshAccess())
}

func TestJudgePorts(t *testing.T) {
	line := judgePorts([]socket{
		{port: 443, proto: "tcp", mine: true},
		{port: 3478, proto: "udp", mine: true},
		{port: 41636, proto: "tcp", mine: true},
		{port: 49090, proto: "udp", mine: true},
		{port: 22, proto: "tcp"},
		{port: 68, proto: "udp"},
		{port: 5353, proto: "udp"},
	}, true)
	want := "ports open to the network: 22/tcp (ssh), 3478/udp, 443/tcp, 5353/udp - alert: 5353/udp listens on the network"
	if line != want {
		t.Errorf("got  %s\nwant %s", line, want)
	}
}
