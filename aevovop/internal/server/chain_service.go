package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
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

// NewChainService builds the node from the environment without listening.
func NewChainService() (*ChainService, error) {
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

// produceLoop appends one block every chain interval until stopped. Each
// block carries the mempool transactions plus whatever the wallet API pushed
// onto the node's ledger inclusion queue in the meantime.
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
			if _, err := s.node.ProduceBlock(50.0, nil); err != nil {
				// A failed append does not stop the loop; the next tick retries.
				continue
			}
		}
	}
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