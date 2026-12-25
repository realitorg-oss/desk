package main

import (
	"fmt"
	"log"
	"net"
	"net/netip"
	"sync"
	"time"

	"tailscale.com/tsnet"
)

// moshPorts are the UDP ports of mosh-server (mosh -p 60000:60010), forwarded like the TCP services.
const moshFirst, moshLast = 60000, 60010

func forwardMosh(node *tsnet.Server) error {
	address, _ := node.TailscaleIPs()
	for port := moshFirst; port <= moshLast; port++ {
		conn, err := node.ListenPacket("udp", netip.AddrPortFrom(address, uint16(port)).String())
		if err != nil {
			return err
		}
		go relayUDP(conn, fmt.Sprintf("127.0.0.1:%d", port))
	}
	return nil
}

// relayUDP gives each sender in the tunnel its own local socket to target, closed after 10 minutes of silence
// (mosh sends a heartbeat every few seconds, and takes a new socket in its stride when it roams).
func relayUDP(conn net.PacketConn, target string) {
	local, err := net.ResolveUDPAddr("udp", target)
	if err != nil {
		log.Print(err)
		return
	}
	var lock sync.Mutex
	peers := map[string]*net.UDPConn{}
	buffer := make([]byte, 65535)
	for {
		n, from, err := conn.ReadFrom(buffer)
		if err != nil {
			log.Print(err)
			return
		}
		lock.Lock()
		upstream := peers[from.String()]
		if upstream == nil {
			if upstream, err = net.DialUDP("udp", nil, local); err != nil {
				lock.Unlock()
				log.Print(err)
				continue
			}
			peers[from.String()] = upstream
			go func(from net.Addr, upstream *net.UDPConn) {
				reply := make([]byte, 65535)
				for {
					upstream.SetReadDeadline(time.Now().Add(10 * time.Minute))
					n, err := upstream.Read(reply)
					if err != nil {
						break
					}
					conn.WriteTo(reply[:n], from)
				}
				lock.Lock()
				delete(peers, from.String())
				lock.Unlock()
				upstream.Close()
			}(from, upstream)
		}
		lock.Unlock()
		upstream.Write(buffer[:n])
	}
}
