package chain

import (
	"bytes"
	"fmt"
	"time"
)

// Chain holds the selected canonical chain: the genesis block plus every
// appended block, ordered by height. It is in-memory unless a BlockStore is
// attached through UseStore, which rebuilds the chain from persisted rows
// and writes every appended block ahead of the memory update. P2P arrives
// with unit 7 of the build plan.
type Chain struct {
	config      ChainConfig
	genesisTime time.Time
	tip         *Block
	byHeight    map[int64]*Block
	byHash      map[[32]byte]int64
	store       BlockStore
}

// NewChain builds a chain whose genesis block sits at height 0 with the
// given time. The genesis block carries no transactions and the zero
// producer address.
func NewChain(genesisTime time.Time) (*Chain, error) {
	genesis, err := NewBlock(0, [32]byte{}, genesisTime, nil, GenesisProducerAddress, 0, nil)
	if err != nil {
		return nil, fmt.Errorf("building genesis block: %w", err)
	}
	return &Chain{
		config:      DefaultConfig(),
		genesisTime: genesisTime,
		tip:         genesis,
		byHeight:    map[int64]*Block{0: genesis},
		byHash:      map[[32]byte]int64{genesis.Hash: 0},
	}, nil
}

// NewChainWithConfig is NewChain with an explicit configuration.
func NewChainWithConfig(genesisTime time.Time, config ChainConfig) (*Chain, error) {
	genesis, err := NewBlock(0, [32]byte{}, genesisTime, nil, GenesisProducerAddress, 0, nil)
	if err != nil {
		return nil, fmt.Errorf("building genesis block: %w", err)
	}
	return &Chain{
		config:      config,
		genesisTime: genesisTime,
		tip:         genesis,
		byHeight:    map[int64]*Block{0: genesis},
		byHash:      map[[32]byte]int64{genesis.Hash: 0},
	}, nil
}

// Tip returns the highest appended block.
func (c *Chain) Tip() *Block { return c.tip }

// Get returns the canonical block at a height.
func (c *Chain) Get(height int64) (*Block, bool) {
	b, ok := c.byHeight[height]
	return b, ok
}

// HeightOf returns the height of the canonical block with a hash. A vote
// names the block it decides on by hash, so the node reads the height from here
// before attaching it.
func (c *Chain) HeightOf(hash [32]byte) (int64, bool) {
	h, ok := c.byHash[hash]
	return h, ok
}

// Append adds a block to the canonical chain. It refuses a block whose
// parent is not the current tip, whose height is not tip+1, or whose
// timestamp is older than the tip's, and it runs the block's own validation
// (header fields, recomputed digests, block votes; see validateHeader). When
// a store is attached the block is persisted first: a failed store write
// refuses the block and leaves the memory chain untouched, so a persisted
// row never describes a block the chain did not accept.
func (c *Chain) Append(b *Block) error {
	if b.Height != c.tip.Height+1 {
		return fmt.Errorf("block height %d does not follow tip %d", b.Height, c.tip.Height)
	}
	if b.ParentHash != c.tip.Hash {
		return fmt.Errorf("block parent hash does not match tip hash")
	}
	if b.Timestamp.Before(c.tip.Timestamp) {
		return fmt.Errorf("block timestamp %s is before tip timestamp %s", b.Timestamp, c.tip.Timestamp)
	}
	if err := validateHeader(b); err != nil {
		return err
	}
	if c.store != nil {
		if err := c.store.Append(b); err != nil {
			return fmt.Errorf("persisting block at height %d: %w", b.Height, err)
		}
	}
	c.tip = b
	c.byHeight[b.Height] = b
	c.byHash[b.Hash] = b.Height
	return nil
}

