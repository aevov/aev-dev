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
	"github.com/aevov/aevovop/internal/validators"
	"github.com/aevov/aevovop/internal/validatorstore"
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

	// maxPendingVoteBlocks bounds how many blocks a node holds held votes for,
	// and maxPendingVotesPerBlock bounds the votes held for one block. Together
	// they cap the memory a peer can spend on this node: past the bound the
	// oldest batch is dropped, and a batch older than pendingVoteTTL is dropped
	// on the next read.
	maxPendingVoteBlocks    = 64
	maxPendingVotesPerBlock = 64
	pendingVoteTTL          = 2 * time.Minute

	// validatorSetInterval is how often a node that votes re-sends its eligible
	// validator set to its peers. A report also goes out on every dial and in
	// answer to a peer hello; the cadence is what carries a set that changed
	// eligibility after the connection was made.
	validatorSetInterval = 12 * time.Second

	// syncInterval is how often a node asks every connected peer for the blocks
	// it is missing. A hello asks once, at connection time, and a new block is
	// pushed to every peer as it is appended, so the cadence is what catches a
	// block that neither path delivered and what walks a node up a chain longer
	// than maxSyncBlocks, which one answer cannot carry. One block interval: a
	// missed push costs at most one interval before the node notices.
	syncInterval = 6 * time.Second
)

// BlockConflict is a block a peer offered at a height this node already holds
// under a different hash. It is the reading that separates two machines that
// built two chains from one machine that lost a packet: the height and the two
// hashes are the whole of it, and an operator reads them to see which machine
// moved.
type BlockConflict struct {
	// Height is the height both blocks claim.
	Height int64
	// LocalHash is the hash this node holds at that height.
	LocalHash string
	// PeerHash is the hash the peer offered at that height.
	PeerHash string
}

// Error renders the conflict with both hashes, which is the reading that makes
// it a named refusal rather than a counter rising.
func (c BlockConflict) Error() string {
	return fmt.Sprintf("aevqoin: block conflict at height %d: this node holds %s, the peer offered %s",
		c.Height, c.LocalHash, c.PeerHash)
}

// pendingVoteBatch is the set of votes one node holds for a block hash, with
// the time the oldest held vote arrived.
type pendingVoteBatch struct {
	at    time.Time
	votes []chain.BlockVote
}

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
	// peerSets holds the eligible validator ids each connected session reported
	// on a MsgValidatorSet, keyed by session id. A session that leaves the
	// connected state loses its entry, so a peer that disconnected stops counting
	// toward the divergence read.
	peerSets map[uint64][]string
	peersMu  sync.RWMutex

	mempool *Mempool
	reasm   *Reassembler

	// voting is nil on a node that does not vote: no registry means no
	// validator set, and every vote path below is skipped, so a node without
	// it behaves exactly as it did before the vote runtime existed.
	voting *Voting

	// pendingVotes holds votes that arrived for a block this node does not have
	// yet, keyed by block hash. A vote can reach a peer before the block it
	// decides on, so the node refuses it for now and keeps it: when the block
	// joins the chain the held vote attaches. pendingMu guards the map; the
	// chain lock is never held across it.
	pendingVotes map[[32]byte]pendingVoteBatch
	pendingMu    sync.Mutex

	// ledgerMu guards ledgerTxQueue: the wallet ledger pushes confirmed
	// transactions from handler goroutines while ProduceBlock drains the
	// queue from the producer's.
	ledgerMu      sync.Mutex
	ledgerTxQueue []ledgerTxEntry

	nextMsgID atomic.Uint32

	// conflict holds the most recent block a peer offered at a height this node
	// already holds under a different hash. A node that has never met one reads
	// nil, which is how a test tells "no conflict" from "a conflict happened".
	// conflictMu guards it; the chain lock is never held across it.
	conflict   *BlockConflict
	conflictMu sync.Mutex

	// genesisChecked records that this node has asked a peer for height 0 once.
	// The request is what compares two machines' genesis blocks, and asking
	// again on every interval would re-request a block the node already holds.
	genesisChecked atomic.Bool

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	relayed     atomic.Uint64
	rejected    atomic.Uint64
	votesCast   atomic.Uint64
	votesFailed atomic.Uint64
}

