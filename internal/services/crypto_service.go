// Package services implements business logic, AES-256 encryption, OS locale detection, and structured logging.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

const aes256KeyBytes = 32

// CryptoService manages local AES-256-GCM key generation, encryption/decryption, and password hashing.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type CryptoService struct {
	keyPath string
}

// NewCryptoService initializes a CryptoService storing its 256-bit key at keyPath.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NewCryptoService(keyPath string) *CryptoService {
	return &CryptoService{keyPath: keyPath}
}

// KeyPath returns the absolute path of the local AES-256 key file.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CryptoService) KeyPath() string {
	return c.keyPath
}

// EnsureKey loads the existing AES-256 key or generates and persists a new cryptographically random key.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CryptoService) EnsureKey() ([]byte, error) {
	if raw, err := os.ReadFile(c.keyPath); err == nil {
		decoded, decErr := hex.DecodeString(strings.TrimSpace(string(raw)))
		if decErr != nil || len(decoded) != aes256KeyBytes {
			return nil, fmt.Errorf("invalid AES-256 key material at %s", c.keyPath)
		}
		return decoded, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("read key file: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(c.keyPath), 0o700); err != nil {
		return nil, fmt.Errorf("create key directory: %w", err)
	}

	key := make([]byte, aes256KeyBytes)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, fmt.Errorf("generate random AES-256 key: %w", err)
	}

	encoded := hex.EncodeToString(key)
	if err := os.WriteFile(c.keyPath, []byte(encoded), 0o600); err != nil {
		return nil, fmt.Errorf("write AES-256 key file: %w", err)
	}
	return key, nil
}

// Encrypt seals plaintext using AES-256-GCM with a random nonce prepended to the ciphertext.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CryptoService) Encrypt(plaintext []byte) (string, error) {
	key, err := c.EnsureKey()
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("create AES cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("create GCM mode: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("generate GCM nonce: %w", err)
	}

	sealed := gcm.Seal(nonce, nonce, plaintext, nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

// Decrypt authenticates and decrypts a base64-encoded AES-256-GCM payload.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CryptoService) Decrypt(encoded string) ([]byte, error) {
	key, err := c.EnsureKey()
	if err != nil {
		return nil, err
	}

	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return nil, fmt.Errorf("decode encrypted payload: %w", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create AES cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create GCM mode: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(raw) < nonceSize {
		return nil, errors.New("ciphertext shorter than GCM nonce")
	}
	nonce, ciphertext := raw[:nonceSize], raw[nonceSize:]

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("decrypt AES-256-GCM payload: %w", err)
	}
	return plaintext, nil
}

// HashPassword produces a bcrypt digest suitable for local Server API authentication.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CryptoService) HashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hashed), nil
}

// VerifyPassword compares a plaintext password against its stored bcrypt hash.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CryptoService) VerifyPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// GenerateRandomHex returns a cryptographically secure hex token of byteLen bytes.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CryptoService) GenerateRandomHex(byteLen int) (string, error) {
	buf := make([]byte, byteLen)
	if _, err := io.ReadFull(rand.Reader, buf); err != nil {
		return "", fmt.Errorf("generate random secret: %w", err)
	}
	return hex.EncodeToString(buf), nil
}
