package main

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// devicesText lists the devices and machines of the network of this main node, one per line: name, state, last
// seen.
func devicesText() (string, error) {
	connectControl()
	list, err := nodes()
	if err != nil {
		return "", err
	}
	slices.SortFunc(list, func(a, b headscaleNode) int { return strings.Compare(a.Name, b.Name) })
	var out strings.Builder
	for _, n := range list {
		if tagged(n, "tag:relay") {
			continue
		}
		state := "offline, last seen " + n.LastSeen.Local().Format(time.DateTime)
		if n.Online {
			state = "online"
		}
		kind := "device"
		if isMachine(n) {
			kind = "machine"
		}
		fmt.Fprintf(&out, "%s\t%s\t%s\n", n.Name, kind, state)
	}
	return out.String(), nil
}

// removeDevice takes a device or a machine out of the network: it must be linked again with a new code.
func removeDevice(name string) error {
	connectControl()
	list, err := nodes()
	if err != nil {
		return err
	}
	for _, n := range list {
		if (n.Name == name || n.Hostname == name) && !tagged(n, "tag:relay") {
			return deleteNode(n.ID)
		}
	}
	return fmt.Errorf("no device %q: desk devices lists them", name)
}
