package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

	"tailscale.com/tsnet"

	"realitorg-desk/server/client"
)

// devicesOf are the devices and machines of one network; self is the node that asks, 0 when it is not one.
func devicesOf(list []headscaleNode, network string, self int64) []client.Device {
	devices := []client.Device{}
	for _, n := range list {
		if network == "" || networkOf(n) != network {
			continue
		}
		devices = append(devices, client.Device{
			ID:       n.ID,
			Name:     n.Hostname,
			Network:  network,
			Online:   n.Online,
			LastSeen: n.LastSeen.UTC(),
			Self:     n.ID == self,
			Machine:  isMachine(n),
		})
	}
	return devices
}

// relayAPI is served by the relay's node on port 80, in the tunnel: the devices page (http://portal.desk) and
// the API of the apps (on the node's address). Every answer is about the caller's network only. Devices are
// served, machines only ask who they are; only under these two names: a page elsewhere cannot rebind its name
// onto it.
func relayAPI(node *tsnet.Server, address string) http.Handler {
	who, err := node.LocalClient()
	if err != nil {
		log.Fatal(err)
	}
	caller := func(r *http.Request) (headscaleNode, bool) {
		res, err := who.WhoIs(r.Context(), r.RemoteAddr)
		if err != nil || res.Node == nil {
			return headscaleNode{}, false
		}
		return nodeByID(int64(res.Node.ID))
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; frame-ancestors 'none'")
		http.ServeFileFS(w, r, files, "devices.html")
	})
	mux.HandleFunc("GET /devices", func(w http.ResponseWriter, r *http.Request) {
		self, _ := caller(r)
		list, err := nodes()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(devicesOf(list, networkOf(self), self.ID))
	})
	// The owner's devices unlink anything of the network; a member's devices, the member's own.
	mux.HandleFunc("DELETE /devices/{id}", func(w http.ResponseWriter, r *http.Request) {
		self, _ := caller(r)
		n, ok := nodeByID(parseID(r.PathValue("id")))
		if !ok || networkOf(n) != networkOf(self) || (self.User != networkOf(self) && n.User != self.User) {
			http.NotFound(w, r)
			return
		}
		if err := deleteNode(n.ID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		log.Printf("%s.%s unlinked", n.Name, networkOf(n))
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /code", func(w http.ResponseWriter, r *http.Request) {
		self, _ := caller(r)
		_, memberName, _ := strings.Cut(self.User, ".")
		code, err := networkCode(networkOf(self), memberName, false)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"code": code})
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "portal."+domain && r.Host != address && r.Host != address+":80" {
			http.Error(w, "unknown host", http.StatusMisdirectedRequest)
			return
		}
		self, ok := caller(r)
		if !ok || networkOf(self) == "" {
			http.Error(w, "unknown node", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodGet && r.URL.Path == "/self" {
			json.NewEncoder(w).Encode(map[string]string{"name": self.Name, "network": networkOf(self)})
			return
		}
		if len(self.Tags) > 0 {
			http.Error(w, "devices only", http.StatusForbidden)
			return
		}
		if site := r.Header.Get("Sec-Fetch-Site"); r.Method != http.MethodGet && site != "" && site != "same-origin" {
			http.Error(w, "cross-origin request refused", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func parseID(text string) int64 {
	id, _ := strconv.ParseInt(text, 10, 64)
	return id
}

func nodeByID(id int64) (headscaleNode, bool) {
	list, err := nodes()
	if err != nil {
		return headscaleNode{}, false
	}
	for _, n := range list {
		if n.ID == id {
			return n, true
		}
	}
	return headscaleNode{}, false
}
