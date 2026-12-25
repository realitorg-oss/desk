package main

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
)

// configuration of a machine: the relay it joins, its name in the tunnel (<name>.desk) and, until its
// first connection, its machine code. The relay only reads DESK_URL.
type configuration struct {
	URL  string `json:"url"`
	Name string `json:"name"`
	Key  string `json:"key,omitempty"`
	// NoExit keeps the devices of the network from going out to the internet through this machine.
	NoExit bool `json:"noExit,omitempty"`
	// Drives are the folders of this computer shared with the network over SMB.
	Drives []drive `json:"drives,omitempty"`
}

type drive struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

var environment = map[string]func(*configuration) *string{
	"DESK_URL":  func(c *configuration) *string { return &c.URL },
	"DESK_NAME": func(c *configuration) *string { return &c.Name },
}

// stateDir holds everything desk keeps: /var/lib/desk (systemd's StateDirectory, the relay's volume),
// %ProgramData%\desk on Windows, or DESK_STATE.
func stateDir() string {
	if dir := os.Getenv("DESK_STATE"); dir != "" {
		return dir
	}
	return defaultStateDir()
}

func configurationFile() string { return filepath.Join(stateDir(), "configuration.json") }
func tunnelDir() string         { return filepath.Join(stateDir(), "tunnel") }

func loadConfiguration() configuration {
	var c configuration
	if data, err := os.ReadFile(configurationFile()); err == nil {
		if err := json.Unmarshal(data, &c); err != nil {
			log.Fatalf("%s: %v", configurationFile(), err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		log.Fatal(err)
	}
	for name, field := range environment {
		if value, ok := os.LookupEnv(name); ok {
			*field(&c) = value
		}
	}
	return c
}

func saveConfiguration(c configuration) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err := secureStateDir(); err != nil {
		return err
	}
	if err := os.MkdirAll(stateDir(), 0o700); err != nil {
		return err
	}
	temporary := configurationFile() + ".tmp"
	if err := os.WriteFile(temporary, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(temporary, configurationFile())
}
