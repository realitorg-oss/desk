package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	v1 "github.com/juanfont/headscale/gen/go/headscale/v1"
	"github.com/juanfont/headscale/hscontrol"
	"github.com/juanfont/headscale/hscontrol/types"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type headscaleNode struct {
	ID        int64
	Name      string
	Hostname  string
	Online    bool
	Addresses []string
	LastSeen  time.Time
	Tags      []string
	User      string
}

var control v1.HeadscaleServiceClient

func startCoordination(public, stun, prefix string) {
	dir := filepath.Dir(headscaleConfig())
	if err := os.MkdirAll(dir, 0o700); err != nil {
		log.Fatal(err)
	}
	list, err := loadNetworks()
	if err != nil {
		log.Fatal(err)
	}
	if err := writePolicy(list); err != nil {
		log.Fatal(err)
	}
	config, _ := files.ReadFile("headscale.yaml")
	config = []byte(strings.NewReplacer(
		"{{url}}", public,
		"{{listen}}", coordination,
		"{{state}}", dir,
		"{{stun}}", stun,
		"{{prefix}}", prefix,
	).Replace(string(config)))
	if err := os.WriteFile(headscaleConfig(), config, 0o600); err != nil {
		log.Fatal(err)
	}
	if err := types.LoadConfig(headscaleConfig(), true); err != nil {
		log.Fatal(err)
	}
	cfg, err := types.LoadServerConfig()
	if err != nil {
		log.Fatal(err)
	}
	server, err := hscontrol.NewHeadscale(cfg)
	if err != nil {
		log.Fatal(err)
	}
	go func() { log.Fatal(server.Serve()) }()
	waitCoordination()
	connectControl()
	if _, err := control.BackfillNodeIPs(context.Background(), &v1.BackfillNodeIPsRequest{Confirmed: true}); err != nil {
		log.Print(err)
	}
}

func headscaleConfig() string { return filepath.Join(stateDir(), "headscale", "config.yaml") }

// connectControl reaches the Headscale of this relay through its socket: from desk relay itself, or
// from desk code next to it.
func connectControl() {
	conn, err := grpc.NewClient("unix://"+filepath.Join(stateDir(), "headscale", "headscale.sock"), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	control = v1.NewHeadscaleServiceClient(conn)
}

func waitCoordination() {
	for range 60 {
		if res, err := http.Get("http://" + coordination + "/health"); err == nil {
			res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(time.Second)
	}
	log.Fatal("coordination did not start")
}

// nodes are read with the names of their users from the users themselves: Headscale keeps a node's copy of its
// user's name until it restarts, stale after a rename.
func nodes() ([]headscaleNode, error) {
	ctx := context.Background()
	res, err := control.ListNodes(ctx, &v1.ListNodesRequest{})
	if err != nil {
		return nil, err
	}
	users, err := control.ListUsers(ctx, &v1.ListUsersRequest{})
	if err != nil {
		return nil, err
	}
	names := map[uint64]string{}
	for _, u := range users.GetUsers() {
		names[u.GetId()] = u.GetName()
	}
	var list []headscaleNode
	for _, n := range res.GetNodes() {
		user := ""
		if len(n.GetTags()) == 0 {
			user = names[n.GetUser().GetId()]
		}
		list = append(list, headscaleNode{
			ID:        int64(n.GetId()),
			Name:      n.GetGivenName(),
			Hostname:  strings.ToLower(n.GetName()),
			Online:    n.GetOnline(),
			Addresses: n.GetIpAddresses(),
			LastSeen:  n.GetLastSeen().AsTime(),
			Tags:      n.GetTags(),
			User:      user,
		})
	}
	return list, nil
}

func deleteNode(id int64) error {
	_, err := control.DeleteNode(context.Background(), &v1.DeleteNodeRequest{NodeId: uint64(id)})
	return err
}
