// Package encryption seals the secrets modlet must read back, such as
// provider API keys, so a database dump or backup doesn't give them away.
package encryption

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
)

const KeySize = 32

var ErrUnreadable = errors.New("sealed value can't be opened with this key")

// Cipher seals with AES-256-GCM, which authenticates as it encrypts, so a
// value sealed under another key or tampered with fails to open instead of
// yielding garbage.
type Cipher struct {
	aead cipher.AEAD
}

func NewCipher(key []byte) (*Cipher, error) {
	if len(key) != KeySize {
		return nil, fmt.Errorf("encryption key must be %d bytes, got %d", KeySize, len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Cipher{aead: aead}, nil
}

// Seal returns the nonce followed by the ciphertext. Nonces are random, which
// is safe for GCM far beyond the number of secrets modlet will ever seal.
func (c *Cipher) Seal(plaintext string) []byte {
	nonce := make([]byte, c.aead.NonceSize(), c.aead.NonceSize()+len(plaintext)+c.aead.Overhead())
	rand.Read(nonce)
	return c.aead.Seal(nonce, nonce, []byte(plaintext), nil)
}

func (c *Cipher) Open(sealed []byte) (string, error) {
	if len(sealed) < c.aead.NonceSize() {
		return "", ErrUnreadable
	}
	nonce, ciphertext := sealed[:c.aead.NonceSize()], sealed[c.aead.NonceSize():]
	plaintext, err := c.aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", ErrUnreadable
	}
	return string(plaintext), nil
}
