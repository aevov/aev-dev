package chain

import "crypto/sha256"

// MerkleRoot builds the binary merkle root over transaction hashes: pairs
// are hashed as SHA-256(left || right) and an odd last node is duplicated
// to pair with itself. The empty list roots to 32 zero bytes, so a block
// with no transactions is still a fixed-width commitment.
func MerkleRoot(hashes [][32]byte) [32]byte {
	if len(hashes) == 0 {
		return [32]byte{}
	}
	level := make([][32]byte, len(hashes))
	copy(level, hashes)
	for len(level) > 1 {
		next := make([][32]byte, 0, (len(level)+1)/2)
		for i := 0; i < len(level); i += 2 {
			left := level[i]
			right := level[i]
			if i+1 < len(level) {
				right = level[i+1]
			}
			var pair [64]byte
			copy(pair[:32], left[:])
			copy(pair[32:], right[:])
			next = append(next, sha256.Sum256(pair[:]))
		}
		level = next
	}
	return level[0]
}