// Voting is what a node needs to cast block votes: the registry that decides
// which validators may vote and which producer addresses may build a block,
// and the keystore directory holding the keys those votes are signed with.
// Secrets stay in the keystore files; only the public material reaches the
// database.
type Voting struct {
	Registry *validators.Registry
	Keys     *validatorstore.Store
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
		cfg:      cfg,
		ch:       ch,
		clients:  make(map[string]*aevip.Client),
		served:   make(map[uint64]*aevip.Session),
		peerSets: make(map[uint64][]string),
		mempool:  NewMempool(),
		reasm:    NewReassembler(),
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

	n.wg.Add(1)
	go n.reportValidatorSet()

	n.wg.Add(1)
	go n.resyncPeers()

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
	n.sendValidatorSet(sess)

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
	n.peerSets = make(map[uint64][]string)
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
			delete(n.peerSets, sess.ID())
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

	// The producing node votes on its own block with every validator key it
	// holds that the registry admits. Without a registry nothing is cast.
	n.castVote(newTip.Hash, newTip.Height, chain.VoteApprove)

	// Attaching a vote replaces the chain entry with a copy carrying it, so the
	// block read here is the one that holds the producer's own vote: peers
	// receive a block whose first vote is already on it, rather than a vote
	// message that arrives before the block and is refused.
	n.chainMu.Lock()
	if voted, ok := n.ch.Get(newTip.Height); ok {
		newTip = voted
	}
	n.chainMu.Unlock()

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
		// Answering a hello with the eligible set is how a node that dialed nobody
		// still learns the set of the peer that dialed it.
		n.sendValidatorSet(from)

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
			ok, err := n.appendRemoteBlock(raw, from)
			if err != nil {
				// A conflict at one height ends the run: the rest of the answers
				// are the same peer's chain, and appending past a height the two
				// machines disagree on builds on a block this node refuses.
				return
			}
			if !ok {
				return
			}
		}

	case MsgVote:
		n.handleVote(msg)

	case MsgValidatorSet:
		n.handleValidatorSet(msg, from)

	default:
		n.rejected.Add(1)
	}
}

// appendRemoteBlock validates and appends one wire block, removing its
// transactions from the mempool on success. It reports whether the block joined
// the canonical chain, and returns the block's conflict as an error when the
// peer offered a different block at a height this node already holds.
func (n *Node) appendRemoteBlock(raw json.RawMessage, from *aevip.Session) (bool, error) {
	var block chain.Block
	if err := json.Unmarshal(raw, &block); err != nil {
		n.rejected.Add(1)
		return false, nil
	}

	// A block from an address the registry does not admit is refused before it
	// touches the chain, and the node signs a reject vote over it. The reject is
	// the only path that produces chain.VoteReject: every other block a node
	// receives is either appended and approved or refused by the chain layer for
	// a hash that does not match.
	if n.voting != nil {
		allowed, err := n.voting.Registry.ProducerAllowed(n.voteContext(), block.ProducerAddress)
		if err != nil {
			n.rejected.Add(1)
			return false, nil
		}
		if !allowed {
			n.rejected.Add(1)
			if chain.VerifyHeader(&block) == nil {
				n.castVote(block.Hash, -1, chain.VoteReject)
			}
			return false, nil
		}
	}

	n.chainMu.Lock()
	// A height this node already holds is the one place a peer's block can say
	// something this node cannot learn from Append: Append refuses it on the
	// height rule and the node counts a rejection, which does not say whether the
	// two machines built the same block. When the hashes differ the two chains
	// diverged at that height, and the conflict names both hashes.
	if held, ok := n.ch.Get(int64(block.Height)); ok {
		if held.Hash != block.Hash {
			conflict := BlockConflict{
				Height:    int64(block.Height),
				LocalHash: EncodeBlockHash(held.Hash),
				PeerHash:  EncodeBlockHash(block.Hash),
			}
			n.chainMu.Unlock()
			n.recordBlockConflict(conflict)
			return false, conflict
		}
		// The stated hash matches a block this node holds. A re-sync asks for a
		// run of heights and overlaps what the node already has, so this is a
		// duplicate delivery rather than a failure and is not counted as one. A
		// block whose content was edited while its stated hash was left alone
		// fails this verification and falls through to Append, which recomputes
		// the hash and refuses it.
		if chain.VerifyHeader(&block) == nil {
			n.chainMu.Unlock()
			return true, nil
		}
	}

	err := n.ch.Append(&block)
	if err == nil {
		for _, h := range block.TxHashes {
			n.mempool.RemoveHash(h)
		}
	}
	n.chainMu.Unlock()

	if err != nil {
		n.rejected.Add(1)
		return false, nil
	}

	n.castVote(block.Hash, block.Height, chain.VoteApprove)

	// Votes held for this block arrive before the block does. Now that it is on
	// the chain they attach, and the ones that newly attach are relayed.
	n.flushPendingVotes(block.Hash)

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
	return true, nil
}

