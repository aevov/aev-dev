// Package p2p wires the aevip transport into the AevQoin node: peer
// discovery, transaction and block gossip, and relay. Messages travel on
// aevip channel 1 with dual-layer encryption and gzip compression from the
// transport layer; messages larger than one packet payload are chunked here
// because aevip's own fragmenter is not wired into its send path.
package p2p

import (
	"encoding/binary"
	"errors"
	"sync"
	"time"
)

const (
	// GossipChannelID is the aevip channel all gossip messages use.
	GossipChannelID uint32 = 1

	// chunkHeaderSize is msgID (uint32) + total (uint16) + index (uint16).
	chunkHeaderSize = 10
	// chunkDataSize bounds each chunk body. A packet payload holds 480
	// bytes and dual-layer encryption adds 56, so header + data must stay
	// under 424.
	chunkDataSize = 400
)

// chunkMessage splits data into framed chunks for sending. Each chunk is
// self-contained: [msgID][total][index][body].
func chunkMessage(msgID uint32, data []byte) ([][]byte, error) {
	total := (len(data) + chunkDataSize - 1) / chunkDataSize
	if total == 0 {
		total = 1
	}
	if total > 65535 {
		return nil, errors.New("message too large: exceeds 65535 chunks")
	}

	chunks := make([][]byte, 0, total)
	for i := 0; i < total; i++ {
		start := i * chunkDataSize
		end := start + chunkDataSize
		if end > len(data) {
			end = len(data)
		}
		buf := make([]byte, chunkHeaderSize+end-start)
		binary.BigEndian.PutUint32(buf[0:4], msgID)
		binary.BigEndian.PutUint16(buf[4:6], uint16(total))
		binary.BigEndian.PutUint16(buf[6:8], uint16(i))
		copy(buf[chunkHeaderSize:], data[start:end])
		chunks = append(chunks, buf)
	}
	return chunks, nil
}

// parseChunk splits a received chunk into its header fields and body.
func parseChunk(raw []byte) (msgID uint32, index, total uint16, body []byte, err error) {
	if len(raw) < chunkHeaderSize {
		return 0, 0, 0, nil, errors.New("chunk too short")
	}
	msgID = binary.BigEndian.Uint32(raw[0:4])
	total = binary.BigEndian.Uint16(raw[4:6])
	index = binary.BigEndian.Uint16(raw[6:8])
	if total == 0 {
		return 0, 0, 0, nil, errors.New("chunk total is zero")
	}
	if index >= total {
		return 0, 0, 0, nil, errors.New("chunk index beyond total")
	}
	return msgID, index, total, raw[chunkHeaderSize:], nil
}

type partialMsg struct {
	total   uint16
	parts   map[uint16][]byte
	created time.Time
}

// Reassembler reassembles chunked messages. Partial sets are keyed by the
// sender's aevip session ID and the message ID, so two peers using the same
// message-ID counter cannot interleave into one partial.
type Reassembler struct {
	mu      sync.Mutex
	partial map[string]*partialMsg
}

func NewReassembler() *Reassembler {
	return &Reassembler{partial: make(map[string]*partialMsg)}
}

// Add feeds one received chunk. It returns the complete message bytes when
// the final chunk arrives, and nil while the message is still partial.
func (r *Reassembler) Add(senderID uint64, raw []byte) ([]byte, error) {
	msgID, index, total, body, err := parseChunk(raw)
	if err != nil {
		return nil, err
	}

	key := senderKey(senderID, msgID)

	r.mu.Lock()
	defer r.mu.Unlock()

	pm, ok := r.partial[key]
	if !ok {
		pm = &partialMsg{total: total, parts: make(map[uint16][]byte, total), created: time.Now()}
		r.partial[key] = pm
	}
	if pm.total != total {
		delete(r.partial, key)
		return nil, errors.New("chunk total contradicts earlier chunks")
	}
	pm.parts[index] = body

	if len(pm.parts) < int(pm.total) {
		return nil, nil
	}

	size := 0
	for i := uint16(0); i < pm.total; i++ {
		size += len(pm.parts[i])
	}
	out := make([]byte, 0, size)
	for i := uint16(0); i < pm.total; i++ {
		out = append(out, pm.parts[i]...)
	}
	delete(r.partial, key)
	return out, nil
}

// PruneOld drops partial messages older than maxAge so an interrupted
// transfer cannot hold memory.
func (r *Reassembler) PruneOld(maxAge time.Duration) int {
	r.mu.Lock()
	defer r.mu.Unlock()

	deadline := time.Now().Add(-maxAge)
	removed := 0
	for key, pm := range r.partial {
		if pm.created.Before(deadline) {
			delete(r.partial, key)
			removed++
		}
	}
	return removed
}

func senderKey(senderID uint64, msgID uint32) string {
	var buf [12]byte
	binary.BigEndian.PutUint64(buf[0:8], senderID)
	binary.BigEndian.PutUint32(buf[8:12], msgID)
	return string(buf[:])
}
