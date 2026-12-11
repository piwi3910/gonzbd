// Package backup creates and restores gonzbd backups.
//
// A backup is a .tar.gz with two entries: manifest.json and gonzbd.db, an
// online SQLite snapshot (the sqlite backup API, not a file copy) taken
// while the application keeps running. The snapshot holds everything gonzbd
// persists: settings, servers and their passwords, API keys, categories,
// jobs and history. It therefore contains secrets, and the manifest says so.
// Backups never include downloaded data, incomplete files or logs.
//
// Restore is offline: it refuses while an instance holds the state
// directory lock, verifies the manifest, checksum and schema, and replaces
// the database atomically, keeping the previous one as gonzbd.db.pre-restore.
package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

const (
	// Format identifies the archive; FormatVersion changes when its layout does.
	Format        = "gonzbd-backup"
	FormatVersion = 1

	manifestName = "manifest.json"
	dbName       = "gonzbd.db"

	// DBFile is the database file name inside the state directory.
	DBFile = "gonzbd.db"

	maxDBBytes = 16 << 30
)

// SecretsWarning is shown whenever a backup is restored.
const SecretsWarning = "this backup contains secrets: usenet server passwords, API keys and the admin password hash, in the clear. " +
	"Anyone who can read the file can use them. Keep it private; rotate the keys and passwords if it was exposed."

// Manifest describes a backup.
type Manifest struct {
	Format          string    `json:"format"`
	FormatVersion   int       `json:"format_version"`
	AppVersion      string    `json:"app_version"`
	SchemaVersion   int       `json:"schema_version"`
	CreatedAt       time.Time `json:"created_at"`
	ContainsSecrets bool      `json:"contains_secrets"`
	DBFile          string    `json:"db_file"`
	DBBytes         int64     `json:"db_bytes"`
	DBSHA256        string    `json:"db_sha256"`
}

// Options configure Write.
type Options struct {
	// AppVersion is recorded in the manifest.
	AppVersion string
	// TempDir holds the snapshot while the archive is written. Empty uses
	// the OS temp directory.
	TempDir string
	// Now is the clock; default time.Now.
	Now func() time.Time
}

// Write takes an online snapshot of st and streams the archive to w. The
// application is not paused: downloads and API writes continue, and the
// archive holds the committed state at one instant.
func Write(ctx context.Context, st *store.Store, w io.Writer, o Options) (Manifest, error) {
	if o.Now == nil {
		o.Now = time.Now
	}
	dir, err := os.MkdirTemp(o.TempDir, "gonzbd-backup-")
	if err != nil {
		return Manifest{}, fmt.Errorf("backup: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	snap := filepath.Join(dir, dbName)
	if err := st.Snapshot(ctx, snap); err != nil {
		return Manifest{}, err
	}
	version, err := store.VerifyFile(ctx, snap)
	if err != nil {
		return Manifest{}, fmt.Errorf("backup: snapshot is not usable: %w", err)
	}
	sum, size, err := hashFile(snap)
	if err != nil {
		return Manifest{}, err
	}
	m := Manifest{
		Format: Format, FormatVersion: FormatVersion, AppVersion: o.AppVersion, SchemaVersion: version,
		CreatedAt: o.Now().UTC(), ContainsSecrets: true, DBFile: dbName, DBBytes: size, DBSHA256: sum,
	}
	gz := gzip.NewWriter(w)
	tw := tar.NewWriter(gz)
	mb, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return Manifest{}, err
	}
	if err := writeEntry(tw, manifestName, int64(len(mb)), m.CreatedAt, bytes.NewReader(mb)); err != nil {
		return Manifest{}, err
	}
	f, err := os.Open(snap) //nolint:gosec // our own temp file
	if err != nil {
		return Manifest{}, err
	}
	defer func() { _ = f.Close() }()
	if err := writeEntry(tw, dbName, size, m.CreatedAt, f); err != nil {
		return Manifest{}, err
	}
	if err := tw.Close(); err != nil {
		return Manifest{}, err
	}
	if err := gz.Close(); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

// WriteFile is Write into path, created with mode 0600 (the archive holds
// secrets) and renamed into place only when complete.
func WriteFile(ctx context.Context, st *store.Store, path string, o Options) (Manifest, error) {
	tmp := path + ".part"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // user-chosen output path
	if err != nil {
		return Manifest{}, fmt.Errorf("backup: %w", err)
	}
	m, err := Write(ctx, st, f, o)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(tmp)
		return Manifest{}, err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return Manifest{}, fmt.Errorf("backup: %w", err)
	}
	return m, nil
}

func writeEntry(tw *tar.Writer, name string, size int64, mod time.Time, r io.Reader) error {
	if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: size, ModTime: mod, Typeflag: tar.TypeReg}); err != nil {
		return err
	}
	n, err := io.Copy(tw, r)
	if err != nil {
		return err
	}
	if n != size {
		return fmt.Errorf("backup: %s changed while it was written", name)
	}
	return nil
}

