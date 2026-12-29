package backup

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/lazyre"
	"github.com/piwi3910/gonzo/internal/store"
)

// Kind says why a backup was made.
type Kind string

// The kinds of stored backups.
const (
	KindManual        Kind = "manual"
	KindNightly       Kind = "nightly"
	KindBeforeUpgrade Kind = "before_upgrade"
	KindBeforeImport  Kind = "before_import"
	KindBeforeRestore Kind = "before_restore"
)

// prefixes maps a kind to the file name prefix that carries it.
var prefixes = map[Kind]string{
	KindManual: "backup", KindNightly: "nightly", KindBeforeUpgrade: "pre-upgrade",
	KindBeforeImport: "pre-import", KindBeforeRestore: "pre-restore",
}

// nameRE is the only shape of file name the service lists, serves, restores
// or deletes: a known prefix, a UTC time stamp and an optional counter.
var nameRE = lazyre.New(`^(backup|nightly|pre-upgrade|pre-import|pre-restore)-(\d{8}T\d{6}Z)(-\d+)?\.tar\.gz$`)

// ErrBadName means the name is not the name of a stored backup.
var ErrBadName = errors.New("backup: not a backup name")

// ErrNotFound means no stored backup has that name.
var ErrNotFound = errors.New("backup: no such backup")

// Item is one stored backup.
type Item struct {
	Name string `json:"name"`
	Kind Kind   `json:"kind"`
	// Label is what the admin called a manual backup; omitted when none.
	Label         string    `json:"label,omitempty"`
	Size          int64     `json:"size"`
	CreatedAt     time.Time `json:"created_at"`
	AppVersion    string    `json:"app_version"`
	SchemaVersion int       `json:"schema_version"`
	// Secrets says whether the backup holds secrets: none, encrypted or plain.
	Secrets SecretsState `json:"secrets"`
	// Sealing is "key" or "passphrase" for an encrypted backup. KeyID names
	// the backup key a key-sealed backup was made with.
	Sealing string `json:"sealing,omitempty"`
	KeyID   string `json:"key_id,omitempty"`
}

func itemOf(name string, size int64, m Manifest) Item {
	it := Item{Name: name, Kind: kindOf(name), Label: m.Label, Size: size, CreatedAt: m.CreatedAt, AppVersion: m.AppVersion, SchemaVersion: m.SchemaVersion, Secrets: m.SecretsState()}
	if m.Secrets != nil {
		it.Sealing, it.KeyID = m.Secrets.sealing(), m.Secrets.KeyID
	}
	return it
}

// RestoreOutcome is what the app reports after it re-checked the queue.
type RestoreOutcome struct {
	// WasPaused says downloads were paused before the restore started.
	WasPaused bool `json:"was_paused"`
	// Resumed says downloads were running again afterwards.
	Resumed bool `json:"resumed"`
	// Requeued counts the jobs the re-check put back in the queue.
	Requeued int `json:"requeued"`
}

// ServiceOptions configure a Service.
type ServiceOptions struct {
	Store *store.Store
	Dir   string // where the backups live; created 0700
	// DefaultDir is where backups go when no folder is chosen; empty means Dir.
	DefaultDir string
	AppVersion string
	TempDir    string
	Logger     *slog.Logger
	Now        func() time.Time
	// Key is the instance backup key (LoadOrCreateKey): every backup the
	// service makes seals its secrets with it, and a restore opens a backup
	// made with it without asking. Nil makes backups without secrets.
	Key []byte
	// BeforeRestore runs when a restore is about to replace the database. It
	// pauses downloads and stops running work, and returns the function that
	// re-checks the queue and resumes once the database is replaced. When it
	// returns an error nothing is restored.
	BeforeRestore func(ctx context.Context) (after func(ctx context.Context) (RestoreOutcome, error), err error)
	// Protected lists folders a backup folder must not be inside of (the
	// incomplete and complete folders). Nil means none.
	Protected func() []string
	// PluginsDir is the folder the plugins live in (GONZBD-199): backups carry its
	// files and a restore puts them back. Empty leaves plugin files out.
	PluginsDir string
	// OnCreated runs after a backup was written to the backup folder (the
	// uploader to remote destinations, GONZBD-213). It must not block.
	OnCreated func(Item)
}

