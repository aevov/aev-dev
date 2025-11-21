package network

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/pocketbase/pocketbase"
)

// Coordinator coordinates P2P network operations
type Coordinator struct {
	app      *pocketbase.PocketBase
	registry *Registry
	dht      *DHT
	peers    map[string]*Peer
	mu       sync.RWMutex
}

// NewCoordinator creates a new network coordinator
func NewCoordinator(app *pocketbase.PocketBase) *Coordinator {
	return &Coordinator{
		app:      app,
		registry: NewRegistry(app),
		dht:      NewDHT(),
		peers:    make(map[string]*Peer),
	}
}

// GetRegistry returns the node registry
func (c *Coordinator) GetRegistry() *Registry {
	return c.registry
}

// ConnectPeer establishes connection to a peer
func (c *Coordinator) ConnectPeer(ctx context.Context, nodeID, endpoint string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Check if already connected
	if _, exists := c.peers[nodeID]; exists {
		return fmt.Errorf("already connected to peer %s", nodeID)
	}

	// Create peer
	peer := &Peer{
		NodeID:      nodeID,
		Endpoint:    endpoint,
		Connected:   true,
		Latency:     0,
		LastContact: time.Now(),
	}

	// TODO: Establish actual connection (WebSocket, gRPC, etc.)

	c.peers[nodeID] = peer

	return nil
}

// DisconnectPeer disconnects from a peer
func (c *Coordinator) DisconnectPeer(nodeID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	peer, exists := c.peers[nodeID]
	if !exists {
		return fmt.Errorf("not connected to peer %s", nodeID)
	}

	peer.Connected = false
	delete(c.peers, nodeID)

	return nil
}

// BroadcastMessage broadcasts a message to all connected peers
func (c *Coordinator) BroadcastMessage(ctx context.Context, message interface{}) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for _, peer := range c.peers {
		if peer.Connected {
			// TODO: Send message to peer
			peer.MessagesSent++
			peer.LastContact = time.Now()
		}
	}

	return nil
}

// SendMessage sends a message to a specific peer
func (c *Coordinator) SendMessage(ctx context.Context, nodeID string, message interface{}) error {
	c.mu.RLock()
	peer, exists := c.peers[nodeID]
	c.mu.RUnlock()

	if !exists {
		return fmt.Errorf("not connected to peer %s", nodeID)
	}

	if !peer.Connected {
		return fmt.Errorf("peer %s is not connected", nodeID)
	}

	// TODO: Send message to peer
	peer.MessagesSent++
	peer.LastContact = time.Now()

	return nil
}

// DiscoverPeers discovers new peers in the network
func (c *Coordinator) DiscoverPeers(ctx context.Context, limit int) ([]*Node, error) {
	// Get healthy nodes from registry
	nodes, err := c.registry.GetHealthyNodes(ctx)
	if err != nil {
		return nil, err
	}

	// Limit results
	if limit > 0 && len(nodes) > limit {
		nodes = nodes[:limit]
	}

	return nodes, nil
}

// GetPeers returns all connected peers
func (c *Coordinator) GetPeers() []*Peer {
	c.mu.RLock()
	defer c.mu.RUnlock()

	peers := make([]*Peer, 0, len(c.peers))
	for _, peer := range c.peers {
		peerCopy := *peer
		peers = append(peers, &peerCopy)
	}

	return peers
}

// MeasureLatency measures latency to a peer
func (c *Coordinator) MeasureLatency(ctx context.Context, nodeID string) (time.Duration, error) {
	c.mu.RLock()
	peer, exists := c.peers[nodeID]
	c.mu.RUnlock()

	if !exists {
		return 0, fmt.Errorf("not connected to peer %s", nodeID)
	}

	// TODO: Implement actual latency measurement (ping/pong)
	latency := 50 * time.Millisecond
	peer.Latency = latency.Milliseconds()

	return latency, nil
}

// FindNode finds a node by ID using DHT
func (c *Coordinator) FindNode(ctx context.Context, nodeID string) (*Node, error) {
	// First check DHT
	result := c.dht.Lookup(nodeID)
	if result.Found {
		// Get full node info from registry
		return c.registry.GetNode(ctx, nodeID)
	}

	// Fallback to registry
	return c.registry.GetNode(ctx, nodeID)
}

// StoreInDHT stores a key-value pair in the DHT
func (c *Coordinator) StoreInDHT(ctx context.Context, key, value string, ttl int) error {
	query := &DHTQuery{
		Key:   key,
		Type:  "store",
		Value: value,
		TTL:   ttl,
	}

	_, err := c.dht.Query(query, "local-node")
	return err
}

// LookupInDHT looks up a value in the DHT
func (c *Coordinator) LookupInDHT(ctx context.Context, key string) (*DHTResponse, error) {
	return c.dht.Lookup(key), nil
}
