package auth

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
)

const tokenBytes = 32

// newToken returns a random URL-safe secret and the hash that is stored in the
// database. The secret itself is never stored.
func newToken() (secret, hash string, err error) {
	raw := make([]byte, tokenBytes)
	if _, err := io.ReadFull(randReader, raw); err != nil {
		return "", "", fmt.Errorf("generate token: %w", err)
	}
	secret = base64.RawURLEncoding.EncodeToString(raw)
	return secret, hashToken(secret), nil
}

// hashToken returns the hex SHA-256 of a session token or invitation code.
// The secrets are random with 256 bits, so a fast hash is sufficient.
func hashToken(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}