// Service keeps backups in a directory: creating, listing, serving and
// deleting them, comparing one with the live state, restoring one while the
// application runs, and pruning the nightly ones.
type Service struct {
	o     ServiceOptions
	mu    sync.Mutex // one operation on the directory at a time
	dirMu sync.RWMutex
	dir   string
}

// NewService returns a Service and creates its directory.
func NewService(o ServiceOptions) (*Service, error) {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	if err := os.MkdirAll(o.Dir, 0o700); err != nil {
		return nil, fmt.Errorf("backup: %w", err)
	}
	return &Service{o: o, dir: o.Dir}, nil
}

// SetOnCreated sets the function that runs after a backup is written (see
// ServiceOptions.OnCreated). Call it before the service is used.
func (s *Service) SetOnCreated(f func(Item)) { s.o.OnCreated = f }

// DefaultDir is where backups are kept unless a folder is chosen.
func (s *Service) DefaultDir() string {
	if s.o.DefaultDir != "" {
		return s.o.DefaultDir
	}
	return s.o.Dir
}

// Dir is the directory the backups are kept in.
func (s *Service) Dir() string {
	s.dirMu.RLock()
	defer s.dirMu.RUnlock()
	return s.dir
}

// ValidName reports whether name is a well-formed backup name.
func ValidName(name string) bool { return nameRE.MatchString(name) }

func kindOf(name string) Kind {
	m := nameRE.FindStringSubmatch(name)
	if m == nil {
		return ""
	}
	for k, p := range prefixes {
		if p == m[1] {
			return k
		}
	}
	return ""
}

// Create writes a backup of the live database and returns it. Its secrets
// are sealed with the instance backup key. This is what the nightly,
// before-upgrade, before-import and before-restore backups use.
func (s *Service) Create(ctx context.Context, kind Kind) (Item, error) {
	return s.CreateWith(ctx, kind, CreateOptions{})
}

// CreateOptions say how a new backup seals its secrets.
type CreateOptions struct {
	// Passphrase seals the secrets with it instead of the instance backup
	// key. It is used for this call only and never stored or logged.
	Passphrase string
	// Label is stored with the backup (see ValidLabel); empty for none.
	Label string
}

// KeyID names the instance backup key; empty when the service has none.
func (s *Service) KeyID() string {
	if len(s.o.Key) == 0 {
		return ""
	}
	return KeyID(s.o.Key)
}

// RevealKey returns the instance backup key as the admin keeps it. The
// caller must have checked who asks; the key is never logged.
func (s *Service) RevealKey() (id, key string, ok bool) {
	if len(s.o.Key) == 0 {
		return "", "", false
	}
	return KeyID(s.o.Key), FormatKey(s.o.Key), true
}

// CreateWith is Create with options.
func (s *Service) CreateWith(ctx context.Context, kind Kind, co CreateOptions) (Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.createLocked(ctx, kind, co)
}

func (s *Service) createLocked(ctx context.Context, kind Kind, co CreateOptions) (Item, error) {
	prefix, ok := prefixes[kind]
	if !ok {
		return Item{}, fmt.Errorf("backup: unknown kind %q", kind)
	}
	if !ValidLabel(co.Label) {
		return Item{}, fmt.Errorf("backup: invalid label")
	}
	now := s.o.Now().UTC()
	stamp := now.Format("20060102T150405Z")
	name := prefix + "-" + stamp + ".tar.gz"
	for i := 2; ; i++ {
		if _, err := os.Lstat(filepath.Join(s.Dir(), name)); errors.Is(err, os.ErrNotExist) {
			break
		}
		name = prefix + "-" + stamp + "-" + strconv.Itoa(i) + ".tar.gz"
	}
	m, err := WriteFile(ctx, s.o.Store, filepath.Join(s.Dir(), name), Options{AppVersion: s.o.AppVersion, TempDir: s.o.TempDir, Now: func() time.Time { return now }, Key: s.o.Key, Passphrase: co.Passphrase, Label: co.Label, PluginsDir: s.o.PluginsDir})
	if err != nil {
		return Item{}, err
	}
	fi, err := os.Stat(filepath.Join(s.Dir(), name))
	if err != nil {
		return Item{}, err
	}
	s.o.Logger.Info("backup created", "name", name, "kind", kind, "schema_version", m.SchemaVersion, "db_bytes", m.DBBytes, "secrets", m.SecretsState())
	it := itemOf(name, fi.Size(), m)
	if s.o.OnCreated != nil {
		s.o.OnCreated(it)
	}
	return it, nil
}

