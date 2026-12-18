package chain

import "fmt"

// BlockStore persists canonical blocks. The implementation lives outside
// this package (internal/chainstore); the interface keeps internal/chain
// free of any storage dependency.
type BlockStore interface {
	// Append stores one block. An implementation must refuse a duplicate
	// height, so a block is written once.
	Append(b *Block) error
	// UpdateVotes stores the vote set of an already stored block. The row at
	// the block's height must exist, and the stored hash must still match the
	// block's: votes are not part of the block digest, so rewriting the votes
	// leaves the stored hash unchanged. An implementation refuses a missing row
	// rather than inserting one.
	UpdateVotes(b *Block) error
	// LoadAll returns every stored block ordered by height ascending.
	LoadAll() ([]*Block, error)
}

// UseStore attaches a persistence store to the chain. When the store holds
// no rows the in-memory genesis is persisted, so the next restart finds a
// height-0 row. When rows exist the chain state is replaced by them: every
// row must pass the same validation Append applies, including the parent,
// height, timestamp and hash links between consecutive rows, and the
// genesis time is recovered from the height-0 row's timestamp. A store that
// fails to load or validate leaves the chain untouched.
func (c *Chain) UseStore(s BlockStore) error {
	rows, err := s.LoadAll()
	if err != nil {
		return fmt.Errorf("loading persisted blocks: %w", err)
	}
	if len(rows) > 0 {
		if err := c.rebuild(rows); err != nil {
			return err
		}
	} else {
		if err := s.Append(c.tip); err != nil {
			return fmt.Errorf("persisting genesis block: %w", err)
		}
	}
	c.store = s
	return nil
}

// rebuild replaces the chain state with persisted rows. The rows arrive
// ordered by height ascending and must start at height 0 and link
// unbroken to the tip. Every row is header-validated; a row that fails is
// refused and the chain keeps its previous state.
func (c *Chain) rebuild(rows []*Block) error {
	if rows[0].Height != 0 {
		return fmt.Errorf("persisted chain does not start at height 0: first row is %d", rows[0].Height)
	}
	prev := rows[0]
	if err := validateHeader(prev); err != nil {
		return fmt.Errorf("persisted genesis block: %w", err)
	}
	for _, b := range rows[1:] {
		if err := validateHeader(b); err != nil {
			return fmt.Errorf("persisted block at height %d: %w", b.Height, err)
		}
		if b.Height != prev.Height+1 {
			return fmt.Errorf("persisted block at height %d does not follow height %d", b.Height, prev.Height)
		}
		if b.ParentHash != prev.Hash {
			return fmt.Errorf("persisted block at height %d does not link to its parent", b.Height)
		}
		if b.Timestamp.Before(prev.Timestamp) {
			return fmt.Errorf("persisted block at height %d predates its parent", b.Height)
		}
		prev = b
	}
	byHeight := make(map[int64]*Block, len(rows))
	byHash := make(map[[32]byte]int64, len(rows))
	for _, b := range rows {
		byHeight[b.Height] = b
		byHash[b.Hash] = b.Height
	}
	c.genesisTime = rows[0].Timestamp
	c.tip = rows[len(rows)-1]
	c.byHeight = byHeight
	c.byHash = byHash
	return nil
}

// validateHeader runs the checks Append applies to one block's own fields:
// the producer address, the recomputed merkle root and block hash, the
// hash-derived Odu coordinate, and every block vote's signature.
func validateHeader(b *Block) error {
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
	return b.VerifyAllVotes()
}

// VerifyHeader runs the same self-checks Append applies to one block's own
// fields, without reading or writing the chain. A node calls it before signing
// a decision on a block it will not append, so a vote is only ever cast over a
// hash the block itself proves: a stated hash that does not match the
// recomputed one refuses.
func VerifyHeader(b *Block) error { return validateHeader(b) }
