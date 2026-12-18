package aevip

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

const (
	// ChannelCommand is the control channel (Channel 0)
	ChannelCommand uint32 = 0
)

// Channel represents a multiplexed data stream
type Channel struct {
	id         uint32
	sendQueue  chan *Packet
	recvQueue  chan *Packet
	deliver    func(*Packet) error
	closed     bool
	mu         sync.RWMutex
	ctx        context.Context
	cancel     context.CancelFunc
	// lastActive is a Unix-nanosecond timestamp stored atomically: Send runs
	// under a shared read lock and is called concurrently by several goroutines,
	// so a plain time.Time field would race on every send.
	lastActive atomic.Int64
}

// NewChannel creates a new channel
func NewChannel(id uint32) *Channel {
	ctx, cancel := context.WithCancel(context.Background())
	ch := &Channel{
		id:        id,
		sendQueue: make(chan *Packet, 100),
		recvQueue: make(chan *Packet, 100),
		ctx:       ctx,
		cancel:    cancel,
	}
	ch.lastActive.Store(time.Now().UnixNano())
	return ch
}

// ID returns the channel ID
func (c *Channel) ID() uint32 {
	return c.id
}

// Send queues a packet for sending
func (c *Channel) Send(data []byte) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.closed {
		return errors.New("channel closed")
	}

	pkt := NewPacket(PacketTypeData, c.id)
	pkt.Payload = data
	c.lastActive.Store(time.Now().UnixNano())

	// When wired to a session, hand the packet straight to the transport path.
	if c.deliver != nil {
		return c.deliver(pkt)
	}

	select {
	case c.sendQueue <- pkt:
		return nil
	case <-c.ctx.Done():
		return errors.New("channel closed")
	default:
		return errors.New("send queue full")
	}
}

// Receive gets the next received packet
func (c *Channel) Receive(timeout time.Duration) ([]byte, error) {
	c.mu.RLock()
	if c.closed {
		c.mu.RUnlock()
		return nil, errors.New("channel closed")
	}
	c.mu.RUnlock()

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case pkt := <-c.recvQueue:
		c.lastActive.Store(time.Now().UnixNano())
		return pkt.Payload, nil
	case <-timer.C:
		return nil, errors.New("receive timeout")
	case <-c.ctx.Done():
		return nil, errors.New("channel closed")
	}
}

// Close closes the channel
func (c *Channel) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return
	}

	c.closed = true
	c.cancel()
	close(c.sendQueue)
	close(c.recvQueue)
}

// IsClosed returns true if channel is closed
func (c *Channel) IsClosed() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.closed
}

// LastActive returns the last activity time
func (c *Channel) LastActive() time.Time {
	return time.Unix(0, c.lastActive.Load())
}

// ChannelManager manages multiple channels for a session
type ChannelManager struct {
	channels map[uint32]*Channel
	deliver  func(*Packet) error
	mu       sync.RWMutex
	nextID   uint32
}

// NewChannelManager creates a new channel manager
func NewChannelManager() *ChannelManager {
	cm := &ChannelManager{
		channels: make(map[uint32]*Channel),
		nextID:   1, // Channel 0 is reserved for commands
	}

	// Create command channel
	cm.channels[ChannelCommand] = NewChannel(ChannelCommand)

	return cm
}

// SetDeliver wires every channel to a session's packet send path. Channels
// created before or after this call inherit the same function.
func (cm *ChannelManager) SetDeliver(fn func(*Packet) error) {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	cm.deliver = fn
	for _, ch := range cm.channels {
		ch.deliver = fn
	}
}

// CreateChannel creates a new channel with auto-assigned ID
func (cm *ChannelManager) CreateChannel() *Channel {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	id := cm.nextID
	cm.nextID++

	ch := NewChannel(id)
	ch.deliver = cm.deliver
	cm.channels[id] = ch

	return ch
}

// GetChannel retrieves a channel by ID
func (cm *ChannelManager) GetChannel(id uint32) (*Channel, bool) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	ch, ok := cm.channels[id]
	return ch, ok
}

// GetOrCreateChannel gets an existing channel or creates a new one
func (cm *ChannelManager) GetOrCreateChannel(id uint32) *Channel {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if ch, ok := cm.channels[id]; ok {
		return ch
	}

	ch := NewChannel(id)
	ch.deliver = cm.deliver
	cm.channels[id] = ch

	// Update nextID if necessary
	if id >= cm.nextID {
		cm.nextID = id + 1
	}

	return ch
}

// CloseChannel closes and removes a channel
func (cm *ChannelManager) CloseChannel(id uint32) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if ch, ok := cm.channels[id]; ok {
		ch.Close()
		delete(cm.channels, id)
	}
}

// CloseAll closes all channels
func (cm *ChannelManager) CloseAll() {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	for id, ch := range cm.channels {
		ch.Close()
		delete(cm.channels, id)
	}
}

// GetAllChannels returns all active channels
func (cm *ChannelManager) GetAllChannels() []*Channel {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	channels := make([]*Channel, 0, len(cm.channels))
	for _, ch := range cm.channels {
		channels = append(channels, ch)
	}

	return channels
}

// PruneInactive closes channels that have been inactive for the specified duration
func (cm *ChannelManager) PruneInactive(maxIdle time.Duration) int {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	now := time.Now()
	count := 0

	for id, ch := range cm.channels {
		if id == ChannelCommand {
			continue // Never prune command channel
		}

		if now.Sub(ch.LastActive()) > maxIdle {
			ch.Close()
			delete(cm.channels, id)
			count++
		}
	}

	return count
}

// CommandChannel returns the command channel
func (cm *ChannelManager) CommandChannel() *Channel {
	ch, _ := cm.GetChannel(ChannelCommand)
	return ch
}