// ReadManifest reads the manifest of the archive at path without extracting
// the database.
func ReadManifest(path string) (Manifest, error) {
	f, err := os.Open(path) //nolint:gosec // a validated name inside the backup directory
	if err != nil {
		return Manifest{}, err
	}
	defer func() { _ = f.Close() }()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return Manifest{}, fmt.Errorf("backup: %s is not a gzip archive: %w", filepath.Base(path), err)
	}
	defer func() { _ = gz.Close() }()
	tr := tar.NewReader(gz)
	h, err := tr.Next()
	if err != nil {
		return Manifest{}, fmt.Errorf("backup: reading %s: %w", filepath.Base(path), err)
	}
	if h.Name != manifestName || h.Size > 1<<20 {
		return Manifest{}, errors.New("backup: the archive does not start with its manifest")
	}
	var m Manifest
	if err := json.NewDecoder(io.LimitReader(tr, h.Size)).Decode(&m); err != nil {
		return Manifest{}, fmt.Errorf("backup: manifest: %w", err)
	}
	return m, m.check()
}

// List returns the stored backups, newest first. A file that is not a valid
// backup is left out.
func (s *Service) List() ([]Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entries, err := os.ReadDir(s.Dir())
	if err != nil {
		return nil, fmt.Errorf("backup: %w", err)
	}
	out := []Item{}
	for _, e := range entries {
		if !e.Type().IsRegular() || !ValidName(e.Name()) {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			continue
		}
		m, err := ReadManifest(filepath.Join(s.Dir(), e.Name()))
		if err != nil {
			s.o.Logger.Warn("backup: skipping an unreadable file", "name", e.Name(), "err", err)
			continue
		}
		out = append(out, itemOf(e.Name(), fi.Size(), m))
	}
	slices.SortFunc(out, func(a, b Item) int {
		if c := b.CreatedAt.Compare(a.CreatedAt); c != 0 {
			return c
		}
		return strings.Compare(b.Name, a.Name)
	})
	return out, nil
}

// Path returns the path of the stored backup name. The name is validated
// (no separators, no traversal) and the file must exist.
func (s *Service) Path(name string) (string, error) {
	if !ValidName(name) {
		return "", ErrBadName
	}
	p := filepath.Join(s.Dir(), name)
	fi, err := os.Lstat(p)
	if err != nil || !fi.Mode().IsRegular() {
		return "", ErrNotFound
	}
	return p, nil
}

// Delete removes the stored backup name.
func (s *Service) Delete(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.Path(name)
	if err != nil {
		return err
	}
	return os.Remove(p)
}

// Prune removes the nightly backups older than keepDays and returns how many.
// Manual backups and those made before an import or restore are kept.
func (s *Service) Prune(keepDays int) (int, error) {
	if keepDays <= 0 {
		return 0, nil
	}
	items, err := s.List()
	if err != nil {
		return 0, err
	}
	cutoff := s.o.Now().Add(-time.Duration(keepDays) * 24 * time.Hour)
	n := 0
	for _, it := range items {
		if it.Kind == KindNightly && it.CreatedAt.Before(cutoff) {
			if err := s.Delete(it.Name); err == nil {
				n++
			}
		}
	}
	return n, nil
}

// Count is how many of one thing a backup and the live state hold.
type Count struct {
	Backup int `json:"backup"`
	Now    int `json:"now"`
}

// ServersDiff compares the servers by name.
type ServersDiff struct {
	Count
	OnlyNow    []string `json:"only_now"`
	OnlyBackup []string `json:"only_backup"`
}

