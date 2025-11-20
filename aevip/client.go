package aevip

import (
	"fmt"
	"net"
	"time"
)

// Client is an AevIP client that connects to a server
type Client struct {
	session *Session
}

// ClientConfig configures a client connection
type ClientConfig struct {
	ServerAddr       string
	PreferUDP        bool
	UDPTimeout       time.Duration
	MasterKey        []byte
	EnableEncryption bool
	CompressionLevel int
	MaxFragmentSize  int
}

// NewClient creates a new AevIP client
func NewClient(config ClientConfig) (*Client, error) {
	var transport Transport
	var err error

	if config.PreferUDP {
		// Try UDP with TCP fallback
		remoteAddr, err := net.ResolveUDPAddr("udp", config.ServerAddr)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve server address: %w", err)
		}

		udpTimeout := config.UDPTimeout
		if udpTimeout == 0 {
			udpTimeout = 5 * time.Second
		}

		transport, err = NewAdaptiveTransport("", remoteAddr, udpTimeout)
		if err != nil {
			return nil, fmt.Errorf("failed to create transport: %w", err)
		}
	} else {
		// Use TCP directly
		conn, err := net.Dial("tcp", config.ServerAddr)
		if err != nil {
			return nil, fmt.Errorf("failed to connect: %w", err)
		}

		transport = NewTCPTransport(conn)
	}

	// Create session
	sessionConfig := SessionConfig{
		Transport:        transport,
		MasterKey:        config.MasterKey,
		EnableEncryption: config.EnableEncryption,
		CompressionLevel: config.CompressionLevel,
		MaxFragmentSize:  config.MaxFragmentSize,
	}

	session, err := NewSession(sessionConfig)
	if err != nil {
		transport.Close()
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	client := &Client{
		session: session,
	}

	return client, nil
}

// Connect connects to the server
func (c *Client) Connect() error {
	return c.session.Start()
}

// Close closes the connection
func (c *Client) Close() error {
	return c.session.Close()
}

// Send sends data on a channel
func (c *Client) Send(channelID uint32, data []byte) error {
	return c.session.Send(channelID, data)
}

// Receive receives data from a channel
func (c *Client) Receive(channelID uint32, timeout time.Duration) ([]byte, error) {
	return c.session.Receive(channelID, timeout)
}

// CreateChannel creates a new channel
func (c *Client) CreateChannel() (*Channel, error) {
	return c.session.CreateChannel()
}

// GetChannel gets a channel by ID
func (c *Client) GetChannel(id uint32) (*Channel, bool) {
	return c.session.GetChannel(id)
}

// Session returns the underlying session
func (c *Client) Session() *Session {
	return c.session
}

// Stats returns session statistics
func (c *Client) Stats() SessionStats {
	return c.session.Stats()
}