func hashFile(path string) (string, int64, error) {
	f, err := os.Open(path) //nolint:gosec // our own temp file
	if err != nil {
		return "", 0, err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// Extract reads the archive at path, checks it and writes its database to
// destDB. Only the two known entries are accepted, whatever the archive
// claims; nothing else is ever written.
func Extract(path, destDB string) (Manifest, error) {
	f, err := os.Open(path) //nolint:gosec // user-chosen archive
	if err != nil {
		return Manifest{}, fmt.Errorf("backup: %w", err)
	}
	defer func() { _ = f.Close() }()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return Manifest{}, fmt.Errorf("backup: %s is not a gzip archive: %w", path, err)
	}
	defer func() { _ = gz.Close() }()
	tr := tar.NewReader(gz)
	var m Manifest
	var haveManifest, haveDB bool
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Manifest{}, fmt.Errorf("backup: reading %s: %w", path, err)
		}
		switch {
		case h.Name == manifestName && h.Typeflag == tar.TypeReg && !haveManifest:
			if h.Size > 1<<20 {
				return Manifest{}, errors.New("backup: manifest is implausibly large")
			}
			if err := json.NewDecoder(io.LimitReader(tr, h.Size)).Decode(&m); err != nil {
				return Manifest{}, fmt.Errorf("backup: manifest: %w", err)
			}
			haveManifest = true
		case h.Name == dbName && h.Typeflag == tar.TypeReg && !haveDB:
			if !haveManifest {
				return Manifest{}, errors.New("backup: archive has no manifest before the database")
			}
			if err := m.check(); err != nil {
				return Manifest{}, err
			}
			if h.Size != m.DBBytes || h.Size > maxDBBytes {
				return Manifest{}, fmt.Errorf("backup: database is %d bytes, the manifest says %d", h.Size, m.DBBytes)
			}
			if err := copyVerified(destDB, tr, m); err != nil {
				return Manifest{}, err
			}
			haveDB = true
		default:
			return Manifest{}, fmt.Errorf("backup: unexpected archive entry %q", h.Name)
		}
	}
	if !haveManifest || !haveDB {
		return Manifest{}, errors.New("backup: archive lacks manifest.json or gonzbd.db")
	}
	return m, nil
}

func (m Manifest) check() error {
	if m.Format != Format {
		return fmt.Errorf("backup: not a gonzbd backup (format %q)", m.Format)
	}
	if m.FormatVersion != FormatVersion {
		return fmt.Errorf("backup: archive format version %d is not supported (this binary reads %d)", m.FormatVersion, FormatVersion)
	}
	if m.DBFile != dbName {
		return fmt.Errorf("backup: unexpected database file %q", m.DBFile)
	}
	return nil
}

func copyVerified(dest string, r io.Reader, m Manifest) (err error) {
	f, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // temp path chosen by Restore
	if err != nil {
		return fmt.Errorf("backup: %w", err)
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			_ = os.Remove(dest)
		}
	}()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(r, m.DBBytes+1))
	if err != nil {
		return fmt.Errorf("backup: reading database: %w", err)
	}
	if n != m.DBBytes || hex.EncodeToString(h.Sum(nil)) != m.DBSHA256 {
		return errors.New("backup: database checksum does not match the manifest (corrupt or truncated archive)")
	}
	return f.Sync()
}