// ChangedDiff counts how many entries present in both differ.
type ChangedDiff struct {
	Count
	Changed int `json:"changed"`
}

// Comparison is the dry run of a restore: what the backup holds against
// what is in place now.
type Comparison struct {
	Servers    ServersDiff `json:"servers"`
	Categories ChangedDiff `json:"categories"`
	APIKeys    ChangedDiff `json:"api_keys"`
	History    Count       `json:"history"`
}

// Preview is the answer of a restore dry run.
type Preview struct {
	Name            string    `json:"name"`
	Kind            Kind      `json:"kind"`
	CreatedAt       time.Time `json:"created_at"`
	AppVersion      string    `json:"app_version"`
	SchemaVersion   int       `json:"schema_version"`
	ContainsSecrets bool      `json:"contains_secrets"`
	// Secrets is none, encrypted or plain. Sealing and KeyID say what an
	// encrypted backup was sealed with; SecretsOpen says the restore can
	// open it with what it has (the instance key, or what was just given),
	// so nothing is asked.
	Secrets     SecretsState `json:"secrets"`
	Sealing     string       `json:"sealing,omitempty"`
	KeyID       string       `json:"key_id,omitempty"`
	SecretsOpen bool         `json:"secrets_open"`
	Comparison  Comparison   `json:"comparison"`
	// PauseSecondsEstimate is how long downloads are expected to pause.
	PauseSecondsEstimate int      `json:"pause_seconds_estimate"`
	Warnings             []string `json:"warnings"`
}

// verified extracts the database of the stored backup into dir and checks it.
func (s *Service) verified(ctx context.Context, name, dir, pluginsDest string) (Manifest, []byte, string, error) {
	p, err := s.Path(name)
	if err != nil {
		return Manifest{}, nil, "", err
	}
	db := filepath.Join(dir, DBFile)
	m, sealed, err := ExtractWithPlugins(p, db, pluginsDest)
	if err != nil {
		return Manifest{}, nil, "", err
	}
	v, err := store.VerifyFile(ctx, db)
	if err != nil {
		return Manifest{}, nil, "", fmt.Errorf("backup: the archive's database is not usable: %w", err)
	}
	if v != m.SchemaVersion {
		return Manifest{}, nil, "", fmt.Errorf("backup: manifest says schema version %d, the database has %d", m.SchemaVersion, v)
	}
	return m, sealed, db, nil
}

// SecretsOutcome says what a restore did about secrets.
type SecretsOutcome struct {
	// Restored: the secrets in the backup were decrypted and applied.
	Restored bool `json:"secrets_restored"`
	// Kept: the backup's secrets were not applied (none in it, or no
	// passphrase given) and the secrets this instance already had were kept
	// for the rows that exist in both.
	Kept bool `json:"secrets_kept"`
}

// prepareSecrets finishes the extracted database db before it replaces the
// live one. When u opens the backup's secrets (the instance key for a backup
// made with it, a pasted key or a passphrase) they are decrypted and applied;
// a wrong passphrase or key is ErrWrongPassphrase or ErrWrongKey and nothing
// is changed. Otherwise everything else is restored and the secrets of the
// running instance stay for the rows that exist in both; rows that only the
// backup has get blank secrets. A format 1 archive already holds its secrets.
func prepareSecrets(ctx context.Context, db string, m Manifest, sealed []byte, u Unlock, live func(context.Context) ([]secretItem, error)) (SecretsOutcome, error) {
	var out SecretsOutcome
	if m.SecretsState() == SecretsPlain {
		return out, nil
	}
	if m.Secrets != nil && m.Secrets.opens(u) {
		items, err := openSecrets(sealed, *m.Secrets, u, m.DBSHA256)
		if err != nil {
			return out, err
		}
		if err := applySecrets(ctx, db, items); err != nil {
			return out, err
		}
		out.Restored = true
		return out, dropBlankKeys(ctx, db)
	}
	if live != nil {
		items, err := live(ctx)
		if err != nil {
			return out, err
		}
		if err := applySecrets(ctx, db, items); err != nil {
			return out, err
		}
		out.Kept = len(items) > 0
	}
	return out, dropBlankKeys(ctx, db)
}

