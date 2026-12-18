package p2p

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	aevip "github.com/Jesse-wakandaisland/aev-dev/aevip"

	"github.com/aevov/aevovop/internal/chain"
)

const (
	// maxSyncBlocks bounds the blocks answered in one MsgBlocks message.
	maxSyncBlocks = 50
	// receivePoll is how long a serve loop waits on one Receive call
	// before re-checking session state and the node context.
	receivePoll = 250 * time.Millisecond
	// sessionPoll is how often the inbound-session poller scans the
	// aevip server for newly accepted sessions. aevip exposes no
	// new-session callback, so the poller is the discovery hook.
	sessionPoll = 100 * time.Millisecond
)

// Config configures a gossip node.
type Config struct {
	// NodeID identifies this node in hello messages.
	NodeID string
	// ListenTCP is the aevip TCP listen address, e.g. "127.0.0.1:7001".
	ListenTCP string
	// ListenUDP is the aevip UDP listen address. Empty defaults to
	// "127.0.0.1:0" (an ephemeral port); gossip runs over TCP.
	ListenUDP string
	// Peers are aevip TCP addresses to dial on Start.
	Peers []string
	// MasterKey is the shared aevip encryption key, at least 32 bytes.
	// Every node in the gossip set must hold the same key.
	MasterKey []byte
	// GenesisTime seeds the local chain. Zero means time.Now.
	GenesisTime time.Time
	// ProducerAddress is the 20-byte AEV address blocks are produced with.
	ProducerAddress string
}

// Node is one AevQoin gossip participant: a local chain, a mempool, an
// aevip server for inbound peers, and aevip clients for dialed peers.
type Node struct {
	cfg Config
	ch  *chain.Chain
	// chainMu guards ch: serve loops append from their own goroutines
	// while ProduceBlock and accessors read from the caller's.
	chainMu sync.Mutex

	server  *aevip.Server
	clients map[string]*aevip.Client
	served  map[uint64]*aevip.Session
	peersMu sync.RWMutex

	mempool *Mempool
	reasm   *Reassembler

	// ledgerMu guards ledgerTxQueue: the wallet ledger pushes confirmed
	// transactions from handler goroutines while ProduceBlock drains the
	// queue from the producer's.
	ledgerMu      sync.Mutex
	ledgerTxQueue []ledgerTxEntry

	nextMsgID atomic.Uint32

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	relayed  atomic.Uint64
	rejected atomic.Uint64
}

// NewNode validates the configuration and builds the local chain. It does
// not listen or dial; Start does.
func NewNode(cfg Config) (*Node, error) {
	if len(cfg.MasterKey) < 32 {
		return nil, errors.New("master key must be at least 32 bytes")
	}
	if cfg.ListenTCP == "" {
		return nil, errors.New("listen TCP address required")
	}
	if err := chain.ValidateProducerAddress(cfg.ProducerAddress); err != nil {
		return nil, fmt.Errorf("producer address: %w", err)
	}
	if cfg.NodeID == "" {
		cfg.NodeID = "aevqoin-node"
	}
	if cfg.ListenUDP == "" {
		cfg.ListenUDP = "127.0.0.1:0"
	}
	if cfg.GenesisTime.IsZero() {
		cfg.GenesisTime = time.Now()
	}

	ch, err := chain.NewChain(cfg.GenesisTime)
	if err != nil {
		return nil, fmt.Errorf("building chain: %w", err)
	}

	return &Node{
		cfg:     cfg,
		ch:      ch,
		clients: make(map[string]*aevip.Client),
		served:  make(map[uint64]*aevip.Session),
		mempool: NewMempool(),
		reasm:   NewReassembler(),
	}, nil
}

