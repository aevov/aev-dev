package aevip

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// SessionState represents the state of a session
type SessionState int

const (
	StateNew SessionState = iota
	StateConnecting
	StateConnected
	StateClosing
	StateClosed
)

// Session represents an AevIP session with a remote peer
type Session struct {
	id            uint64
	state         atomic.Value // SessionState
	transport     Transport
	crypto        *CryptoLayer
	compressor    *Compressor
	fragmenter    *Fragmenter
	defragmenter  *Defragmenter
	channels      *ChannelManager
	sequenceID    uint32
	seqMu         sync.Mutex
	remoteVersion uint8

	// Statistics
	stats   SessionStats
	statsMu sync.Mutex

	// Control
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	mu     sync.RWMutex
}

// SessionStats tracks session statistics
type SessionStats struct {
	PacketsSent     uint64
	PacketsReceived uint64
	BytesSent       uint64
	BytesReceived   uint64
	ErrorCount      uint64
	StartTime       time.Time
	LastActivity    time.Time
}

// SessionConfig configures a new session
type SessionConfig struct {
	Transport        Transport
	MasterKey        []byte
	CompressionLevel int
	MaxFragmentSize  int
	EnableEncryption bool
}

// NewSession creates a new AevIP session
func NewSession(config SessionConfig) (*Session, error) {
	if config.Transport == nil {
		return nil, errors.New("transport is required")
	}

	// Generate session ID
	sessionID, err := generateSessionID()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())

	session := &Session{
		id:           sessionID,
		transport:    config.Transport,
		compressor:   NewCompressor(config.CompressionLevel),
		fragmenter:   NewFragmenter(config.MaxFragmentSize),
		defragmenter: NewDefragmenter(),
		channels:     NewChannelManager(),
		ctx:          ctx,
		cancel:       cancel,
		stats: SessionStats{
			StartTime:    time.Now(),
			LastActivity: time.Now(),
		},
	}

	session.state.Store(StateNew)

	// Wire channel sends to this session's transport path.
	session.channels.SetDeliver(session.sendPacket)

	// Initialize encryption if enabled
	if config.EnableEncryption {
		if len(config.MasterKey) == 0 {
			config.MasterKey, err = GenerateMasterKey()
			if err != nil {
				return nil, err
			}
		}

		session.crypto, err = NewCryptoLayer(config.MasterKey)
		if err != nil {
			return nil, err
		}
	}

	return session, nil
}

// Start starts the session
func (s *Session) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	state := s.state.Load().(SessionState)
	if state != StateNew {
		return fmt.Errorf("invalid state: %v", state)
	}

	s.state.Store(StateConnecting)

	// Start receive loop
	s.wg.Add(1)
	go s.receiveLoop()

	// Start maintenance loop
	s.wg.Add(1)
	go s.maintenanceLoop()

	// Send connect packet
	if err := s.sendConnect(); err != nil {
		return err
	}

	s.state.Store(StateConnected)
	return nil
}

// Close closes the session
func (s *Session) Close() error {
	s.mu.Lock()
	state := s.state.Load().(SessionState)
	if state == StateClosed || state == StateClosing {
		s.mu.Unlock()
		return nil
	}

	s.state.Store(StateClosing)
	s.mu.Unlock()

	// Send close packet
	_ = s.sendClose()

	// Close the transport before waiting: receiveLoop blocks in
	// transport.Receive, and context cancellation does not unblock a
	// pending read on a connection.
	transportErr := s.transport.Close()

	// Cancel context and wait for goroutines
	s.cancel()
	s.wg.Wait()

	// Close channels
	s.channels.CloseAll()

	s.state.Store(StateClosed)
	return transportErr
}

// Send sends data on a channel
func (s *Session) Send(channelID uint32, data []byte) error {
	if s.state.Load().(SessionState) != StateConnected {
		return errors.New("session not connected")
	}

	channel := s.channels.GetOrCreateChannel(channelID)
	return channel.Send(data)
}

// Receive receives data from a channel
func (s *Session) Receive(channelID uint32, timeout time.Duration) ([]byte, error) {
	if s.state.Load().(SessionState) != StateConnected {
		return nil, errors.New("session not connected")
	}

	channel := s.channels.GetOrCreateChannel(channelID)
	return channel.Receive(timeout)
}

// CreateChannel creates a new channel
func (s *Session) CreateChannel() (*Channel, error) {
	if s.state.Load().(SessionState) != StateConnected {
		return nil, errors.New("session not connected")
	}

	return s.channels.CreateChannel(), nil
}

// GetChannel gets a channel by ID
func (s *Session) GetChannel(id uint32) (*Channel, bool) {
	return s.channels.GetChannel(id)
}

// receiveLoop handles incoming packets
func (s *Session) receiveLoop() {
	defer s.wg.Done()

	for {
		select {
		case <-s.ctx.Done():
			return
		default:
			pkt, err := s.transport.Receive()
			if err != nil {
				if s.state.Load().(SessionState) != StateClosing {
					s.statsMu.Lock()
					s.stats.ErrorCount++
					s.statsMu.Unlock()
				}
				continue
			}

			if err := s.handlePacket(pkt); err != nil {
				s.statsMu.Lock()
				s.stats.ErrorCount++
				s.statsMu.Unlock()
			}
		}
	}
}

