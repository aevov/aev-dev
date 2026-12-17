package signing

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// curveOrder is n, the secp256k1 group order. A secret equal to or above
// n is not canonical: SetByteSlice reduces it, so the round-trip check in
// KeyPairFromSecret must refuse it.
const curveOrderHex = "FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141"

func TestGenerateKeyPairAndVerify(t *testing.T) {
	key, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair: %v", err)
	}
	if len(key.Secret) != SecretKeyBytes {
		t.Fatalf("secret width %d, want %d", len(key.Secret), SecretKeyBytes)
	}
	if len(key.Public) != PublicKeyBytes {
		t.Fatalf("public width %d, want %d", len(key.Public), PublicKeyBytes)
	}
	digest := Digest("AEVQOIN_TEST_V1", "round-1", "validator-7", "commit")
	sig, err := Sign(key, digest)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	if len(sig) != SignatureBytes {
		t.Fatalf("signature width %d, want %d", len(sig), SignatureBytes)
	}
	if err := Verify(key.Public, digest, sig); err != nil {
		t.Fatalf("Verify of a valid signature failed: %v", err)
	}
}

func TestSignIsDeterministic(t *testing.T) {
	key, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair: %v", err)
	}
	digest := Digest("AEVQOIN_TEST_V1", "field")
	sig1, err := Sign(key, digest)
	if err != nil {
		t.Fatalf("Sign first: %v", err)
	}
	sig2, err := Sign(key, digest)
	if err != nil {
		t.Fatalf("Sign second: %v", err)
	}
	if !bytes.Equal(sig1, sig2) {
		t.Fatal("two signatures over the same digest differ; signing must be deterministic")
	}
}

func TestWrongKeyRejects(t *testing.T) {
	key, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair: %v", err)
	}
	other, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair second: %v", err)
	}
	digest := Digest("AEVQOIN_TEST_V1", "payload")
	sig, err := Sign(key, digest)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	if err := Verify(other.Public, digest, sig); err == nil {
		t.Fatal("verification succeeded under the wrong public key")
	}
}

func TestTamperedDigestRejects(t *testing.T) {
	key, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair: %v", err)
	}
	digest := Digest("AEVQOIN_TEST_V1", "payload")
	sig, err := Sign(key, digest)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	tampered := Digest("AEVQOIN_TEST_V1", "payloac")
	if err := Verify(key.Public, tampered, sig); err == nil {
		t.Fatal("verification succeeded under a tampered digest")
	}
}

func TestMalformedInputsReject(t *testing.T) {
	key, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair: %v", err)
	}
	digest := Digest("AEVQOIN_TEST_V1", "payload")
	sig, err := Sign(key, digest)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	if err := Verify(key.Public[:31], digest, sig); err == nil {
		t.Fatal("short public key accepted")
	}
	if err := Verify(key.Public, digest, sig[:63]); err == nil {
		t.Fatal("short signature accepted")
	}
	badSig := append([]byte(nil), sig...)
	badSig[10] ^= 0x01
	if err := Verify(key.Public, digest, badSig); err == nil {
		t.Fatal("flipped signature byte accepted")
	}
}

func TestNonCanonicalSecretsReject(t *testing.T) {
	order, err := hex.DecodeString(curveOrderHex)
	if err != nil {
		t.Fatalf("decoding curve order: %v", err)
	}
	cases := map[string][]byte{
		"empty":       {},
		"short":       make([]byte, 31),
		"long":        make([]byte, 33),
		"zero":        make([]byte, SecretKeyBytes),
		"curve order": order,
	}
	for name, secret := range cases {
		if _, err := KeyPairFromSecret(secret); err == nil {
			t.Fatalf("secret %q accepted", name)
		}
	}
}

func TestKeyPairFromSecretHexRoundTrip(t *testing.T) {
	key, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair: %v", err)
	}
	restored, err := KeyPairFromSecretHex(hex.EncodeToString(key.Secret))
	if err != nil {
		t.Fatalf("KeyPairFromSecretHex: %v", err)
	}
	if !bytes.Equal(restored.Public, key.Public) {
		t.Fatal("restored key pair has a different public key")
	}
	if _, err := KeyPairFromSecretHex("nothex"); err == nil {
		t.Fatal("non-hex secret accepted")
	}
}

func TestSignHexVerifyHexRoundTrip(t *testing.T) {
	key, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair: %v", err)
	}
	digest := Digest("AEVQOIN_TEST_V1", "tx", "1", "2", "3")
	sigHex, err := SignHex(key, digest)
	if err != nil {
		t.Fatalf("SignHex: %v", err)
	}
	if err := VerifyHex(hex.EncodeToString(key.Public), digest, sigHex); err != nil {
		t.Fatalf("VerifyHex of a valid signature failed: %v", err)
	}
}

func TestDigestIsInjectiveAcrossFieldSplits(t *testing.T) {
	a := Digest("AEVQOIN_TEST_V1", "ab", "c")
	b := Digest("AEVQOIN_TEST_V1", "a", "bc")
	if a == b {
		t.Fatal("field splits 'ab'+'c' and 'a'+'bc' produced the same digest")
	}
	other := Digest("AEVQOIN_TEST_V2", "ab", "c")
	if a == other {
		t.Fatal("different domain tags produced the same digest")
	}
	empty := Digest("AEVQOIN_TEST_V1")
	if a == empty {
		t.Fatal("a fieldless digest collided with a two-field digest")
	}
}
