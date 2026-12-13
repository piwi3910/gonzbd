package backup

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The instance backup key (GONZBD-161, GONZBD-ADR-15).
//
// 32 random bytes in backup.key in the state directory, beside the database
// and never inside it. Every backup seals its secrets with it unless the
// admin chose a passphrase for that one backup. The manifest names the key by
// its id, the first 8 bytes of SHA-256 over the key as hex, which does not
// reveal the key. The key and the passphrase are never logged.

const (
	// KeyFile is the file name of the backup key inside the state directory.
	KeyFile = "backup.key"
	// KeyBytes is the length of the backup key.
	KeyBytes = 32
)

// ErrWrongKey means the backup key given does not open the secrets in the backup.
var ErrWrongKey = errors.New("the backup key does not match this backup's secrets (it was sealed with a different key, or the secrets entry was damaged)")

// LoadOrCreateKey returns the backup key in stateDir, creating it (mode 0600)
// when there is none. A file that is not a 32 byte key is an error: it is
// never overwritten, since that would lose the secrets of every backup made
// with it.
func LoadOrCreateKey(stateDir string) ([]byte, error) {
	path := filepath.Join(stateDir, KeyFile)
	for range 2 {
		b, err := os.ReadFile(path) //nolint:gosec // fixed name in the state dir
		if err == nil {
			if len(b) != KeyBytes {
				return nil, fmt.Errorf("backup key: %s holds %d bytes, a key is %d; move it away to get a new key", path, len(b), KeyBytes)
			}
			if fi, err := os.Stat(path); err == nil && fi.Mode().Perm()&0o077 != 0 {
				_ = os.Chmod(path, 0o600)
			}
			return b, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("backup key: %w", err)
		}
		if err := os.MkdirAll(stateDir, 0o750); err != nil {
			return nil, fmt.Errorf("backup key: %w", err)
		}
		key := make([]byte, KeyBytes)
		if _, err := rand.Read(key); err != nil {
			return nil, fmt.Errorf("backup key: %w", err)
		}
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // fixed name in the state dir
		if errors.Is(err, os.ErrExist) {
			continue // another process created it first: read theirs
		}
		if err != nil {
			return nil, fmt.Errorf("backup key: %w", err)
		}
		_, err = f.Write(key)
		if err == nil {
			err = f.Sync()
		}
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			_ = os.Remove(path)
			return nil, fmt.Errorf("backup key: %w", err)
		}
		return key, nil
	}
	return nil, errors.New("backup key: the key file keeps changing")
}

// KeyID names a key without revealing it: the first 8 bytes of its SHA-256, as hex.
func KeyID(key []byte) string {
	sum := sha256.Sum256(key)
	return hex.EncodeToString(sum[:8])
}

// FormatKey writes a key the way the admin keeps it: 64 hex characters.
func FormatKey(key []byte) string { return hex.EncodeToString(key) }

// ParseKey reads a key pasted or kept as 64 hex characters (case and
// surrounding space do not matter).
func ParseKey(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != KeyBytes {
		return nil, errors.New("the backup key is 64 hexadecimal characters")
	}
	return b, nil
}