// DryRun checks the stored backup name and compares it with the live state.
// Nothing is changed.
func (s *Service) DryRun(ctx context.Context, name string) (Preview, error) {
	return s.DryRunWith(ctx, name, "")
}

// DryRunWith is DryRun that also tries passphrase on the secrets of the
// backup when one is given: a wrong one is ErrWrongPassphrase, so the dialog
// can say so before anything pauses.
func (s *Service) DryRunWith(ctx context.Context, name, passphrase string) (Preview, error) {
	return s.DryRunUnlock(ctx, name, Unlock{Passphrase: passphrase})
}

// DryRunUnlock is DryRun that also tries what u holds on the secrets of the
// backup (a pasted key or a passphrase; the instance key is added): a wrong
// one is ErrWrongKey or ErrWrongPassphrase.
func (s *Service) DryRunUnlock(ctx context.Context, name string, u Unlock) (Preview, error) {
	u.Instance = s.o.Key
	s.mu.Lock()
	defer s.mu.Unlock()
	dir, err := os.MkdirTemp(s.o.TempDir, "gonzo-restore-check-")
	if err != nil {
		return Preview{}, fmt.Errorf("backup: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	m, sealed, db, err := s.verified(ctx, name, dir, "")
	if err != nil {
		return Preview{}, err
	}
	open := false
	if m.Secrets != nil && m.Secrets.opens(u) {
		if _, err := openSecrets(sealed, *m.Secrets, u, m.DBSHA256); err != nil {
			return Preview{}, err
		}
		open = true
	}
	then, err := store.SummarizeFile(ctx, db)
	if err != nil {
		return Preview{}, err
	}
	now, err := s.o.Store.Summarize(ctx)
	if err != nil {
		return Preview{}, err
	}
	p := Preview{
		Name: name, Kind: kindOf(name), CreatedAt: m.CreatedAt, AppVersion: m.AppVersion, SchemaVersion: m.SchemaVersion,
		ContainsSecrets: m.ContainsSecrets, Secrets: m.SecretsState(), Comparison: compare(then, now),
		PauseSecondsEstimate: 20, Warnings: []string{}, SecretsOpen: open,
	}
	if m.Secrets != nil {
		p.Sealing, p.KeyID = m.Secrets.sealing(), m.Secrets.KeyID
	}
	switch m.SecretsState() {
	case SecretsPlain:
		p.Warnings = append(p.Warnings, SecretsWarning)
	case SecretsEncrypted:
		if !open {
			p.Warnings = append(p.Warnings, "this backup holds encrypted secrets; without its backup key or passphrase everything else is restored and the secrets this instance has now are kept.")
		}
	}
	return p, nil
}

func compare(then, now store.Summary) Comparison {
	c := Comparison{}
	c.Servers.Backup, c.Servers.Now = len(then.Servers), len(now.Servers)
	c.Servers.OnlyNow, c.Servers.OnlyBackup = diffNames(now.Servers, then.Servers), diffNames(then.Servers, now.Servers)
	c.Categories.Backup, c.Categories.Now = len(then.Categories), len(now.Categories)
	for k, sig := range then.Categories {
		if cur, ok := now.Categories[k]; ok && cur != sig {
			c.Categories.Changed++
		}
	}
	c.APIKeys.Backup, c.APIKeys.Now = len(then.APIKeys), len(now.APIKeys)
	for k, key := range then.APIKeys {
		if cur, ok := now.APIKeys[k]; ok && cur != key {
			c.APIKeys.Changed++
		}
	}
	c.History.Backup, c.History.Now = then.History, now.History
	return c
}

// diffNames returns the names in a that b lacks (case-insensitive).
func diffNames(a, b []string) []string {
	have := map[string]bool{}
	for _, n := range b {
		have[strings.ToLower(n)] = true
	}
	out := []string{}
	for _, n := range a {
		if !have[strings.ToLower(n)] {
			out = append(out, n)
		}
	}
	return out
}

// RestoreResult is the answer of an applied restore.
type RestoreResult struct {
	Restored       bool   `json:"restored"`
	Name           string `json:"name"`
	PreviousBackup string `json:"previous_backup"`
	RestoreOutcome
	SecretsOutcome
}

// Restore replaces the live state with the stored backup name: the archive
// is checked first, then downloads are paused and running work stopped
// (BeforeRestore), a backup of the current state is made, the database is
// replaced, and the queue is re-checked and downloads resumed if they were
// running. A failure before the replacement leaves the state untouched.
func (s *Service) Restore(ctx context.Context, name string) (RestoreResult, error) {
	return s.RestoreWith(ctx, name, "")
}

// RestoreWith is Restore that also restores the backup's encrypted secrets
// when passphrase is given (see prepareSecrets). A wrong passphrase fails the
// restore before anything is paused or changed.
func (s *Service) RestoreWith(ctx context.Context, name, passphrase string) (RestoreResult, error) {
	return s.RestoreUnlock(ctx, name, Unlock{Passphrase: passphrase})
}

// RestoreUnlock is Restore that also restores the backup's encrypted secrets
// when u opens them. A backup made with this instance's backup key opens
// without u holding anything. A wrong key or passphrase fails the restore
// before anything is paused or changed.
func (s *Service) RestoreUnlock(ctx context.Context, name string, u Unlock) (RestoreResult, error) {
	u.Instance = s.o.Key
	s.mu.Lock()
	defer s.mu.Unlock()
	dir, err := os.MkdirTemp(s.o.TempDir, "gonzo-restore-")
	if err != nil {
		return RestoreResult{}, fmt.Errorf("backup: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	var pdest string
	if s.o.PluginsDir != "" {
		pdest = s.o.PluginsDir + ".restoring"
		_ = os.RemoveAll(pdest)
		if err := os.MkdirAll(pdest, 0o750); err != nil {
			return RestoreResult{}, fmt.Errorf("backup: %w", err)
		}
		defer func() { _ = os.RemoveAll(pdest) }() // a no-op once renamed into place
	}
	m, sealed, db, err := s.verified(ctx, name, dir, pdest)
	if err != nil {
		return RestoreResult{}, err
	}
	so, err := prepareSecrets(ctx, db, m, sealed, u, func(ctx context.Context) ([]secretItem, error) {
		return readSecrets(ctx, s.o.Store.Read())
	})
	if err != nil {
		return RestoreResult{}, err
	}
	var after func(context.Context) (RestoreOutcome, error)
	if s.o.BeforeRestore != nil {
		if after, err = s.o.BeforeRestore(ctx); err != nil {
			return RestoreResult{}, fmt.Errorf("backup: preparing the restore: %w", err)
		}
	}
	res := RestoreResult{Name: name, SecretsOutcome: so}
	finish := func(restoreErr error) (RestoreResult, error) {
		if after != nil {
			// The queue is re-checked and downloads resume also when the
			// restore failed: the state is then the one it was before.
			out, aerr := after(context.WithoutCancel(ctx))
			res.RestoreOutcome = out
			if restoreErr == nil && aerr != nil {
				restoreErr = fmt.Errorf("the backup was restored but re-checking the queue failed: %w", aerr)
			}
		}
		if restoreErr != nil {
			return RestoreResult{}, restoreErr
		}
		res.Restored = true
		return res, nil
	}
	prev, err := s.createLocked(ctx, KindBeforeRestore, CreateOptions{})
	if err != nil {
		return finish(fmt.Errorf("backing up the current state first: %w", err))
	}
	res.PreviousBackup = prev.Name
	if err := s.o.Store.RestoreFrom(ctx, db); err != nil {
		return finish(err)
	}
	if pdest != "" && m.Plugins != nil {
		if err := swapPlugins(s.o.PluginsDir, pdest); err != nil {
			return finish(fmt.Errorf("the database was restored but %w", err))
		}
	}
	s.o.Logger.Info("backup restored", "name", name, "previous", prev.Name)
	return finish(nil)
}