// Start begins listening, dials every configured peer, and launches the
// inbound-session poller and per-session serve loops.
func (n *Node) Start() error {
	ctx, cancel := context.WithCancel(context.Background())
	n.ctx, n.cancel = ctx, cancel

	server, err := aevip.NewServer(aevip.ServerConfig{
		UDPAddr:          n.cfg.ListenUDP,
		TCPAddr:          n.cfg.ListenTCP,
		MasterKey:        n.cfg.MasterKey,
		EnableEncryption: true,
		CompressionLevel: 6,
		MaxFragmentSize:  400,
	})
	if err != nil {
		cancel()
		return fmt.Errorf("aevip server: %w", err)
	}
	if err := server.Start(); err != nil {
		cancel()
		return fmt.Errorf("aevip server start: %w", err)
	}
	n.server = server

	for _, addr := range n.cfg.Peers {
		if err := n.dialPeer(addr); err != nil {
			// A peer that is down does not stop the node; the inbound
			// poller still serves anyone who dials us.
			continue
		}
	}

	n.wg.Add(1)
	go n.pollInboundSessions()

	return nil
}

// dialPeer connects one outbound aevip client and serves its session.
func (n *Node) dialPeer(addr string) error {
	client, err := aevip.NewClient(aevip.ClientConfig{
		ServerAddr:       addr,
		PreferUDP:        false,
		UDPTimeout:       5 * time.Second,
		MasterKey:        n.cfg.MasterKey,
		EnableEncryption: true,
		CompressionLevel: 6,
		MaxFragmentSize:  400,
	})
	if err != nil {
		return fmt.Errorf("dial %s: %w", addr, err)
	}
	if err := client.Connect(); err != nil {
		client.Close()
		return fmt.Errorf("connect %s: %w", addr, err)
	}

	n.peersMu.Lock()
	n.clients[addr] = client
	n.peersMu.Unlock()

	sess := client.Session()
	n.peersMu.Lock()
	n.served[sess.ID()] = sess
	n.peersMu.Unlock()

	n.sendMessage(sess, n.helloMessage())

	n.wg.Add(1)
	go n.serveSession(sess)

	return nil
}

// Stop shuts the node down: listeners, sessions and serve loops.
func (n *Node) Stop() error {
	if n.cancel == nil {
		return nil
	}
	n.cancel()

	n.peersMu.Lock()
	for addr, client := range n.clients {
		client.Close()
		delete(n.clients, addr)
	}
	n.served = make(map[uint64]*aevip.Session)
	n.peersMu.Unlock()

	var serverErr error
	if n.server != nil {
		serverErr = n.server.Stop()
	}

	n.wg.Wait()
	return serverErr
}

// pollInboundSessions watches the aevip server for accepted sessions and
// attaches a serve loop to each new one. Sessions that leave the connected
// state are dropped from the served map.
func (n *Node) pollInboundSessions() {
	defer n.wg.Done()

	ticker := time.NewTicker(sessionPoll)
	defer ticker.Stop()

	for {
		select {
		case <-n.ctx.Done():
			return
		case <-ticker.C:
			n.reasm.PruneOld(60 * time.Second)
			if n.server == nil {
				continue
			}
			for _, sess := range n.server.GetAllSessions() {
				if sess.State() != aevip.StateConnected {
					continue
				}
				n.peersMu.Lock()
				_, known := n.served[sess.ID()]
				if !known {
					n.served[sess.ID()] = sess
					n.peersMu.Unlock()
					n.sendMessage(sess, n.helloMessage())
					n.wg.Add(1)
					go n.serveSession(sess)
					continue
				}
				n.peersMu.Unlock()
			}
		}
	}
}

// serveSession reads gossip channel messages from one session until the
// session leaves the connected state or the node stops.
func (n *Node) serveSession(sess *aevip.Session) {
	defer n.wg.Done()

	for {
		select {
		case <-n.ctx.Done():
			return
		default:
		}

		if sess.State() != aevip.StateConnected {
			n.peersMu.Lock()
			delete(n.served, sess.ID())
			n.peersMu.Unlock()
			return
		}

		data, err := sess.Receive(GossipChannelID, receivePoll)
		if err != nil {
			continue
		}

		complete, err := n.reasm.Add(sess.ID(), data)
		if err != nil {
			n.rejected.Add(1)
			continue
		}
		if complete == nil {
			continue
		}

		msg, err := UnmarshalMessage(complete)
		if err != nil {
			n.rejected.Add(1)
			continue
		}
		n.handleMessage(msg, sess)
	}
}

