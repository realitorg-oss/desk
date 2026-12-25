package main

import "testing"

func TestVerifyRefusesForgery(t *testing.T) {
	if verify([]byte("desk"), make([]byte, 64)) == nil {
		t.Fatal("a forged signature passed")
	}
	if verify([]byte("desk"), []byte("short")) == nil {
		t.Fatal("a short signature passed")
	}
}

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		next, current string
		want          bool
	}{
		{"0.1.0-beta.35", "0.1.0-beta.34", true},
		{"0.1.0-beta.34", "0.1.0-beta.35", false},
		{"0.1.0-beta.34", "0.1.0-beta.34", false},
		{"0.1.0", "0.1.0-beta.40", true},
		{"0.1.0-beta.40", "0.1.0", false},
		{"0.2.0-beta.1", "0.1.9", true},
		{"0.1.0-beta.10", "0.1.0-beta.9", true},
		{"garbage", "0.1.0", false},
		{"0.1.0-beta.1", "dev", true},
	} {
		if got := newer(c.next, c.current); got != c.want {
			t.Errorf("newer(%s, %s) = %v", c.next, c.current, got)
		}
	}
}
