package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	validDrive = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,31}$`)
	validPath  = regexp.MustCompile("^[^\"'$`\\x00-\\x1f]+$")
)

// checkDrive validates what reaches the system commands: a share name, an existing absolute folder.
func checkDrive(name, path string) error {
	if !validDrive.MatchString(name) {
		return errors.New("name: letters, digits, - and _, 32 at most")
	}
	if !validPath.MatchString(path) || !filepath.IsAbs(path) {
		return errors.New("folder: an absolute path, without quotes")
	}
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		return fmt.Errorf("%s: no such folder", path)
	}
	return nil
}

// driveCommand lists, adds or removes the network drives of this machine: the system shares the folder (SMB), the
// configuration keeps it, and the restarted service opens port 445 in the tunnel while one drive at least exists.
func driveCommand(args []string) error {
	c := loadConfiguration()
	if len(args) == 0 {
		for _, d := range c.Drives {
			fmt.Printf("%s\t%s\n", d.Name, d.Path)
		}
		return nil
	}
	// As desk's account (sudo may drop the environment), only the configuration changes.
	if os.Getenv("DESK_CONFIGURE_ONLY") != "" || !isAdmin() {
		return saveDrives(c, args)
	}
	switch {
	case len(args) == 3 && args[0] == "add":
		path, err := filepath.Abs(args[2])
		if err != nil {
			return err
		}
		if err := checkDrive(args[1], path); err != nil {
			return err
		}
		if slices.ContainsFunc(c.Drives, func(d drive) bool { return strings.EqualFold(d.Name, args[1]) }) {
			return fmt.Errorf("%s: already shared", args[1])
		}
		if err := shareFolder(args[1], path); err != nil {
			return err
		}
		args = []string{"add", args[1], path}
	case len(args) == 2 && args[0] == "remove":
		if !validDrive.MatchString(args[1]) || !slices.ContainsFunc(c.Drives, func(d drive) bool { return d.Name == args[1] }) {
			return fmt.Errorf("%s: no such drive", args[1])
		}
		if err := unshareFolder(args[1]); err != nil {
			return err
		}
	default:
		return errors.New("desk drive [add <name> <folder>|remove <name>]")
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := asService(self, append([]string{"drive"}, args...)...)
	cmd.Env = append(os.Environ(), "DESK_CONFIGURE_ONLY=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		if args[0] == "add" {
			unshareFolder(args[1])
		}
		return fmt.Errorf("%s", strings.TrimSpace(string(out)))
	}
	return restartDesk()
}

// unshareAll stops sharing the drives of this machine, before an uninstall deletes their list.
func unshareAll() {
	for _, d := range loadConfiguration().Drives {
		// desk's account writes the configuration; root only acts on names it would itself have accepted.
		if !validDrive.MatchString(d.Name) {
			continue
		}
		if err := unshareFolder(d.Name); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", d.Name, err)
		}
	}
}

func saveDrives(c configuration, args []string) error {
	switch {
	case len(args) == 3 && args[0] == "add":
		c.Drives = append(c.Drives, drive{Name: args[1], Path: args[2]})
	case len(args) == 2 && args[0] == "remove":
		c.Drives = slices.DeleteFunc(c.Drives, func(d drive) bool { return d.Name == args[1] })
	default:
		return errors.New("desk drive [add <name> <folder>|remove <name>]")
	}
	return saveConfiguration(c)
}
