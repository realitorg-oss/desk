package main

import (
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

//go:embed setup.html
var setupPage string

// What the desktop setup accepts, checked before anything reaches a command.
var (
	validAddress = regexp.MustCompile(`^[a-z0-9]([a-z0-9.-]{0,251}[a-z0-9])?$`)
	validNetwork = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)
	validCode    = regexp.MustCompile(`^https://[a-z0-9.-]+(:[0-9]+)?/hskey-[A-Za-z0-9_-]+$`)
)

// desktopSetup is desk opened with no arguments, by a double click: a page on this computer only, to make it the
// main node of a network, to join one, or to take a code. Each action runs desk itself, as administrator.
func desktopSetup() {
	// The browser opens a one-time link, visible on the command line of the browser: it serves the page once, with
	// the session secret inside, that the page sends back in a header with each action. No cookie: a cookie would go
	// to any other port of 127.0.0.1 too.
	nonce, session := randomHex(), randomHex()
	var once sync.Mutex
	used := false
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	origin := "127.0.0.1:" + fmt.Sprint(listener.Addr().(*net.TCPAddr).Port)
	done := make(chan struct{})
	mux := http.NewServeMux()
	action := func(name string, run func(map[string]string) (string, error)) {
		mux.HandleFunc("POST /"+name, func(w http.ResponseWriter, r *http.Request) {
			var form map[string]string
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&form); err != nil {
				http.Error(w, "bad request", http.StatusBadRequest)
				return
			}
			result, err := run(form)
			if err != nil {
				http.Error(w, err.Error(), http.StatusUnprocessableEntity)
				return
			}
			fmt.Fprint(w, result)
		})
	}
	action("host", func(form map[string]string) (string, error) {
		address, network := strings.ToLower(strings.TrimSpace(form["address"])), strings.ToLower(strings.TrimSpace(form["network"]))
		if !validAddress.MatchString(address) || !strings.Contains(address, ".") {
			return "", fmt.Errorf("domain name: such as desk.example.com")
		}
		if !validNetwork.MatchString(network) {
			return "", fmt.Errorf("network name: lowercase letters, digits and dashes")
		}
		return desktopHost(address, network)
	})
	action("join", func(form map[string]string) (string, error) {
		code := strings.TrimSpace(form["code"])
		if !validCode.MatchString(code) {
			return "", fmt.Errorf("a machine code looks like https://desk.example.com/hskey-auth-...")
		}
		return desktopJoin(code)
	})
	action("code", func(form map[string]string) (string, error) {
		return desktopCode(form["machine"] == "true")
	})
	action("devices", func(map[string]string) (string, error) { return desktopRun(true, "devices") })
	action("remove", func(form map[string]string) (string, error) {
		name := strings.TrimSpace(form["name"])
		if !validNetwork.MatchString(name) {
			return "", fmt.Errorf("no such device")
		}
		return desktopRun(true, "remove", name)
	})
	action("exit", func(form map[string]string) (string, error) {
		state := map[string]string{"true": "on", "false": "off"}[form["on"]]
		if state == "" {
			return "", fmt.Errorf("on: true or false")
		}
		return desktopRun(false, "exit", state)
	})
	action("drives", func(map[string]string) (string, error) { return desktopRun(false, "drive") })
	action("driveAdd", func(form map[string]string) (string, error) {
		name, path := strings.TrimSpace(form["name"]), strings.TrimSpace(form["path"])
		if !validDrive.MatchString(name) {
			return "", fmt.Errorf("name: letters, digits, - and _")
		}
		if !validPath.MatchString(path) || !filepath.IsAbs(path) {
			return "", fmt.Errorf("folder: a full path, such as /Users/me/Documents or C:\\Users\\me\\Documents")
		}
		return desktopRun(false, "drive", "add", name, path)
	})
	action("driveRemove", func(form map[string]string) (string, error) {
		name := strings.TrimSpace(form["name"])
		if !validDrive.MatchString(name) {
			return "", fmt.Errorf("no such drive")
		}
		return desktopRun(false, "drive", "remove", name)
	})
	action("log", func(map[string]string) (string, error) { return desktopRun(false, "log") })
	action("update", func(map[string]string) (string, error) { return desktopUpdate() })
	action("uninstall", func(map[string]string) (string, error) { return desktopRun(false, "uninstall") })
	action("quit", func(map[string]string) (string, error) {
		close(done)
		return "", nil
	})
	server := &http.Server{
		ReadHeaderTimeout: 10 * time.Second,
		// Only this page, at its own address: another site, or a name that resolves here, gets nothing.
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Host != origin || (r.Method == http.MethodPost && r.Header.Get("Origin") != "http://"+origin) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			if r.Method == http.MethodGet && r.URL.Path == "/"+nonce {
				once.Lock()
				first := !used
				used = true
				once.Unlock()
				if !first {
					http.Error(w, "this link was used: open desk again", http.StatusForbidden)
					return
				}
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Header().Set("Cache-Control", "no-store")
				w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'")
				fmt.Fprint(w, strings.Replace(setupPage, "{{session}}", session, 1))
				return
			}
			if r.Method != http.MethodPost || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Desk-Session")), []byte(session)) != 1 {
				http.Error(w, "forbidden: open desk again", http.StatusForbidden)
				return
			}
			mux.ServeHTTP(w, r)
		}),
	}
	go server.Serve(listener)
	page := "http://" + origin + "/" + nonce
	fmt.Println("Desk setup: " + page)
	openBrowser(page)
	select {
	case <-done:
	case <-time.After(2 * time.Hour):
	}
}

func randomHex() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		log.Fatal(err)
	}
	return hex.EncodeToString(b)
}
