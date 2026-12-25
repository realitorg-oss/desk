package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	v1 "github.com/juanfont/headscale/gen/go/headscale/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// A network is what one owner reaches: its machines (tag:<network>), the devices of its owner (Headscale user
// <network>) and of its members (user <network>.<member>). Networks share the coordination, never a route: each one
// gets its own rule, and the rules are the only way between nodes. Names are DNS labels:
// <machine>.<network>.desk.
type network struct {
	Name    string   `json:"name"`
	Owner   string   `json:"owner,omitempty"`
	Members []member `json:"members,omitempty"`
}

type member struct {
	Name    string `json:"name"`
	Subject string `json:"subject,omitempty"`
}

// machinePorts are what a machine serves in the tunnel: SSH, its page, CloudCLI, remote desktop, network drives
// (SMB, only when the machine shares one), mosh.
const machinePorts = "22,80,443,445,3001,3389,60000-60010"

var (
	label        = regexp.MustCompile(`^[a-z][a-z0-9-]{0,30}$`)
	networksLock sync.Mutex
)

func networksFile() string { return filepath.Join(stateDir(), "networks.json") }
func policyFile() string   { return filepath.Join(stateDir(), "headscale", "policy.hujson") }

func loadNetworks() ([]network, error) {
	data, err := os.ReadFile(networksFile())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var list []network
	return list, json.Unmarshal(data, &list)
}

func saveNetworks(list []network) error {
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	temporary := networksFile() + ".tmp"
	if err := os.WriteFile(temporary, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(temporary, networksFile())
}

// compilePolicy is the one place the rules come from. Tags come only from the keys of the codes (no tag owner:
// no node can tag itself); a machine's exit route is approved as soon as it is advertised.
func compilePolicy(list []network) ([]byte, error) {
	type rule struct {
		Action string   `json:"action"`
		Src    []string `json:"src"`
		Dst    []string `json:"dst"`
	}
	type grant struct {
		Src []string `json:"src"`
		Dst []string `json:"dst"`
		IP  []string `json:"ip"`
		Via []string `json:"via"`
	}
	policy := struct {
		TagOwners     map[string][]string `json:"tagOwners"`
		AutoApprovers map[string][]string `json:"autoApprovers"`
		ACLs          []rule              `json:"acls"`
		Grants        []grant             `json:"grants"`
	}{
		TagOwners:     map[string][]string{"tag:relay": {}},
		AutoApprovers: map[string][]string{"exitNode": {}},
		// Headscale lets everything through when there is no rule at all: without any network, this one keeps
		// everything closed.
		ACLs:   []rule{{Action: "accept", Src: []string{"tag:relay"}, Dst: []string{"tag:relay:53"}}},
		Grants: []grant{},
	}
	for _, n := range list {
		tag := "tag:" + n.Name
		policy.TagOwners[tag] = []string{}
		policy.AutoApprovers["exitNode"] = append(policy.AutoApprovers["exitNode"], tag)
		users := []string{n.Name + "@"}
		for _, m := range n.Members {
			users = append(users, n.Name+"."+m.Name+"@")
		}
		policy.ACLs = append(policy.ACLs, rule{
			Action: "accept",
			Src:    users,
			Dst:    []string{"tag:relay:53,80", tag + ":" + machinePorts},
		})
		// The internet through the network's own machines only: a rule to autogroup:internet would let a device
		// leave through the exit of any network.
		policy.Grants = append(policy.Grants, grant{Src: users, Dst: []string{"autogroup:internet"}, IP: []string{"*"}, Via: []string{tag}})
	}
	return json.MarshalIndent(policy, "", "  ")
}

// writePolicy writes the rules of the networks for Headscale, which reads them at its start; reloadPolicy then
// has it read them again (SIGHUP, handled by Headscale in this process).
func writePolicy(list []network) error {
	policy, err := compilePolicy(list)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(policyFile()), 0o700); err != nil {
		return err
	}
	return os.WriteFile(policyFile(), policy, 0o600)
}

func pidFile() string { return filepath.Join(stateDir(), "desk.pid") }

// maxNetworks an account owns: their names are shared by every account.
const maxNetworks = 20

var errTooManyNetworks = fmt.Errorf("%d networks per account at most", maxNetworks)

// addNetwork creates a network, or returns the existing one with that owner and name.
func addNetwork(name, owner string) error {
	if !label.MatchString(name) || name == "portal" || name == "relay" || name == "desk" {
		return fmt.Errorf("network name %q: a lowercase letter, then letters, digits and dashes, 31 at most", name)
	}
	networksLock.Lock()
	defer networksLock.Unlock()
	list, err := loadNetworks()
	if err != nil {
		return err
	}
	owned := 0
	for _, n := range list {
		if n.Name == name {
			if n.Owner == owner {
				return nil
			}
			return fmt.Errorf("network %q is taken", name)
		}
		if owner != "" && n.Owner == owner {
			owned++
		}
	}
	if owned >= maxNetworks {
		return errTooManyNetworks
	}
	list = append(list, network{Name: name, Owner: owner})
	if err := saveNetworks(list); err != nil {
		return err
	}
	if err := writePolicy(list); err != nil {
		return err
	}
	return reloadPolicy()
}

func findNetwork(name string) (network, bool) {
	list, err := loadNetworks()
	if err != nil {
		return network{}, false
	}
	i := slices.IndexFunc(list, func(n network) bool { return n.Name == name })
	if i < 0 {
		return network{}, false
	}
	return list[i], true
}

