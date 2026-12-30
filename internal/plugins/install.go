package plugins

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/piwi3910/gonzo/internal/netdns"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/activity"
)

// The plugin manager's installer (GONZBD-199).
//
// Installing is two steps so that nothing a package asks for happens before the
// admin has seen it. Stage* downloads or reads the package, checks it (size,
// archive safety, manifest, signature, the minimum Gonzo, that it loads) and
// parks it in a staging folder; the result says what the plugin asks for and how
// its signature fared. Confirm then installs it, when the admin approved what it
// asks for (and, for an unsigned package, accepted that). An update that asks for
// more than was approved needs the approval again.

// Install sources.
const (
	SourceFile      = "file"
	SourceCatalogue = "catalogue"
	SourceURL       = "url"
)

// Bounds of the installer.
const (
	// StagedTTL is how long a staged package waits for its confirmation.
	StagedTTL = 15 * time.Minute
	// MaxStaged bounds the packages that wait at once.
	MaxStaged = 8
	// MaxCatalogueBytes bounds a catalogue document.
	MaxCatalogueBytes = 2 << 20
	// MaxManifestDownload bounds a remote plugin's manifest.
	MaxManifestDownload = 128 << 10
	stagingDir          = ".staging"
	fetchTimeout        = 90 * time.Second
)

// Errors of the installer. They are safe to show.
var (
	ErrStagedGone         = errors.New("plugins: that installation expired or does not exist, start it again")
	ErrUnsignedConfirm    = errors.New("plugins: the package is not signed by a key you trust: confirm that you want to install it unsigned")
	ErrUnsignedNotAllowed = errors.New("plugins: this instance does not allow packages that are not signed by a trusted key")
	ErrApprovalRequired   = errors.New("plugins: what the plugin asks for must be approved")
	ErrBadSignature       = errors.New("plugins: the signature does not match the package")
	ErrChecksum           = errors.New("plugins: the download does not match its checksum")
	ErrTooManyStaged      = errors.New("plugins: too many installations are waiting for confirmation")
	ErrNotInstalled       = errors.New("plugins: the plugin was not installed through the manager, so there is no source to update it from")
	ErrUpdateFailed       = errors.New("plugins: the update did not start; the previous version is back")
)

// Requested is what a plugin asks for: shown for approval, and stored as what
// was approved.
type Requested struct {
	Capabilities []Capability `json:"capabilities"`
	Hosts        []string     `json:"hosts"`
	Hooks        []string     `json:"hooks"`
	// UI lists the slots of the interface it adds (menu entries, pages, panels).
	UI []string `json:"ui"`
}

func requestedOf(man Manifest, raw []byte) Requested {
	return Requested{Capabilities: nonNil(man.Capabilities), Hosts: nonNil(man.Hosts), Hooks: nonNil(man.Hooks), UI: uiSlots(raw)}
}