// handlePacket processes a received packet
func (s *Session) handlePacket(pkt *Packet) error {
	s.statsMu.Lock()
	s.stats.PacketsReceived++
	s.stats.BytesReceived += uint64(len(pkt.Payload))
	s.stats.LastActivity = time.Now()
	s.statsMu.Unlock()

	// Decrypt if needed
	if s.crypto != nil && pkt.HasFlag(FlagEncrypted) {
		if err := s.crypto.DecryptPacket(pkt); err != nil {
			return err
		}
	}

	// Decompress if needed
	if pkt.HasFlag(FlagCompressed) {
		if err := s.compressor.DecompressPacket(pkt); err != nil {
			return err
		}
	}

	// Handle fragmentation
	if pkt.HasFlag(FlagFragmented) {
		data, complete, err := s.defragmenter.AddFragment(pkt)
		if err != nil {
			return err
		}
		if !complete {
			return nil // Wait for more fragments
		}
		pkt.Payload = data
		pkt.ClearFlag(FlagFragmented)
	}

	// Route to appropriate handler
	switch pkt.Type {
	case PacketTypeData:
		return s.handleData(pkt)
	case PacketTypeCommand:
		return s.handleCommand(pkt)
	case PacketTypePing:
		return s.handlePing(pkt)
	case PacketTypePong:
		return s.handlePong(pkt)
	case PacketTypeConnect:
		return s.handleConnect(pkt)
	case PacketTypeClose:
		return s.handleClose(pkt)
	default:
		return fmt.Errorf("unknown packet type: %d", pkt.Type)
	}
}

// handleData routes data packet to channel
func (s *Session) handleData(pkt *Packet) error {
	channel := s.channels.GetOrCreateChannel(pkt.ChannelID)
	if channel.IsClosed() {
		return errors.New("channel closed")
	}

	select {
	case channel.recvQueue <- pkt:
		return nil
	default:
		return errors.New("channel receive queue full")
	}
}

// handleCommand handles command packets
func (s *Session) handleCommand(pkt *Packet) error {
	// Route to command channel
	return s.handleData(pkt)
}

// handlePing responds to ping with pong
func (s *Session) handlePing(pkt *Packet) error {
	pong := NewPacket(PacketTypePong, 0)
	pong.SessionID = s.id
	pong.Timestamp = uint64(time.Now().UnixNano())
	return s.sendPacket(pong)
}

// handlePong handles pong response
func (s *Session) handlePong(pkt *Packet) error {
	// Update latency statistics
	return nil
}

// handleConnect handles connection establishment
func (s *Session) handleConnect(pkt *Packet) error {
	s.remoteVersion = pkt.Version
	return nil
}

// handleClose handles connection closure
func (s *Session) handleClose(pkt *Packet) error {
	go s.Close()
	return nil
}

// sendConnect sends a connect packet
func (s *Session) sendConnect() error {
	pkt := NewPacket(PacketTypeConnect, 0)
	pkt.SessionID = s.id
	pkt.Timestamp = uint64(time.Now().UnixNano())
	return s.sendPacket(pkt)
}

// sendClose sends a close packet
func (s *Session) sendClose() error {
	pkt := NewPacket(PacketTypeClose, 0)
	pkt.SessionID = s.id
	pkt.Timestamp = uint64(time.Now().UnixNano())
	return s.sendPacket(pkt)
}

// sendPacket sends a packet
func (s *Session) sendPacket(pkt *Packet) error {
	// seqMu, not s.mu: Start holds s.mu while calling sendConnect, and
	// Channel.Send reaches here from application goroutines.
	s.seqMu.Lock()
	pkt.SequenceID = s.sequenceID
	s.sequenceID++
	s.seqMu.Unlock()

	pkt.SessionID = s.id
	pkt.Timestamp = uint64(time.Now().UnixNano())

	// Compress if beneficial
	if len(pkt.Payload) > 128 {
		_ = s.compressor.CompressPacket(pkt)
	}

	// Encrypt if enabled
	if s.crypto != nil {
		if err := s.crypto.EncryptPacket(pkt); err != nil {
			return err
		}
	}

	// Send packet
	if err := s.transport.Send(pkt); err != nil {
		s.statsMu.Lock()
		s.stats.ErrorCount++
		s.statsMu.Unlock()
		return err
	}

	s.statsMu.Lock()
	s.stats.PacketsSent++
	s.stats.BytesSent += uint64(len(pkt.Payload))
	s.stats.LastActivity = time.Now()
	s.statsMu.Unlock()

	return nil
}

// maintenanceLoop performs periodic maintenance
func (s *Session) maintenanceLoop() {
	defer s.wg.Done()

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			// Prune inactive channels
			s.channels.PruneInactive(5 * time.Minute)

			// Prune old fragments
			s.defragmenter.PruneOld(60 * time.Second.Nanoseconds())

			// Send keepalive ping
			s.statsMu.Lock()
			idle := time.Since(s.stats.LastActivity)
			s.statsMu.Unlock()
			if idle > 30*time.Second {
				ping := NewPacket(PacketTypePing, 0)
				_ = s.sendPacket(ping)
			}
		}
	}
}

// Stats returns session statistics
func (s *Session) Stats() SessionStats {
	s.statsMu.Lock()
	defer s.statsMu.Unlock()
	return s.stats
}

// ID returns the session ID
func (s *Session) ID() uint64 {
	return s.id
}

// State returns the current session state
func (s *Session) State() SessionState {
	return s.state.Load().(SessionState)
}

// generateSessionID generates a random session ID
func generateSessionID() (uint64, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint64(b), nil
}
