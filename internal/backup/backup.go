// Package backup creates and restores Gonzo backups.
//
// A backup is a .tar.gz with manifest.json, gonzo.db (an online SQLite
// snapshot, the sqlite backup API and not a file copy, taken while the
// application keeps running) and secrets.enc. The snapshot holds everything
// Gonzo persists except its secrets (server passwords, API keys and the
// like): those are blanked in it and written encrypted in secrets.enc,
// sealed with the instance backup key or, for a backup on request, a
// passphrase (secrets.go, key.go). Backups never include downloaded data,
// incomplete files or logs.
//
// Restore is offline: it refuses while an instance holds the state
// directory lock, verifies the manifest, checksum and schema, and replaces
// the database atomically, keeping the previous one as gonzo.db.pre-restore.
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
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/lazyre"
	"github.com/piwi3910/gonzo/internal/store"
)

const (
	// Format identifies the archive; FormatVersion changes when its layout does.
	Format = "gonzo-backup"
	// FormatVersion 3 names in the manifest what the secrets are sealed with,
	// the instance backup key or a passphrase (GONZBD-161). Version 2 keeps
	// secrets out of the snapshot (GONZBD-156), sealed with a passphrase.
	// Version 1 archives hold them in the clear. All are still read.
	FormatVersion = 3

	manifestName = "manifest.json"
	dbName       = "gonzo.db"

	// DBFile is the database file name inside the state directory.
	DBFile = "gonzo.db"

	maxDBBytes = 16 << 30
)

// SecretsWarning is shown whenever a backup that holds secrets in the clear
// (a format 1 archive) is restored.
const SecretsWarning = "this backup contains secrets: usenet server passwords and API keys, in the clear. " +
	"Anyone who can read the file can use them. Keep it private; rotate the keys and passwords if it was exposed."

// EncryptedSecretsNote is shown for a backup whose secrets are encrypted.
const EncryptedSecretsNote = "this backup's secrets are encrypted with the instance backup key or the passphrase it was made with; without one of them they cannot be recovered. " +
	"The rest of the backup is not encrypted: it holds server names, hosts, categories, history and password hashes."

// Manifest describes a backup.
type Manifest struct {
	Format        string    `json:"format"`
	FormatVersion int       `json:"format_version"`
	AppVersion    string    `json:"app_version"`
	SchemaVersion int       `json:"schema_version"`
	CreatedAt     time.Time `json:"created_at"`
	// ContainsSecrets means secrets in the clear: only format 1 archives.
	ContainsSecrets bool `json:"contains_secrets"`
	// Label is the short name the admin gave a manual backup (GONZBD-341);
	// empty for an unlabelled one.
	Label string `json:"label,omitempty"`
	// Secrets describes secrets.enc; nil when the archive holds no secrets.
	Secrets *SecretsInfo `json:"secrets,omitempty"`
	// Plugins describes the plugin files in the archive (plugins/<id>/...); nil
	// for a backup that carries none.
	Plugins  *PluginsInfo `json:"plugins,omitempty"`
	DBFile   string       `json:"db_file"`
	DBBytes  int64        `json:"db_bytes"`
	DBSHA256 string       `json:"db_sha256"`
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
	// Key is the instance backup key. Every archive holds secrets.enc sealed
	// with it, unless Passphrase is set; without either the archive holds no
	// secrets (an offline tool with no state directory).
	Key []byte
	// Passphrase seals the secrets with a passphrase instead of Key. It is
	// used for this call only; it is never stored or logged.
	Passphrase string
	// PluginsDir is the folder the plugins live in; the archive carries their
	// files. Empty leaves them out.
	PluginsDir string
	// Label is recorded in the manifest. The caller has validated it.
	Label string
}

// MaxLabel is the longest label a backup can carry.
const MaxLabel = 40

var labelRE = lazyre.New(`^[A-Za-z0-9_-]+$`)

// ValidLabel reports whether s can label a backup: at most MaxLabel
// characters, only letters, digits, dash and underscore. The empty label is
// valid and means none.
func ValidLabel(s string) bool {
	return s == "" || (len(s) <= MaxLabel && labelRE.MatchString(s))
}

// SecretsState reports what the archive holds in the way of secrets.
func (m Manifest) SecretsState() SecretsState {
	switch {
	case m.Secrets != nil:
		return SecretsEncrypted
	case m.ContainsSecrets:
		return SecretsPlain
	}
	return SecretsNone
}

