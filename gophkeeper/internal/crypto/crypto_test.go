package crypto

import (
	"bytes"
	"testing"
)

func TestDeriveKey(t *testing.T) {
	password := "testpassword"
	key := DeriveKey(password, nil)

	if len(key) != 32 {
		t.Errorf("expected key length of 32, but got %d", len(key))
	}
}

func TestEncryptDecrypt(t *testing.T) {
	password := "supersecret"
	key := DeriveKey(password, nil)
	plaintext := []byte("this is a very secret message")

	t.Run("successful encryption-decryption", func(t *testing.T) {
		ciphertext, err := Encrypt(plaintext, key)
		if err != nil {
			t.Fatalf("encryption failed: %v", err)
		}

		decrypted, err := Decrypt(ciphertext, key)
		if err != nil {
			t.Fatalf("decryption failed: %v", err)
		}

		if !bytes.Equal(plaintext, decrypted) {
			t.Errorf("decrypted text does not match original plaintext. got: %s, want: %s", decrypted, plaintext)
		}
	})

	t.Run("decryption with wrong key", func(t *testing.T) {
		wrongPassword := "wrongpassword"
		wrongKey := DeriveKey(wrongPassword, nil)

		ciphertext, err := Encrypt(plaintext, key)
		if err != nil {
			t.Fatalf("encryption failed: %v", err)
		}

		_, err = Decrypt(ciphertext, wrongKey)
		if err == nil {
			t.Error("expected decryption to fail with wrong key, but it succeeded")
		}
	})

	t.Run("tampered ciphertext", func(t *testing.T) {
		ciphertext, err := Encrypt(plaintext, key)
		if err != nil {
			t.Fatalf("encryption failed: %v", err)
		}

		// Повредим шифротекст
		ciphertext[len(ciphertext)-1] ^= 0xff

		_, err = Decrypt(ciphertext, key)
		if err == nil {
			t.Error("expected decryption to fail with tampered ciphertext, but it succeeded")
		}
	})
}
