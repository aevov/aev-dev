package aevip

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	// PacketSize is the fixed size of all AevIP packets (512 bytes)
	PacketSize = 512

	// Header sizes
	HeaderSize     = 32
	MaxPayloadSize = PacketSize - HeaderSize

	// Packet types
	PacketTypeData    = 0x01
	PacketTypeCommand = 0x02
	PacketTypeAck     = 0x03
	PacketTypePing    = 0x04
	PacketTypePong    = 0x05
	PacketTypeConnect = 0x06
	PacketTypeClose   = 0x07
)

// Packet represents an AevIP packet with a fixed size of 512 bytes
type Packet struct {
	// Header fields (32 bytes)
	Version   uint8  // Protocol version (1 byte)
	Type      uint8  // Packet type (1 byte)
	Flags     uint16 // Packet flags (2 bytes)
	ChannelID uint32 // Channel ID (4 bytes)
	SequenceID uint32 // Sequence number (4 bytes)
	SessionID uint64 // Session identifier (8 bytes)
	Timestamp uint64 // Timestamp (8 bytes)
	Length    uint16 // Payload length (2 bytes)
	Checksum  uint16 // Header checksum (2 bytes)

	// Payload (480 bytes max)
	Payload []byte
}

// Packet flags
const (
	FlagEncrypted   = 1 << 0 // Packet is encrypted
	FlagCompressed  = 1 << 1 // Packet is compressed
	FlagFragmented  = 1 << 2 // Packet is fragmented
	FlagLastFragment = 1 << 3 // Last fragment in sequence
	FlagPriority    = 1 << 4 // High priority packet
)

// NewPacket creates a new packet with the specified type and channel
func NewPacket(packetType uint8, channelID uint32) *Packet {
	return &Packet{
		Version:   1,
		Type:      packetType,
		ChannelID: channelID,
		Payload:   make([]byte, 0, MaxPayloadSize),
	}
}

// Serialize converts the packet to a 512-byte buffer
func (p *Packet) Serialize() ([]byte, error) {
	buf := make([]byte, PacketSize)

	// Write header
	buf[0] = p.Version
	buf[1] = p.Type
	binary.BigEndian.PutUint16(buf[2:4], p.Flags)
	binary.BigEndian.PutUint32(buf[4:8], p.ChannelID)
	binary.BigEndian.PutUint32(buf[8:12], p.SequenceID)
	binary.BigEndian.PutUint64(buf[12:20], p.SessionID)
	binary.BigEndian.PutUint64(buf[20:28], p.Timestamp)
	binary.BigEndian.PutUint16(buf[28:30], uint16(len(p.Payload)))

	// Calculate and write checksum
	p.Checksum = calculateChecksum(buf[:30])
	binary.BigEndian.PutUint16(buf[30:32], p.Checksum)

	// Write payload
	if len(p.Payload) > MaxPayloadSize {
		return nil, errors.New("payload exceeds maximum size")
	}
	copy(buf[HeaderSize:], p.Payload)

	return buf, nil
}

// Deserialize parses a 512-byte buffer into a packet
func (p *Packet) Deserialize(buf []byte) error {
	if len(buf) != PacketSize {
		return fmt.Errorf("invalid packet size: expected %d, got %d", PacketSize, len(buf))
	}

	// Read header
	p.Version = buf[0]
	p.Type = buf[1]
	p.Flags = binary.BigEndian.Uint16(buf[2:4])
	p.ChannelID = binary.BigEndian.Uint32(buf[4:8])
	p.SequenceID = binary.BigEndian.Uint32(buf[8:12])
	p.SessionID = binary.BigEndian.Uint64(buf[12:20])
	p.Timestamp = binary.BigEndian.Uint64(buf[20:28])
	p.Length = binary.BigEndian.Uint16(buf[28:30])
	p.Checksum = binary.BigEndian.Uint16(buf[30:32])

	// Verify checksum
	expectedChecksum := calculateChecksum(buf[:30])
	if p.Checksum != expectedChecksum {
		return errors.New("checksum mismatch")
	}

	// Read payload
	if p.Length > MaxPayloadSize {
		return errors.New("payload length exceeds maximum")
	}
	p.Payload = make([]byte, p.Length)
	copy(p.Payload, buf[HeaderSize:HeaderSize+p.Length])

	return nil
}

// SetFlag sets a flag bit
func (p *Packet) SetFlag(flag uint16) {
	p.Flags |= flag
}

// ClearFlag clears a flag bit
func (p *Packet) ClearFlag(flag uint16) {
	p.Flags &^= flag
}

// HasFlag checks if a flag is set
func (p *Packet) HasFlag(flag uint16) bool {
	return (p.Flags & flag) != 0
}

// calculateChecksum computes a simple checksum for the header
func calculateChecksum(data []byte) uint16 {
	var sum uint32
	for i := 0; i < len(data); i += 2 {
		if i+1 < len(data) {
			sum += uint32(binary.BigEndian.Uint16(data[i : i+2]))
		} else {
			sum += uint32(data[i]) << 8
		}
	}
	// Fold 32-bit sum to 16 bits
	for sum > 0xffff {
		sum = (sum & 0xffff) + (sum >> 16)
	}
	return ^uint16(sum)
}
