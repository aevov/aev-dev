package consensus

import (
	"encoding/hex"
	"testing"

	"github.com/aevov/aevovop/internal/signing"
)

func signVote(t *testing.T, key *signing.KeyPair, req *VoteRequest, validatorID string) *VoteRequest {
	t.Helper()
	sig, err := signing.SignHex(key, voteDigest(req.RoundID, validatorID, req.Decision, req.Confidence, req.Reasoning))
	if err != nil {
		t.Fatalf("SignHex: %v", err)
	}
	req.Signature = sig
	req.PublicKey = hex.EncodeToString(key.Public)
	return req
}

func TestSignedVoteVerifies(t *testing.T) {
	key, err := signing.GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair: %v", err)
	}
	req := &VoteRequest{
		RoundID:    "round-abc",
		Decision:   VoteApprove,
		Confidence: 0.95,
		Reasoning:  "pattern matches reference",
	}
	signVote(t, key, req, "validator-1")

	if err := signing.VerifyHex(req.PublicKey, voteDigest(req.RoundID, "validator-1", req.Decision, req.Confidence, req.Reasoning), req.Signature); err != nil {
		t.Fatalf("verification of a signed vote failed: %v", err)
	}
}

func TestVoteWrongValidatorRejects(t *testing.T) {
	key, err := signing.GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair: %v", err)
	}
	req := signVote(t, key, &VoteRequest{
		RoundID:    "round-abc",
		Decision:   VoteApprove,
		Confidence: 0.9,
	}, "validator-1")

	// The engine verifies under the authenticated validator ID; presenting
	// the same signature as validator-2 must fail.
	if err := signing.VerifyHex(req.PublicKey, voteDigest(req.RoundID, "validator-2", req.Decision, req.Confidence, req.Reasoning), req.Signature); err == nil {
		t.Fatal("a vote signature verified under a different validator ID")
	}
}

func TestVoteTamperedConfidenceRejects(t *testing.T) {
	key, err := signing.GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair: %v", err)
	}
	req := signVote(t, key, &VoteRequest{
		RoundID:    "round-abc",
		Decision:   VoteApprove,
		Confidence: 0.9,
	}, "validator-1")

	if err := signing.VerifyHex(req.PublicKey, voteDigest(req.RoundID, "validator-1", req.Decision, 1.0, req.Reasoning), req.Signature); err == nil {
		t.Fatal("a vote verified with its confidence raised to 1.0 after signing")
	}
}

func TestVoteTamperedDecisionRejects(t *testing.T) {
	key, err := signing.GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair: %v", err)
	}
	req := signVote(t, key, &VoteRequest{
		RoundID:    "round-abc",
		Decision:   VoteReject,
		Confidence: 0.8,
	}, "validator-1")

	if err := signing.VerifyHex(req.PublicKey, voteDigest(req.RoundID, "validator-1", VoteApprove, req.Confidence, req.Reasoning), req.Signature); err == nil {
		t.Fatal("a reject vote verified as an approve vote after the decision was edited")
	}
}

func TestVoteDigestBindsRound(t *testing.T) {
	d1 := voteDigest("round-a", "validator-1", VoteApprove, 0.9, "")
	d2 := voteDigest("round-b", "validator-1", VoteApprove, 0.9, "")
	if d1 == d2 {
		t.Fatal("the same vote in two rounds produced the same digest; a signature would replay across rounds")
	}
}

func TestVoteConfidenceFormattingIsCanonical(t *testing.T) {
	// 0.1 + 0.2 must render as "0.3", not a long binary expansion, so
	// signing and verification compute identical bytes.
	d := voteDigest("round-a", "validator-1", VoteApprove, 0.1+0.2, "")
	if d != voteDigest("round-a", "validator-1", VoteApprove, 0.3, "") {
		t.Fatal("0.1+0.2 and 0.3 produced different digests")
	}
}
