package p2p

import (
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/aevov/aevovop/internal/chain"
)

// MessageType names a gossip message kind.
type MessageType string

const (
	// MsgHello announces the sender's node ID and chain tip height.
	MsgHello MessageType = "hello"
	// MsgTx carries one signed transaction.
	MsgTx MessageType = "tx"
	// MsgBlock carries one block for append and relay.
	MsgBlock MessageType = "block"
	// MsgGetBlocks asks the peer for blocks starting at FromHeight.
	MsgGetBlocks MessageType = "getblocks"
	// MsgBlocks carries a run of blocks answering MsgGetBlocks.
	MsgBlocks MessageType = "blocks"
	// MsgVote carries one validator's decision on a named block hash.
	MsgVote MessageType = "vote"
	// MsgValidatorSet carries one machine's eligible validator set, so a peer can
	// compare it with its own before producing.
	MsgValidatorSet MessageType = "validatorset"
)

// Message is the gossip wire format. Block payloads are kept as raw JSON so
// the receiving node unmarshals them into chain.Block and lets
// Chain.Append recompute every hash — a block that does not match its own
// stated hashes is refused by the chain layer, not trusted here.
type Message struct {
	Type       MessageType       `json:"type"`
	NodeID     string            `json:"node_id,omitempty"`
	Height     uint64            `json:"height,omitempty"`
	FromHeight uint64            `json:"from_height,omitempty"`
	Tx         *Tx               `json:"tx,omitempty"`
	Block      json.RawMessage   `json:"block,omitempty"`
	Blocks     []json.RawMessage `json:"blocks,omitempty"`
	// BlockHash names the block a MsgVote decides on, as 64 hex characters.
	// A vote's signature binds this hash, so the receiver reads the hash from
	// the wire and verifies against the block it holds under that hash rather
	// than trusting a stated height.
	BlockHash string           `json:"block_hash,omitempty"`
	Vote      *chain.BlockVote `json:"vote,omitempty"`
	// Validators carries the sender's eligible validator ids on a
	// MsgValidatorSet report, in the order Registry.Eligible returns them. It has
	// no omitempty: a machine that reports an empty set is reporting, and dropping
	// the field would make an empty set indistinguishable from no report at all.
	// On every other message kind the field is null and carries nothing.
	Validators []string `json:"validators"`
}

// EncodeBlockHash renders a block hash for the wire.
func EncodeBlockHash(hash [32]byte) string { return hex.EncodeToString(hash[:]) }

// DecodeBlockHash parses the wire form of a block hash, refusing anything
// that is not exactly 32 bytes of hex.
func DecodeBlockHash(s string) ([32]byte, error) {
	var hash [32]byte
	raw, err := hex.DecodeString(s)
	if err != nil {
		return hash, fmt.Errorf("block hash %q is not hex: %w", s, err)
	}
	if len(raw) != len(hash) {
		return hash, fmt.Errorf("block hash %q is %d bytes, want %d", s, len(raw), len(hash))
	}
	copy(hash[:], raw)
	return hash, nil
}

// Marshal renders a message for the wire.
func (m Message) Marshal() ([]byte, error) {
	return json.Marshal(m)
}

// UnmarshalMessage parses wire bytes into a Message.
func UnmarshalMessage(data []byte) (Message, error) {
	var m Message
	err := json.Unmarshal(data, &m)
	return m, err
}
