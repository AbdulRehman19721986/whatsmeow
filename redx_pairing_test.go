package whatsmeow

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"testing"

	"golang.org/x/crypto/pbkdf2"
)

func TestNormalizeREDXPairingCode(t *testing.T) {
	valid := []struct{ input, want string }{
		{"", "REDXMINI"},
		{"  redxmini  ", "REDXMINI"},
		{"a1b2c3d4", "A1B2C3D4"},
	}
	for _, tt := range valid {
		got, err := normalizeREDXPairingCode(tt.input)
		if err != nil || got != tt.want {
			t.Fatalf("normalizeREDXPairingCode(%q) = %q, %v; want %q", tt.input, got, err, tt.want)
		}
	}
	for _, invalid := range []string{"short", "123456789", "ABCD-123", "ÄBCDEFGH", "ABCDEFG "} {
		if _, err := normalizeREDXPairingCode(invalid); err == nil {
			t.Errorf("normalizeREDXPairingCode(%q) unexpectedly succeeded", invalid)
		}
	}
}

func TestGenerateCompanionEphemeralKeyWithREDXCode(t *testing.T) {
	code, err := normalizeREDXPairingCode("redxmini")
	if err != nil {
		t.Fatal(err)
	}
	keyPair, wrapped, code := generateCompanionEphemeralKeyWithCode(code)
	if code != "REDXMINI" {
		t.Fatalf("generated code = %q, want REDXMINI", code)
	}
	if len(wrapped) != 80 {
		t.Fatalf("wrapped ephemeral key length = %d, want 80", len(wrapped))
	}
	key := pbkdf2.Key([]byte(code), wrapped[:32], 2<<16, 32, sha256.New)
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	decrypted := make([]byte, 32)
	cipher.NewCTR(block, wrapped[32:48]).XORKeyStream(decrypted, wrapped[48:80])
	if !bytes.Equal(decrypted, keyPair.Pub[:]) {
		t.Fatal("custom-code wrapped public key did not decrypt to the original key")
	}
}
