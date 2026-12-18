package p2p

import (
	"errors"
	"sync"
)

// Mempool holds transactions received but not yet included in a block.
// Entries are keyed by transaction hash; duplicates are refused.
type Mempool struct {
	mu    sync.Mutex
	order []Tx
	index map[[32]byte]struct{}
}

func NewMempool() *Mempool {
	return &Mempool{index: make(map[[32]byte]struct{})}
}

// Add stores tx unless its hash is already present.
func (m *Mempool) Add(tx Tx) error {
	h := TxHash(tx)

	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.index[h]; ok {
		return errors.New("transaction already in mempool")
	}
	m.index[h] = struct{}{}
	m.order = append(m.order, tx)
	return nil
}

// Take removes and returns up to max transactions in arrival order.
func (m *Mempool) Take(max int) []Tx {
	m.mu.Lock()
	defer m.mu.Unlock()

	if max <= 0 || max > len(m.order) {
		max = len(m.order)
	}
	taken := make([]Tx, max)
	copy(taken, m.order[:max])
	m.order = m.order[max:]
	for _, tx := range taken {
		delete(m.index, TxHash(tx))
	}
	return taken
}

// RemoveHash drops a transaction by hash if present.
func (m *Mempool) RemoveHash(h [32]byte) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.index[h]; !ok {
		return
	}
	delete(m.index, h)
	kept := m.order[:0]
	for _, tx := range m.order {
		if TxHash(tx) != h {
			kept = append(kept, tx)
		}
	}
	m.order = kept
}

// Count returns the number of mempool entries.
func (m *Mempool) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.order)
}

// Snapshot returns a copy of the pending transactions in arrival order
// without removing them.
func (m *Mempool) Snapshot() []Tx {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Tx, len(m.order))
	copy(out, m.order)
	return out
}