// uiSlots lists the interface slots a manifest declares, read loosely so it
// keeps working as the manifest's "ui" section grows: "kind:id" for each entry
// of each list under "ui".
func uiSlots(raw []byte) []string {
	out := []string{}
	var top map[string]json.RawMessage
	if json.Unmarshal(raw, &top) != nil {
		return out
	}
	var ui map[string]json.RawMessage
	if json.Unmarshal(top["ui"], &ui) != nil {
		return out
	}
	for _, kind := range sortedKeys(ui) {
		var items []map[string]any
		if json.Unmarshal(ui[kind], &items) != nil {
			out = append(out, kind)
			continue
		}
		for i, it := range items {
			id := ""
			for _, f := range []string{"id", "title", "label", "name"} {
				if s, ok := it[f].(string); ok && s != "" {
					id = s
					break
				}
			}
			if id == "" {
				id = fmt.Sprintf("#%d", i+1)
			}
			out = append(out, kind+":"+id)
		}
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	slices.Sort(ks)
	return ks
}

// minus returns what is in r and not in have.
func (r Requested) minus(have Requested) Requested {
	d := Requested{Capabilities: []Capability{}, Hosts: []string{}, Hooks: []string{}, UI: []string{}}
	for _, c := range r.Capabilities {
		if !slices.Contains(have.Capabilities, c) {
			d.Capabilities = append(d.Capabilities, c)
		}
	}
	for _, h := range r.Hosts {
		if !slices.Contains(have.Hosts, h) {
			d.Hosts = append(d.Hosts, h)
		}
	}
	for _, h := range r.Hooks {
		if !slices.Contains(have.Hooks, h) {
			d.Hooks = append(d.Hooks, h)
		}
	}
	for _, u := range r.UI {
		if !slices.Contains(have.UI, u) {
			d.UI = append(d.UI, u)
		}
	}
	return d
}

func (r Requested) empty() bool {
	return len(r.Capabilities) == 0 && len(r.Hosts) == 0 && len(r.Hooks) == 0 && len(r.UI) == 0
}

// InstallRecord is what is kept about where a plugin came from.
type InstallRecord struct {
	Source      string    `json:"source"`
	SourceURL   string    `json:"source_url,omitempty"`
	Version     string    `json:"version"`
	SHA256      string    `json:"sha256,omitempty"`
	Signature   string    `json:"signature"`
	KeyID       string    `json:"key_id,omitempty"`
	Signer      string    `json:"signer,omitempty"`
	Approved    Requested `json:"approved"`
	InstalledAt time.Time `json:"installed_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (r repo) install(ctx context.Context, id string) (InstallRecord, bool, error) {
	var rec InstallRecord
	var approved, inst, upd string
	err := r.st.Read().QueryRowContext(ctx, `SELECT source, source_url, version, sha256, signature, key_id, signer, approved, installed_at, updated_at FROM plugin_installs WHERE plugin_id = ?`, id).
		Scan(&rec.Source, &rec.SourceURL, &rec.Version, &rec.SHA256, &rec.Signature, &rec.KeyID, &rec.Signer, &approved, &inst, &upd)
	if errors.Is(err, sql.ErrNoRows) {
		return InstallRecord{}, false, nil
	}
	if err != nil {
		return InstallRecord{}, false, err
	}
	_ = json.Unmarshal([]byte(approved), &rec.Approved)
	rec.Approved = rec.Approved.norm()
	rec.InstalledAt, _ = time.Parse(time.RFC3339Nano, inst)
	rec.UpdatedAt, _ = time.Parse(time.RFC3339Nano, upd)
	return rec, true, nil
}

func (r Requested) norm() Requested {
	return Requested{Capabilities: nonNil(r.Capabilities), Hosts: nonNil(r.Hosts), Hooks: nonNil(r.Hooks), UI: nonNil(r.UI)}
}

func (r repo) saveInstall(ctx context.Context, id string, rec InstallRecord) error {
	ap, _ := json.Marshal(rec.Approved.norm())
	now := ts(time.Now())
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO plugin_installs(plugin_id, source, source_url, version, sha256, signature, key_id, signer, approved, installed_at, updated_at)
VALUES (?,?,?,?,?,?,?,?,?,?,?)
ON CONFLICT(plugin_id) DO UPDATE SET source = excluded.source, source_url = excluded.source_url, version = excluded.version, sha256 = excluded.sha256,
 signature = excluded.signature, key_id = excluded.key_id, signer = excluded.signer, approved = excluded.approved, updated_at = excluded.updated_at`,
			id, rec.Source, rec.SourceURL, rec.Version, rec.SHA256, rec.Signature, rec.KeyID, rec.Signer, string(ap), now, now)
		return err
	})
}

// deletePlugin forgets everything the database holds about a plugin.
func (r repo) deletePlugin(ctx context.Context, id string) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		for _, t := range []string{"plugins", "plugin_kv", "plugin_keys", "plugin_installs", "plugin_stats", "plugin_secrets"} {
			col := "plugin_id"
			if t == "plugins" {
				col = "id"
			}
			if _, err := tx.ExecContext(ctx, "DELETE FROM "+t+" WHERE "+col+" = ?", id); err != nil { //nolint:gosec // fixed table names
				return err
			}
		}
		return nil
	})
}

