package encryption

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestSealOpensBackWithTheSameKey(t *testing.T) {
	c := newTestCipher(t, 1)
	sealed := c.Seal("sk-secret")
	if bytes.Contains(sealed, []byte("sk-secret")) {
		t.Fatalf("sealed value %q holds the plaintext", sealed)
	}
	if again := c.Seal("sk-secret"); bytes.Equal(sealed, again) {
		t.Errorf("sealing twice gave the same bytes, want a fresh nonce each time")
	}
	opened, err := c.Open(sealed)
	if err != nil || opened != "sk-secret" {
		t.Errorf("Open() = %q, %v, want sk-secret", opened, err)
	}
}

func TestOpenRejectsWhatItCantRead(t *testing.T) {
	c := newTestCipher(t, 1)
	sealed := c.Seal("sk-secret")
	tampered := bytes.Clone(sealed)
	tampered[len(tampered)-1] ^= 1

	tests := []struct {
		name   string
		cipher *Cipher
		sealed []byte
	}{
		{"another key", newTestCipher(t, 2), sealed},
		{"tampered", c, tampered},
		{"too short", c, sealed[:5]},
		{"empty", c, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := test.cipher.Open(test.sealed); !errors.Is(err, ErrUnreadable) {
				t.Errorf("Open() error = %v, want ErrUnreadable", err)
			}
		})
	}
}

func TestNewCipherNeedsA256BitKey(t *testing.T) {
	for _, size := range []int{0, 16, 31, 33} {
		if _, err := NewCipher(make([]byte, size)); err == nil || !strings.Contains(err.Error(), "32 bytes") {
			t.Errorf("NewCipher(%d bytes) error = %v, want a size error", size, err)
		}
	}
}

func newTestCipher(t *testing.T, seed byte) *Cipher {
	t.Helper()
	c, err := NewCipher(bytes.Repeat([]byte{seed}, KeySize))
	if err != nil {
		t.Fatalf("NewCipher() error = %v", err)
	}
	return c
}
