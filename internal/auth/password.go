package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"runtime/debug"
	"strings"
	"sync/atomic"

	"golang.org/x/crypto/argon2"
)

// argon2id parameters (OWASP profile: 7 MiB, 5 passes, 1 lane). They are
// stored inside each hash, so they can be changed without invalidating
// existing passwords; a hash with other parameters is rehashed at the next
// successful login.
const (
	argonMemoryKiB = 7 * 1024
	argonTime      = 5
	argonThreads   = 1
	argonKeyLen    = 32
	argonSaltLen   = 16
)

var (
	// argonRuns counts argon2 computations; tests use it to prove none runs
	// at start.
	argonRuns atomic.Int64
	// freePending coalesces the memory-release goroutines.
	freePending atomic.Bool
)

// deriveKey runs argon2id and then hands its scratch buffer back to the OS.
// The buffer is garbage as soon as the call returns, but the Go runtime would
// otherwise keep those megabytes resident for minutes. The release runs off
// the request path.
func deriveKey(pw, salt []byte, t, m uint32, p uint8, n uint32) []byte {
	argonRuns.Add(1)
	key := argon2.IDKey(pw, salt, t, m, p, n)
	if freePending.CompareAndSwap(false, true) {
		go func() {
			defer freePending.Store(false)
			debug.FreeOSMemory()
		}()
	}
	return key
}

func hashPassword(pw string) (string, error) {
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("auth: salt: %w", err)
	}
	key := deriveKey([]byte(pw), salt, argonTime, argonMemoryKiB, argonThreads, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version,
		argonMemoryKiB, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key)), nil
}

var errBadHash = errors.New("auth: malformed password hash")

// needsRehash reports whether encoded was made with parameters other than the
// current ones.
func needsRehash(encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 {
		return false
	}
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false
	}
	return m != argonMemoryKiB || t != argonTime || p != argonThreads
}

// verifyPassword compares pw against an encoded hash in constant time.
func verifyPassword(pw, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, errBadHash
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, errBadHash
	}
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil || m == 0 || t == 0 || p == 0 {
		return false, errBadHash
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, errBadHash
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) == 0 {
		return false, errBadHash
	}
	got := deriveKey([]byte(pw), salt, t, m, p, uint32(len(want))) //nolint:gosec // length comes from our own stored hash
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
