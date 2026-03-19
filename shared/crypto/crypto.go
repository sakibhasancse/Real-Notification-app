package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

// encryptionKey is loaded once from the environment.
var encryptionKey []byte

func init() {
	key := os.Getenv("PROVIDER_ENCRYPTION_KEY")
	if key == "" {
		// Fallback dev key — 32 bytes ASCII (NOT for production)
		key = "dev-insecure-key-change-in-prod!!"
	}
	// Pad or trim to exactly 32 bytes
	bKey := []byte(key)
	if len(bKey) < 32 {
		padded := make([]byte, 32)
		copy(padded, bKey)
		bKey = padded
	}
	encryptionKey = bKey[:32]
}

// Encrypt encrypts plaintext using AES-256-GCM and returns a base64-encoded ciphertext.
func Encrypt(plaintext string) (string, error) {
	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return "", fmt.Errorf("crypto: failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("crypto: failed to create GCM: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("crypto: failed to generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt decrypts a base64-encoded AES-256-GCM ciphertext and returns plaintext.
func Decrypt(ciphertext string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("crypto: failed to decode base64: %w", err)
	}

	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return "", fmt.Errorf("crypto: failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("crypto: failed to create GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("crypto: ciphertext too short")
	}

	nonce, ciphertextBytes := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertextBytes, nil)
	if err != nil {
		return "", fmt.Errorf("crypto: failed to decrypt: %w", err)
	}

	return string(plaintext), nil
}

// EncryptCredentials serializes a credentials map to JSON, then encrypts it.
func EncryptCredentials(creds map[string]string) (string, error) {
	raw, err := json.Marshal(creds)
	if err != nil {
		return "", fmt.Errorf("crypto: failed to marshal credentials: %w", err)
	}
	return Encrypt(string(raw))
}

// DecryptCredentials decrypts an encrypted blob and returns the credentials map.
func DecryptCredentials(encrypted string) (map[string]string, error) {
	plaintext, err := Decrypt(encrypted)
	if err != nil {
		return nil, err
	}
	var creds map[string]string
	if err := json.Unmarshal([]byte(plaintext), &creds); err != nil {
		return nil, fmt.Errorf("crypto: failed to unmarshal credentials: %w", err)
	}
	return creds, nil
}

// MaskCredentials replaces all credential values with "****" for safe UI display.
// Only the last 4 characters of each value are shown (like a masked API key).
func MaskCredentials(creds map[string]string) map[string]string {
	masked := make(map[string]string, len(creds))
	for k, v := range creds {
		if len(v) > 4 {
			masked[k] = strings.Repeat("*", len(v)-4) + v[len(v)-4:]
		} else {
			masked[k] = "****"
		}
	}
	return masked
}