// recordBlockConflict keeps the most recent conflict. A node that has never met
// one reports none, which is how a caller reads "the two chains agree" without
// having to compare every height.
func (n *Node) recordBlockConflict(c BlockConflict) {
	n.conflictMu.Lock()
	n.conflict = &c
	n.conflictMu.Unlock()
}

// LastBlockConflict reports the most recent block conflict this node recorded and
// whether one happened at all.
func (n *Node) LastBlockConflict() (BlockConflict, bool) {
	n.conflictMu.Lock()
	defer n.conflictMu.Unlock()
	if n.conflict == nil {
		return BlockConflict{}, false
	}
	return *n.conflict, true
}

// answerGetBlocks sends up to maxSyncBlocks blocks starting at fromHeight.
// Height 0 is served on request: a joining node asks for it to compare its own
// genesis block with the peer's, and refusing it would leave two machines that
// were started with different genesis times unable to discover it.
func (n *Node) answerGetBlocks(fromHeight uint64, to *aevip.Session) {
	n.chainMu.Lock()
	defer n.chainMu.Unlock()

	tip := n.ch.Tip().Height
	if uint64(tip) < fromHeight {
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

// UseVoting attaches the validator set and the node's voting keys. It must be
// called before Start, like UseChainStore: casting a vote reads the chain to
// find the block height, and that read must not interleave with production.
// A nil Voting leaves the node without voting; a Voting with either half
// missing is refused rather than half-armed.
func (n *Node) UseVoting(v *Voting) error {
	if v == nil {
		n.voting = nil
		return nil
	}
	if v.Registry == nil {
		return errors.New("voting registry is nil")
	}
	if v.Keys == nil {
		return errors.New("voting keystore store is nil")
	}
	n.voting = v
	return nil
}

// VotingEnabled reports whether this node casts votes.
func (n *Node) VotingEnabled() bool { return n.voting != nil }

// SelectedProducer returns the wallet address that must produce the block at
// height: the address at index (height-1)%len(schedule) of the registry's
// producer schedule, which orders the eligible validators by reputation
// descending and validator id. An empty address with a nil error means the
// producer rule does not apply: the node holds no registry, or no validator is
// eligible. That is the same reading ProducerAllowed makes, so a node with no
// eligible validator keeps producing as it did before the schedule existed.
func (n *Node) SelectedProducer(height int64) (string, error) {
	if n.voting == nil || n.voting.Registry == nil {
		return "", nil
	}

	schedule, err := n.voting.Registry.ProducerSchedule(n.voteContext())
	if err != nil {
		return "", fmt.Errorf("producer schedule for height %d: %w", height, err)
	}
	if len(schedule) == 0 {
		return "", nil
	}
	// Height 0 is genesis, which NewChain builds and no producer appends.
	// Without this check the index below is negative and the read panics.
	if height < 1 {
		return "", fmt.Errorf("producer schedule is indexed from height 1, got %d", height)
	}
	return schedule[(height-1)%int64(len(schedule))], nil
}

// IsSelectedProducer reports whether this node may produce the block at height.
// It is true whenever SelectedProducer names no address, so a node with no
// eligible validator is never declined.
func (n *Node) IsSelectedProducer(height int64) (bool, error) {
	address, err := n.SelectedProducer(height)
	if err != nil {
		return false, err
	}
	if address == "" {
		return true, nil
	}
	return address == n.cfg.ProducerAddress, nil
}

// voteContext is the context registry reads run under. Before Start the node
// has no context, so reads fall back to a background one.
func (n *Node) voteContext() context.Context {
	if n.ctx != nil {
		return n.ctx
	}
	return context.Background()
}

// validatorSetMessage renders this node's eligible validator set for the wire, in
// the order Registry.Eligible returns them. It reports false when the node holds
// no registry: a node that does not vote reports nothing rather than an empty set,
// so a peer never reads "no eligible validator" from a node that had no validator
// set to begin with.
func (n *Node) validatorSetMessage() (Message, bool) {
	if n.voting == nil || n.voting.Registry == nil {
		return Message{}, false
	}
	eligible, err := n.voting.Registry.Eligible(n.voteContext())
	if err != nil {
		return Message{}, false
	}
	ids := make([]string, 0, len(eligible))
	for _, v := range eligible {
		ids = append(ids, v.ID)
	}
	return Message{Type: MsgValidatorSet, NodeID: n.cfg.NodeID, Validators: ids}, true
}

// sendValidatorSet sends this node's eligible set to one session, and does
// nothing on a node that holds no registry.
func (n *Node) sendValidatorSet(to *aevip.Session) {
	msg, ok := n.validatorSetMessage()
	if !ok {
		return
	}
	n.sendMessage(to, msg)
}

// reportValidatorSet re-sends the eligible set to every peer on a cadence. The
// dial and hello paths carry a set at connection time; the cadence is what
// carries a set whose eligibility changed afterwards, so a peer does not have to
// reconnect to learn it.
func (n *Node) reportValidatorSet() {
	defer n.wg.Done()

	ticker := time.NewTicker(validatorSetInterval)
	defer ticker.Stop()

	for {
		select {
		case <-n.ctx.Done():
			return
		case <-ticker.C:
			msg, ok := n.validatorSetMessage()
			if !ok {
				continue
			}
			n.broadcast(msg, nil)
		}
	}
}

// resyncPeers asks every connected peer, on a cadence, for the blocks this node
// is missing. Two paths already deliver a block — a hello asks once at connection
// time and a new block is pushed to every peer as it is appended — and this is
// the third: it catches a block neither delivered, and it walks a node up a chain
// longer than maxSyncBlocks, which one answer cannot carry.
//
// The first request a node makes asks for height 0 as well, so two machines that
// were started with different genesis times discover it on the first pass rather
// than after building divergent chains on top.
func (n *Node) resyncPeers() {
	defer n.wg.Done()

	ticker := time.NewTicker(syncInterval)
	defer ticker.Stop()

	for {
		select {
		case <-n.ctx.Done():
			return
		case <-ticker.C:
			n.requestMissingBlocks()
		}
	}
}

// requestMissingBlocks sends one MsgGetBlocks to every connected session. It
// asks from height 0 the first time and from the height after the local tip
// afterwards; a peer with nothing to send answers with nothing.
func (n *Node) requestMissingBlocks() {
	n.peersMu.RLock()
	sessions := make([]*aevip.Session, 0, len(n.served))
	for _, sess := range n.served {
		sessions = append(sessions, sess)
	}
	n.peersMu.RUnlock()

	from := uint64(0)
	if n.genesisChecked.CompareAndSwap(false, true) {
		// The first pass asks for height 0, which is how two machines started
		// with different genesis times discover it. Every later pass asks only
		// for what is past the local tip, so a node that already holds genesis
		// does not re-request a block it holds.
		from = 0
	} else {
		n.chainMu.Lock()
		tip := uint64(n.ch.Tip().Height)
		n.chainMu.Unlock()
		from = tip + 1
	}

	for _, sess := range sessions {
		if sess.State() != aevip.StateConnected {
			continue
		}
		n.sendMessage(sess, Message{Type: MsgGetBlocks, NodeID: n.cfg.NodeID, FromHeight: from})
	}
}

// handleValidatorSet records one peer's reported eligible set against the session
// it arrived on. A report carrying no validators field is refused: a node running
// this build always carries the field, so a missing one is a message no peer sent.
func (n *Node) handleValidatorSet(msg Message, from *aevip.Session) {
	if from == nil || msg.Validators == nil {
		n.rejected.Add(1)
		return
	}
	n.peersMu.Lock()
	n.peerSets[from.ID()] = msg.Validators
	n.peersMu.Unlock()
}

// PeerValidatorSetCount reports how many connected sessions have reported an
// eligible validator set. A node running alone reads zero.
func (n *Node) PeerValidatorSetCount() int {
	n.peersMu.RLock()
	defer n.peersMu.RUnlock()
	return len(n.peerSets)
}

// ValidatorSetsDiverge reports whether any connected peer's reported eligible
// validator set differs from this node's own. It is false when this node holds no
// registry, when no peer has reported a set, and when every report matches, so a
// node running alone and a node whose peers agree both keep producing.
//
// The comparison is the eligible validator ids in the order Registry.Eligible
// returns them, which is validator id ascending on every machine holding the same
// rows. A divergence stops production rather than resolving itself: two machines
// with different sets name different producers for some height and would build two
// blocks at that height.
func (n *Node) ValidatorSetsDiverge() (bool, error) {
	if n.voting == nil || n.voting.Registry == nil {
		return false, nil
	}

	n.peersMu.RLock()
	reported := make(map[uint64][]string, len(n.peerSets))
	for id, set := range n.peerSets {
		reported[id] = set
	}
	n.peersMu.RUnlock()
	if len(reported) == 0 {
		return false, nil
	}

	eligible, err := n.voting.Registry.Eligible(n.voteContext())
	if err != nil {
		return false, fmt.Errorf("reading the eligible validator set: %w", err)
	}
	local := make([]string, 0, len(eligible))
	for _, v := range eligible {
		local = append(local, v.ID)
	}

	for _, peer := range reported {
		if !sameIDs(local, peer) {
			return true, nil
		}
	}
	return false, nil
}

// sameIDs reports whether two validator id lists hold the same ids in the same
// order. An empty list and a nil list are the same set.
func sameIDs(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// castVote signs one decision on a block hash for every validator key this
// node holds, attaches it to the local block when the block is already
// appended, and relays it to peers. height is the block's height, or a
// negative number for a decision on a block the node refuses to append: there
// is no local row to attach such a vote to, so it is only broadcast, and a peer
// that does hold the block attaches and relays it.
//
// A vote is relayed only when it was newly attached locally, which stops a
// vote from circulating forever between two peers. A key the registry does not
// admit is skipped, so a node holding a key for a validator that lost its
// eligibility stops voting for it.
func (n *Node) castVote(hash [32]byte, height int64, decision string) {
	if n.voting == nil {
		return
	}
	ctx := n.voteContext()
	for _, id := range n.voting.Keys.List() {
		ks, err := n.voting.Keys.Load(id)
		if err != nil {
			continue
		}
		pair, err := ks.KeyPair()
		if err != nil {
			continue
		}
		vote, err := chain.SignBlockVote(pair, hash, id, decision)
		if err != nil {
			continue
		}
		if err := n.voting.Registry.AuthorizeVote(ctx, vote); err != nil {
			continue
		}
		n.votesCast.Add(1)

		if height >= 0 {
			n.chainMu.Lock()
			attached, err := n.ch.AddVotes(height, []chain.BlockVote{vote})
			n.chainMu.Unlock()
			if err != nil {
				n.votesFailed.Add(1)
				continue
			}
			if attached == 0 {
				continue // this validator's vote is already on the block
			}
		}
		n.broadcast(n.voteMessage(hash, vote), nil)
	}
}

// handleVote verifies an inbound vote against the registry and the local block
// it names, attaches it when that block is present, and relays it only when the
// attach was new. A vote for a block this node does not hold is refused and held
// for the block: the vote and the block travel on separate messages and can
// arrive in either order.
func (n *Node) handleVote(msg Message) {
	if n.voting == nil || msg.Vote == nil {
		n.rejected.Add(1)
		return
	}
	hash, err := DecodeBlockHash(msg.BlockHash)
	if err != nil {
		n.rejected.Add(1)
		return
	}
	if err := n.voting.Registry.AuthorizeVote(n.voteContext(), *msg.Vote); err != nil {
		n.rejected.Add(1)
		return
	}

	n.chainMu.Lock()
	_, known := n.ch.HeightOf(hash)
	n.chainMu.Unlock()
	if !known {
		n.rejected.Add(1)
		n.holdVote(hash, *msg.Vote)
		return
	}
	n.attachAndRelayVote(hash, *msg.Vote)
}

// attachAndRelayVote attaches one already-authorized vote to the local block
// with this hash and relays it when the attach was new. It reports whether the
// vote newly attached.
//
// A vote is relayed only on a new attach, which is what stops a vote circulating
// forever between two peers: the second node to receive it finds the validator id
// already on the block, attaches nothing, and relays nothing. A vote the chain
// refuses — a signature that does not verify over the block's own hash — is
// counted as failed and not relayed.
func (n *Node) attachAndRelayVote(hash [32]byte, vote chain.BlockVote) bool {
	n.chainMu.Lock()
	height, known := n.ch.HeightOf(hash)
	attached, err := 0, error(nil)
	if known {
		attached, err = n.ch.AddVotes(height, []chain.BlockVote{vote})
	}
	n.chainMu.Unlock()

	if !known {
		return false
	}
	if err != nil {
		n.votesFailed.Add(1)
		return false
	}
	if attached == 0 {
		return false
	}
	n.votesCast.Add(1)
	n.broadcast(n.voteMessage(hash, vote), nil)
	return true
}

// holdVote records one authorized vote for a block hash this node does not hold.
// Batches older than pendingVoteTTL are dropped on the way in, and past
// maxPendingVoteBlocks the oldest batch is dropped, so the map stays bounded
// whatever a peer sends.
func (n *Node) holdVote(hash [32]byte, vote chain.BlockVote) {
	now := time.Now()
	n.pendingMu.Lock()
	defer n.pendingMu.Unlock()

	if n.pendingVotes == nil {
		n.pendingVotes = make(map[[32]byte]pendingVoteBatch)
	}
	oldestHash := [32]byte{}
	oldestAt := time.Time{}
	for h, batch := range n.pendingVotes {
		if now.Sub(batch.at) > pendingVoteTTL {
			delete(n.pendingVotes, h)
			continue
		}
		if oldestAt.IsZero() || batch.at.Before(oldestAt) {
			oldestHash, oldestAt = h, batch.at
		}
	}
	if len(n.pendingVotes) >= maxPendingVoteBlocks {
		delete(n.pendingVotes, oldestHash)
	}

	batch := n.pendingVotes[hash]
	if len(batch.votes) >= maxPendingVotesPerBlock {
		return
	}
	if batch.at.IsZero() {
		batch.at = now
	}
	batch.votes = append(batch.votes, vote)
	n.pendingVotes[hash] = batch
}

// flushPendingVotes attaches the votes held for a block that has just joined the
// chain and relays the ones that newly attached. It is called after the append,
// so the block the votes are checked against is already on the chain.
func (n *Node) flushPendingVotes(hash [32]byte) {
	n.pendingMu.Lock()
	batch := n.pendingVotes[hash]
	delete(n.pendingVotes, hash)
	n.pendingMu.Unlock()

	for _, vote := range batch.votes {
		n.attachAndRelayVote(hash, vote)
	}
}

// PendingVotes returns how many votes this node holds for blocks it does not
// have yet.
func (n *Node) PendingVotes() int {
	n.pendingMu.Lock()
	defer n.pendingMu.Unlock()
	total := 0
	for _, batch := range n.pendingVotes {
		total += len(batch.votes)
	}
	return total
}

// voteMessage renders one vote for the wire.
func (n *Node) voteMessage(hash [32]byte, vote chain.BlockVote) Message {
	return Message{
		Type:      MsgVote,
		NodeID:    n.cfg.NodeID,
		BlockHash: EncodeBlockHash(hash),
		Vote:      &vote,
	}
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

// VotesCast returns the number of validator votes this node signed, whether it
// attached them to a local block or broadcast them.
func (n *Node) VotesCast() uint64 { return n.votesCast.Load() }

// VotesFailed returns the number of votes this node signed but could not attach
// to a local block: the store refused the write, or the height is gone.
func (n *Node) VotesFailed() uint64 { return n.votesFailed.Load() }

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
