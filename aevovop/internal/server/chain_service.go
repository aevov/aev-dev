package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/aevov/aevovop/internal/chain"
	"github.com/aevov/aevovop/internal/p2p"
	"github.com/aevov/aevovop/internal/signing"
	"github.com/aevov/aevovop/internal/walletstore"
)

// ChainService owns one AevQoin gossip node for the local server. It builds
// the node from environment configuration with local defaults, runs a block
// producer at the chain's 6-second cadence, and exposes the read accessors the
// explorer API consumes. A solo node with no peers is valid: the chain still
// grows locally, which is what a browser run against a local node reads.
//
// This is prototype-depth consensus, consistent with the aev-dev record. The
// producer emits blocks on the cadence: mempool transactions first, then any
// confirmed wallet transfers pushed onto the node's ledger inclusion queue by
// the wallet API. The queue's hashes join the block's TxHashes, and each
// wallet transaction records the height that carried it.
type ChainService struct {
	node   *p2p.Node
	cancel context.CancelFunc
	done   chan struct{}
}

// chainServiceEnv reads the node configuration from the environment. Every
// value has a local default so `go run` starts a working solo node with no
// setup; an operator running a real gossip set sets the peers and the shared
// master key.
func chainServiceEnv() p2p.Config {
	cfg := p2p.Config{}

	cfg.NodeID = envOr("AEVQOIN_NODE_ID", "aevqoin-local")
	cfg.ListenTCP = envOr("AEVQOIN_LISTEN_TCP", "127.0.0.1:7001")
	cfg.ListenUDP = envOr("AEVQOIN_LISTEN_UDP", "127.0.0.1:0")

	if peers := os.Getenv("AEVQOIN_PEERS"); peers != "" {
		for _, p := range strings.Split(peers, ",") {
			if p = strings.TrimSpace(p); p != "" {
				cfg.Peers = append(cfg.Peers, p)
			}
		}
	}

	// The master key encrypts gossip between nodes that share it. A solo node
	// needs a key of at least 32 bytes but has no peers to agree with, so a
	// random key is generated when the environment does not supply one. A node
	// that joins a set must set AEVQOIN_MASTER_KEY to the shared hex key.
	if keyHex := os.Getenv("AEVQOIN_MASTER_KEY"); keyHex != "" {
		if key, err := hex.DecodeString(keyHex); err == nil && len(key) >= 32 {
			cfg.MasterKey = key
		}
	}
	if len(cfg.MasterKey) < 32 {
		cfg.MasterKey = make([]byte, 32)
		_, _ = rand.Read(cfg.MasterKey)
	}

	// The producer address is the 20-byte account blocks are produced with. A
	// generated key gives a valid default; an operator sets the address they
	// control.
	cfg.ProducerAddress = os.Getenv("AEVQOIN_PRODUCER_ADDRESS")
	if cfg.ProducerAddress == "" || chain.ValidateProducerAddress(cfg.ProducerAddress) != nil {
		key, err := signing.GenerateKeyPair()
		if err == nil {
			cfg.ProducerAddress = walletstore.DeriveAddress(hex.EncodeToString(key.Public))
		}
	}

	if gs := os.Getenv("AEVQOIN_GENESIS_TIME"); gs != "" {
		if t, err := time.Parse(time.RFC3339, gs); err == nil {
			cfg.GenesisTime = t
		}
	}

	return cfg
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// sharedIdentityError reports the first environment variable a node that names
// peers has not set to a usable value. A solo node keeps the local defaults
// above because it has no peer to agree with. A node that names peers builds a
// chain whose genesis hash commits to AEVQOIN_GENESIS_TIME and gossips under
// AEVQOIN_MASTER_KEY, so a value this process invents instead of reading builds
// a chain no other node can join: two machines started apart carry different
// height-0 hashes, and a key generated per start cannot decrypt a peer's frames.
// A value that is set but unusable is refused here rather than replaced by the
// default, because the replacement is the divergence this guard exists to stop.
func sharedIdentityError() error {
	if strings.TrimSpace(os.Getenv("AEVQOIN_PEERS")) == "" {
		return nil
	}

	genesis := strings.TrimSpace(os.Getenv("AEVQOIN_GENESIS_TIME"))
	if genesis == "" {
		return errors.New("AEVQOIN_GENESIS_TIME is required when AEVQOIN_PEERS is set: the genesis hash commits to it, so two machines started apart build incompatible chains")
	}
	if _, err := time.Parse(time.RFC3339, genesis); err != nil {
		return fmt.Errorf("AEVQOIN_GENESIS_TIME %q is not RFC3339: %w", genesis, err)
	}

	keyHex := strings.TrimSpace(os.Getenv("AEVQOIN_MASTER_KEY"))
	if keyHex == "" {
		return errors.New("AEVQOIN_MASTER_KEY is required when AEVQOIN_PEERS is set: a key generated per start cannot decrypt a peer's gossip")
	}
	key, err := hex.DecodeString(keyHex)
	if err != nil {
		return fmt.Errorf("AEVQOIN_MASTER_KEY is not hex: %w", err)
	}
	if len(key) < 32 {
		return fmt.Errorf("AEVQOIN_MASTER_KEY is %d bytes, want at least 32", len(key))
	}

	if strings.TrimSpace(os.Getenv("AEVQOIN_NODE_ID")) == "" {
		return errors.New("AEVQOIN_NODE_ID is required when AEVQOIN_PEERS is set: hello messages carry it and two nodes sharing one id cannot tell their own from a peer's")
	}

	producer := strings.TrimSpace(os.Getenv("AEVQOIN_PRODUCER_ADDRESS"))
	if producer == "" {
		return errors.New("AEVQOIN_PRODUCER_ADDRESS is required when AEVQOIN_PEERS is set: blocks carry it and a generated address is not the wallet the validator stake belongs to")
	}
	if err := chain.ValidateProducerAddress(producer); err != nil {
		return fmt.Errorf("AEVQOIN_PRODUCER_ADDRESS %q: %w", producer, err)
	}

	return nil
}

// NewChainService builds the node from the environment without listening.
func NewChainService() (*ChainService, error) {
	if err := sharedIdentityError(); err != nil {
		return nil, err
	}
	cfg := chainServiceEnv()
	node, err := p2p.NewNode(cfg)
	if err != nil {
		return nil, err
	}
	return &ChainService{node: node}, nil
}

// NewChainServiceFromNode wraps an already-built node. Tests use this to hand
// the service a node on fixed ports.
func NewChainServiceFromNode(node *p2p.Node) *ChainService {
	return &ChainService{node: node}
}

// UseChainStore attaches a block store to the node's chain before the
// producer starts, so persisted blocks are replayed into the in-memory chain
// first. It must be called before Start: replay and production must not
// interleave. A store that fails to load or validate leaves the chain
// in-memory; the caller decides whether that is fatal.
func (s *ChainService) UseChainStore(store chain.BlockStore) error {
	return s.node.UseChainStore(store)
}

// UseVoting attaches the validator registry and the node's voting keystores
// before the producer starts, so the replay and production do not interleave
// with a vote read. A nil Voting leaves the node without voting.
func (s *ChainService) UseVoting(v *p2p.Voting) error {
	return s.node.UseVoting(v)
}

// Start begins listening and launches the producer loop.
func (s *ChainService) Start() error {
	if err := s.node.Start(); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.done = make(chan struct{})
	go s.produceLoop(ctx)
	return nil
}

// produceLoop applies the producer schedule once per chain interval until
// stopped. Each block it appends carries the mempool transactions plus whatever
// the wallet API pushed onto the node's ledger inclusion queue in the meantime.
func (s *ChainService) produceLoop(ctx context.Context) {
	defer close(s.done)
	interval := chain.DefaultConfig().BlockInterval
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if _, err := s.produceOne(); err != nil {
				// Neither a declined tick nor a failed append stops the loop;
				// the next tick reads the schedule again.
				continue
			}
		}
	}
}