func (n *Node) helloMessage() Message {
	n.chainMu.Lock()
	height := uint64(n.ch.Tip().Height)
	n.chainMu.Unlock()

	return Message{
		Type:   MsgHello,
		NodeID: n.cfg.NodeID,
		Height: height,
	}
}

// SubmitTx verifies a transaction, stores it in the mempool and relays it
// to every connected session.
func (n *Node) SubmitTx(tx Tx) error {
	if err := VerifyTx(tx); err != nil {
		n.rejected.Add(1)
		return err
	}
	if err := n.mempool.Add(tx); err != nil {
		return err
	}
	n.broadcast(Message{Type: MsgTx, Tx: &tx}, nil)
	return nil
}

// ledgerTxEntry is a wallet-ledger transaction queued for block inclusion.
// The ledger verified and confirmed the transaction before queueing it; the
// block commits to the transaction's hash, and mark records the height once
// a block carrying the hash joins the chain.
type ledgerTxEntry struct {
	hash [32]byte
	mark func(height int64)
}

// AddLedgerTx queues a confirmed wallet transaction's hash for inclusion in
// the next block this node produces. mark is called with the block height
// once a block carrying the hash is appended, on this node or a peer's; the
// queue keeps an entry until that happens, including across a failed append.
func (n *Node) AddLedgerTx(hash [32]byte, mark func(height int64)) {
	n.ledgerMu.Lock()
	n.ledgerTxQueue = append(n.ledgerTxQueue, ledgerTxEntry{hash: hash, mark: mark})
	n.ledgerMu.Unlock()
}

// PendingLedgerTxs reports how many confirmed transactions are queued for
// block inclusion. It is the only read of the queue from outside the node,
// so a restart's re-enqueue can be measured without draining it.
func (n *Node) PendingLedgerTxs() int {
	n.ledgerMu.Lock()
	defer n.ledgerMu.Unlock()
	return len(n.ledgerTxQueue)
}

// restoreLedger puts a drained queue back when a block build or append
// failed, so a confirmed transaction is never dropped from inclusion.
func (n *Node) restoreLedger(entries []ledgerTxEntry) {
	n.ledgerMu.Lock()
	n.ledgerTxQueue = append(entries, n.ledgerTxQueue...)
	n.ledgerMu.Unlock()
}

// ProduceBlock drains up to 100 mempool transactions and the ledger queue
// into a new block at the next height, appends it locally and relays it to
// peers. Ledger entries are marked with the new height on success.
func (n *Node) ProduceBlock(score float64, proofs []chain.ContributionProof) (*chain.Block, error) {
	txs := n.mempool.Take(100)
	hashes := make([][32]byte, 0, len(txs))
	for _, tx := range txs {
		hashes = append(hashes, TxHash(tx))
	}

	n.ledgerMu.Lock()
	ledger := n.ledgerTxQueue
	n.ledgerTxQueue = nil
	n.ledgerMu.Unlock()
	for _, entry := range ledger {
		hashes = append(hashes, entry.hash)
	}

	n.chainMu.Lock()
	tip := n.ch.Tip()
	block, err := chain.NewBlock(tip.Height+1, tip.Hash, time.Now(), hashes,
		n.cfg.ProducerAddress, score, proofs)
	if err != nil {
		n.chainMu.Unlock()
		n.restoreLedger(ledger)
		return nil, fmt.Errorf("building block: %w", err)
	}
	if err := n.ch.Append(block); err != nil {
		n.chainMu.Unlock()
		n.restoreLedger(ledger)
		return nil, fmt.Errorf("appending local block: %w", err)
	}
	newTip := n.ch.Tip()
	n.chainMu.Unlock()

	for _, entry := range ledger {
		entry.mark(newTip.Height)
	}

	raw, err := json.Marshal(newTip)
	if err != nil {
		return nil, fmt.Errorf("encoding block: %w", err)
	}
	n.broadcast(Message{Type: MsgBlock, Block: raw}, nil)
	return newTip, nil
}

