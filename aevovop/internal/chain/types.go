// Package chain implements the WaterChain block layer: block structure,
// merkle root over transactions, Proof-of-Coherence validator selection with
// BIP-340 signed block votes, the finality rule, and the 6-second block
// cadence. Parameters come from the designated record,
// aevcoin-waterchain.md (2026-12-12): sections 2, 3, 6 and 7.
package chain

import "time"

// ChainConfig carries the WaterChain constants from the designation record.
type ChainConfig struct {
	// BlockInterval is the block cadence: 6 seconds, the lattice epoch
	// cadence (record section 2).
	BlockInterval time.Duration
	// EpochLength is 100,800 blocks, 7 days (record section 2).
	EpochLength int64
	// FinalityDepth is the number of blocks on top of a block before it is
	// final. The adopted prior art (AEVOV-WEB4-ARCHITECTURE-PAPER.md
	// section 8.2, cited in record section 3) states finality at 6 blocks;
	// the record adopts that structure with the interval and address
	// changes only.
	FinalityDepth int64
	// MinValidators and MaxValidators bound Proof-of-Coherence validator
	// selection at 3 and 21 (record section 6).
	MinValidators int
	MaxValidators int
	// MinReputation is the eligibility floor for producing and voting:
	// 30.0 on the published 0-100 scale (record section 6).
	MinReputation float64
}

// DefaultConfig returns the reference configuration from the record.
func DefaultConfig() ChainConfig {
	return ChainConfig{
		BlockInterval: 6 * time.Second,
		EpochLength:   100800,
		FinalityDepth: 6,
		MinValidators: 3,
		MaxValidators: 21,
		MinReputation: 30.0,
	}
}

const (
	// OduCoordinateCount is the size of the Odù address space: 256
	// coordinates, and every block hash determines exactly one of them
	// (record section 7). The mapping rule itself is held in the
	// implementation specification and not published; the rule used here
	// is stated in OduCoordinate below.
	OduCoordinateCount = 256

	// GenesisProducerAddress is the 20-byte account form filled with zeros,
	// used for the genesis block, which has no producer.
	GenesisProducerAddress = "AEV" + "0000000000000000000000000000000000000000"
)

// Domain tags for the canonical digests. The block and block-vote digests
// use the same length-prefixed construction as the transaction and vote
// digests in internal/signing, so no field content can imitate a separator.
const (
	BlockDomainTag     = "AEVQOIN_BLOCK_V1"
	BlockVoteDomainTag = "AEVQOIN_BLOCK_VOTE_V1"
)

// ContributionProofType names the three proof types of the adopted prior
// art block header (record section 3): Storage, Compute, Bandwidth.
type ContributionProofType string

const (
	ProofStorage   ContributionProofType = "storage"
	ProofCompute   ContributionProofType = "compute"
	ProofBandwidth ContributionProofType = "bandwidth"
)

// ContributionProof is one contribution proof in the block header. Data is
// hex-encoded proof bytes.
type ContributionProof struct {
	Type ContributionProofType `json:"type"`
	Data string                `json:"data"`
}

// BlockVote is one validator's signed approval or rejection of a block. The
// signature is BIP-340 over blockVoteDigest, which binds the block hash,
// the validator id, the decision and the signer's public key, so a vote
// cannot be moved to another block, another validator or another decision.
type BlockVote struct {
	ValidatorID string `json:"validator_id"`
	Decision    string `json:"decision"` // "approve" or "reject"
	Signature   string `json:"signature"`
	PublicKey   string `json:"public_key"` // x-only, hex
}

// Block decisions for a block vote.
const (
	VoteApprove = "approve"
	VoteReject  = "reject"
)

// Block is one WaterChain block. The header fields are those adopted from
// the prior art structure in record section 3 — a contribution score, a
// 20-byte producer address, and typed contribution proofs — under the
// record's own interval and address property.
type Block struct {
	Height            int64               `json:"height"`
	ParentHash        [32]byte            `json:"parent_hash"`
	Timestamp         time.Time           `json:"timestamp"`
	MerkleRoot        [32]byte            `json:"merkle_root"`
	TxHashes          [][32]byte          `json:"tx_hashes"`
	ProducerAddress   string              `json:"producer_address"`
	ContributionScore float64             `json:"contribution_score"`
	Proofs            []ContributionProof `json:"proofs"`
	Hash              [32]byte            `json:"hash"`
	OduCoordinate     int                 `json:"odu_coordinate"`
	Votes             []BlockVote         `json:"votes,omitempty"`
}
