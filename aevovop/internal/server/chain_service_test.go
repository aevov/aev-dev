package server

import (
	"strings"
	"testing"
	"time"
)

// identityEnv holds every environment variable sharedIdentityError reads. A
// test that leaves one inherited from the host would grade the host's
// configuration instead of the case it names, so each test clears all of them.
var identityEnv = []string{
	"AEVQOIN_PEERS",
	"AEVQOIN_GENESIS_TIME",
	"AEVQOIN_MASTER_KEY",
	"AEVQOIN_NODE_ID",
	"AEVQOIN_PRODUCER_ADDRESS",
	"AEVQOIN_LISTEN_TCP",
	"AEVQOIN_LISTEN_UDP",
}

func clearIdentityEnv(t *testing.T) {
	t.Helper()
	for _, k := range identityEnv {
		t.Setenv(k, "")
	}
}

// setIdentity writes the shared-identity environment for one build. Keys are
// written in the order given so a caller can see which values a case changes.
func setIdentity(t *testing.T, env map[string]string) {
	t.Helper()
	clearIdentityEnv(t)
	for k, v := range env {
		t.Setenv(k, v)
	}
}

// testProducerAddress is a valid 20-byte account: "AEV" plus exactly 40 hex
// characters. Built from a repeated literal so the width is counted, not typed.
func testProducerAddress() string {
	return "AEV" + strings.Repeat("0123456789abcdef", 2) + "01234567"
}

// testMasterKeyHex is 32 bytes of hex, the width p2p.NewNode requires.
func testMasterKeyHex() string {
	return strings.Repeat("ab", 32)
}

const testGenesisTime = "2026-12-18T00:00:00Z"

// fullSharedIdentity is the complete configured set every guard case starts
// from and then removes one value from.
func fullSharedIdentity() map[string]string {
	return map[string]string{
		"AEVQOIN_PEERS":            "10.0.0.2:7001,10.0.0.3:7001",
		"AEVQOIN_GENESIS_TIME":     testGenesisTime,
		"AEVQOIN_MASTER_KEY":       testMasterKeyHex(),
		"AEVQOIN_NODE_ID":          "aevqoin-validator-a",
		"AEVQOIN_PRODUCER_ADDRESS": testProducerAddress(),
	}
}

// TestNewChainServiceRefusesUnsharedIdentity grades the guard: a node that names
// peers must not proceed on an identity this process invented. Each row removes
// one usable value and the error must name the variable that is missing, so an
// operator reading the log knows which line of the deploy configuration to fix.
func TestNewChainServiceRefusesUnsharedIdentity(t *testing.T) {
	cases := []struct {
		name     string
		omit     string
		override map[string]string
		wantErr  string
	}{
		{
			name:    "no genesis time",
			omit:    "AEVQOIN_GENESIS_TIME",
			wantErr: "AEVQOIN_GENESIS_TIME",
		},
		{
			name:     "genesis time not RFC3339",
			omit:     "AEVQOIN_GENESIS_TIME",
			override: map[string]string{"AEVQOIN_GENESIS_TIME": "December 18, 2026"},
			wantErr:  "AEVQOIN_GENESIS_TIME",
		},
		{
			name:    "no master key",
			omit:    "AEVQOIN_MASTER_KEY",
			wantErr: "AEVQOIN_MASTER_KEY",
		},
		{
			name:     "master key not hex",
			omit:     "AEVQOIN_MASTER_KEY",
			override: map[string]string{"AEVQOIN_MASTER_KEY": "not-hex-at-all"},
			wantErr:  "AEVQOIN_MASTER_KEY",
		},
		{
			name:     "master key sixteen bytes",
			omit:     "AEVQOIN_MASTER_KEY",
			override: map[string]string{"AEVQOIN_MASTER_KEY": strings.Repeat("ab", 16)},
			wantErr:  "AEVQOIN_MASTER_KEY",
		},
		{
			name:    "no node id",
			omit:    "AEVQOIN_NODE_ID",
			wantErr: "AEVQOIN_NODE_ID",
		},
		{
			name:    "no producer address",
			omit:    "AEVQOIN_PRODUCER_ADDRESS",
			wantErr: "AEVQOIN_PRODUCER_ADDRESS",
		},
		{
			name:     "producer address forty-four characters",
			omit:     "AEVQOIN_PRODUCER_ADDRESS",
			override: map[string]string{"AEVQOIN_PRODUCER_ADDRESS": "AEV" + strings.Repeat("0123456789", 4) + "a"},
			wantErr:  "AEVQOIN_PRODUCER_ADDRESS",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := fullSharedIdentity()
			if _, overridden := tc.override[tc.omit]; !overridden {
				delete(env, tc.omit)
			}
			for k, v := range tc.override {
				env[k] = v
			}
			setIdentity(t, env)

			svc, err := NewChainService()
			if err == nil {
				t.Fatalf("NewChainService accepted a set with no usable %s; the guard did not fire", tc.omit)
			}
			if svc != nil {
				t.Fatalf("NewChainService returned a service alongside error %v", err)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("error does not name %s: %v", tc.wantErr, err)
			}
		})
	}
}

