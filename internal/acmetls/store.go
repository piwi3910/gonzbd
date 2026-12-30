package acmetls

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Dir is the folder under the state directory that holds everything ACME writes.
const Dir = "acme"

// Store keeps the ACME account key, the certificate with its key, and the retry state, one folder per
// certificate authority directory, so a switch between staging and production never mixes them. Every
// file is written owner-only (0600) in a folder of 0700, by writing a temporary file in that folder
// and renaming it. It writes nowhere else: the process needs no other writable path.
type Store struct{ root string }

// NewStore returns the store under stateDir/acme. Nothing is created until something is saved.
func NewStore(stateDir string) *Store { return &Store{root: filepath.Join(stateDir, Dir)} }

func (s *Store) dir(directoryURL string) string {
	sum := sha256.Sum256([]byte(directoryURL))
	return filepath.Join(s.root, hex.EncodeToString(sum[:6]))
}

func (s *Store) write(directoryURL, name string, data []byte) error {
	d := s.dir(directoryURL)
	if err := os.MkdirAll(d, 0o700); err != nil {
		return err
	}
	for _, p := range []string{s.root, d} {
		if err := os.Chmod(p, 0o700); err != nil { //nolint:gosec // folders hold owner-only keys; 0700 is the point
			return err
		}
	}
	f, err := os.CreateTemp(d, ".tmp-"+name+"-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer func() { _ = os.Remove(tmp) }() // a no-op once renamed
	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(d, name))
}

func (s *Store) read(directoryURL, name string) ([]byte, error) {
	return os.ReadFile(filepath.Join(s.dir(directoryURL), name)) //nolint:gosec // our own folder
}

func encodeKey(k *ecdsa.PrivateKey) ([]byte, error) {
	der, err := x509.MarshalECPrivateKey(k)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der}), nil
}

func decodeKey(b []byte) (*ecdsa.PrivateKey, error) {
	blk, _ := pem.Decode(b)
	if blk == nil {
		return nil, errors.New("no PEM block")
	}
	return x509.ParseECPrivateKey(blk.Bytes)
}

// AccountKey returns the account key for the directory, creating it on first use.
func (s *Store) AccountKey(directoryURL string) (crypto.Signer, error) {
	if b, err := s.read(directoryURL, "account.key"); err == nil {
		if k, err := decodeKey(b); err == nil {
			return k, nil
		}
		// An unreadable key is replaced: the authority simply registers a new account.
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	b, err := encodeKey(k)
	if err != nil {
		return nil, err
	}
	return k, s.write(directoryURL, "account.key", b)
}

// Issued is a certificate with its key.
type Issued struct {
	// Chain is the leaf first, then the intermediates, DER.
	Chain [][]byte
	Key   *ecdsa.PrivateKey
	Leaf  *x509.Certificate
}

// TLS returns the certificate as the TLS stack wants it.
func (i *Issued) TLS() *tls.Certificate {
	return &tls.Certificate{Certificate: i.Chain, PrivateKey: i.Key, Leaf: i.Leaf}
}

// NewKey returns a fresh certificate key.
func NewKey() (*ecdsa.PrivateKey, error) { return ecdsa.GenerateKey(elliptic.P256(), rand.Reader) }

// SaveCert stores the certificate chain and its key; the key file is written before the chain, so a
// chain on disk always has its key.
func (s *Store) SaveCert(directoryURL string, chain [][]byte, key *ecdsa.PrivateKey) error {
	kb, err := encodeKey(key)
	if err != nil {
		return err
	}
	var cb []byte
	for _, der := range chain {
		cb = append(cb, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})...)
	}
	if err := s.write(directoryURL, "cert.key", kb); err != nil {
		return err
	}
	return s.write(directoryURL, "cert.pem", cb)
}

// LoadCert reads the stored certificate; it returns os.ErrNotExist when there is none.
func (s *Store) LoadCert(directoryURL string) (*Issued, error) {
	cb, err := s.read(directoryURL, "cert.pem")
	if err != nil {
		return nil, err
	}
	kb, err := s.read(directoryURL, "cert.key")
	if err != nil {
		return nil, err
	}
	key, err := decodeKey(kb)
	if err != nil {
		return nil, fmt.Errorf("stored certificate key: %w", err)
	}
	var chain [][]byte
	for {
		var blk *pem.Block
		blk, cb = pem.Decode(cb)
		if blk == nil {
			break
		}
		if blk.Type == "CERTIFICATE" {
			chain = append(chain, blk.Bytes)
		}
	}
	if len(chain) == 0 {
		return nil, errors.New("stored certificate has no certificate")
	}
	leaf, err := x509.ParseCertificate(chain[0])
	if err != nil {
		return nil, err
	}
	if pub, ok := leaf.PublicKey.(*ecdsa.PublicKey); !ok || !pub.Equal(&key.PublicKey) {
		return nil, errors.New("stored certificate does not match its key")
	}
	return &Issued{Chain: chain, Key: key, Leaf: leaf}, nil
}

// RetryState is what survives a restart so a failing authority is not asked again at once.
type RetryState struct {
	// Failures is the number of failed attempts in a row.
	Failures int `json:"failures"`
	// NextAttempt is the earliest time the next attempt may start.
	NextAttempt time.Time `json:"next_attempt"`
	// Fingerprint identifies the setting the failures were for; a changed setting starts afresh.
	Fingerprint string `json:"fingerprint"`
	// Code and Params say why the last attempt failed.
	Code   string         `json:"code,omitempty"`
	Params map[string]any `json:"params,omitempty"`
}

// LoadState reads the retry state; none stored is the zero value.
func (s *Store) LoadState(directoryURL string) RetryState {
	var st RetryState
	if b, err := s.read(directoryURL, "state.json"); err == nil {
		_ = json.Unmarshal(b, &st)
	}
	return st
}

// SaveState stores the retry state.
func (s *Store) SaveState(directoryURL string, st RetryState) error {
	b, err := json.Marshal(st)
	if err != nil {
		return err
	}
	return s.write(directoryURL, "state.json", b)
}

// randReader is the source of randomness for requests; a variable so a test can read it.
var randReader = rand.Reader
