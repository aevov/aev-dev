package chain

import (
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/aevov/aevovop/internal/signing"
)

// NewBlock builds a block from its header fields: it computes the merkle
// root over the transaction hashes, then the block hash and the Odù
// coordinate. Nothing here is trusted later; Append recomputes both.
func NewBlock(height int64, parentHash [32]byte, timestamp time.Time, txHashes [][32]byte, producerAddress string, contributionScore float64, proofs []ContributionProof) (*Block, error) {
	if err := ValidateProducerAddress(producerAddress); err != nil {
		return nil, err
	}
	b := &Block{
		Height:            height,
		ParentHash:        parentHash,
		Timestamp:         timestamp,
		MerkleRoot:        MerkleRoot(txHashes),
		TxHashes:          txHashes,
		ProducerAddress:   producerAddress,
		ContributionScore: contributionScore,
		Proofs:            proofs,
	}
	b.Hash = blockDigest(b)
	b.OduCoordinate = OduCoordinate(b.Hash)
	return b, nil
}

// blockDigest is the canonical 32-byte signing message for a block header:
// domain tag, then every field length-prefixed. The timestamp enters as
// Unix nanoseconds in decimal, so two blocks at the same instant hash the
// same regardless of their time.Local offsets. Votes are not part of the
// digest: they are signed over the finished block hash.
func blockDigest(b *Block) [32]byte {
	fields := []string{
		strconv.FormatInt(b.Height, 10),
		hex.EncodeToString(b.ParentHash[:]),
		strconv.FormatInt(b.Timestamp.UnixNano(), 10),
		hex.EncodeToString(b.MerkleRoot[:]),
		b.ProducerAddress,
		strconv.FormatFloat(b.ContributionScore, 'f', -1, 64),
	}
	for _, p := range b.Proofs {
		fields = append(fields, string(p.Type), p.Data)
	}
	return signing.Digest(BlockDomainTag, fields...)
}

// OduCoordinate maps a block hash to exactly one of the 256 Odù
// coordinates (record section 7). The mapping is deterministic and needs no
// additional input. The published record holds the mapping rule and bit
// layout in the implementation specification; the rule used here is the
// final byte of the hash, which spans 0-255 exactly.
func OduCoordinate(hash [32]byte) int {
	return int(hash[31])
}

// ValidateProducerAddress checks the 20-byte account form: the "AEV" prefix
// followed by 40 hex characters (record section 2, address width 20 bytes).
func ValidateProducerAddress(address string) error {
	if len(address) != 43 || !strings.HasPrefix(address, "AEV") {
		return fmt.Errorf("producer address must be AEV plus 40 hex characters, got %q", address)
	}
	if _, err := hex.DecodeString(address[3:]); err != nil {
		return fmt.Errorf("producer address is not valid hex: %w", err)
	}
	return nil
}

// blockVoteDigest is the canonical signing message for one validator's vote
// on a finished block. The public key is a field, so a signature cannot be
// moved to a different validator identity.
func blockVoteDigest(hash [32]byte, validatorID, decision, publicKeyHex string) [32]byte {
	return signing.Digest(BlockVoteDomainTag,
		hex.EncodeToString(hash[:]),
		validatorID,
		decision,
		publicKeyHex,
	)
}

// SignBlockVote signs a decision on the block hash with a BIP-340 key and
// returns the vote. The digest binds the block hash, validator id, decision
// and public key.
func SignBlockVote(key *signing.KeyPair, hash [32]byte, validatorID, decision string) (BlockVote, error) {
	if decision != VoteApprove && decision != VoteReject {
		return BlockVote{}, fmt.Errorf("block vote decision must be %q or %q, got %q", VoteApprove, VoteReject, decision)
	}
	pubHex := hex.EncodeToString(key.Public)
	sigHex, err := signing.SignHex(key, blockVoteDigest(hash, validatorID, decision, pubHex))
	if err != nil {
		return BlockVote{}, err
	}
	return BlockVote{
		ValidatorID: validatorID,
		Decision:    decision,
		Signature:   sigHex,
		PublicKey:   pubHex,
	}, nil
}

// VerifyVote checks one block vote's BIP-340 signature over the canonical
// digest. It returns nil when the vote is authentic.
func VerifyVote(hash [32]byte, vote BlockVote) error {
	if vote.Decision != VoteApprove && vote.Decision != VoteReject {
		return fmt.Errorf("block vote decision must be %q or %q, got %q", VoteApprove, VoteReject, vote.Decision)
	}
	return signing.VerifyHex(vote.PublicKey, blockVoteDigest(hash, vote.ValidatorID, vote.Decision, vote.PublicKey), vote.Signature)
}

// ApprovalCount returns the number of votes on the block that verify
// cryptographically and carry the approve decision. Votes that fail
// verification never count, so an unauthenticated block has zero approvals.
func (b *Block) ApprovalCount() int {
	count := 0
	for _, v := range b.Votes {
		if v.Decision == VoteApprove && VerifyVote(b.Hash, v) == nil {
			count++
		}
	}
	return count
}

// VerifyAllVotes checks every vote on the block and returns an error naming
// the first that fails. A block is not appendable with an unauthenticated
// vote attached.
func (b *Block) VerifyAllVotes() error {
	for i, v := range b.Votes {
		if err := VerifyVote(b.Hash, v); err != nil {
			return fmt.Errorf("vote %d (%s) failed verification: %w", i, v.ValidatorID, err)
		}
	}
	return nil
}