// TestNewChainServiceSoloNodeNeedsNoSharedIdentity is the zero row: with no
// peers the guard returns nil, so a local run keeps its per-process defaults.
// Without this row the guard could refuse every node and the rows above would
// still pass.
func TestNewChainServiceSoloNodeNeedsNoSharedIdentity(t *testing.T) {
	clearIdentityEnv(t)

	svc, err := NewChainService()
	if err != nil {
		t.Fatalf("solo node refused: %v", err)
	}
	if svc.Node() == nil {
		t.Fatal("solo node built a nil node")
	}
	if got := svc.Node().NodeID(); got != "aevqoin-local" {
		t.Errorf("solo node id = %q, want the local default", got)
	}
}

// TestNewChainServiceWithFullSharedIdentity builds a node from the complete
// configured set, and reads back the values the environment carried rather than
// defaults the process chose.
func TestNewChainServiceWithFullSharedIdentity(t *testing.T) {
	setIdentity(t, fullSharedIdentity())

	svc, err := NewChainService()
	if err != nil {
		t.Fatalf("NewChainService refused a complete shared identity: %v", err)
	}

	node := svc.Node()
	if got := node.NodeID(); got != "aevqoin-validator-a" {
		t.Errorf("node id = %q, want the configured value", got)
	}

	genesis, ok := node.BlockAtHeight(0)
	if !ok {
		t.Fatal("node has no height-0 block")
	}
	if genesis.Height != 0 {
		t.Errorf("genesis height = %d, want 0", genesis.Height)
	}
	want := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)
	if !genesis.Timestamp.Equal(want) {
		t.Errorf("genesis timestamp = %s, want %s", genesis.Timestamp, want)
	}
}

// TestSharedGenesisTimeFixesTheHeightZeroHash reads the property the guard
// protects: two nodes that share a genesis time reach the same height-0 hash
// whatever their node ids, because the block digest signs the instant and not
// the identity. The control varies only the genesis time by seven seconds and
// reads a different hash, which is the divergence two machines produce when
// each stamps its own start time.
func TestSharedGenesisTimeFixesTheHeightZeroHash(t *testing.T) {
	hashAt := func(nodeID, genesisTime string) [32]byte {
		env := fullSharedIdentity()
		env["AEVQOIN_NODE_ID"] = nodeID
		env["AEVQOIN_GENESIS_TIME"] = genesisTime
		setIdentity(t, env)

		svc, err := NewChainService()
		if err != nil {
			t.Fatalf("NewChainService for %s: %v", nodeID, err)
		}
		genesis, ok := svc.Node().BlockAtHeight(0)
		if !ok {
			t.Fatalf("node %s has no height-0 block", nodeID)
		}
		return genesis.Hash
	}

	first := hashAt("validator-a", testGenesisTime)
	second := hashAt("validator-b", testGenesisTime)
	control := hashAt("validator-a", "2026-12-18T00:00:07Z")

	if first != second {
		t.Errorf("nodes sharing a genesis time reached different height-0 hashes: %x vs %x", first, second)
	}
	if first == control {
		t.Error("height-0 hash did not change when the genesis time changed by seven seconds, so the digest does not commit to it")
	}
}
