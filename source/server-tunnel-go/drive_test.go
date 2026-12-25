package main

import (
	"os"
	"testing"
)

func TestCheckDrive(t *testing.T) {
	folder := t.TempDir()
	if err := checkDrive("Documents", folder); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, path string }{
		{"", folder},
		{"a b", folder},
		{"x;rm", folder},
		{"ok", "relative"},
		{"ok", folder + "/missing"},
		{"ok", folder + "'; reboot '"},
		{"ok", folder + "$(id)"},
		{"ok", folder + "\nid"},
	} {
		if checkDrive(c.name, c.path) == nil {
			t.Errorf("accepted %q %q", c.name, c.path)
		}
	}
}

func TestSaveDrives(t *testing.T) {
	t.Setenv("DESK_STATE", t.TempDir())
	os.Unsetenv("DESK_URL")
	if err := saveDrives(loadConfiguration(), []string{"add", "docs", "/srv/docs"}); err != nil {
		t.Fatal(err)
	}
	if d := loadConfiguration().Drives; len(d) != 1 || d[0].Path != "/srv/docs" {
		t.Fatalf("drives %v", d)
	}
	if err := saveDrives(loadConfiguration(), []string{"remove", "docs"}); err != nil {
		t.Fatal(err)
	}
	if d := loadConfiguration().Drives; len(d) != 0 {
		t.Fatalf("drives %v", d)
	}
}
