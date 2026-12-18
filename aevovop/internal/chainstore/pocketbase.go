// Package chainstore persists the WaterChain canonical blocks in the
// PocketBase SQLite database, on the same volume that already holds the
// wallet ledger. It implements chain.BlockStore, so internal/chain stays
// free of any storage dependency: the interface names Append and LoadAll,
// this file backs them with a chain_blocks collection.
//
// Each row stores the whole block as JSON in the "block" field and repeats
// the height and hash as indexed columns. Storing the block verbatim keeps
// the round trip exact — the bytes that go in are the bytes that come back —
// while the height and hash columns let the database enforce uniqueness and
// let a query order blocks by height without parsing any JSON.
package chainstore

import (
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/aevov/aevovop/internal/chain"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/models"
)

// CollectionName is the PocketBase collection holding canonical blocks.
const CollectionName = "chain_blocks"

// PocketBaseStore is a chain.BlockStore backed by the chain_blocks
// collection of a running PocketBase app.
type PocketBaseStore struct {
	app *pocketbase.PocketBase
}

// NewPocketBaseStore wraps a PocketBase app as a block store.
func NewPocketBaseStore(app *pocketbase.PocketBase) *PocketBaseStore {
	return &PocketBaseStore{app: app}
}

// Append stores one block. A height that is already present is refused here,
// so a block is written once: the check runs before the save because the
// collection's unique index is not enforced on this dao write path (measured:
// a second row at the same height saved without error). The chain itself also
// refuses a block whose height is not tip+1, so this guard is the store
// upholding its own contract rather than the only line of defence.
func (s *PocketBaseStore) Append(b *chain.Block) error {
	existing, err := s.app.Dao().FindFirstRecordByFilter(
		CollectionName, "height = {:height}",
		map[string]interface{}{"height": b.Height})
	if err == nil && existing != nil {
		return fmt.Errorf("block at height %d is already stored", b.Height)
	}

	raw, err := json.Marshal(b)
	if err != nil {
		return fmt.Errorf("encoding block at height %d: %w", b.Height, err)
	}

	collection, err := s.app.Dao().FindCollectionByNameOrId(CollectionName)
	if err != nil {
		return fmt.Errorf("chain_blocks collection missing: %w", err)
	}

	record := models.NewRecord(collection)
	record.Set("height", b.Height)
	record.Set("hash", hex.EncodeToString(b.Hash[:]))
	record.Set("block", string(raw))

	if err := s.app.Dao().SaveRecord(record); err != nil {
		return fmt.Errorf("storing block at height %d: %w", b.Height, err)
	}
	return nil
}

// UpdateVotes rewrites the stored block row with a new vote set. The row at the
// block's height must already exist and its stored hash must still match the
// block: votes are not part of the block digest, so the hash column is unchanged
// by this write, and a row that disagrees with the block is refused rather than
// overwritten. A missing height is refused, never inserted.
func (s *PocketBaseStore) UpdateVotes(b *chain.Block) error {
	record, err := s.app.Dao().FindFirstRecordByFilter(
		CollectionName, "height = {:height}",
		map[string]interface{}{"height": b.Height})
	if err != nil || record == nil {
		return fmt.Errorf("no stored block at height %d to update votes on", b.Height)
	}
	if got := record.GetString("hash"); got != hex.EncodeToString(b.Hash[:]) {
		return fmt.Errorf("stored hash at height %d is %s, block hash is %s", b.Height, got, hex.EncodeToString(b.Hash[:]))
	}

	raw, err := json.Marshal(b)
	if err != nil {
		return fmt.Errorf("encoding block at height %d: %w", b.Height, err)
	}
	record.Set("block", string(raw))
	if err := s.app.Dao().SaveRecord(record); err != nil {
		return fmt.Errorf("storing votes at height %d: %w", b.Height, err)
	}
	return nil
}

// LoadAll returns every stored block ordered by height ascending. A row
// whose stored JSON does not decode, or whose decoded height disagrees with
// its indexed column, is refused rather than silently skipped: a store that
// cannot be read whole is not a chain that can be trusted.
func (s *PocketBaseStore) LoadAll() ([]*chain.Block, error) {
	records, err := s.app.Dao().FindRecordsByFilter(
		CollectionName, "height >= 0", "height", 0, 0, nil)
	if err != nil {
		return nil, fmt.Errorf("reading chain_blocks: %w", err)
	}

	blocks := make([]*chain.Block, 0, len(records))
	for _, rec := range records {
		var b chain.Block
		if err := json.Unmarshal([]byte(rec.GetString("block")), &b); err != nil {
			return nil, fmt.Errorf("decoding stored block at height %d: %w", rec.GetInt("height"), err)
		}
		if int64(b.Height) != int64(rec.GetInt("height")) {
			return nil, fmt.Errorf("stored block at height %d decodes to height %d", rec.GetInt("height"), b.Height)
		}
		blocks = append(blocks, &b)
	}
	return blocks, nil
}