// produceOne decides this tick's block and appends it. It stops when a peer's
// reported eligible validator set differs from this machine's own, then reads the
// producer schedule for the height after the current tip and appends only when
// this node holds the address the schedule names for that height. When another
// validator is selected it returns a nil block and a nil error, having taken
// nothing from the mempool or the ledger queue, so a declined tick costs a waiting
// node nothing it can spend twice.
//
// A schedule read that fails also appends nothing. Producing without a schedule
// is what lets two machines build two blocks at one height: Chain.Append then
// refuses the loser on the height and parent checks, and the chain stalls with
// one machine ahead of the others.
func (s *ChainService) produceOne() (*chain.Block, error) {
	diverged, err := s.node.ValidatorSetsDiverge()
	if err != nil {
		return nil, err
	}
	if diverged {
		// Both disagreeing sides stop here. The sets come back into agreement
		// through the import endpoint, which is the only write path; an
		// automatic import of a peer's set would make this check unfireable.
		return nil, nil
	}

	height := s.node.TipHeight() + 1

	selected, err := s.node.IsSelectedProducer(height)
	if err != nil {
		return nil, err
	}
	if !selected {
		return nil, nil
	}

	return s.node.ProduceBlock(50.0, nil)
}

// Stop ends the producer loop and shuts the node down.
func (s *ChainService) Stop() error {
	if s.cancel != nil {
		s.cancel()
		if s.done != nil {
			<-s.done
		}
	}
	return s.node.Stop()
}

// Node returns the underlying gossip node.
func (s *ChainService) Node() *p2p.Node { return s.node }
