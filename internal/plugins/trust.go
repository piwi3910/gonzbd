package plugins

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// Package signatures (GONZBD-199).
//
// A plugin package is a .zip or .tar.gz file. Its digest is the SHA-256 of the
// file's bytes. The author signs that digest with an ed25519 key. What is signed
// is the ASCII text SignedPrefix followed by the digest in lower-case hex, so a
// signature made for another purpose cannot be replayed as a package signature.
// The signature travels as a JSON document (a file next to the package, or the
// fields of a catalogue entry):
//
//	{"format":"gonzbd-plugin-signature","version":1,"algorithm":"ed25519",
//	 "key_id":"15cc10cfaf0fcba5","sha256":"<hex>","signature":"<base64, 64 bytes>"}
//
// key_id is the first 16 hex characters of the SHA-256 of the raw public key.
// gonzbd checks the signature against the first-party key built into the binary
// and the keys an admin added.
const (
	// SignedPrefix starts the message that is signed.
	SignedPrefix = "gonzbd-plugin-sha256:"
	// SignatureFormat names the signature document.
	SignatureFormat = "gonzbd-plugin-signature"
	// MaxTrustedKeys bounds the keys an admin can add.
	MaxTrustedKeys = 32
)

// FirstPartyKeyBase64 is the public key first-party plugins are signed with.
const FirstPartyKeyBase64 = "tIJ5u7uow9l+z/hPsXCCd/Qpiz+TtsnrEd7qqr+wE3w=" // public key, not a secret; gitleaks:allow

// Signature states of an installable package.
const (
	SigValid      = "valid"
	SigUnsigned   = "unsigned"
	SigUnknownKey = "unknown_key"
	SigInvalid    = "invalid"
)

// KeyID returns the id of a public key.
func KeyID(pub ed25519.PublicKey) string {
	h := sha256.Sum256(pub)
	return hex.EncodeToString(h[:8])
}

// SignedMessage is the text that is signed for a package digest (lower-case hex).
func SignedMessage(sha256hex string) []byte { return []byte(SignedPrefix + strings.ToLower(sha256hex)) }

// SignatureDoc is the signature document.
type SignatureDoc struct {
	Format    string `json:"format"`
	Version   int    `json:"version"`
	Algorithm string `json:"algorithm"`
	KeyID     string `json:"key_id"`
	SHA256    string `json:"sha256"`
	Signature string `json:"signature"`
}

// Sign signs the package digest and returns the signature document.
func Sign(priv ed25519.PrivateKey, sha256hex string) SignatureDoc {
	pub, _ := priv.Public().(ed25519.PublicKey)
	return SignatureDoc{Format: SignatureFormat, Version: 1, Algorithm: "ed25519", KeyID: KeyID(pub), SHA256: strings.ToLower(sha256hex),
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(priv, SignedMessage(sha256hex)))}
}

// ParseSignature reads a signature document.
func ParseSignature(b []byte) (SignatureDoc, error) {
	var d SignatureDoc
	if len(b) > 4096 {
		return d, errors.New("the signature file is too large")
	}
	if err := json.Unmarshal(b, &d); err != nil {
		return d, fmt.Errorf("the signature file is not valid: %w", err)
	}
	if d.Format != SignatureFormat || d.Version != 1 || d.Algorithm != "ed25519" {
		return d, errors.New("the signature file is not a gonzbd plugin signature (ed25519, version 1)")
	}
	return d, nil
}

// TrustedKey is a public key signatures are checked against.
type TrustedKey struct {
	ID    string    `json:"id"`
	Label string    `json:"label"`
	Key   string    `json:"public_key"`
	Built bool      `json:"first_party"`
	Added time.Time `json:"added_at,omitzero"`
	pub   ed25519.PublicKey
}

func firstPartyKey() TrustedKey {
	b, _ := base64.StdEncoding.DecodeString(FirstPartyKeyBase64)
	return TrustedKey{ID: KeyID(b), Label: "gonzbd", Key: FirstPartyKeyBase64, Built: true, pub: b}
}

// ParsePublicKey reads a public key: base64 of the 32 raw bytes.
func ParsePublicKey(s string) (ed25519.PublicKey, error) {
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil || len(b) != ed25519.PublicKeySize {
		return nil, errors.New("a public key is the base64 text of 32 bytes (an ed25519 key)")
	}
	return ed25519.PublicKey(b), nil
}

// Verification is the outcome of checking a package's signature.
type Verification struct {
	// State is one of the Sig constants.
	State string `json:"state"`
	// KeyID and Signer name the key that signed; Signer is the key's label.
	KeyID  string `json:"key_id,omitempty"`
	Signer string `json:"signer,omitempty"`
	// Detail says why a signature is invalid or its key unknown.
	Detail string `json:"detail,omitempty"`
}

