package aevip

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"io"

	"golang.org/x/crypto/chacha20poly1305"
)

// CryptoLayer provides dual encryption for AevIP packets
// First layer: ChaCha20-Poly1305 (fast, modern)
// Second layer: AES-256-GCM (proven, hardware-accelerated)
type CryptoLayer struct {
	primaryKey   []byte // ChaCha20 key (32 bytes)
	secondaryKey []byte // AES key (32 bytes)

	chachaAEAD cipher.AEAD
	aesAEAD    cipher.AEAD
}

// NewCryptoLayer creates a new dual encryption layer
func NewCryptoLayer(masterKey []byte) (*CryptoLayer, error) {
	if len(masterKey) < 32 {
		return nil, errors.New("master key must be at least 32 bytes")
	}

	cl := &CryptoLayer{}

	// Derive two keys from master key using SHA-256
	hash1 := sha256.Sum256(masterKey)
	cl.primaryKey = hash1[:]

	hash2 := sha256.Sum256(append(masterKey, []byte("aevip-secondary")...))
	cl.secondaryKey = hash2[:]

	// Initialize ChaCha20-Poly1305
	var err error
	cl.chachaAEAD, err = chacha20poly1305.NewX(cl.primaryKey)
	if err != nil {
		return nil, err
	}

	// Initialize AES-256-GCM
	block, err := aes.NewCipher(cl.secondaryKey)
	if err != nil {
		return nil, err
	}
	cl.aesAEAD, err = cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	return cl, nil
}

// GenerateMasterKey generates a random master key
func GenerateMasterKey() ([]byte, error) {
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	return key, nil
}

// Encrypt applies dual encryption to data
func (cl *CryptoLayer) Encrypt(plaintext []byte) ([]byte, error) {
	// First layer: ChaCha20-Poly1305
	nonce1 := make([]byte, cl.chachaAEAD.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce1); err != nil {
		return nil, err
	}

	ciphertext1 := cl.chachaAEAD.Seal(nonce1, nonce1, plaintext, nil)

	// Second layer: AES-256-GCM
	nonce2 := make([]byte, cl.aesAEAD.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce2); err != nil {
		return nil, err
	}

	ciphertext2 := cl.aesAEAD.Seal(nonce2, nonce2, ciphertext1, nil)

	return ciphertext2, nil
}

// Decrypt removes dual encryption from data
func (cl *CryptoLayer) Decrypt(ciphertext []byte) ([]byte, error) {
	// Second layer: AES-256-GCM
	if len(ciphertext) < cl.aesAEAD.NonceSize() {
		return nil, errors.New("ciphertext too short")
	}

	nonce2 := ciphertext[:cl.aesAEAD.NonceSize()]
	ciphertext2 := ciphertext[cl.aesAEAD.NonceSize():]

	plaintext1, err := cl.aesAEAD.Open(nil, nonce2, ciphertext2, nil)
	if err != nil {
		return nil, err
	}

	// First layer: ChaCha20-Poly1305
	if len(plaintext1) < cl.chachaAEAD.NonceSize() {
		return nil, errors.New("ciphertext too short after first decryption")
	}

	nonce1 := plaintext1[:cl.chachaAEAD.NonceSize()]
	ciphertext1 := plaintext1[cl.chachaAEAD.NonceSize():]

	plaintext, err := cl.chachaAEAD.Open(nil, nonce1, ciphertext1, nil)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}

// EncryptPacket encrypts a packet's payload
func (cl *CryptoLayer) EncryptPacket(pkt *Packet) error {
	if len(pkt.Payload) == 0 {
		return nil
	}

	encrypted, err := cl.Encrypt(pkt.Payload)
	if err != nil {
		return err
	}

	if len(encrypted) > MaxPayloadSize {
		return errors.New("encrypted payload exceeds maximum size")
	}

	pkt.Payload = encrypted
	pkt.SetFlag(FlagEncrypted)
	return nil
}

// DecryptPacket decrypts a packet's payload
func (cl *CryptoLayer) DecryptPacket(pkt *Packet) error {
	if !pkt.HasFlag(FlagEncrypted) {
		return nil
	}

	if len(pkt.Payload) == 0 {
		return nil
	}

	decrypted, err := cl.Decrypt(pkt.Payload)
	if err != nil {
		return err
	}

	pkt.Payload = decrypted
	pkt.ClearFlag(FlagEncrypted)
	return nil
}

// KeyRotation handles key rotation for long-lived connections
type KeyRotation struct {
	crypto   *CryptoLayer
	sequence uint64
}

// NewKeyRotation creates a new key rotation handler
func NewKeyRotation(masterKey []byte) (*KeyRotation, error) {
	crypto, err := NewCryptoLayer(masterKey)
	if err != nil {
		return nil, err
	}

	return &KeyRotation{
		crypto:   crypto,
		sequence: 0,
	}, nil
}

// RotateKeys generates new keys based on sequence number
func (kr *KeyRotation) RotateKeys() error {
	kr.sequence++

	// Derive new master key from current keys and sequence
	data := append(kr.crypto.primaryKey, kr.crypto.secondaryKey...)
	data = append(data, byte(kr.sequence>>56), byte(kr.sequence>>48),
		byte(kr.sequence>>40), byte(kr.sequence>>32),
		byte(kr.sequence>>24), byte(kr.sequence>>16),
		byte(kr.sequence>>8), byte(kr.sequence))

	hash := sha256.Sum256(data)
	newCrypto, err := NewCryptoLayer(hash[:])
	if err != nil {
		return err
	}

	kr.crypto = newCrypto
	return nil
}