// handleMessage routes one decoded gossip message. from is the session the
// message arrived on (nil for locally injected messages in tests); relay
// never sends a message back to the session it came from.
func (n *Node) handleMessage(msg Message, from *aevip.Session) {
	switch msg.Type {
	case MsgHello:
		n.chainMu.Lock()
		tip := uint64(n.ch.Tip().Height)
		n.chainMu.Unlock()
		if msg.Height > tip {
			n.sendMessage(from, Message{
				Type:       MsgGetBlocks,
				NodeID:     n.cfg.NodeID,
				FromHeight: tip + 1,
			})
		}

	case MsgTx:
		if msg.Tx == nil {
			n.rejected.Add(1)
			return
		}
		if err := VerifyTx(*msg.Tx); err != nil {
			n.rejected.Add(1)
			return
		}
		if err := n.mempool.Add(*msg.Tx); err != nil {
			return // duplicate
		}
		n.broadcast(Message{Type: MsgTx, Tx: msg.Tx}, from)

	case MsgBlock:
		n.appendRemoteBlock(msg.Block, from)

	case MsgGetBlocks:
		n.answerGetBlocks(msg.FromHeight, from)

	case MsgBlocks:
		for _, raw := range msg.Blocks {
			if !n.appendRemoteBlock(raw, from) {
				return
			}
		}

	default:
		n.rejected.Add(1)
	}
}

// appendRemoteBlock validates and appends one wire block, removing its
// transactions from the mempool on success. It reports whether the block
// joined the canonical chain.
func (n *Node) appendRemoteBlock(raw json.RawMessage, from *aevip.Session) bool {
	var block chain.Block
	if err := json.Unmarshal(raw, &block); err != nil {
		n.rejected.Add(1)
		return false
	}

	n.chainMu.Lock()
	err := n.ch.Append(&block)
	if err == nil {
		for _, h := range block.TxHashes {
			n.mempool.RemoveHash(h)
		}
	}
	n.chainMu.Unlock()

	if err != nil {
		n.rejected.Add(1)
		return false
	}

	// Ledger entries whose hashes this block carries are included: mark them
	// with the height and drop them from the queue.
	n.ledgerMu.Lock()
	var matched []ledgerTxEntry
	kept := make([]ledgerTxEntry, 0, len(n.ledgerTxQueue))
	for _, entry := range n.ledgerTxQueue {
		found := false
		for _, h := range block.TxHashes {
			if h == entry.hash {
				found = true
				break
			}
		}
		if found {
			matched = append(matched, entry)
		} else {
			kept = append(kept, entry)
		}
	}
	n.ledgerTxQueue = kept
	n.ledgerMu.Unlock()

	for _, entry := range matched {
		entry.mark(block.Height)
	}

	n.relayed.Add(1)
	n.broadcast(Message{Type: MsgBlock, Block: raw}, from)
	return true
}

// answerGetBlocks sends up to maxSyncBlocks blocks starting at fromHeight.
func (n *Node) answerGetBlocks(fromHeight uint64, to *aevip.Session) {
	n.chainMu.Lock()
	defer n.chainMu.Unlock()

	tip := n.ch.Tip().Height
	if fromHeight < 1 || uint64(tip) < fromHeight {
		return
	}
	end := fromHeight + maxSyncBlocks - 1
	if uint64(tip) < end {
		end = uint64(tip)
	}

	blocks := make([]json.RawMessage, 0, end-fromHeight+1)
	for h := fromHeight; h <= end; h++ {
		b, ok := n.ch.Get(int64(h))
		if !ok {
			break
		}
		raw, err := json.Marshal(b)
		if err != nil {
			return
		}
		blocks = append(blocks, raw)
	}
	if len(blocks) == 0 {
		return
	}
	n.sendMessage(to, Message{Type: MsgBlocks, NodeID: n.cfg.NodeID, Blocks: blocks})
}