// Staged is a package that is checked and waits for confirmation.
type Staged struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	Source    string    `json:"source"`
	// SourceURL is the catalogue or manifest address, without credentials.
	SourceURL string `json:"source_url,omitempty"`
	ID        string `json:"id"`
	Name      string `json:"name"`
	Version   string `json:"version"`
	Kind      Kind   `json:"kind"`
	// Description, MinGonzo and Limits are the manifest's.
	Description string `json:"description,omitempty"`
	MinGonzo    string `json:"min_gonzo,omitempty"`
	Limits      Limits `json:"limits"`
	// Entry is, for a remote plugin, where its events go.
	Entry  string `json:"entry,omitempty"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
	// Requested is everything the plugin asks for; NewlyRequested is what was not
	// approved before (all of it for a first installation).
	Requested      Requested    `json:"requested"`
	NewlyRequested Requested    `json:"newly_requested"`
	Signature      Verification `json:"signature"`
	// NeedsUnsignedConfirm says the signature is not valid, so confirming needs AcceptUnsigned.
	NeedsUnsignedConfirm bool `json:"needs_unsigned_confirm"`
	// Update is set when the plugin is installed already: PreviousVersion is its version.
	Update          bool   `json:"update"`
	PreviousVersion string `json:"previous_version,omitempty"`
	WasEnabled      bool   `json:"was_enabled,omitempty"`
}

type stagedEntry struct {
	Staged
	root       string // <staging>/<token>
	dir        string // the plugin folder inside root, named by the id
	manifest   Manifest
	sourceCopy string
}

type installer struct {
	mu     sync.Mutex
	staged map[string]*stagedEntry
	run    sync.Mutex // one install, update or removal at a time
}

func (m *Manager) stageRoot() string { return filepath.Join(m.o.Dir, stagingDir) }

// cleanStaging removes the staging folder: it is empty after a start, since
// staged packages live in memory only.
func (m *Manager) cleanStaging() { _ = os.RemoveAll(m.stageRoot()) }

func (m *Manager) expireStaged() {
	m.inst.mu.Lock()
	defer m.inst.mu.Unlock()
	now := time.Now()
	for t, e := range m.inst.staged {
		if now.After(e.ExpiresAt) {
			delete(m.inst.staged, t)
			_ = os.RemoveAll(e.root)
		}
	}
}

func newToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// newStage makes an empty staging folder and registers nothing yet.
func (m *Manager) newStage() (token, root string, err error) {
	m.expireStaged()
	m.inst.mu.Lock()
	n := len(m.inst.staged)
	m.inst.mu.Unlock()
	if n >= MaxStaged {
		return "", "", ErrTooManyStaged
	}
	token = newToken()
	root = filepath.Join(m.stageRoot(), token)
	if err := os.MkdirAll(root, 0o750); err != nil {
		return "", "", fmt.Errorf("plugins: the staging folder: %w", err)
	}
	return token, root, nil
}

// StageFile reads an uploaded package (a .zip or .tar.gz) of at most
// MaxPackageBytes; sig is its signature document, nil for none.
func (m *Manager) StageFile(ctx context.Context, r io.Reader, sig []byte) (Staged, error) {
	return m.stagePackage(ctx, SourceFile, "", r, sig, "", nil)
}

func (m *Manager) stagePackage(ctx context.Context, source, srcURL string, r io.Reader, sig []byte, wantSHA string, entrySig *SignatureDoc) (Staged, error) {
	token, root, err := m.newStage()
	if err != nil {
		return Staged{}, err
	}
	ok := false
	defer func() {
		if !ok {
			_ = os.RemoveAll(root)
		}
	}()
	pkg := filepath.Join(root, "package")
	f, err := os.OpenFile(pkg, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // our staging folder
	if err != nil {
		return Staged{}, err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(r, MaxPackageBytes+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return Staged{}, fmt.Errorf("plugins: reading the package: %w", err)
	}
	if n > MaxPackageBytes {
		return Staged{}, pkgErr("the package is larger than %d MiB", MaxPackageBytes>>20)
	}
	if n == 0 {
		return Staged{}, pkgErr("the package is empty")
	}
	sum := hex.EncodeToString(h.Sum(nil))
	if wantSHA != "" && !strings.EqualFold(wantSHA, sum) {
		return Staged{}, ErrChecksum
	}
	var sd *SignatureDoc
	switch {
	case entrySig != nil:
		sd = entrySig
	case len(sig) > 0:
		d, perr := ParseSignature(sig)
		if perr != nil {
			return Staged{}, &ErrPackage{Msg: perr.Error()}
		}
		sd = &d
	}
	ver, err := m.Verify(ctx, sum, sd)
	if err != nil {
		return Staged{}, err
	}
	if ver.State == SigInvalid {
		return Staged{}, fmt.Errorf("%w: %s", ErrBadSignature, ver.Detail)
	}
	raw := filepath.Join(root, "raw")
	if err := os.Mkdir(raw, 0o750); err != nil {
		return Staged{}, err
	}
	top, err := ExtractPackage(pkg, raw)
	if err != nil {
		return Staged{}, err
	}
	_ = os.Remove(pkg)
	mraw, err := readLimited(filepath.Join(top, ManifestFile), 128<<10)
	if err != nil {
		return Staged{}, pkgErr("the manifest cannot be read: %v", err)
	}
	st, err := m.finishStage(ctx, token, root, top, mraw, source, srcURL, sum, n, ver)
	if err != nil {
		return Staged{}, err
	}
	ok = true
	return st, nil
}

// finishStage parses the manifest in top, moves the plugin into <root>/<id>,
// checks that it loads and registers the staged install.
func (m *Manager) finishStage(ctx context.Context, token, root, top string, rawManifest []byte, source, srcURL, sum string, size int64, ver Verification) (Staged, error) {
	man, err := ParseManifest(rawManifest)
	if err != nil {
		return Staged{}, &ErrPackage{Msg: err.Error()}
	}
	if ver.State != SigValid && !m.unsignedAllowed(ctx) {
		return Staged{}, ErrUnsignedNotAllowed
	}
	if man.MinGonzo != "" && !VersionAtLeast(m.o.Version, man.MinGonzo) {
		return Staged{}, pkgErr("the plugin needs Gonzo %s or newer, this is %s", man.MinGonzo, m.o.Version)
	}
	dir := filepath.Join(root, man.ID)
	if top != dir {
		if err := os.Rename(top, dir); err != nil {
			return Staged{}, err
		}
	}
	if man.Kind != KindRemote {
		if _, err := entryPath(dir, man); err != nil {
			return Staged{}, pkgErr("the entry file %s is missing or leaves the plugin's folder", man.Entry)
		}
	}
	// A plugin that does not load (a script with a syntax error, a module that is not valid
	// WebAssembly) is refused now, not when it is switched on.
	if err := m.trialLoad(ctx, dir, man); err != nil {
		return Staged{}, pkgErr("the plugin does not load: %s", scrub(err.Error()))
	}
	req := requestedOf(man, rawManifest)
	st := Staged{
		Token: token, ExpiresAt: time.Now().Add(StagedTTL), Source: source, SourceURL: redactURL(srcURL),
		ID: man.ID, Name: man.Name, Version: man.Version, Kind: man.Kind, Description: man.Description, MinGonzo: man.MinGonzo,
		Limits: Limits{TimeoutMS: man.Timeout(), MemoryMB: man.MemoryMB()}, SHA256: sum, Size: size,
		Requested: req, NewlyRequested: req, Signature: ver, NeedsUnsignedConfirm: ver.State != SigValid,
	}
	if man.Kind == KindRemote {
		st.Entry = man.Entry
	}
	if cur := m.get(man.ID); cur != nil {
		st.Update, st.PreviousVersion = true, cur.manifest.Version
		cur.mu.Lock()
		st.WasEnabled = cur.inst != nil
		cur.mu.Unlock()
	}
	if rec, found, err := m.repo.install(ctx, man.ID); err == nil && found {
		st.NewlyRequested = req.minus(rec.Approved)
	}
	m.inst.mu.Lock()
	if m.inst.staged == nil {
		m.inst.staged = map[string]*stagedEntry{}
	}
	m.inst.staged[token] = &stagedEntry{Staged: st, root: root, dir: dir, manifest: man, sourceCopy: srcURL}
	m.inst.mu.Unlock()
	return st, nil
}

// trialLoad loads the plugin once and closes it, to prove it can start.
func (m *Manager) trialLoad(ctx context.Context, dir string, man Manifest) error {
	load := m.loaders[man.Kind]
	if load == nil {
		return fmt.Errorf("no runtime for %s plugins", man.Kind)
	}
	p := &plugin{manifest: man, dir: dir, logs: newPluginLog(man.ID), stats: &pluginStats{}}
	lctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	inst, err := load(lctx, m, p)
	if err != nil {
		return err
	}
	return inst.Close()
}

// redactURL drops the credentials and the query of a URL, which can carry a token.
func redactURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	u.User = nil
	if u.RawQuery != "" {
		u.RawQuery = "..."
	}
	u.Fragment = ""
	return u.String()
}

// ---- downloads ----

func (m *Manager) httpClient() *http.Client {
	return &http.Client{
		Timeout: fetchTimeout,
		Transport: &http.Transport{Proxy: m.o.Proxy.Func(nil), DialContext: netdns.Dial(&net.Dialer{Timeout: 30 * time.Second}), DisableKeepAlives: true, TLSHandshakeTimeout: 15 * time.Second,
			ResponseHeaderTimeout: 30 * time.Second},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			if via[0].URL.Scheme == "https" && req.URL.Scheme != "https" {
				return errors.New("a redirect from https to http is refused")
			}
			return nil
		},
	}
}

func checkURL(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return nil, errors.New("the address must be an http:// or https:// URL")
	}
	return u, nil
}

// download GETs raw (through the outbound proxy) and returns the body, which is
// at most limit bytes. The error never contains the address.
func (m *Manager) download(ctx context.Context, raw string, limit int64) (io.ReadCloser, error) {
	u, err := checkURL(raw)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "gonzo-plugin-manager")
	resp, err := m.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("the download failed: %s", scrub(unwrapURLError(err)))
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("the server answered %d", resp.StatusCode)
	}
	if resp.ContentLength > limit {
		_ = resp.Body.Close()
		return nil, pkgErr("the download is larger than %d MiB", max(limit>>20, 1))
	}
	return resp.Body, nil
}

func (m *Manager) downloadBytes(ctx context.Context, raw string, limit int64) ([]byte, error) {
	rc, err := m.download(ctx, raw, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rc.Close() }()
	b, err := io.ReadAll(io.LimitReader(rc, limit+1))
	if err != nil {
		return nil, fmt.Errorf("the download failed: %s", scrub(unwrapURLError(err)))
	}
	if int64(len(b)) > limit {
		return nil, pkgErr("the download is larger than %d KiB", limit>>10)
	}
	return b, nil
}

// ---- catalogue ----

// CatalogueFormat names a catalogue document.
const CatalogueFormat = "gonzo-plugin-catalogue"

// Catalogue is a JSON index of plugins: where to download each version, its
// SHA-256 and its signature (see trust.go for the format).
type Catalogue struct {
	Format  string           `json:"format"`
	Version int              `json:"version"`
	Name    string           `json:"name,omitempty"`
	Plugins []CatalogueEntry `json:"plugins"`
}

// CatalogueEntry is one plugin of a catalogue.
type CatalogueEntry struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Kind        Kind   `json:"kind,omitempty"`
	Homepage    string `json:"homepage,omitempty"`
	// Versions lists the releases, any order; the highest number is the latest.
	Versions []CatalogueVersion `json:"versions"`
}

// CatalogueVersion is one release of a plugin.
type CatalogueVersion struct {
	Version string `json:"version"`
	// URL is the package, absolute or relative to the catalogue.
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	// Signature is the base64 ed25519 signature over the package digest (see
	// SignedMessage); KeyID names the key. Both empty means unsigned.
	Signature string `json:"signature,omitempty"`
	KeyID     string `json:"key_id,omitempty"`
	Size      int64  `json:"size,omitempty"`
	MinGonzo  string `json:"min_gonzo,omitempty"`
	// Capabilities and Hosts are a preview for the listing; the manifest in the
	// package is what counts.
	Capabilities []Capability `json:"capabilities,omitempty"`
	Hosts        []string     `json:"hosts,omitempty"`
}

func (v CatalogueVersion) sig() *SignatureDoc {
	if v.Signature == "" {
		return nil
	}
	return &SignatureDoc{Format: SignatureFormat, Version: 1, Algorithm: "ed25519", KeyID: v.KeyID, SHA256: v.SHA256, Signature: v.Signature}
}

func (e CatalogueEntry) latest() (CatalogueVersion, bool) {
	var best CatalogueVersion
	found := false
	for _, v := range e.Versions {
		if parseVersion(v.Version) == nil {
			continue
		}
		if !found || versionLess(best.Version, v.Version) {
			best, found = v, true
		}
	}
	return best, found
}

func versionLess(a, b string) bool { return !VersionAtLeast(a, b) }

// CatalogueView is a catalogue as the manager shows it.
type CatalogueView struct {
	Name    string          `json:"name"`
	URL     string          `json:"url"`
	Plugins []CatalogueItem `json:"plugins"`
}

// CatalogueItem is a plugin of a catalogue, with its latest version and what is installed.
type CatalogueItem struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Kind        Kind   `json:"kind,omitempty"`
	Homepage    string `json:"homepage,omitempty"`
	// Latest is the highest version; Versions lists every version number.
	Latest   CatalogueVersionView `json:"latest"`
	Versions []string             `json:"versions"`
	// InstalledVersion is set when the plugin is installed.
	InstalledVersion string `json:"installed_version,omitempty"`
	UpdateAvailable  bool   `json:"update_available"`
}

// CatalogueVersionView is a release without the download address.
type CatalogueVersionView struct {
	Version      string       `json:"version"`
	Signed       bool         `json:"signed"`
	KeyID        string       `json:"key_id,omitempty"`
	Size         int64        `json:"size,omitempty"`
	MinGonzo     string       `json:"min_gonzo,omitempty"`
	Capabilities []Capability `json:"capabilities"`
	Hosts        []string     `json:"hosts"`
}

func (m *Manager) fetchCatalogue(ctx context.Context, raw string) (Catalogue, *url.URL, error) {
	u, err := checkURL(raw)
	if err != nil {
		return Catalogue{}, nil, err
	}
	b, err := m.downloadBytes(ctx, u.String(), MaxCatalogueBytes)
	if err != nil {
		return Catalogue{}, nil, err
	}
	var c Catalogue
	if err := json.Unmarshal(b, &c); err != nil {
		return Catalogue{}, nil, pkgErr("the catalogue is not valid JSON: %v", err)
	}
	if c.Format != CatalogueFormat || c.Version != 1 {
		return Catalogue{}, nil, pkgErr("the address does not serve a Gonzo plugin catalogue (format %q, version 1)", CatalogueFormat)
	}
	if len(c.Plugins) > 500 {
		return Catalogue{}, nil, pkgErr("the catalogue lists more than 500 plugins")
	}
	for _, e := range c.Plugins {
		if !idPattern.MatchString(e.ID) {
			return Catalogue{}, nil, pkgErr("the catalogue lists a plugin with an invalid id %q", e.ID)
		}
		if len(e.Versions) > 100 {
			return Catalogue{}, nil, pkgErr("the catalogue lists more than 100 versions of %s", e.ID)
		}
	}
	return c, u, nil
}

// ReadCatalogue fetches a catalogue and marks what is installed.
func (m *Manager) ReadCatalogue(ctx context.Context, raw string) (CatalogueView, error) {
	c, u, err := m.fetchCatalogue(ctx, raw)
	if err != nil {
		return CatalogueView{}, err
	}
	view := CatalogueView{Name: c.Name, URL: redactURL(u.String()), Plugins: []CatalogueItem{}}
	for _, e := range c.Plugins {
		lv, ok := e.latest()
		if !ok {
			continue
		}
		it := CatalogueItem{ID: e.ID, Name: e.Name, Description: e.Description, Kind: e.Kind, Homepage: e.Homepage, Versions: []string{},
			Latest: CatalogueVersionView{Version: lv.Version, Signed: lv.Signature != "", KeyID: lv.KeyID, Size: lv.Size, MinGonzo: lv.MinGonzo,
				Capabilities: nonNil(lv.Capabilities), Hosts: nonNil(lv.Hosts)}}
		if it.Name == "" {
			it.Name = e.ID
		}
		for _, v := range e.Versions {
			it.Versions = append(it.Versions, v.Version)
		}
		if cur := m.get(e.ID); cur != nil {
			it.InstalledVersion = cur.manifest.Version
			it.UpdateAvailable = versionLess(cur.manifest.Version, lv.Version)
		}
		view.Plugins = append(view.Plugins, it)
	}
	return view, nil
}

// StageCatalogue downloads a plugin of a catalogue (version "" is the latest)
// and checks it against the catalogue's checksum and signature.
func (m *Manager) StageCatalogue(ctx context.Context, catalogueURL, id, version string) (Staged, error) {
	c, base, err := m.fetchCatalogue(ctx, catalogueURL)
	if err != nil {
		return Staged{}, err
	}
	var entry *CatalogueEntry
	for i := range c.Plugins {
		if c.Plugins[i].ID == id {
			entry = &c.Plugins[i]
		}
	}
	if entry == nil {
		return Staged{}, pkgErr("the catalogue does not list %q", id)
	}
	var v CatalogueVersion
	if version == "" {
		var ok bool
		if v, ok = entry.latest(); !ok {
			return Staged{}, pkgErr("the catalogue lists no version of %q", id)
		}
	} else {
		found := false
		for _, x := range entry.Versions {
			if x.Version == version {
				v, found = x, true
			}
		}
		if !found {
			return Staged{}, pkgErr("the catalogue does not list version %s of %q", version, id)
		}
	}
	if len(v.SHA256) != 64 {
		return Staged{}, pkgErr("the catalogue gives no SHA-256 for %s %s", id, v.Version)
	}
	ref, err := url.Parse(v.URL)
	if err != nil || v.URL == "" {
		return Staged{}, pkgErr("the catalogue gives no download address for %s %s", id, v.Version)
	}
	rc, err := m.download(ctx, base.ResolveReference(ref).String(), MaxPackageBytes)
	if err != nil {
		return Staged{}, err
	}
	defer func() { _ = rc.Close() }()
	st, err := m.stagePackage(ctx, SourceCatalogue, base.String(), rc, nil, v.SHA256, v.sig())
	if err != nil {
		return Staged{}, err
	}
	if st.ID != id || st.Version != v.Version {
		m.Discard(st.Token)
		return Staged{}, pkgErr("the package holds %s %s, the catalogue promised %s %s", st.ID, st.Version, id, v.Version)
	}
	return st, nil
}

// StageURL installs a remote plugin from the address of its manifest. The
// manifest is unsigned: Gonzo shows that and asks for the confirmation.
func (m *Manager) StageURL(ctx context.Context, manifestURL string) (Staged, error) {
	u, err := checkURL(manifestURL)
	if err != nil {
		return Staged{}, err
	}
	b, err := m.downloadBytes(ctx, u.String(), MaxManifestDownload)
	if err != nil {
		return Staged{}, err
	}
	man, err := ParseManifest(b)
	if err != nil {
		return Staged{}, &ErrPackage{Msg: err.Error()}
	}
	if man.Kind != KindRemote {
		return Staged{}, pkgErr("a manifest address installs a remote plugin; this one is a %s plugin, install its package instead", man.Kind)
	}
	token, root, err := m.newStage()
	if err != nil {
		return Staged{}, err
	}
	ok := false
	defer func() {
		if !ok {
			_ = os.RemoveAll(root)
		}
	}()
	top := filepath.Join(root, man.ID)
	if err := os.Mkdir(top, 0o750); err != nil {
		return Staged{}, err
	}
	if err := os.WriteFile(filepath.Join(top, ManifestFile), b, 0o600); err != nil {
		return Staged{}, err
	}
	sum := sha256.Sum256(b)
	st, err := m.finishStage(ctx, token, root, top, b, SourceURL, u.String(), hex.EncodeToString(sum[:]), int64(len(b)), Verification{State: SigUnsigned})
	if err != nil {
		return Staged{}, err
	}
	ok = true
	return st, nil
}

// Discard throws a staged package away.
func (m *Manager) Discard(token string) {
	m.inst.mu.Lock()
	e := m.inst.staged[token]
	delete(m.inst.staged, token)
	m.inst.mu.Unlock()
	if e != nil {
		_ = os.RemoveAll(e.root)
	}
}

// Confirmation is the admin's answer for a staged package.
type Confirmation struct {
	// AcceptUnsigned confirms installing a package that is not signed by a trusted key.
	AcceptUnsigned bool `json:"accept_unsigned"`
	// Approve lists what the admin approved; it must cover NewlyRequested.
	Approve Requested `json:"approve"`
	// Enable switches the plugin on after installing it.
	Enable bool `json:"enable"`
}

// Installed is the result of an installation.
type Installed struct {
	Info Info `json:"plugin"`
	// Credentials are set when enabling made a remote plugin's credentials; they are shown once.
	Credentials *Credentials `json:"credentials,omitempty"`
	// EnableError says why the plugin was installed but not switched on.
	EnableError string `json:"enable_error,omitempty"`
}

// unsignedAllowed reports the allow_unsigned_plugins switch.
func (m *Manager) unsignedAllowed(ctx context.Context) bool {
	return m.o.AllowUnsigned != nil && m.o.AllowUnsigned(ctx)
}

// Confirm installs a staged package.
func (m *Manager) Confirm(ctx context.Context, token string, c Confirmation) (Installed, error) {
	m.inst.run.Lock()
	defer m.inst.run.Unlock()
	m.expireStaged()
	m.inst.mu.Lock()
	e := m.inst.staged[token]
	m.inst.mu.Unlock()
	if e == nil {
		return Installed{}, ErrStagedGone
	}
	if e.NeedsUnsignedConfirm && !m.unsignedAllowed(ctx) {
		return Installed{}, ErrUnsignedNotAllowed
	}
	if e.NeedsUnsignedConfirm && !c.AcceptUnsigned {
		return Installed{}, ErrUnsignedConfirm
	}
	// Recompute what is new: the plugin may have been installed or updated since staging.
	need := e.Requested
	if rec, found, err := m.repo.install(ctx, e.ID); err != nil {
		return Installed{}, err
	} else if found {
		need = e.Requested.minus(rec.Approved)
	}
	if miss := need.minus(c.Approve); !miss.empty() {
		return Installed{}, fmt.Errorf("%w: %s", ErrApprovalRequired, describeRequested(miss))
	}
	rec := InstallRecord{Source: e.Source, SourceURL: e.sourceCopy, Version: e.Version, SHA256: e.SHA256,
		Signature: e.Signature.State, KeyID: e.Signature.KeyID, Signer: e.Signature.Signer, Approved: e.Requested}
	if err := m.swapIn(ctx, e); err != nil {
		return Installed{}, err
	}
	if err := m.repo.saveInstall(ctx, e.ID, rec); err != nil {
		m.log.Warn("plugins: saving the install record", "plugin", e.ID, "err", err)
	}
	m.Discard(token)
	cur := m.get(e.ID)
	if cur != nil {
		cur.logs.add(m, "info", fmt.Sprintf("installed version %s (%s, signature %s)", e.Version, e.Source, e.Signature.State), false)
	}
	m.activity(activity.Event{Type: "plugin.installed", Source: activity.SourcePlugin, Level: activity.LevelInfo,
		Title: fmt.Sprintf("Plugin %s %s was installed", e.Name, e.Version), TargetType: "plugin", TargetID: e.ID})
	out := Installed{}
	if c.Enable && !e.WasEnabled {
		i, creds, err := m.Enable(ctx, e.ID)
		if err != nil {
			out.EnableError = scrub(err.Error())
		} else {
			out.Credentials = creds
			out.Info = i
		}
	}
	if out.Info.ID == "" {
		i, err := m.Get(ctx, e.ID)
		if err != nil {
			return Installed{}, err
		}
		out.Info = i
	}
	return out, nil
}

func describeRequested(r Requested) string {
	var parts []string
	if len(r.Capabilities) > 0 {
		cs := make([]string, len(r.Capabilities))
		for i, c := range r.Capabilities {
			cs[i] = string(c)
		}
		parts = append(parts, "capabilities "+strings.Join(cs, ", "))
	}
	if len(r.Hosts) > 0 {
		parts = append(parts, "hosts "+strings.Join(r.Hosts, ", "))
	}
	if len(r.Hooks) > 0 {
		parts = append(parts, "hooks "+strings.Join(r.Hooks, ", "))
	}
	if len(r.UI) > 0 {
		parts = append(parts, "interface "+strings.Join(r.UI, ", "))
	}
	return strings.Join(parts, "; ")
}

// swapIn puts the staged plugin in place of the installed one (or in a new
// folder). An update that does not start, when the plugin was running, is rolled
// back: the previous files return and the plugin runs again; its data is never
// touched.
func (m *Manager) swapIn(ctx context.Context, e *stagedEntry) error {
	dst := filepath.Join(m.o.Dir, e.ID)
	if err := os.MkdirAll(m.o.Dir, 0o750); err != nil {
		return err
	}
	cur := m.get(e.ID)
	_, statErr := os.Lstat(dst)
	exists := statErr == nil
	if !exists {
		if len(m.list()) >= MaxPlugins {
			return fmt.Errorf("plugins: at most %d plugins can be installed", MaxPlugins)
		}
		if err := os.Rename(e.dir, dst); err != nil {
			return fmt.Errorf("plugins: installing: %w", err)
		}
		return m.Scan(ctx)
	}
	wasRunning := false
	if cur != nil {
		cur.mu.Lock()
		wasRunning = cur.inst != nil
		cur.mu.Unlock()
		m.stopPlugin(cur, true)
	}
	old := filepath.Join(e.root, "previous")
	if err := os.Rename(dst, old); err != nil {
		m.restoreRunning(ctx, cur, wasRunning)
		return fmt.Errorf("plugins: replacing the plugin's files: %w", err)
	}
	rollback := func(why string) error {
		_ = os.RemoveAll(dst)
		if err := os.Rename(old, dst); err != nil {
			m.log.Error("plugins: the previous version could not be put back", "plugin", e.ID, "err", err)
			return fmt.Errorf("plugins: the update failed (%s) and the previous version could not be put back: %w", why, err)
		}
		if wasRunning {
			_ = m.repo.save(ctx, e.ID, State{Enabled: true})
		}
		_ = m.Scan(ctx)
		if p := m.get(e.ID); p != nil {
			p.logs.add(m, "warn", "the update to "+e.Version+" failed, the previous version is back: "+why, false)
		}
		return fmt.Errorf("%w: %s", ErrUpdateFailed, why)
	}
	if err := os.Rename(e.dir, dst); err != nil {
		return rollback(err.Error())
	}
	if err := m.Scan(ctx); err != nil {
		return rollback(err.Error())
	}
	if p := m.get(e.ID); p == nil || p.loadErr != "" {
		why := "the new version cannot be used"
		if p != nil {
			why = p.loadErr
		}
		return rollback(why)
	}
	if wasRunning {
		p := m.get(e.ID)
		p.mu.Lock()
		running := p.inst != nil
		p.mu.Unlock()
		if !running {
			why := "the new version did not start"
			if st, found, err := m.repo.state(ctx, e.ID); err == nil && found && st.DisabledReason != "" {
				why = st.DisabledReason
			}
			return rollback(why)
		}
	}
	return nil
}

func (m *Manager) restoreRunning(ctx context.Context, p *plugin, was bool) {
	if p != nil && was {
		_ = m.activate(ctx, p)
	}
}

// Update stages the latest version of a plugin installed from a catalogue (or the
// manifest of a remote plugin installed from an address).
func (m *Manager) Update(ctx context.Context, id string) (Staged, error) {
	if m.get(id) == nil {
		return Staged{}, ErrNotFound
	}
	rec, found, err := m.repo.install(ctx, id)
	if err != nil {
		return Staged{}, err
	}
	if !found || rec.SourceURL == "" {
		return Staged{}, ErrNotInstalled
	}
	switch rec.Source {
	case SourceCatalogue:
		return m.StageCatalogue(ctx, rec.SourceURL, id, "")
	case SourceURL:
		return m.StageURL(ctx, rec.SourceURL)
	}
	return Staged{}, ErrNotInstalled
}

// Remove deletes a plugin: its files and its data (key-value storage, state,
// credentials, install record, counters). The caller has asked for it twice.
func (m *Manager) Remove(ctx context.Context, id string) error {
	m.inst.run.Lock()
	defer m.inst.run.Unlock()
	p := m.get(id)
	if p == nil {
		return ErrNotFound
	}
	m.stopPlugin(p, true)
	dir := filepath.Join(m.o.Dir, id)
	if fi, err := os.Lstat(dir); err == nil {
		if fi.Mode()&os.ModeSymlink != 0 {
			if err := os.Remove(dir); err != nil {
				return err
			}
		} else if err := os.RemoveAll(dir); err != nil {
			return fmt.Errorf("plugins: deleting the files: %w", err)
		}
	}
	if err := m.repo.deletePlugin(ctx, id); err != nil {
		return err
	}
	m.mu.Lock()
	delete(m.plugins, id)
	m.mu.Unlock()
	m.activity(activity.Event{Type: "plugin.removed", Source: activity.SourcePlugin, Level: activity.LevelInfo,
		Title: "Plugin " + p.manifest.Name + " was removed", TargetType: "plugin", TargetID: id})
	return nil
}

// InstallRecord returns what is kept about where a plugin came from.
func (m *Manager) InstallRecord(ctx context.Context, id string) (InstallRecord, bool, error) {
	return m.repo.install(ctx, id)
}

// approvedFor returns what the plugin's manifest asks for beyond what the admin
// approved when it was installed. A plugin that was put in the folder by hand has
// no install record and nothing to approve: enabling it is the admin's approval.
func (m *Manager) approvedFor(ctx context.Context, p *plugin) (needs Requested, err error) {
	raw, _ := readLimited(filepath.Join(p.dir, ManifestFile), 128<<10)
	req := requestedOf(p.manifest, raw)
	rec, found, err := m.repo.install(ctx, p.manifest.ID)
	if err != nil {
		return Requested{}, err
	}
	if !found {
		return Requested{}, nil // put there by hand: enabling it is the admin's approval
	}
	return req.minus(rec.Approved), nil
}

// StopAll switches every plugin off in memory, without changing what is stored
// about it: a restore replaces the files and the database underneath, then calls
// Reload.
func (m *Manager) StopAll() {
	for _, p := range m.list() {
		m.deactivate(p)
	}
}

// Reload forgets every plugin and reads the plugins folder and the stored state
// again: after a restore, which replaced both. Plugins that were enabled in the
// restored state start.
func (m *Manager) Reload(ctx context.Context) error {
	m.StopAll()
	m.mu.Lock()
	m.plugins = map[string]*plugin{}
	m.mu.Unlock()
	return m.Scan(ctx)
}
