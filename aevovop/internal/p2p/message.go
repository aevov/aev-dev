package p2p

import "encoding/json"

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