// broadcast sends msg to every connected session except exclude. Outbound
// client sessions are registered in served, so one pass over served covers
// both directions and never sends a message twice to one peer.
func (n *Node) broadcast(msg Message, exclude *aevip.Session) {
	n.peersMu.RLock()
	sessions := make([]*aevip.Session, 0, len(n.served))
	for _, sess := range n.served {
		sessions = append(sessions, sess)
	}
	n.peersMu.RUnlock()

	for _, sess := range sessions {
		if exclude != nil && sess.ID() == exclude.ID() {
			continue
		}
		if sess.State() != aevip.StateConnected {
			continue
		}
		n.sendMessage(sess, msg)
	}
}

// sendMessage encodes msg into chunks and sends each on the gossip channel.
func (n *Node) sendMessage(sess *aevip.Session, msg Message) error {
	if sess == nil || sess.State() != aevip.StateConnected {
		return errors.New("session not connected")
	}

	data, err := msg.Marshal()
	if err != nil {
		return fmt.Errorf("marshaling message: %w", err)
	}

	msgID := n.nextMsgID.Add(1)
	chunks, err := chunkMessage(msgID, data)
	if err != nil {
		return err
	}

	for _, chunk := range chunks {
		if err := sess.Send(GossipChannelID, chunk); err != nil {
			return fmt.Errorf("sending chunk: %w", err)
		}
	}
	return nil
}

// UseChainStore attaches a persistence store to the local chain under the
// chain lock, so the replay and the genesis persist happen with no concurrent
// writer. Callers invoke it before Start: rebuilding from persisted rows and
// producing new blocks must not interleave.
func (n *Node) UseChainStore(s chain.BlockStore) error {
	n.chainMu.Lock()
	defer n.chainMu.Unlock()
	return n.ch.UseStore(s)
}

// Chain returns the node's local chain. Callers must hold no assumption of
// concurrent mutation; Chain itself is not internally locked, and the node
// serializes its own accesses through chainMu.
func (n *Node) Chain() *chain.Chain { return n.ch }

// NodeID returns this node's identity from its hello messages.
func (n *Node) NodeID() string { return n.cfg.NodeID }

// TipHeight returns the current chain tip height.
func (n *Node) TipHeight() int64 {
	n.chainMu.Lock()
	defer n.chainMu.Unlock()
	return n.ch.Tip().Height
}

// MempoolCount returns the number of pending transactions.
func (n *Node) MempoolCount() int { return n.mempool.Count() }

// SessionCount returns connected gossip sessions (inbound and outbound).
func (n *Node) SessionCount() int {
	n.peersMu.RLock()
	defer n.peersMu.RUnlock()
	return len(n.served)
}

// Counters returns relayed and rejected message counts.
func (n *Node) Counters() (relayed, rejected uint64) {
	return n.relayed.Load(), n.rejected.Load()
}

// TipBlock returns the current tip block under the node's chain lock. A block
// is immutable once appended, so reading the returned block's fields after the
// lock is released does not race with the producer loop.
func (n *Node) TipBlock() *chain.Block {
	n.chainMu.Lock()
	defer n.chainMu.Unlock()
	return n.ch.Tip()
}

// TipAndFinalized returns the tip height and the finalized height under the
// node's chain lock, so the two are read from one consistent chain state.
func (n *Node) TipAndFinalized() (int64, int64) {
	n.chainMu.Lock()
	defer n.chainMu.Unlock()
	return n.ch.Tip().Height, n.ch.FinalizedHeight()
}

// BlockAtHeight returns the block at a height under the node's chain lock.
func (n *Node) BlockAtHeight(height int64) (*chain.Block, bool) {
	n.chainMu.Lock()
	defer n.chainMu.Unlock()
	return n.ch.Get(height)
}

// MempoolSnapshot returns a copy of the pending transactions in arrival order
// without removing them, for read-only explorer access.
func (n *Node) MempoolSnapshot() []Tx { return n.mempool.Snapshot() }
