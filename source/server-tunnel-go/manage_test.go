package main

import "testing"

func TestDevicesOfOneNetwork(t *testing.T) {
	list := []headscaleNode{
		{ID: 1, Hostname: "phone", User: "home"},
		{ID: 2, Hostname: "nas", Tags: []string{"tag:home"}},
		{ID: 3, Hostname: "guest", User: "home.ada"},
		{ID: 4, Hostname: "elsewhere", User: "work"},
		{ID: 5, Hostname: "relay", Tags: []string{"tag:relay"}},
	}
	got := devicesOf(list, "home", 0)
	if len(got) != 3 || got[0].Name != "phone" || got[0].Machine || !got[1].Machine || got[2].Name != "guest" {
		t.Errorf("devices of home: %+v", got)
	}
	if left := devicesOf(list, "", 0); len(left) != 0 {
		t.Errorf("devices of no network: %+v", left)
	}
}
