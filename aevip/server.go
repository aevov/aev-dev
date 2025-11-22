package aevip

import (
	"context"
	"fmt"
	"net"
	"sync"
)

// Server is an AevIP server that accepts connections
type Server struct {
	udpAddr  *net.UDPAddr
	tcpAddr  *net.TCPAddr
	udpConn  *net.UDPConn
	tcpListener *net.TCPListener

	sessions map[uint64]*Session
	mu       sync.RWMutex

	masterKey []byte
	config    SessionConfig

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// ServerConfig configures a server
type ServerConfig struct {
	UDPAddr          string
	TCPAddr          string
	MasterKey        []byte
	EnableEncryption bool
	CompressionLevel int
	MaxFragmentSize  int
}

// NewServer creates a new AevIP server
func NewServer(config ServerConfig) (*Server, error) {
	ctx, cancel := context.WithCancel(context.Background())

	server := &Server{
		sessions:  make(map[uint64]*Session),
		masterKey: config.MasterKey,
		ctx:       ctx,
		cancel:    cancel,
		config: SessionConfig{
			MasterKey:        config.MasterKey,
			EnableEncryption: config.EnableEncryption,
			CompressionLevel: config.CompressionLevel,
			MaxFragmentSize:  config.MaxFragmentSize,
		},
	}

	// Resolve UDP address
	var err error
	server.udpAddr, err = net.ResolveUDPAddr("udp", config.UDPAddr)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve UDP address: %w", err)
	}

	// Resolve TCP address
	server.tcpAddr, err = net.ResolveTCPAddr("tcp", config.TCPAddr)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve TCP address: %w", err)
	}

	return server, nil
}

// Start starts the server
func (s *Server) Start() error {
	// Start UDP listener
	var err error
	s.udpConn, err = net.ListenUDP("udp", s.udpAddr)
	if err != nil {
		return fmt.Errorf("failed to start UDP listener: %w", err)
	}

	// Start TCP listener
	s.tcpListener, err = net.ListenTCP("tcp", s.tcpAddr)
	if err != nil {
		s.udpConn.Close()
		return fmt.Errorf("failed to start TCP listener: %w", err)
	}

	// Start UDP accept loop
	s.wg.Add(1)
	go s.acceptUDP()

	// Start TCP accept loop
	s.wg.Add(1)
	go s.acceptTCP()

	fmt.Printf("AevIP server listening on UDP %s and TCP %s\n",
		s.udpConn.LocalAddr(), s.tcpListener.Addr())

	return nil
}

// Stop stops the server
func (s *Server) Stop() error {
	s.cancel()

	// Close all sessions
	s.mu.Lock()
	for _, session := range s.sessions {
		session.Close()
	}
	s.sessions = make(map[uint64]*Session)
	s.mu.Unlock()

	// Close listeners
	if s.udpConn != nil {
		s.udpConn.Close()
	}
	if s.tcpListener != nil {
		s.tcpListener.Close()
	}

	s.wg.Wait()

	return nil
}

// acceptUDP handles incoming UDP connections
func (s *Server) acceptUDP() {
	defer s.wg.Done()

	// Map of remote addresses to sessions
	addrSessions := make(map[string]*Session)

	for {
		select {
		case <-s.ctx.Done():
			return
		default:
			buf := make([]byte, PacketSize)
			n, addr, err := s.udpConn.ReadFromUDP(buf)
			if err != nil {
				continue
			}

			if n != PacketSize {
				continue
			}

			// Parse packet to get session ID
			pkt := &Packet{}
			if err := pkt.Deserialize(buf); err != nil {
				continue
			}

			// Get or create session
			addrKey := addr.String()
			session, ok := addrSessions[addrKey]

			if !ok {
				// Create new session
				transport, err := NewUDPTransport("", addr)
				if err != nil {
					continue
				}

				sessionConfig := s.config
				sessionConfig.Transport = transport

				session, err = NewSession(sessionConfig)
				if err != nil {
					transport.Close()
					continue
				}

				addrSessions[addrKey] = session

				s.mu.Lock()
				s.sessions[session.ID()] = session
				s.mu.Unlock()

				// Start session
				go session.Start()
			}

			// Handle packet
			go session.handlePacket(pkt)
		}
	}
}

// acceptTCP handles incoming TCP connections
func (s *Server) acceptTCP() {
	defer s.wg.Done()

	for {
		select {
		case <-s.ctx.Done():
			return
		default:
			conn, err := s.tcpListener.AcceptTCP()
			if err != nil {
				continue
			}

			go s.handleTCPConnection(conn)
		}
	}
}

// handleTCPConnection handles a TCP connection
func (s *Server) handleTCPConnection(conn *net.TCPConn) {
	transport := NewTCPTransport(conn)

	sessionConfig := s.config
	sessionConfig.Transport = transport

	session, err := NewSession(sessionConfig)
	if err != nil {
		transport.Close()
		return
	}

	s.mu.Lock()
	s.sessions[session.ID()] = session
	s.mu.Unlock()

	// Start session
	if err := session.Start(); err != nil {
		session.Close()
		return
	}

	// Wait for session to close
	<-session.ctx.Done()

	s.mu.Lock()
	delete(s.sessions, session.ID())
	s.mu.Unlock()
}

// GetSession gets a session by ID
func (s *Server) GetSession(id uint64) (*Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	session, ok := s.sessions[id]
	return session, ok
}

// GetAllSessions returns all active sessions
func (s *Server) GetAllSessions() []*Session {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sessions := make([]*Session, 0, len(s.sessions))
	for _, session := range s.sessions {
		sessions = append(sessions, session)
	}

	return sessions
}

// SessionCount returns the number of active sessions
func (s *Server) SessionCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.sessions)
}
