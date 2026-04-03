package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"

	"golang.org/x/crypto/pbkdf2"
)

const (
	// Salt used for key derivation. In a production system this should be
	// per-user and stored server-side, but for the MVP a fixed salt combined
	// with the user's unique password provides reasonable E2EE.
	defaultSalt = "cliplink-e2ee-v1"
	keyLen      = 32 // AES-256
	iterations  = 100_000
	prefix      = "enc::" // prefix to identify encrypted content
)

// DeriveKey derives a 256-bit AES key from the user's password using PBKDF2-SHA256.
func DeriveKey(password string) []byte {
	return pbkdf2.Key([]byte(password), []byte(defaultSalt), iterations, keyLen, sha256.New)
}

// Encrypt encrypts plaintext using AES-256-GCM and returns a base64 string prefixed with "enc::".
func Encrypt(plaintext string, key []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("create gcm: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	encoded := base64.StdEncoding.EncodeToString(ciphertext)

	return prefix + encoded, nil
}

// Decrypt decrypts an "enc::"-prefixed base64 string using AES-256-GCM.
func Decrypt(encrypted string, key []byte) (string, error) {
	if !IsEncrypted(encrypted) {
		// Not encrypted, return as-is (backwards compatibility)
		return encrypted, nil
	}

	data, err := base64.StdEncoding.DecodeString(encrypted[len(prefix):])
	if err != nil {
		return "", fmt.Errorf("decode base64: %w", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("create gcm: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt: %w", err)
	}

	return string(plaintext), nil
}

// IsEncrypted returns true if the content has the encryption prefix.
func IsEncrypted(content string) bool {
	return len(content) > len(prefix) && content[:len(prefix)] == prefix
}
