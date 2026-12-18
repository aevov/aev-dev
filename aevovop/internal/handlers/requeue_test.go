package handlers

import (
	"bytes"
	"context"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	"github.com/aevov/aevovop/internal/p2p"
	"github.com/aevov/aevovop/internal/rewards"
	"github.com/aevov/aevovop/internal/signing"
	"github.com/aevov/aevovop/internal/walletstore"
	_ "github.com/aevov/aevovop/migrations"
	"github.com/pocketbase/pocketbase"
	pbmigrations "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/models"
	"github.com/pocketbase/pocketbase/tools/migrate"
)

// bootstrapApp creates a PocketBase app on a temporary data directory and
// applies every registered migration, the same way apis.Serve leaves it
// before the OnBeforeServe hooks run.
func bootstrapApp(t *testing.T) *pocketbase.PocketBase {
	t.Helper()
	app := pocketbase.NewWithConfig(pocketbase.Config{
		DefaultDataDir:  t.TempDir(),
		DefaultDev:      false,
		HideStartBanner: true,
	})
	if err := app.Bootstrap(); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	runner, err := migrate.NewRunner(app.DB(), pbmigrations.AppMigrations)
	if err != nil {
		t.Fatalf("new migration runner: %v", err)
	}
	if _, err := runner.Up(); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
	return app
}

// insertConfirmedTransfer stores one transaction record. A null blockHeight
// argument leaves the block_height field unset, which is the state a
// confirmed transfer is in before any block carries it.
func insertConfirmedTransfer(t *testing.T, app *pocketbase.PocketBase, txID, hash string, blockHeight *int64) {
	t.Helper()
	collection, err := app.Dao().FindCollectionByNameOrId("transactions")
	if err != nil {
		t.Fatalf("transactions collection missing: %v", err)
	}
	rec := models.NewRecord(collection)
	rec.Set("transaction_id", txID)
	rec.Set("type", string(rewards.TransactionTypeTransfer))
	rec.Set("from", "AEV"+strings.Repeat("0", 40))
	rec.Set("to", "AEV"+strings.Repeat("1", 40))
	rec.Set("amount", int64(1_000_000))
	rec.Set("currency", "AQ")
	rec.Set("status", string(rewards.TransactionStatusConfirmed))
	rec.Set("hash", hash)
	rec.Set("fee", int64(1_000))
	if blockHeight != nil {
		rec.Set("block_height", *blockHeight)
	}
	if err := app.Dao().SaveRecord(rec); err != nil {
		t.Fatalf("saving transaction %s: %v", txID, err)
	}
}

// newRequeueNode builds a gossip node without starting it: NewNode gives a
// working local chain and ProduceBlock appends locally, so the inclusion
// loop can be exercised with no listener.
func newRequeueNode(t *testing.T) *p2p.Node {
	t.Helper()
	key, err := signing.GenerateKeyPair()
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	node, err := p2p.NewNode(p2p.Config{
		NodeID:          "requeue-test",
		ListenTCP:       "127.0.0.1:0",
		MasterKey:       bytes.Repeat([]byte("k"), 32),
		ProducerAddress: walletstore.DeriveAddress(hex.EncodeToString(key.Public)),
		GenesisTime:     time.Now().Add(-time.Hour),
	})
	if err != nil {
		t.Fatalf("new node: %v", err)
	}
	return node
}

