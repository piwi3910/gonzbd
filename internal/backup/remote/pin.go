package remote

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"strings"
)

// CertFingerprint is the SHA-256 of a certificate as lower-case hex.
func CertFingerprint(c *x509.Certificate) string {
	sum := sha256.Sum256(c.Raw)
	return hex.EncodeToString(sum[:])
}

// normalizePin accepts a SHA-256 fingerprint with or without colons or
// spaces, in either case, and returns it as 64 lower-case hex characters.
func normalizePin(s string) (string, error) {
	s = strings.NewReplacer(":", "", " ", "", "\n", "").Replace(strings.TrimSpace(s))
	s = strings.ToLower(s)
	s = strings.TrimPrefix(s, "sha256")
	if len(s) != 64 {
		return "", errors.New("a SHA-256 fingerprint is 64 hexadecimal characters")
	}
	if _, err := hex.DecodeString(s); err != nil {
		return "", errors.New("a SHA-256 fingerprint is 64 hexadecimal characters")
	}
	return s, nil
}
