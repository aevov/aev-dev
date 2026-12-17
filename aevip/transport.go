package aevip

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"
)

// TransportType defines the transport protocol
type TransportType int

const (
	TransportUDP TransportType = iota
	TransportTCP
)

// Transport handles packet transmission over UDP or TCP
type Transport interface {
	Send(packet *Packet) error
	Receive() (*Packet, error)
	Close() error
	LocalAddr() net.Addr
	RemoteAddr() net.Addr
	Type() TransportType
}

// UDPTransport implements Transport over UDP
type UDPTransport struct {
	conn   *net.UDPConn
	remote *net.UDPAddr
	mu     sync.RWMutex
}

// NewUDPTransport creates a new UDP transport
func NewUDPTransport(localAddr string, remoteAddr *net.UDPAddr) (*UDPTransport, error) {
	laddr, err := net.ResolveUDPAddr("udp", localAddr)
	if err != nil {
		return nil, err
	}

	conn, err := net.ListenUDP("udp", laddr)
	if err != nil {
		return nil, err
	}

	return &UDPTransport{
		conn:   conn,
		remote: remoteAddr,
	}, nil
}

func (t *UDPTransport) Send(packet *Packet) error {
	data, err := packet.Serialize()
	if err != nil {
		return err
	}

	t.mu.RLock()
	remote := t.remote
	t.mu.RUnlock()

	if remote == nil {
		return errors.New("remote address not set")
	}

	_, err = t.conn.WriteToUDP(data, remote)
	return err
}

func (t *UDPTransport) Receive() (*Packet, error) {
	buf := make([]byte, PacketSize)
	n, addr, err := t.conn.ReadFromUDP(buf)
	if err != nil {
		return nil, err
	}

	if n != PacketSize {
		return nil, fmt.Errorf("invalid packet size: %d", n)
	}

	// Update remote address if not set
	t.mu.Lock()
	if t.remote == nil {
		t.remote = addr
	}
	t.mu.Unlock()

	packet := &Packet{}
	if err := packet.Deserialize(buf); err != nil {
		return nil, err
	}

	return packet, nil
}

func (t *UDPTransport) Close() error {
	return t.conn.Close()
}

func (t *UDPTransport) LocalAddr() net.Addr {
	return t.conn.LocalAddr()
}

func (t *UDPTransport) RemoteAddr() net.Addr {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.remote
}

func (t *UDPTransport) Type() TransportType {
	return TransportUDP
}

// TCPTransport implements Transport over TCP
type TCPTransport struct {
	conn net.Conn
	mu   sync.Mutex
}

// NewTCPTransport creates a new TCP transport
func NewTCPTransport(conn net.Conn) *TCPTransport {
	return &TCPTransport{
		conn: conn,
	}
}

func (t *TCPTransport) Send(packet *Packet) error {
	data, err := packet.Serialize()
	if err != nil {
		return err
	}

	// net.Conn supports one concurrent reader and one concurrent writer;
	// no lock here. A lock held across Receive blocked every Send for as
	// long as the peer was idle.
	_, err = t.conn.Write(data)
	return err
}

func (t *TCPTransport) Receive() (*Packet, error) {
	buf := make([]byte, PacketSize)

	n := 0
	for n < PacketSize {
		read, err := t.conn.Read(buf[n:])
		if err != nil {
			return nil, err
		}
		n += read
	}

	packet := &Packet{}
	if err := packet.Deserialize(buf); err != nil {
		return nil, err
	}

	return packet, nil
}

func (t *TCPTransport) Close() error {
	return t.conn.Close()
}

func (t *TCPTransport) LocalAddr() net.Addr {
	return t.conn.LocalAddr()
}

func (t *TCPTransport) RemoteAddr() net.Addr {
	return t.conn.RemoteAddr()
}

func (t *TCPTransport) Type() TransportType {
	return TransportTCP
}

// AdaptiveTransport automatically switches between UDP and TCP
type AdaptiveTransport struct {
	udp         *UDPTransport
	tcp         *TCPTransport
	active      Transport
	udpTimeout  time.Duration
	tcpFallback bool
	mu          sync.RWMutex
	ctx         context.Context
	cancel      context.CancelFunc
}

// NewAdaptiveTransport creates a transport that prefers UDP but falls back to TCP
func NewAdaptiveTransport(localAddr string, remoteAddr *net.UDPAddr, udpTimeout time.Duration) (*AdaptiveTransport, error) {
	udp, err := NewUDPTransport(localAddr, remoteAddr)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())

	at := &AdaptiveTransport{
		udp:        udp,
		active:     udp,
		udpTimeout: udpTimeout,
		ctx:        ctx,
		cancel:     cancel,
	}

	// Monitor UDP health
	go at.monitorHealth()

	return at, nil
}

func (at *AdaptiveTransport) monitorHealth() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	failureCount := 0

	for {
		select {
		case <-at.ctx.Done():
			return
		case <-ticker.C:
			at.mu.RLock()
			active := at.active
			at.mu.RUnlock()

			if active.Type() == TransportUDP {
				// Send ping packet
				ping := NewPacket(PacketTypePing, 0)
				if err := active.Send(ping); err != nil {
					failureCount++
					if failureCount >= 3 {
						// Switch to TCP
						at.switchToTCP()
					}
				} else {
					failureCount = 0
				}
			}
		}
	}
}

func (at *AdaptiveTransport) switchToTCP() error {
	at.mu.Lock()
	defer at.mu.Unlock()

	if at.tcpFallback {
		return nil // Already on TCP
	}

	// Connect via TCP
	remote := at.udp.RemoteAddr()
	if remote == nil {
		return errors.New("no remote address for TCP connection")
	}

	conn, err := net.DialTimeout("tcp", remote.String(), 10*time.Second)
	if err != nil {
		return err
	}

	at.tcp = NewTCPTransport(conn)
	at.active = at.tcp
	at.tcpFallback = true

	return nil
}

func (at *AdaptiveTransport) Send(packet *Packet) error {
	at.mu.RLock()
	active := at.active
	at.mu.RUnlock()

	return active.Send(packet)
}

func (at *AdaptiveTransport) Receive() (*Packet, error) {
	at.mu.RLock()
	active := at.active
	at.mu.RUnlock()

	return active.Receive()
}

func (at *AdaptiveTransport) Close() error {
	at.cancel()

	at.mu.Lock()
	defer at.mu.Unlock()

	var errs []error
	if at.udp != nil {
		if err := at.udp.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if at.tcp != nil {
		if err := at.tcp.Close(); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return errs[0]
	}
	return nil
}

func (at *AdaptiveTransport) LocalAddr() net.Addr {
	at.mu.RLock()
	defer at.mu.RUnlock()
	return at.active.LocalAddr()
}

func (at *AdaptiveTransport) RemoteAddr() net.Addr {
	at.mu.RLock()
	defer at.mu.RUnlock()
	return at.active.RemoteAddr()
}

func (at *AdaptiveTransport) Type() TransportType {
	at.mu.RLock()
	defer at.mu.RUnlock()
	return at.active.Type()
}

// IsUsingTCP returns true if currently using TCP fallback
func (at *AdaptiveTransport) IsUsingTCP() bool {
	at.mu.RLock()
	defer at.mu.RUnlock()
	return at.tcpFallback
}
