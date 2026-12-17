package chain

import (
	"bytes"
	"fmt"
	"time"
)

// Chain holds the selected canonical chain: the genesis block plus every
// appended block, ordered by height. It is in-memory; persistence and P2P
// arrive with units 5 and 7 of the build plan.
type Chain struct {
	config      ChainConfig
	genesisTime time.Time
	tip         *Block
	byHeight    map[int64]*Block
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
	}, nil
}

// Tip returns the highest appended block.
func (c *Chain) Tip() *Block { return c.tip }

// Get returns the canonical block at a height.
func (c *Chain) Get(height int64) (*Block, bool) {
	b, ok := c.byHeight[height]
	return b, ok
}

// Append adds a block to the canonical chain. It recomputes the merkle root
// and the block hash from the header fields and refuses a block whose stated
// values disagree, refuses a parent that is not the current tip, refuses a
// height that is not tip+1, refuses a timestamp older than the tip's, and
// refuses any block vote that does not verify.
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
	if err := ValidateProducerAddress(b.ProducerAddress); err != nil {
		return err
	}
	if got := MerkleRoot(b.TxHashes); got != b.MerkleRoot {
		return fmt.Errorf("stated merkle root does not match the recomputed root")
	}
	if got := blockDigest(b); got != b.Hash {
		return fmt.Errorf("stated block hash does not match the recomputed hash")
	}
	if got := OduCoordinate(b.Hash); got != b.OduCoordinate {
		return fmt.Errorf("stated Odu coordinate %d does not match the hash-derived %d", b.OduCoordinate, got)
	}
	if err := b.VerifyAllVotes(); err != nil {
		return err
	}
	c.tip = b
	c.byHeight[b.Height] = b
	return nil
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