// Verify checks sig over the digest of the package. A missing signature is
// "unsigned"; a signature by a key nobody trusts is "unknown_key"; one that does
// not match the digest (a changed package, or a forged signature) is "invalid".
func (m *Manager) Verify(ctx context.Context, sha256hex string, sig *SignatureDoc) (Verification, error) {
	if sig == nil {
		return Verification{State: SigUnsigned}, nil
	}
	if sig.SHA256 != "" && !strings.EqualFold(sig.SHA256, sha256hex) {
		return Verification{State: SigInvalid, KeyID: sig.KeyID, Detail: "the signature was made for a different package (the checksums differ)"}, nil
	}
	raw, err := base64.StdEncoding.DecodeString(sig.Signature)
	if err != nil || len(raw) != ed25519.SignatureSize {
		return Verification{State: SigInvalid, KeyID: sig.KeyID, Detail: "the signature is not 64 bytes of base64"}, nil
	}
	keys, err := m.TrustedKeys(ctx)
	if err != nil {
		return Verification{}, err
	}
	var candidates []TrustedKey
	for _, k := range keys {
		if sig.KeyID == "" || k.ID == sig.KeyID {
			candidates = append(candidates, k)
		}
	}
	if len(candidates) == 0 {
		return Verification{State: SigUnknownKey, KeyID: sig.KeyID, Detail: "the key that signed this package is not one you trust"}, nil
	}
	for _, k := range candidates {
		if ed25519.Verify(k.pub, SignedMessage(sha256hex), raw) {
			return Verification{State: SigValid, KeyID: k.ID, Signer: k.Label}, nil
		}
	}
	return Verification{State: SigInvalid, KeyID: sig.KeyID, Detail: "the signature does not match the package: it was changed after it was signed, or the signature is forged"}, nil
}

// TrustedKeys lists the first-party key and the keys an admin added.
func (m *Manager) TrustedKeys(ctx context.Context) ([]TrustedKey, error) {
	out := []TrustedKey{firstPartyKey()}
	rows, err := m.o.Store.Read().QueryContext(ctx, `SELECT key_id, public_key, label, added_at FROM plugin_trusted_keys ORDER BY added_at, key_id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var k TrustedKey
		var added string
		if err := rows.Scan(&k.ID, &k.Key, &k.Label, &added); err != nil {
			return nil, err
		}
		pub, perr := ParsePublicKey(k.Key)
		if perr != nil {
			continue
		}
		k.pub = pub
		k.Added, _ = time.Parse(time.RFC3339Nano, added)
		out = append(out, k)
	}
	return out, rows.Err()
}

// Errors of the key list.
var (
	ErrKeyExists   = errors.New("plugins: that key is already trusted")
	ErrKeyNotFound = errors.New("plugins: no such trusted key")
	ErrBuiltInKey  = errors.New("plugins: the first-party key is built in and cannot be removed")
	ErrTooManyKeys = errors.New("plugins: too many trusted keys")
)

// AddTrustedKey trusts a public key.
func (m *Manager) AddTrustedKey(ctx context.Context, publicKey, label string) (TrustedKey, error) {
	pub, err := ParsePublicKey(publicKey)
	if err != nil {
		return TrustedKey{}, err
	}
	label = strings.TrimSpace(label)
	if utf8.RuneCountInString(label) > 80 {
		return TrustedKey{}, errors.New("the label must be at most 80 characters")
	}
	id := KeyID(pub)
	if id == firstPartyKey().ID {
		return TrustedKey{}, ErrKeyExists
	}
	now := time.Now().UTC()
	err = m.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM plugin_trusted_keys`).Scan(&n); err != nil {
			return err
		}
		if n >= MaxTrustedKeys {
			return ErrTooManyKeys
		}
		res, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO plugin_trusted_keys(key_id, public_key, label, added_at) VALUES (?,?,?,?)`,
			id, base64.StdEncoding.EncodeToString(pub), label, now.Format(time.RFC3339Nano))
		if err != nil {
			return err
		}
		if c, _ := res.RowsAffected(); c == 0 {
			return ErrKeyExists
		}
		return nil
	})
	if err != nil {
		return TrustedKey{}, err
	}
	return TrustedKey{ID: id, Label: label, Key: base64.StdEncoding.EncodeToString(pub), Added: now, pub: pub}, nil
}

// RemoveTrustedKey stops trusting a key an admin added.
func (m *Manager) RemoveTrustedKey(ctx context.Context, id string) error {
	if id == firstPartyKey().ID {
		return ErrBuiltInKey
	}
	var gone bool
	err := m.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM plugin_trusted_keys WHERE key_id = ?`, id)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		gone = n > 0
		return nil
	})
	if err == nil && !gone {
		return ErrKeyNotFound
	}
	return err
}