// userID returns the Headscale user of that name, created if needed.
func userID(ctx context.Context, name string) (uint64, error) {
	users, err := control.ListUsers(ctx, &v1.ListUsersRequest{Name: name})
	if err != nil {
		return 0, err
	}
	for _, u := range users.GetUsers() {
		if u.GetName() == name {
			return u.GetId(), nil
		}
	}
	user, err := control.CreateUser(ctx, &v1.CreateUserRequest{Name: name})
	if err != nil {
		return 0, err
	}
	return user.GetUser().GetId(), nil
}

// networkKey is valid one hour, once: a device of the owner, of a member, or a machine of the network.
func networkKey(name, memberName string, machine bool) (string, error) {
	n, ok := findNetwork(name)
	if !ok {
		return "", fmt.Errorf("no network %q", name)
	}
	user := n.Name
	if memberName != "" {
		if !slices.ContainsFunc(n.Members, func(m member) bool { return m.Name == memberName }) {
			return "", fmt.Errorf("no member %q in %q", memberName, name)
		}
		user += "." + memberName
	}
	var tags []string
	if machine {
		user, tags = n.Name, []string{"tag:" + n.Name}
	}
	return createKey(user, tags)
}

func createKey(user string, tags []string) (string, error) {
	ctx := context.Background()
	id, err := userID(ctx, user)
	if err != nil {
		return "", err
	}
	key, err := control.CreatePreAuthKey(ctx, &v1.CreatePreAuthKeyRequest{User: id, Expiration: timestamppb.New(time.Now().Add(time.Hour)), AclTags: tags})
	if err != nil {
		return "", err
	}
	if key.GetPreAuthKey().GetKey() == "" {
		return "", errors.New("coordination returned an empty key")
	}
	return key.GetPreAuthKey().GetKey(), nil
}

// networkOf is the network of a node: its tag for a machine, the first part of its user for a device. The relay
// (tag:relay) belongs to none.
func networkOf(n headscaleNode) string {
	for _, t := range n.Tags {
		if name, ok := strings.CutPrefix(t, "tag:"); ok && name != "relay" {
			return name
		}
	}
	if len(n.Tags) > 0 {
		return ""
	}
	name, _, _ := strings.Cut(n.User, ".")
	return name
}

func isMachine(n headscaleNode) bool {
	return len(n.Tags) > 0 && !tagged(n, "tag:relay")
}

// migrateNetwork turns the network of before networks (user desk, tag:machine) into the network name, in place:
// its devices and machines keep their keys, so nothing is linked again.
func migrateNetwork(name string) error {
	if err := addNetwork(name, ""); err != nil {
		return err
	}
	time.Sleep(2 * time.Second)
	ctx := context.Background()
	list, err := nodes()
	if err != nil {
		return err
	}
	for _, n := range list {
		if !tagged(n, "tag:machine") {
			continue
		}
		if _, err := control.SetTags(ctx, &v1.SetTagsRequest{NodeId: uint64(n.ID), Tags: []string{"tag:" + name}}); err != nil {
			return fmt.Errorf("%s: %w", n.Name, err)
		}
	}
	users, err := control.ListUsers(ctx, &v1.ListUsersRequest{Name: "desk"})
	if err != nil {
		return err
	}
	for _, u := range users.GetUsers() {
		if u.GetName() == "desk" {
			if _, err := control.RenameUser(ctx, &v1.RenameUserRequest{OldId: u.GetId(), NewName: name}); err != nil {
				return err
			}
		}
	}
	return nil
}

// renameNetwork gives a network a new name in place: its machines take the new tag, its users the new name, so
// nothing is linked again. The machines' addresses change: their authorities too, at their next start.
func renameNetwork(from, to string) error {
	if !label.MatchString(to) || to == "portal" || to == "relay" || to == "desk" {
		return fmt.Errorf("network name %q: a lowercase letter, then letters, digits and dashes, 31 at most", to)
	}
	networksLock.Lock()
	list, err := loadNetworks()
	if err != nil {
		networksLock.Unlock()
		return err
	}
	i := slices.IndexFunc(list, func(n network) bool { return n.Name == from })
	if slices.ContainsFunc(list, func(n network) bool { return n.Name == to }) || i < 0 {
		networksLock.Unlock()
		return fmt.Errorf("renaming %q to %q: no such network, or the new name is taken", from, to)
	}
	// Both names in the policy while the machines move.
	both := append(slices.Clone(list), network{Name: to, Owner: list[i].Owner, Members: list[i].Members})
	if err := writePolicy(both); err != nil {
		networksLock.Unlock()
		return err
	}
	networksLock.Unlock()
	if err := reloadPolicy(); err != nil {
		return err
	}
	time.Sleep(2 * time.Second)
	ctx := context.Background()
	nodesList, err := nodes()
	if err != nil {
		return err
	}
	for _, n := range nodesList {
		if isMachine(n) && networkOf(n) == from {
			if _, err := control.SetTags(ctx, &v1.SetTagsRequest{NodeId: uint64(n.ID), Tags: []string{"tag:" + to}}); err != nil {
				return fmt.Errorf("%s: %w", n.Hostname, err)
			}
		}
	}
	users, err := control.ListUsers(ctx, &v1.ListUsersRequest{})
	if err != nil {
		return err
	}
	for _, u := range users.GetUsers() {
		if name, ok := strings.CutPrefix(u.GetName(), from); ok && (name == "" || strings.HasPrefix(name, ".")) {
			if _, err := control.RenameUser(ctx, &v1.RenameUserRequest{OldId: u.GetId(), NewName: to + name}); err != nil {
				return err
			}
		}
	}
	networksLock.Lock()
	defer networksLock.Unlock()
	list[i].Name = to
	if err := saveNetworks(list); err != nil {
		return err
	}
	if err := writePolicy(list); err != nil {
		return err
	}
	return reloadPolicy()
}