// Write takes an online snapshot of st and streams the archive to w. The
// application is not paused: downloads and API writes continue, and the
// archive holds the committed state at one instant.
func Write(ctx context.Context, st *store.Store, w io.Writer, o Options) (Manifest, error) {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Passphrase != "" && len(o.Passphrase) < MinPassphrase {
		return Manifest{}, ErrPassphraseRequired
	}
	dir, err := os.MkdirTemp(o.TempDir, "gonzo-backup-")
	if err != nil {
		return Manifest{}, fmt.Errorf("backup: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	snap := filepath.Join(dir, dbName)
	if err := st.Snapshot(ctx, snap); err != nil {
		return Manifest{}, err
	}
	items, err := scrubFile(ctx, snap)
	if err != nil {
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
		CreatedAt: o.Now().UTC(), Label: o.Label, DBFile: dbName, DBBytes: size, DBSHA256: sum,
	}
	var pfiles []pluginFile
	if o.PluginsDir != "" {
		psnap := filepath.Join(dir, "plugins")
		if err := os.Mkdir(psnap, 0o700); err != nil {
			return Manifest{}, fmt.Errorf("backup: %w", err)
		}
		var pinfo *PluginsInfo
		if pfiles, pinfo, err = snapshotPlugins(o.PluginsDir, psnap); err != nil {
			return Manifest{}, err
		}
		m.Plugins = pinfo
	}
	var sealed []byte
	if o.Passphrase != "" || len(o.Key) > 0 {
		ct, info, err := sealSecrets(items, o.Passphrase, o.Key, sum)
		if err != nil {
			return Manifest{}, err
		}
		sealed, m.Secrets = ct, &info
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
	if sealed != nil {
		if err := writeEntry(tw, secretsName, int64(len(sealed)), m.CreatedAt, bytes.NewReader(sealed)); err != nil {
			return Manifest{}, err
		}
	}
	if err := writePluginEntries(tw, pfiles, m.CreatedAt); err != nil {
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

// WriteFile is Write into path, created with mode 0600 (it may hold encrypted
// secrets, and always names servers and hosts) and renamed into place only when complete.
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
// destDB. Only the known entries are accepted, whatever the archive claims;
// nothing else is ever written. The secrets entry, if any, is not returned:
// see ExtractAll.
func Extract(path, destDB string) (Manifest, error) {
	m, _, err := ExtractAll(path, destDB)
	return m, err
}

// ExtractAll is Extract that also returns the encrypted secrets entry (nil
// when the archive has none).
func ExtractAll(path, destDB string) (Manifest, []byte, error) {
	return ExtractWithPlugins(path, destDB, "")
}

// ExtractWithPlugins is ExtractAll that also writes the plugin files of the
// archive below pluginsDest (an existing, empty folder; "" skips them).
func ExtractWithPlugins(path, destDB, pluginsDest string) (Manifest, []byte, error) {
	f, err := os.Open(path) //nolint:gosec // user-chosen archive
	if err != nil {
		return Manifest{}, nil, fmt.Errorf("backup: %w", err)
	}
	defer func() { _ = f.Close() }()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return Manifest{}, nil, fmt.Errorf("backup: %s is not a gzip archive: %w", path, err)
	}
	defer func() { _ = gz.Close() }()
	tr := tar.NewReader(gz)
	var m Manifest
	var sealed []byte
	var haveManifest, haveDB, haveSecrets bool
	var pFiles int
	var pBytes int64
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Manifest{}, nil, fmt.Errorf("backup: reading %s: %w", path, err)
		}
		switch {
		case h.Name == manifestName && h.Typeflag == tar.TypeReg && !haveManifest:
			if h.Size > 1<<20 {
				return Manifest{}, nil, errors.New("backup: manifest is implausibly large")
			}
			if err := json.NewDecoder(io.LimitReader(tr, h.Size)).Decode(&m); err != nil {
				return Manifest{}, nil, fmt.Errorf("backup: manifest: %w", err)
			}
			haveManifest = true
		case h.Name == dbName && h.Typeflag == tar.TypeReg && !haveDB:
			if !haveManifest {
				return Manifest{}, nil, errors.New("backup: archive has no manifest before the database")
			}
			if err := m.check(); err != nil {
				return Manifest{}, nil, err
			}
			if h.Size != m.DBBytes || h.Size > maxDBBytes {
				return Manifest{}, nil, fmt.Errorf("backup: database is %d bytes, the manifest says %d", h.Size, m.DBBytes)
			}
			if err := copyVerified(destDB, tr, m); err != nil {
				return Manifest{}, nil, err
			}
			haveDB = true
		case h.Name == secretsName && h.Typeflag == tar.TypeReg && !haveSecrets && haveDB && m.Secrets != nil:
			if h.Size != m.Secrets.EntryBytes || h.Size > maxSecretsBytes {
				return Manifest{}, nil, fmt.Errorf("backup: secrets entry is %d bytes, the manifest says %d", h.Size, m.Secrets.EntryBytes)
			}
			if sealed, err = io.ReadAll(io.LimitReader(tr, h.Size)); err != nil || int64(len(sealed)) != h.Size {
				return Manifest{}, nil, errors.New("backup: the secrets entry is truncated")
			}
			haveSecrets = true
		case strings.HasPrefix(h.Name, pluginPrefix) && h.Typeflag == tar.TypeReg && haveDB && m.Plugins != nil:
			pFiles++
			pBytes += h.Size
			if pFiles > maxPluginFiles || pBytes > maxPluginsBytes {
				return Manifest{}, nil, errors.New("backup: the plugin files are larger than a backup carries")
			}
			if pluginsDest == "" {
				continue // not wanted: the reader skips the data
			}
			if _, err := extractPluginEntry(pluginsDest, h.Name, h.Size, tr); err != nil {
				return Manifest{}, nil, err
			}
		default:
			return Manifest{}, nil, fmt.Errorf("backup: unexpected archive entry %q", h.Name)
		}
	}
	if m.Plugins != nil && (pFiles != m.Plugins.Files || pBytes != m.Plugins.Bytes) {
		return Manifest{}, nil, fmt.Errorf("backup: the archive holds %d plugin files and %d bytes, the manifest says %d and %d", pFiles, pBytes, m.Plugins.Files, m.Plugins.Bytes)
	}
	if !haveManifest || !haveDB {
		return Manifest{}, nil, errors.New("backup: archive lacks manifest.json or gonzo.db")
	}
	if m.Secrets != nil && !haveSecrets {
		return Manifest{}, nil, errors.New("backup: the manifest announces secrets but the archive has no secrets entry")
	}
	return m, sealed, nil
}

func (m Manifest) check() error {
	if m.Format != Format {
		return fmt.Errorf("backup: not a Gonzo backup (format %q)", m.Format)
	}
	if m.FormatVersion < 1 || m.FormatVersion > FormatVersion {
		return fmt.Errorf("backup: archive format version %d is not supported (this binary reads 1 to %d)", m.FormatVersion, FormatVersion)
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
