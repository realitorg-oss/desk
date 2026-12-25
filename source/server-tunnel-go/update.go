package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

// version is set at build time (-ldflags "-X main.version=...").
var version = "dev"

// releaseKey verifies what desk downloads to update itself: the public half of the key that
// signs each binary of a release.
const releaseKey = "ezSTl3S7qq6PBk4OrSd+yRHHP05SVSqpFIFUe1PZlRs="

// installed is where install.sh puts desk on Linux and macOS, owned by root.
const installed = "/opt/desk/desk"

func downloads() string {
	if base := os.Getenv("DESK_DOWNLOADS_URL"); base != "" {
		return strings.TrimSuffix(base, "/")
	}
	return "https://desk.real-it.org/download"
}

// update, as root from desk-update.timer (install.sh), every six hours: a newer version, signed together with its
// number (no going back to an older one), takes the place of /opt/desk/desk, then desk.service restarts on it.
// sudo systemctl disable --now desk-update.timer stops it: nothing else of a self-hosted network calls Real-IT.org.
func update() error {
	self, err := os.Executable()
	if err != nil || self != installed {
		return fmt.Errorf("only %s updates itself (install.sh)", installed)
	}
	latest, err := fetch(downloads()+"/version", 64)
	if err != nil {
		return err
	}
	next := strings.TrimSpace(string(latest))
	if !newer(next, version) {
		return nil
	}
	name := fmt.Sprintf("/desk-%s-%s", runtime.GOOS, runtime.GOARCH)
	binary, err := fetch(downloads()+name, 200<<20)
	if err != nil {
		return err
	}
	signature, err := fetch(downloads()+name+".sig", 64)
	if err != nil {
		return err
	}
	if err := verify(signed(next, binary), signature); err != nil {
		return err
	}
	temporary := filepath.Join(filepath.Dir(installed), ".desk.new")
	if err := os.WriteFile(temporary, binary, 0o755); err != nil {
		return err
	}
	if err := os.Rename(temporary, installed); err != nil {
		return err
	}
	log.Printf("update: %s installed in place of %s", next, version)
	return restartAfterUpdate()
}

// signed is what the release key signs: the version, a zero byte, the binary.
func signed(version string, binary []byte) []byte {
	return append(append([]byte(version), 0), binary...)
}

// newer compares X.Y.Z[-beta.N]: a release is newer than its betas.
func newer(next, current string) bool {
	parse := func(v string) []int {
		core, beta, isBeta := strings.Cut(v, "-beta.")
		parts := strings.Split(core, ".")
		if len(parts) != 3 {
			return nil
		}
		numbers := make([]int, 4)
		for i, part := range parts {
			n, err := strconv.Atoi(part)
			if err != nil {
				return nil
			}
			numbers[i] = n
		}
		numbers[3] = math.MaxInt
		if isBeta {
			n, err := strconv.Atoi(beta)
			if err != nil {
				return nil
			}
			numbers[3] = n
		}
		return numbers
	}
	a, b := parse(next), parse(current)
	if a == nil {
		return false
	}
	if b == nil {
		return true
	}
	return slices.Compare(a, b) > 0
}

func verify(binary, signature []byte) error {
	key, _ := base64.StdEncoding.DecodeString(releaseKey)
	if len(signature) != ed25519.SignatureSize || !ed25519.Verify(key, binary, signature) {
		return errors.New("bad signature, update refused")
	}
	return nil
}

func fetch(url string, limit int64) ([]byte, error) {
	client := &http.Client{Timeout: 5 * time.Minute}
	response, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, response.Status)
	}
	return io.ReadAll(io.LimitReader(response.Body, limit))
}

// downloadFiles serves /download/ from DESK_DOWNLOADS (the image: what install.sh and autoUpdate fetch, built and
// signed in CI); 404 without it.
func downloadFiles() http.Handler {
	directory := os.Getenv("DESK_DOWNLOADS")
	if directory == "" {
		return http.NotFoundHandler()
	}
	files := http.StripPrefix("/download/", http.FileServer(http.Dir(directory)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(w, r)
	})
}
