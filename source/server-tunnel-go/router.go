package main

import (
	"crypto/rand"
	"fmt"
	"log"
	"math/big"
	"os"
	"path/filepath"
	"strings"
)

// router runs the coordination of a single network, DESK_NETWORK, on this computer: the self-hosted desk.
func router() {
	name := os.Getenv("DESK_NETWORK")
	if name == "" {
		log.Fatal("set DESK_NETWORK: the name of this network, as in <machine>.<network>.desk")
	}
	if err := os.MkdirAll(stateDir(), 0o700); err != nil {
		log.Fatal(err)
	}
	prefix, err := routerPrefix()
	if err != nil {
		log.Fatal(err)
	}
	list, err := loadNetworks()
	if err != nil {
		log.Fatal(err)
	}
	if len(list) == 0 {
		if err := saveNetworks([]network{{Name: name}}); err != nil {
			log.Fatal(err)
		}
	} else if len(list) != 1 || list[0].Name != name {
		log.Fatalf("this router runs the network %q, not %q", list[0].Name, name)
	}
	coordinator(prefix)
}

// routerPrefix draws once a /16 of 100.64.0.0/10 for this router, out of 100.100 (Tailscale's own) and 100.127
// (the cloud's): a device in two networks never sees two of them overlap, unless it draws the same.
func routerPrefix() (string, error) {
	file := filepath.Join(stateDir(), "prefix")
	if data, err := os.ReadFile(file); err == nil {
		return strings.TrimSpace(string(data)), nil
	}
	for {
		n, err := rand.Int(rand.Reader, big.NewInt(64))
		if err != nil {
			return "", err
		}
		second := 64 + int(n.Int64())
		if second == 100 || second == 127 {
			continue
		}
		prefix := fmt.Sprintf("100.%d.0.0/16", second)
		return prefix, os.WriteFile(file, []byte(prefix+"\n"), 0o600)
	}
}
