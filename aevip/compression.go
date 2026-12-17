package aevip

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"sync"
	"time"
)

// Compressor handles packet compression
type Compressor struct {
	level int
	pool  sync.Pool
}

// NewCompressor creates a new compressor with the specified level
func NewCompressor(level int) *Compressor {
	return &Compressor{
		level: level,
		pool: sync.Pool{
			New: func() interface{} {
				w, _ := gzip.NewWriterLevel(nil, level)
				return w
			},
		},
	}
}

// Compress compresses data using gzip
func (c *Compressor) Compress(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return data, nil
	}

	var buf bytes.Buffer
	w := c.pool.Get().(*gzip.Writer)
	defer c.pool.Put(w)

	w.Reset(&buf)

	if _, err := w.Write(data); err != nil {
		return nil, err
	}

	if err := w.Close(); err != nil {
		return nil, err
	}

	// Only return compressed data if it's actually smaller
	compressed := buf.Bytes()
	if len(compressed) < len(data) {
		return compressed, nil
	}

	return data, nil
}

// Decompress decompresses gzip data
func (c *Compressor) Decompress(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return data, nil
	}

	r, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer r.Close()

	return io.ReadAll(r)
}

// CompressPacket compresses a packet's payload if beneficial
func (c *Compressor) CompressPacket(pkt *Packet) error {
	if len(pkt.Payload) == 0 {
		return nil
	}

	compressed, err := c.Compress(pkt.Payload)
	if err != nil {
		return err
	}

	// Only use compression if it reduced size
	if len(compressed) < len(pkt.Payload) {
		pkt.Payload = compressed
		pkt.SetFlag(FlagCompressed)
	}

	return nil
}

// DecompressPacket decompresses a packet's payload
func (c *Compressor) DecompressPacket(pkt *Packet) error {
	if !pkt.HasFlag(FlagCompressed) {
		return nil
	}

	if len(pkt.Payload) == 0 {
		return nil
	}

	decompressed, err := c.Decompress(pkt.Payload)
	if err != nil {
		return err
	}

	pkt.Payload = decompressed
	pkt.ClearFlag(FlagCompressed)
	return nil
}

// Fragment handles packet fragmentation for large payloads
type Fragment struct {
	FragmentID   uint32
	TotalFragments uint16
	FragmentIndex uint16
	Data         []byte
}

// Fragmenter handles packet fragmentation
type Fragmenter struct {
	maxSize int
}

// NewFragmenter creates a new fragmenter
func NewFragmenter(maxSize int) *Fragmenter {
	if maxSize <= 0 || maxSize > MaxPayloadSize-16 {
		maxSize = MaxPayloadSize - 16 // Reserve space for fragment header
	}

	return &Fragmenter{
		maxSize: maxSize,
	}
}

// Fragment splits data into multiple fragments
func (f *Fragmenter) Fragment(data []byte, channelID uint32) ([]*Packet, error) {
	if len(data) == 0 {
		return nil, errors.New("cannot fragment empty data")
	}

	// Generate unique fragment ID
	fragmentID, err := generateFragmentID()
	if err != nil {
		return nil, err
	}

	// Calculate number of fragments needed
	totalFragments := int(math.Ceil(float64(len(data)) / float64(f.maxSize)))
	if totalFragments > 65535 {
		return nil, errors.New("data too large to fragment")
	}

	packets := make([]*Packet, totalFragments)

	for i := 0; i < totalFragments; i++ {
		start := i * f.maxSize
		end := start + f.maxSize
		if end > len(data) {
			end = len(data)
		}

		pkt := NewPacket(PacketTypeData, channelID)
		pkt.SetFlag(FlagFragmented)

		if i == totalFragments-1 {
			pkt.SetFlag(FlagLastFragment)
		}

		// Build fragment payload: [FragmentID(4)][Total(2)][Index(2)][Data]
		payload := make([]byte, 8+len(data[start:end]))
		binary.BigEndian.PutUint32(payload[0:4], fragmentID)
		binary.BigEndian.PutUint16(payload[4:6], uint16(totalFragments))
		binary.BigEndian.PutUint16(payload[6:8], uint16(i))
		copy(payload[8:], data[start:end])

		pkt.Payload = payload
		packets[i] = pkt
	}

	return packets, nil
}

// Defragmenter reassembles fragmented packets
type Defragmenter struct {
	fragments map[uint32]*fragmentSet
	mu        sync.Mutex
}

type fragmentSet struct {
	total     uint16
	received  map[uint16][]byte
	timestamp int64
}

// NewDefragmenter creates a new defragmenter
func NewDefragmenter() *Defragmenter {
	return &Defragmenter{
		fragments: make(map[uint32]*fragmentSet),
	}
}

// AddFragment adds a fragment and returns complete data if all fragments received
func (d *Defragmenter) AddFragment(pkt *Packet) ([]byte, bool, error) {
	if !pkt.HasFlag(FlagFragmented) {
		return nil, false, errors.New("packet is not fragmented")
	}

	if len(pkt.Payload) < 8 {
		return nil, false, errors.New("fragment payload too short")
	}

	// Parse fragment header
	fragmentID := binary.BigEndian.Uint32(pkt.Payload[0:4])
	totalFragments := binary.BigEndian.Uint16(pkt.Payload[4:6])
	fragmentIndex := binary.BigEndian.Uint16(pkt.Payload[6:8])
	fragmentData := pkt.Payload[8:]

	d.mu.Lock()
	defer d.mu.Unlock()

	// Get or create fragment set
	fs, ok := d.fragments[fragmentID]
	if !ok {
		fs = &fragmentSet{
			total:     totalFragments,
			received:  make(map[uint16][]byte),
			timestamp: int64(pkt.Timestamp),
		}
		d.fragments[fragmentID] = fs
	}

	// Add fragment
	fs.received[fragmentIndex] = fragmentData

	// Check if all fragments received
	if len(fs.received) == int(fs.total) {
		// Reassemble data
		var buf bytes.Buffer
		for i := uint16(0); i < fs.total; i++ {
			data, ok := fs.received[i]
			if !ok {
				return nil, false, errors.New("missing fragment")
			}
			buf.Write(data)
		}

		// Clean up
		delete(d.fragments, fragmentID)

		return buf.Bytes(), true, nil
	}

	return nil, false, nil
}

// PruneOld removes fragment sets older than the specified age (in nanoseconds)
func (d *Defragmenter) PruneOld(maxAge int64) int {
	d.mu.Lock()
	defer d.mu.Unlock()

	now := time.Now().UnixNano()
	count := 0

	for id, fs := range d.fragments {
		if now-fs.timestamp > maxAge {
			delete(d.fragments, id)
			count++
		}
	}

	return count
}

// generateFragmentID creates a random fragment ID
func generateFragmentID() (uint32, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint32(b), nil
}
