package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveHostReplacesALink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(t.TempDir(), "victim")
	if err := os.WriteFile(target, []byte("untouched"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, "host.json")); err != nil {
		t.Fatal(err)
	}
	if err := saveHostIn(dir, host{URL: "https://desk.example.com", Network: "home"}); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(target); string(data) != "untouched" {
		t.Fatalf("the target of the link was written: %q", data)
	}
	if info, err := os.Lstat(filepath.Join(dir, "host.json")); err != nil || info.Mode()&os.ModeSymlink != 0 {
		t.Fatalf("host.json is still a link: %v", err)
	}
}
