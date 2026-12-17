package aevip

import (
	"bytes"
	"net"
	"testing"
	"time"
)

// pairSessions connects two sessions over a local TCP pair so that data sent
// on one side is delivered to the other. The listener is used only to pick a
// free port; the accepted connection carries the session transport.
func pairSessions(t *testing.T, masterKey []byte, encrypt bool) (*Session, *Session) {
	t.Helper()

	ln, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	accepted := make(chan *net.TCPConn, 1)
	go func() {
		conn, err := ln.AcceptTCP()
		if err == nil {
			accepted <- conn
		}
	}()

	clientConn, err := net.DialTCP("tcp", nil, ln.Addr().(*net.TCPAddr))
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	serverConn := <-accepted

	newSession := func(conn *net.TCPConn) *Session {
		s, err := NewSession(SessionConfig{
			Transport:        NewTCPTransport(conn),
			MasterKey:        masterKey,
			EnableEncryption: encrypt,
			CompressionLevel: 6,
		})
		if err != nil {
			t.Fatalf("new session: %v", err)
		}
		return s
	}

	serverSess := newSession(serverConn)
	clientSess := newSession(clientConn)

	if err := serverSess.Start(); err != nil {
		t.Fatalf("server start: %v", err)
	}
	if err := clientSess.Start(); err != nil {
		t.Fatalf("client start: %v", err)
	}

	t.Cleanup(func() {
		serverSess.Close()
		clientSess.Close()
	})

	return serverSess, clientSess
}

func TestSessionSendReceiveOverTCP(t *testing.T) {
	serverSess, clientSess := pairSessions(t, nil, false)

	payload := bytes.Repeat([]byte("gossip payload "), 20)
	if err := clientSess.Send(1, payload); err != nil {
		t.Fatalf("send: %v", err)
	}

	got, err := serverSess.Receive(1, 5*time.Second)
	if err != nil {
		t.Fatalf("receive: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("payload mismatch: got %d bytes, want %d", len(got), len(payload))
	}

	// Reverse direction, different channel.
	reply := []byte("ack")
	if err := serverSess.Send(2, reply); err != nil {
		t.Fatalf("reply send: %v", err)
	}
	gotReply, err := clientSess.Receive(2, 5*time.Second)
	if err != nil {
		t.Fatalf("reply receive: %v", err)
	}
	if !bytes.Equal(gotReply, reply) {
		t.Fatalf("reply mismatch: got %q, want %q", gotReply, reply)
	}
}

func TestSessionSendReceiveEncrypted(t *testing.T) {
	masterKey := []byte("aevqoin-p2p-test-master-key-0123")
	if len(masterKey) != 32 {
		t.Fatalf("master key must be 32 bytes, got %d", len(masterKey))
	}

	serverSess, clientSess := pairSessions(t, masterKey, true)

	payload := []byte(`{"type":"tx","amount":1000}`)
	if err := clientSess.Send(1, payload); err != nil {
		t.Fatalf("send: %v", err)
	}

	got, err := serverSess.Receive(1, 5*time.Second)
	if err != nil {
		t.Fatalf("receive: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("payload mismatch after decryption")
	}

	stats := clientSess.Stats()
	if stats.PacketsSent == 0 {
		t.Fatalf("packets sent counter stayed at 0")
	}
}

// A session whose peer never sends must not block Receive beyond the timeout.
func TestSessionReceiveTimeout(t *testing.T) {
	serverSess, clientSess := pairSessions(t, nil, false)
	_ = clientSess

	start := time.Now()
	_, err := serverSess.Receive(7, 200*time.Millisecond)
	elapsed := time.Since(start)

	if err == nil {
		t.Fatalf("expected timeout error")
	}
	if elapsed < 150*time.Millisecond {
		t.Fatalf("receive returned before the timeout: %v", elapsed)
	}
}