// TestUnincludedConfirmedTransfersSelectsOnlyUnincluded checks the query:
// a confirmed transfer with no block height is returned whether the column
// holds 0 or null; a confirmed transfer already carried by a block and a
// pending transfer are not.
func TestUnincludedConfirmedTransfersSelectsOnlyUnincluded(t *testing.T) {
	app := bootstrapApp(t)
	height5 := int64(5)
	insertConfirmedTransfer(t, app, "tx-unincluded", strings.Repeat("a", 64), nil)
	insertConfirmedTransfer(t, app, "tx-included", strings.Repeat("b", 64), &height5)
	// A pending transfer is not confirmed, so the inclusion queue never
	// takes it even with no block height.
	pendingID := "tx-pending"
	collection, err := app.Dao().FindCollectionByNameOrId("transactions")
	if err != nil {
		t.Fatalf("transactions collection missing: %v", err)
	}
	rec := models.NewRecord(collection)
	rec.Set("transaction_id", pendingID)
	rec.Set("type", string(rewards.TransactionTypeTransfer))
	rec.Set("to", "AEV"+strings.Repeat("1", 40))
	rec.Set("amount", int64(1_000_000))
	rec.Set("currency", "AQ")
	rec.Set("status", string(rewards.TransactionStatusPending))
	rec.Set("hash", strings.Repeat("c", 64))
	rec.Set("fee", int64(1_000))
	if err := app.Dao().SaveRecord(rec); err != nil {
		t.Fatalf("saving pending transaction: %v", err)
	}

	tm := rewards.NewTransactionManager(app, rewards.NewWalletManager(app), rewards.DefaultRewardConfig())
	got, err := tm.UnincludedConfirmedTransfers(context.Background())
	if err != nil {
		t.Fatalf("UnincludedConfirmedTransfers: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d unincluded transfers, want 1: %+v", len(got), got)
	}
	if got[0].ID != "tx-unincluded" {
		t.Errorf("selected %s, want tx-unincluded", got[0].ID)
	}
	if got[0].BlockHeight != 0 {
		t.Errorf("BlockHeight = %d, want 0", got[0].BlockHeight)
	}
}

// TestRequeueUnincludedTransfersCarriesTheNextBlock is the restart path:
// a confirmed transfer whose inclusion height was lost with the previous
// process is re-queued, the next produced block carries its hash, and the
// record's block_height is written back.
func TestRequeueUnincludedTransfersCarriesTheNextBlock(t *testing.T) {
	app := bootstrapApp(t)
	txHash := strings.Repeat("ab", 32)
	insertConfirmedTransfer(t, app, "tx-requeue", txHash, nil)

	node := newRequeueNode(t)
	h := NewRewardsHandlers(app)

	if got := node.PendingLedgerTxs(); got != 0 {
		t.Fatalf("fresh node has %d queued ledger txs, want 0", got)
	}
	h.RequeueUnincludedTransfers(node)
	if got := node.PendingLedgerTxs(); got != 1 {
		t.Fatalf("queue holds %d txs after re-enqueue, want 1", got)
	}

	block, err := node.ProduceBlock(50.0, nil)
	if err != nil {
		t.Fatalf("ProduceBlock: %v", err)
	}
	if got := node.PendingLedgerTxs(); got != 0 {
		t.Errorf("queue holds %d txs after production, want 0", got)
	}

	wantHash, err := hex.DecodeString(txHash)
	if err != nil {
		t.Fatalf("bad test hash: %v", err)
	}
	var want [32]byte
	copy(want[:], wantHash)
	found := false
	for _, h := range block.TxHashes {
		if h == want {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("block at height %d does not carry the re-queued tx hash", block.Height)
	}

	rec, err := app.Dao().FindFirstRecordByFilter("transactions", "transaction_id = {:id}",
		map[string]interface{}{"id": "tx-requeue"})
	if err != nil {
		t.Fatalf("reading back tx-requeue: %v", err)
	}
	if got := rec.GetInt("block_height"); int64(got) != block.Height {
		t.Errorf("block_height = %d, want %d", got, block.Height)
	}

	// After inclusion the transfer is no longer unincluded, so a second
	// re-enqueue pass queues nothing.
	h.RequeueUnincludedTransfers(node)
	if got := node.PendingLedgerTxs(); got != 0 {
		t.Errorf("second re-enqueue queued %d txs, want 0", got)
	}
}

// TestRequeueUnincludedTransfersNilNodeIsNoop checks the ledger-only mode:
// with no chain node the call must not panic and must not queue anything.
func TestRequeueUnincludedTransfersNilNodeIsNoop(t *testing.T) {
	app := bootstrapApp(t)
	insertConfirmedTransfer(t, app, "tx-nilnode", strings.Repeat("d", 64), nil)
	h := NewRewardsHandlers(app)
	h.RequeueUnincludedTransfers(nil)
}