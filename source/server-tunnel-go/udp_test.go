package main

import (
	"net"
	"testing"
	"time"
)

func TestRelayUDP(t *testing.T) {
	echo, _ := net.ListenPacket("udp", "127.0.0.1:0")
	defer echo.Close()
	go func() {
		b := make([]byte, 1500)
		for {
			n, from, err := echo.ReadFrom(b)
			if err != nil {
				return
			}
			echo.WriteTo(append([]byte("echo:"), b[:n]...), from)
		}
	}()
	front, _ := net.ListenPacket("udp", "127.0.0.1:0")
	defer front.Close()
	go relayUDP(front, echo.LocalAddr().String())
	for _, word := range []string{"one", "two"} {
		client, _ := net.Dial("udp", front.LocalAddr().String())
		client.Write([]byte(word))
		client.SetReadDeadline(time.Now().Add(2 * time.Second))
		b := make([]byte, 1500)
		n, err := client.Read(b)
		if err != nil || string(b[:n]) != "echo:"+word {
			t.Fatalf("%s: %q %v", word, b[:n], err)
		}
		client.Close()
	}
}