// AddVotes attaches verified votes to the block at a height and reports how
// many were newly attached. A vote whose BIP-340 signature does not verify over
// that block's hash refuses the whole call: an unauthenticated vote never joins
// a block. A vote from a validator that already voted on this block is skipped,
// so the first authenticated vote stands and a relayed duplicate changes
// nothing. Votes are not part of the block digest, so attaching them leaves the
// block hash unchanged. When a store is attached the votes are persisted first:
// a failed write refuses the attachment and leaves the memory chain untouched,
// the write-ahead rule Append follows.
//
// The chain entry is replaced by a copy carrying the votes rather than mutated,
// so a reader that already holds the block pointer keeps an immutable value.
// Callers hold the node's chain lock, as every chain access does.
func (c *Chain) AddVotes(height int64, votes []BlockVote) (int, error) {
	block, ok := c.byHeight[height]
	if !ok {
		return 0, fmt.Errorf("no block at height %d", height)
	}
	if len(votes) == 0 {
		return 0, nil
	}

	have := make(map[string]bool, len(block.Votes))
	for _, v := range block.Votes {
		have[v.ValidatorID] = true
	}

	accepted := make([]BlockVote, 0, len(votes))
	for _, v := range votes {
		if have[v.ValidatorID] {
			continue
		}
		if err := VerifyVote(block.Hash, v); err != nil {
			return 0, fmt.Errorf("vote from %s on the block at height %d: %w", v.ValidatorID, height, err)
		}
		have[v.ValidatorID] = true
		accepted = append(accepted, v)
	}
	if len(accepted) == 0 {
		return 0, nil
	}

	updated := *block
	updated.Votes = make([]BlockVote, 0, len(block.Votes)+len(accepted))
	updated.Votes = append(updated.Votes, block.Votes...)
	updated.Votes = append(updated.Votes, accepted...)

	if c.store != nil {
		if err := c.store.UpdateVotes(&updated); err != nil {
			return 0, fmt.Errorf("persisting votes at height %d: %w", height, err)
		}
	}

	c.byHeight[height] = &updated
	if c.tip == block {
		c.tip = &updated
	}
	return len(accepted), nil
}

// FinalizedHeight returns the highest height that is final: the tip minus
// the finality depth, or a negative number while fewer than
// FinalityDepth+1 blocks exist. A block is final once that many blocks sit
// on top of it (record section 3, finality at 6 blocks).
func (c *Chain) FinalizedHeight() int64 {
	return c.tip.Height - c.config.FinalityDepth
}

// IsFinal reports whether a height is final on the canonical chain.
func (c *Chain) IsFinal(height int64) bool {
	return height >= 0 && height <= c.FinalizedHeight()
}

// ExpectedTime returns the scheduled time for a height under the 6-second
// cadence: genesis time plus height intervals.
func (c *Chain) ExpectedTime(height int64) time.Time {
	return c.genesisTime.Add(time.Duration(height) * c.config.BlockInterval)
}

// HeightAtTime returns the height whose cadence slot contains a time:
// whole intervals since genesis, floored, never below 0.
func (c *Chain) HeightAtTime(t time.Time) int64 {
	d := t.Sub(c.genesisTime)
	if d < 0 {
		return 0
	}
	return int64(d / c.config.BlockInterval)
}

// Resolve picks the canonical block at a height from competing candidates.
// The rule is deterministic and total:
//
//  1. If a committed block at this height is already final, it wins
//     outright. Finality is the point of the rule: a final block cannot be
//     displaced by a challenger with more votes.
//  2. Otherwise the candidate with the most verified approvals wins.
//  3. Equal approvals fall to the lexicographically smallest block hash,
//     which is a total order over distinct blocks.
//
// Two competing blocks at the same height therefore resolve to the same
// winner in any order and on any run.
func (c *Chain) Resolve(height int64, candidates []*Block) (*Block, error) {
	if len(candidates) == 0 {
		return nil, fmt.Errorf("no candidates at height %d", height)
	}
	for _, cand := range candidates {
		if cand.Height != height {
			return nil, fmt.Errorf("candidate at height %d is not at the resolved height %d", cand.Height, height)
		}
	}
	if c.IsFinal(height) {
		if committed, ok := c.byHeight[height]; ok {
			return committed, nil
		}
	}
	winner := candidates[0]
	for _, cand := range candidates[1:] {
		winner = selectWinner(winner, cand)
	}
	return winner, nil
}

// selectWinner applies rules 2 and 3 to two candidates.
func selectWinner(a, b *Block) *Block {
	if bytes.Equal(a.Hash[:], b.Hash[:]) {
		return a
	}
	if aa, bb := a.ApprovalCount(), b.ApprovalCount(); aa != bb {
		if aa > bb {
			return a
		}
		return b
	}
	if bytes.Compare(a.Hash[:], b.Hash[:]) < 0 {
		return a
	}
	return b
}
