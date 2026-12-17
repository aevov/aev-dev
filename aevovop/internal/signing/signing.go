// Package signing provides the BIP-340 Schnorr signature layer over
// secp256k1 for AevQoin transactions and consensus votes, per the
// designated record. Curve arithmetic lives here in Go; the Aifa/QLVM
// layer signs ordered action traces over these digests and never
// replaces curve signing.
package signing

import (
	crand "crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"

	"github.com/btcsuite/btcd/btcec/v2/schnorr"
	secp "github.com/decred/dcrd/dcrec/secp256k1/v4"
)

const (
	// SecretKeyBytes is the width of a secp256k1 secret scalar.
	SecretKeyBytes = 32
	// PublicKeyBytes is the width of a BIP-340 x-only public key.
	PublicKeyBytes = 32
	// SignatureBytes is the width of a BIP-340 signature.
	SignatureBytes = 64

	// fieldSep separates length-prefixed fields in a canonical digest so
	// no field content can imitate a separator.
	fieldSep = 0x1f
)

// KeyPair holds a BIP-340 key: the 32-byte secret scalar and the 32-byte
// x-only public key derived from it.
type KeyPair struct {
	Secret []byte
	Public []byte
}

// GenerateKeyPair creates a new key pair from the system CSPRNG.
func GenerateKeyPair() (*KeyPair, error) {
	priv, err := secp.GeneratePrivateKeyFromRand(crand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generating key: %w", err)
	}
	return keyPairFromPriv(priv), nil
}

// KeyPairFromSecret builds a key pair from a 32-byte secret scalar. It
// refuses secrets that are empty, all-zero, or not a canonical scalar
// below the curve order: SetByteSlice reduces modulo n, so a reduced
// round-trip proves the input was not a valid secret key.
func KeyPairFromSecret(secret []byte) (*KeyPair, error) {
	if len(secret) != SecretKeyBytes {
		return nil, fmt.Errorf("secret key must be %d bytes, got %d", SecretKeyBytes, len(secret))
	}
	var scalar secp.ModNScalar
	scalar.SetByteSlice(secret)
	var roundTrip [SecretKeyBytes]byte
	scalar.PutBytes(&roundTrip)
	if roundTrip != [SecretKeyBytes]byte(secret) {
		return nil, fmt.Errorf("secret key is not a canonical scalar below the curve order")
	}
	if isZeroBytes(roundTrip) {
		return nil, fmt.Errorf("secret key is zero")
	}
	priv := secp.NewPrivateKey(&scalar)
	return keyPairFromPriv(priv), nil
}

// KeyPairFromSecretHex parses a hex-encoded secret and builds the pair.
func KeyPairFromSecretHex(hexSecret string) (*KeyPair, error) {
	secret, err := hex.DecodeString(hexSecret)
	if err != nil {
		return nil, fmt.Errorf("secret key is not valid hex: %w", err)
	}
	return KeyPairFromSecret(secret)
}

func keyPairFromPriv(priv *secp.PrivateKey) *KeyPair {
	pub := priv.PubKey()
	return &KeyPair{
		Secret: priv.Serialize(),
		Public: schnorr.SerializePubKey(pub),
	}
}

func isZeroBytes(b [SecretKeyBytes]byte) bool {
	for _, v := range b {
		if v != 0 {
			return false
		}
	}
	return true
}

// Digest builds the 32-byte signing message for a canonical payload. The
// domain tag separates schemes, and every field is length-prefixed, so
// two different field tuples can never produce the same digest.
func Digest(domainTag string, fields ...string) [32]byte {
	h := sha256.New()
	h.Write([]byte(domainTag))
	h.Write([]byte{fieldSep})
	for _, f := range fields {
		h.Write([]byte(strconv.Itoa(len(f))))
		h.Write([]byte{fieldSep})
		h.Write([]byte(f))
		h.Write([]byte{fieldSep})
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

// Sign produces a 64-byte BIP-340 signature over the digest. Signing is
// deterministic: the nonce derives from the secret key and the message,
// so the same key and digest always yield the same signature.
func Sign(key *KeyPair, digest [32]byte) ([]byte, error) {
	pk, err := keyPairFromSecretInternal(key.Secret)
	if err != nil {
		return nil, err
	}
	sig, err := schnorr.Sign(pk, digest[:])
	if err != nil {
		return nil, fmt.Errorf("signing: %w", err)
	}
	return sig.Serialize(), nil
}

func keyPairFromSecretInternal(secret []byte) (*secp.PrivateKey, error) {
	_, err := KeyPairFromSecret(secret)
	if err != nil {
		return nil, err
	}
	var scalar secp.ModNScalar
	scalar.SetByteSlice(secret)
	return secp.NewPrivateKey(&scalar), nil
}

// Verify checks a 64-byte signature against the x-only public key and
// the digest. It returns nil on success.
func Verify(public []byte, digest [32]byte, sig []byte) error {
	if len(public) != PublicKeyBytes {
		return fmt.Errorf("public key must be %d bytes, got %d", PublicKeyBytes, len(public))
	}
	if len(sig) != SignatureBytes {
		return fmt.Errorf("signature must be %d bytes, got %d", SignatureBytes, len(sig))
	}
	pub, err := schnorr.ParsePubKey(public)
	if err != nil {
		return fmt.Errorf("invalid public key: %w", err)
	}
	parsed, err := schnorr.ParseSignature(sig)
	if err != nil {
		return fmt.Errorf("invalid signature: %w", err)
	}
	if !parsed.Verify(digest[:], pub) {
		return fmt.Errorf("signature verification failed")
	}
	return nil
}

// SignHex signs a digest and returns the signature as hex.
func SignHex(key *KeyPair, digest [32]byte) (string, error) {
	sig, err := Sign(key, digest)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(sig), nil
}

// VerifyHex checks hex-encoded public key and signature bytes.
func VerifyHex(publicHex string, digest [32]byte, sigHex string) error {
	public, err := hex.DecodeString(publicHex)
	if err != nil {
		return fmt.Errorf("public key is not valid hex: %w", err)
	}
	sig, err := hex.DecodeString(sigHex)
	if err != nil {
		return fmt.Errorf("signature is not valid hex: %w", err)
	}
	return Verify(public, digest, sig)
}
