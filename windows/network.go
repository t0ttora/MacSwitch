//go:build windows

package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strings"
	"time"
)

var events = make(chan [8]byte, 16384)

func currentClient() (net.Conn, string) {
	clientMu.Lock()
	defer clientMu.Unlock()
	return clientConn, clientName
}

func registerClient(conn net.Conn) {
	name := conn.RemoteAddr().String()
	if host, _, err := net.SplitHostPort(name); err == nil {
		name = host
	}
	clientMu.Lock()
	old := clientConn
	clientConn = conn
	clientName = name
	clientConnected.Store(true)
	clientMu.Unlock()

	if old != nil {
		log.Printf("replacing existing client connection")
		old.Close()
	}

	// Drop anything stale from a previous session, then push current state.
	for {
		select {
		case <-events:
			continue
		default:
		}
		break
	}
	enqueue(eventReleaseAll())
	if modeMac.Load() {
		enqueue(eventMode(true))
	} else {
		enqueue(eventMode(false))
	}
}

func dropClient(conn net.Conn) {
	clientMu.Lock()
	if clientConn != conn {
		clientMu.Unlock()
		return
	}
	clientConn = nil
	clientName = ""
	clientConnected.Store(false)
	wasMac := modeMac.Swap(false)
	clientMu.Unlock()

	conn.Close()
	postUI(wmUpdateUI, 0)
	if wasMac {
		log.Printf("client disconnected during Mac mode, reverted to Windows mode")
		postUI(wmNotify, notifyDisconnected)
	} else {
		log.Printf("client disconnected")
	}
}

func startNetwork(tcpPort, udpPort int) error {
	ln, err := net.Listen("tcp4", fmt.Sprintf(":%d", tcpPort))
	if err != nil {
		return fmt.Errorf("TCP %d: %w", tcpPort, err)
	}
	udpAddr, err := net.ResolveUDPAddr("udp4", fmt.Sprintf(":%d", udpPort))
	if err != nil {
		ln.Close()
		return fmt.Errorf("UDP resolve %d: %w", udpPort, err)
	}
	udpConn, err := net.ListenUDP("udp4", udpAddr)
	if err != nil {
		ln.Close()
		return fmt.Errorf("UDP %d: %w", udpPort, err)
	}

	log.Printf("listening: TCP %d, UDP %d", tcpPort, udpPort)
	go acceptLoop(ln)
	go writerLoop()
	go discoveryLoop(udpConn, tcpPort)
	return nil
}

func acceptLoop(ln net.Listener) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("accept error: %v", err)
			return
		}
		go handleClient(conn)
	}
}

func handleClient(conn net.Conn) {
	if tc, ok := conn.(*net.TCPConn); ok {
		_ = tc.SetNoDelay(true)
		_ = tc.SetKeepAlive(true)
		_ = tc.SetKeepAlivePeriod(5 * time.Second)
	}
	br := bufio.NewReader(conn)
	_ = conn.SetReadDeadline(time.Now().Add(4 * time.Second))
	line, err := br.ReadString('\n')
	if err != nil {
		log.Printf("handshake read failed from %s: %v", conn.RemoteAddr(), err)
		conn.Close()
		return
	}
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, protocolVersion+" HELLO") {
		log.Printf("bad handshake from %s", conn.RemoteAddr())
		conn.Close()
		return
	}
	_ = conn.SetReadDeadline(time.Time{})

	host, _ := os.Hostname()
	host = strings.ReplaceAll(strings.TrimSpace(host), " ", "_")
	if host == "" {
		host = "Windows"
	}
	_ = conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	if _, err := io.WriteString(conn, fmt.Sprintf("%s OK %s\n", protocolVersion, host)); err != nil {
		log.Printf("handshake write failed: %v", err)
		conn.Close()
		return
	}
	_ = conn.SetWriteDeadline(time.Time{})

	registerClient(conn)
	log.Printf("client connected: %s", conn.RemoteAddr())
	postUI(wmUpdateUI, 0)
	postUI(wmNotify, notifyConnected)

	// Keep reading until the connection dies. The Mac side may send PING lines.
	_, _ = io.Copy(io.Discard, br)
	dropClient(conn)
}

func discoveryLoop(conn *net.UDPConn, tcpPort int) {
	buf := make([]byte, 512)
	for {
		n, addr, err := conn.ReadFromUDP(buf)
		if err != nil {
			log.Printf("udp read error: %v", err)
			return
		}
		msg := strings.TrimSpace(string(buf[:n]))
		if !strings.HasPrefix(msg, protocolVersion+" DISCOVER") {
			continue
		}
		host, _ := os.Hostname()
		host = strings.ReplaceAll(strings.TrimSpace(host), " ", "_")
		if host == "" {
			host = "Windows"
		}
		reply := fmt.Sprintf("%s %s %d\n", protocolVersion, host, tcpPort)
		if _, err := conn.WriteToUDP([]byte(reply), addr); err != nil {
			log.Printf("udp reply error: %v", err)
		}
	}
}

func writerLoop() {
	buf := make([]byte, 0, 8192)
	for ev := range events {
		if !isSendable(ev[0]) {
			continue
		}
		conn, _ := currentClient()
		if conn == nil {
			continue
		}

		buf = buf[:0]
		buf = appendEvent(buf, ev)
		const maxBatchBytes = 6000

	drain:
		for len(buf) < maxBatchBytes {
			select {
			case ev2 := <-events:
				if !isSendable(ev2[0]) {
					continue
				}
				buf = appendEvent(buf, ev2)
			default:
				break drain
			}
		}

		if len(buf) == 0 {
			continue
		}
		// Re-check: a release/mode message is always valid; data messages only in Mac mode.
		_ = conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
		if _, err := conn.Write(buf); err != nil {
			log.Printf("write error: %v", err)
			dropClient(conn)
		}
	}
}

func isSendable(typ byte) bool {
	if typ == msgReleaseAll || typ == msgMode {
		return true
	}
	return modeMac.Load()
}
