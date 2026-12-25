package main

import (
	"log"
	"net"
	"net/netip"
	"slices"
	"strings"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

// lookup answers <machine>.<network>.desk with the machine's address when the caller is of that network, and
// portal.desk with the relay's. A name of another network does not exist for the caller. Machines are named by
// their host name, unique within their network only (two machines of the same name: neither answers).
func lookup(name string, caller netip.Addr, relay [4]byte) ([4]byte, bool) {
	rest, ok := strings.CutSuffix(strings.ToLower(strings.TrimSuffix(name, ".")), "."+domain)
	if !ok {
		return [4]byte{}, false
	}
	if rest == "portal" {
		return relay, true
	}
	machine, net, ok := strings.Cut(rest, ".")
	if !ok || strings.Contains(net, ".") {
		return [4]byte{}, false
	}
	list, err := nodes()
	if err != nil {
		return [4]byte{}, false
	}
	from := ""
	for _, n := range list {
		if slices.Contains(n.Addresses, caller.String()) {
			from = networkOf(n)
		}
	}
	if from == "" || from != net {
		return [4]byte{}, false
	}
	var found []netip.Addr
	for _, n := range list {
		if n.Hostname != machine || !isMachine(n) || networkOf(n) != net {
			continue
		}
		for _, a := range n.Addresses {
			if ip, err := netip.ParseAddr(a); err == nil && ip.Is4() {
				found = append(found, ip)
			}
		}
	}
	if len(found) != 1 {
		return [4]byte{}, false
	}
	return found[0].As4(), true
}

func tagged(n headscaleNode, tag string) bool {
	for _, t := range n.Tags {
		if t == tag {
			return true
		}
	}
	return false
}

func forward(conn net.PacketConn, from net.Addr, query []byte) {
	upstream, err := net.Dial("udp", "1.1.1.1:53")
	if err != nil {
		return
	}
	defer upstream.Close()
	upstream.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := upstream.Write(query); err != nil {
		return
	}
	answer := make([]byte, 4096)
	n, err := upstream.Read(answer)
	if err != nil {
		return
	}
	conn.WriteTo(answer[:n], from)
}

func resolve(conn net.PacketConn, server [4]byte) {
	buffer := make([]byte, 4096)
	for {
		n, from, err := conn.ReadFrom(buffer)
		if err != nil {
			log.Fatal(err)
		}
		var query dnsmessage.Message
		if err := query.Unpack(buffer[:n]); err != nil || len(query.Questions) != 1 {
			continue
		}
		question := query.Questions[0]
		if !strings.HasSuffix(strings.ToLower(strings.TrimSuffix(question.Name.String(), ".")), "."+domain) {
			go forward(conn, from, append([]byte(nil), buffer[:n]...))
			continue
		}
		reply := dnsmessage.Message{
			Header:    dnsmessage.Header{ID: query.ID, Response: true, Authoritative: true, RecursionDesired: query.RecursionDesired},
			Questions: query.Questions,
		}
		caller, _ := netip.ParseAddrPort(from.String())
		address, found := lookup(question.Name.String(), caller.Addr().Unmap(), server)
		if !found {
			reply.RCode = dnsmessage.RCodeNameError
		} else if question.Type == dnsmessage.TypeA {
			reply.Answers = []dnsmessage.Resource{{
				Header: dnsmessage.ResourceHeader{Name: question.Name, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET, TTL: 60},
				Body:   &dnsmessage.AResource{A: address},
			}}
		}
		if packed, err := reply.Pack(); err == nil {
			conn.WriteTo(packed, from)
		}
	}
}
