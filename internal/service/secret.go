package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

// newSecret generates a 32-byte cryptographically random token encoded with
// unpadded base64url (43 chars) and returns both the raw token and its SHA-256 hash.
func newSecret() (raw string, hash []byte, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}
	raw = base64.RawURLEncoding.EncodeToString(b)
	return raw, hashSecret(raw), nil
}

// hashSecret returns the SHA-256 digest of a raw secret token.
func hashSecret(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}
