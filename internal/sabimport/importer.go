package sabimport

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/servers"
	"github.com/piwi3910/gonzbd/internal/settings"
	"github.com/piwi3910/gonzbd/internal/storage"
	"github.com/piwi3910/gonzbd/internal/store"
)

// Errors returned by the Importer.
var (
	ErrUnknownToken      = errors.New("sabimport: the preview token is unknown or has expired; upload the file again")
	ErrBadChoice         = errors.New("sabimport: invalid choice")
	ErrNoImport          = errors.New("sabimport: there is no import to roll back")
	ErrNotLatest         = errors.New("sabimport: only the most recent import can be rolled back")
	ErrAlreadyRolledBack = errors.New("sabimport: this import was already rolled back")
	ErrNoSnapshot        = errors.New("sabimport: the rollback copy of this import is no longer available")
)

// DefaultTTL is how long a preview stays applicable.
const DefaultTTL = 15 * time.Minute

// Options configures an Importer.
type Options struct {
	Store *store.Store
	// CompleteDir and IncompleteDir are the running directories, used for
	// conflict detection and the storage checks.
	CompleteDir   string
	IncompleteDir string
	// Folders, when set, is the live storage settings (GONZBD-153): the
	// running directories are read from it, and "Map paths" changes its
	// incomplete and complete folders (stored, with a rollback copy).
	Folders *storage.Folders
	// TTL is how long a preview token lives; zero means DefaultTTL.
	TTL time.Duration
	// OnChange runs after an apply or rollback changed the servers, so the
	// live fetchers can be reloaded.
	OnChange func(ctx context.Context) error
	// BackupFirst, when set, makes a backup of the current state before an
	// apply changes anything and returns its name. When it fails the apply is
	// refused: nothing is imported without a way back to the file.
	BackupFirst func(ctx context.Context) (string, error)
	// TestServer checks a server's connection; nil means servers.Test.
	TestServer func(ctx context.Context, s servers.Server) servers.TestResult
	Logger     *slog.Logger
}

// Importer previews, applies and rolls back SABnzbd imports. The uploaded
// file is parsed in memory and dropped; only the mapped result is held, until
// it is applied, cancelled or expires.
type Importer struct {
	o       Options
	mu      sync.Mutex
	pending map[string]*pending
	applyMu sync.Mutex
}

type pending struct {
	pv    Preview
	timer *time.Timer
}

// New returns an Importer.
func New(o Options) *Importer {
	if o.TTL <= 0 {
		o.TTL = DefaultTTL
	}
	if o.TestServer == nil {
		o.TestServer = servers.Test
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	return &Importer{o: o, pending: map[string]*pending{}}
}

func newID() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func nowStr() string { return time.Now().UTC().Format(time.RFC3339Nano) }

// Pending returns the number of previews waiting to be applied.
func (im *Importer) Pending() int {
	im.mu.Lock()
	defer im.mu.Unlock()
	return len(im.pending)
}

// LoadState reads the current configuration without changing anything and
// without generating API keys that do not exist yet.
func (im *Importer) LoadState(ctx context.Context) (State, error) {
	db := im.o.Store.Read()
	complete, incomplete := im.dirs()
	st := State{CompleteDir: complete, IncompleteDir: incomplete}
	var err error
	if st.Servers, err = servers.NewRepo(im.o.Store).List(ctx); err != nil {
		return State{}, err
	}
	rows, err := db.QueryContext(ctx, `SELECT name, dir, priority, post_process FROM categories ORDER BY position, name`)
	if err != nil {
		return State{}, fmt.Errorf("sabimport: read categories: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var c categories.Category
		if err := rows.Scan(&c.Name, &c.Dir, &c.Priority, &c.PostProcess); err != nil {
			return State{}, err
		}
		st.Categories = append(st.Categories, c)
	}
	if err := rows.Err(); err != nil {
		return State{}, err
	}
	krows, err := db.QueryContext(ctx, `SELECT scope, key FROM api_keys`)
	if err != nil {
		return State{}, fmt.Errorf("sabimport: read api keys: %w", err)
	}
	defer func() { _ = krows.Close() }()
	for krows.Next() {
		var scope, key string
		if err := krows.Scan(&scope, &key); err != nil {
			return State{}, err
		}
		switch apikeys.Scope(scope) {
		case apikeys.ScopeMain:
			st.MainKey = key
		case apikeys.ScopeNZB:
			st.NZBKey = key
		}
	}
	if err := krows.Err(); err != nil {
		return State{}, err
	}
	if st.BandwidthLimit, err = settings.New(im.o.Store).BandwidthLimit(ctx); err != nil {
		st.BandwidthLimit = 0
	}
	if st.KeepDeleted, err = settings.New(im.o.Store).HistoryKeepDeleted(ctx); err != nil {
		st.KeepDeleted = true
	}
	if st.FailHopeless, err = settings.New(im.o.Store).FailHopelessJobs(ctx); err != nil {
		st.FailHopeless = true
	}
	st.FeedURLs = map[string]string{}
	frows, err := db.QueryContext(ctx, `SELECT name, url FROM rss_feeds`)
	if err != nil {
		return State{}, fmt.Errorf("sabimport: read RSS feeds: %w", err)
	}
	defer func() { _ = frows.Close() }()
	for frows.Next() {
		var name, u string
		if err := frows.Scan(&name, &u); err != nil {
			return State{}, err
		}
		st.FeedURLs[u] = name
	}
	if err := frows.Err(); err != nil {
		return State{}, err
	}
	srows, err := db.QueryContext(ctx, `SELECT name FROM sorters`)
	if err != nil {
		return State{}, fmt.Errorf("sabimport: read sorters: %w", err)
	}
	defer func() { _ = srows.Close() }()
	for srows.Next() {
		var name string
		if err := srows.Scan(&name); err != nil {
			return State{}, err
		}
		st.SorterNames = append(st.SorterNames, name)
	}
	if err := srows.Err(); err != nil {
		return State{}, err
	}
	return st, nil
}

// Preview parses file and returns what importing it would do. Nothing in the
// configuration changes. The returned token applies the preview until it
// expires.
func (im *Importer) Preview(ctx context.Context, file []byte) (string, Preview, error) {
	parsed, err := Parse(bytes.NewReader(file))
	if err != nil {
		return "", Preview{}, err
	}
	cur, err := im.LoadState(ctx)
	if err != nil {
		return "", Preview{}, err
	}
	pv := Plan(ctx, parsed, cur)
	detach(&pv)
	token := newID()
	exp := time.Now().Add(im.o.TTL)
	pv.Token, pv.ExpiresAt = token, exp.UTC().Format(time.RFC3339)
	p := &pending{pv: pv}
	p.timer = time.AfterFunc(im.o.TTL, func() { im.drop(token) })
	im.mu.Lock()
	im.pending[token] = p
	im.mu.Unlock()
	return token, publicCopy(pv), nil
}

// publicCopy returns pv without the unexported secret fields.
func publicCopy(pv Preview) Preview {
	out := pv
	out.Servers = append([]ServerPlan(nil), pv.Servers...)
	for i := range out.Servers {
		out.Servers[i].srv = servers.Server{}
	}
	out.Feeds = append([]FeedPlan(nil), pv.Feeds...)
	for i := range out.Feeds {
		out.Feeds[i].url = ""
	}
	out.Sorters = append([]SorterPlan(nil), pv.Sorters...)
	out.APIKeys = append([]KeyPlan(nil), pv.APIKeys...)
	for i := range out.APIKeys {
		out.APIKeys[i].key = ""
	}
	return out
}

// detach copies every retained string so the (larger) uploaded text can be
// garbage collected as soon as the preview is built.
func detach(pv *Preview) {
	for i := range pv.Servers {
		s := &pv.Servers[i].srv
		s.Name, s.Host, s.Username = strings.Clone(s.Name), strings.Clone(s.Host), strings.Clone(s.Username)
		s.Password, s.Account = strings.Clone(s.Password), strings.Clone(s.Account)
		pv.Servers[i].Key = strings.Clone(pv.Servers[i].Key)
	}
	for i := range pv.Categories {
		pv.Categories[i].Name, pv.Categories[i].Dir = strings.Clone(pv.Categories[i].Name), strings.Clone(pv.Categories[i].Dir)
	}
	for i := range pv.APIKeys {
		pv.APIKeys[i].key = strings.Clone(pv.APIKeys[i].key)
	}
	for i := range pv.Feeds {
		pv.Feeds[i].url = strings.Clone(pv.Feeds[i].url)
	}
}

func (im *Importer) drop(token string) bool {
	im.mu.Lock()
	defer im.mu.Unlock()
	p, ok := im.pending[token]
	if ok {
		p.timer.Stop()
		delete(im.pending, token)
	}
	return ok
}

// Cancel discards a preview. It reports whether the token existed.
func (im *Importer) Cancel(token string) bool { return im.drop(token) }

// Choices selects what an apply imports. A nil slice or pointer means the
// preview's default selection; an empty non-nil slice means none.
type Choices struct {
	// Servers lists the sabnzbd.ini server section names to import. Choosing
	// a duplicate overwrites the existing server with the same host, port
	// and username.
	Servers []string `json:"servers"`
	// Categories lists category names to import.
	Categories []string `json:"categories"`
	// ReplaceAPIKeys replaces API keys that differ from the ones in use.
	ReplaceAPIKeys bool `json:"replace_api_keys"`
	// Bandwidth overrides whether the bandwidth limit is applied.
	Bandwidth *bool `json:"bandwidth"`
	// Actions chooses per item what happens to it, keyed "server:<key>" or
	// "category:<name>": ActionSkip leaves it out, ActionReplace imports it
	// over the one here with the same host, port and user (server) or name
	// (category), ActionAddSecond imports it as an extra entry next to that
	// one. An action wins over the Servers and Categories lists.
	Actions map[string]string `json:"actions"`
	// Feeds lists the RSS feed keys to import (GONZBD-190); nil takes the
	// preview's selection.
	Feeds []string `json:"feeds"`
	// Sorters lists the sorter keys to import (GONZBD-191); nil takes the
	// preview's selection.
	Sorters []string `json:"sorters"`
	// PathMap maps folder prefixes of the old installation to folders here;
	// the category folders it matches are rewritten before they are stored.
	PathMap []PathMapping `json:"path_map"`
}

// What to do with an item the file shares with the current configuration.
const (
	ActionSkip      = "skip"
	ActionReplace   = "replace"
	ActionAddSecond = "add_second"
)

// AppliedItem is one entry of the apply report.
type AppliedItem struct {
	Name   string `json:"name"`
	Action string `json:"action"` // created, updated, skipped
	Reason string `json:"reason,omitempty"`
}

// ServerCheck is the post-import connection check of one server.
type ServerCheck struct {
	Name    string `json:"name"`
	Host    string `json:"host"`
	Port    int    `json:"port"`
	OK      bool   `json:"ok"`
	Skipped bool   `json:"skipped,omitempty"`
	Stage   string `json:"stage,omitempty"`
	Message string `json:"message"`
}

// PathCheck is the post-import storage check of one directory.
type PathCheck struct {
	Role    string `json:"role"`
	Path    string `json:"path"`
	OK      bool   `json:"ok"`
	Skipped bool   `json:"skipped,omitempty"`
	Message string `json:"message"`
}

// ApplyResult reports an apply.
type ApplyResult struct {
	ImportID   string        `json:"import_id"`
	Servers    []AppliedItem `json:"servers"`
	Categories []AppliedItem `json:"categories"`
	APIKeys    []AppliedItem `json:"api_keys"`
	Feeds      []AppliedItem `json:"feeds"`
	Sorters    []AppliedItem `json:"sorters"`
	Bandwidth  *AppliedItem  `json:"bandwidth,omitempty"`
	// HistoryArchive reports the disable_archive switch when the file had one.
	HistoryArchive *AppliedItem `json:"history_archive,omitempty"`
	// FailHopeless reports the fail_hopeless_jobs switch when the file had one.
	FailHopeless *AppliedItem `json:"fail_hopeless,omitempty"`
	// Folders reports the incomplete and complete folder: updated when a
	// mapping applied to them, skipped with the reason when it did not.
	Folders           []AppliedItem `json:"folders"`
	ServerChecks      []ServerCheck `json:"server_checks"`
	PathChecks        []PathCheck   `json:"path_checks"`
	RollbackAvailable bool          `json:"rollback_available"`
	Warnings          []string      `json:"warnings"`
	// Backup names the backup made before the import (see Options.BackupFirst).
	Backup string `json:"backup,omitempty"`
}

func pick(sel []string, all []string, def func(string) bool, what string) (map[string]bool, error) {
	out := map[string]bool{}
	if sel == nil {
		for _, k := range all {
			if def(k) {
				out[k] = true
			}
		}
		return out, nil
	}
	known := map[string]bool{}
	for _, k := range all {
		known[k] = true
	}
	for _, k := range sel {
		if !known[k] {
			return nil, fmt.Errorf("%w: unknown %s %q", ErrBadChoice, what, k)
		}
		out[k] = true
	}
	return out, nil
}

// Apply imports the selected parts of a preview in one transaction, after
// saving a rollback copy of everything it may change. It then checks the
// imported servers and paths and reports failures in the result; a failing
// check does not undo the import.
func (im *Importer) Apply(ctx context.Context, token string, ch Choices) (ApplyResult, error) {
	im.applyMu.Lock()
	defer im.applyMu.Unlock()
	im.mu.Lock()
	p, ok := im.pending[token]
	im.mu.Unlock()
	if !ok {
		return ApplyResult{}, ErrUnknownToken
	}
	pv := p.pv

	var skeys, ckeys []string
	for _, s := range pv.Servers {
		skeys = append(skeys, s.Key)
	}
	for _, c := range pv.Categories {
		ckeys = append(ckeys, c.Name)
	}
	byKey := map[string]*ServerPlan{}
	for i := range pv.Servers {
		byKey[pv.Servers[i].Key] = &pv.Servers[i]
	}
	selServers, err := pick(ch.Servers, skeys, func(k string) bool { return byKey[k].Selected }, "server")
	if err != nil {
		return ApplyResult{}, err
	}
	selCats, err := pick(ch.Categories, ckeys, func(string) bool { return true }, "category")
	if err != nil {
		return ApplyResult{}, err
	}
	var fkeys []string
	fsel := map[string]bool{}
	for _, f := range pv.Feeds {
		fkeys = append(fkeys, f.Key)
		fsel[f.Key] = f.Selected
	}
	selFeeds, err := pick(ch.Feeds, fkeys, func(k string) bool { return fsel[k] }, "feed")
	if err != nil {
		return ApplyResult{}, err
	}
	var okeys []string
	osel := map[string]bool{}
	for _, o := range pv.Sorters {
		okeys = append(okeys, o.Key)
		osel[o.Key] = o.Selected
	}
	selSorters, err := pick(ch.Sorters, okeys, func(k string) bool { return osel[k] }, "sorter")
	if err != nil {
		return ApplyResult{}, err
	}

	second, err := applyActions(ch, pv, selServers, selCats)
	if err != nil {
		return ApplyResult{}, err
	}
	for k := range selServers {
		if !byKey[k].Importable {
			return ApplyResult{}, fmt.Errorf("%w: server %q cannot be imported: %s", ErrBadChoice, k, byKey[k].Problem)
		}
	}
	if err := checkPathMap(ch.PathMap); err != nil {
		return ApplyResult{}, err
	}

	newDirs, folderItems := im.planFolders(pv, ch.PathMap)
	res := ApplyResult{ImportID: newID(), Servers: []AppliedItem{}, Categories: []AppliedItem{}, APIKeys: []AppliedItem{}, Feeds: []AppliedItem{}, Sorters: []AppliedItem{}, Folders: folderItems,
		ServerChecks: []ServerCheck{}, PathChecks: []PathCheck{}, Warnings: []string{}}
	if im.o.BackupFirst != nil {
		name, berr := im.o.BackupFirst(ctx)
		if berr != nil {
			return ApplyResult{}, fmt.Errorf("sabimport: the backup before the import failed, nothing was imported: %w", berr)
		}
		res.Backup = name
	}
	var applied []servers.Server
	var appliedDirs []string
	err = im.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		snap, err := takeSnapshot(ctx, tx)
		if err != nil {
			return err
		}
		if applied, err = im.applyServers(ctx, tx, pv.Servers, selServers, second, &res); err != nil {
			return err
		}
		if appliedDirs, err = im.applyCategories(ctx, tx, pv.Categories, selCats, second, ch.PathMap, &res); err != nil {
			return err
		}
		if newDirs != nil {
			if snap.Storage, err = snapStorageOf(ctx, tx); err != nil {
				return err
			}
			if err := storage.SaveTx(ctx, tx, *newDirs); err != nil {
				return err
			}
		}
		if err := applyKeys(ctx, tx, pv.APIKeys, ch.ReplaceAPIKeys, &res); err != nil {
			return err
		}
		if err := applyBandwidth(ctx, tx, pv.Bandwidth, ch.Bandwidth, &res); err != nil {
			return err
		}
		if err := applyHistoryArchive(ctx, tx, pv.HistoryArchive, &res); err != nil {
			return err
		}
		if err := applyFailHopeless(ctx, tx, pv.FailHopeless, &res); err != nil {
			return err
		}
		if snap.Feeds, err = applyFeeds(ctx, tx, pv.Feeds, selFeeds, &res); err != nil {
			return err
		}
		if snap.Sorters, err = applySorters(ctx, tx, pv.Sorters, selSorters, &res); err != nil {
			return err
		}
		sj, err := json.Marshal(snap)
		if err != nil {
			return err
		}
		sum, err := json.Marshal(res)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE sab_imports SET snapshot = ''`); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO sab_imports(id, applied_at, summary, snapshot) VALUES (?, ?, ?, ?)`,
			res.ImportID, nowStr(), string(sum), string(sj))
		return err
	})
	if err != nil {
		return ApplyResult{}, fmt.Errorf("sabimport: apply: %w", err)
	}
	im.drop(token)
	if newDirs != nil {
		im.o.Folders.Set(*newDirs) // new jobs use the folders; running jobs keep theirs
	}
	res.RollbackAvailable = true
	if im.o.OnChange != nil {
		if err := im.o.OnChange(ctx); err != nil {
			res.Warnings = append(res.Warnings, "the imported servers were saved but could not be loaded yet: "+err.Error())
		}
	}
	res.ServerChecks = im.checkServers(ctx, applied)
	res.PathChecks = im.checkPaths(pv, appliedDirs)
	for _, c := range res.ServerChecks {
		if !c.OK && !c.Skipped {
			res.Warnings = append(res.Warnings, fmt.Sprintf("server %q: %s", c.Name, c.Message))
		}
	}
	for _, c := range res.PathChecks {
		if !c.OK && !c.Skipped {
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s: %s", c.Role, c.Message))
		}
	}
	im.o.Logger.Info("sabnzbd import applied", "import", res.ImportID, "servers", len(applied), "categories", len(appliedDirs))
	return res, nil
}

// serverSelect reads servers with the name and allowance of their shared
// account (the legacy servers.account columns are no longer the truth).
const serverSelect = `SELECT s.id, s.name, s.host, s.port, s.tls, s.username, s.password, s.max_conns, s.pipeline_depth,
	s.priority, s.role, s.enabled, s.retention_days, s.required, s.optional, s.provider_group, COALESCE(a.name, ''), COALESCE(a.max_conns, 0), s.quota_bytes,
	s.quota_period, s.quota_reset_day, s.created_at, s.updated_at, s.ip_version
	FROM servers s LEFT JOIN accounts a ON a.id = s.account_id`

const serverCols = `id, name, host, port, tls, username, password, max_conns, pipeline_depth, priority,
	role, enabled, retention_days, required, optional, provider_group, account, account_max_conns, quota_bytes, quota_period,
	quota_reset_day, created_at, updated_at, ip_version`

func (im *Importer) applyServers(ctx context.Context, tx *sql.Tx, plans []ServerPlan, sel, second map[string]bool, res *ApplyResult) ([]servers.Server, error) {
	var existing []snapServer
	rows, err := tx.QueryContext(ctx, serverSelect)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		s, err := scanServer(rows)
		if err != nil {
			_ = rows.Close()
			return nil, err
		}
		existing = append(existing, s)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	var applied []servers.Server
	now := nowStr()
	for _, sp := range plans {
		if !sel[sp.Key] {
			res.Servers = append(res.Servers, AppliedItem{Name: sp.Name, Action: "skipped", Reason: skipReason(sp)})
			continue
		}
		s, err := sp.srv.Normalized()
		if err != nil {
			return nil, fmt.Errorf("server %q: %w", sp.Name, err)
		}
		id := dupKey(s.Host, s.Port, s.Username)
		var cur *snapServer
		extra := second["server:"+sp.Key]
		for i := range existing {
			if !extra && dupKey(existing[i].Host, existing[i].Port, existing[i].Username) == id {
				cur = &existing[i]
				break
			}
		}
		row := snapServer{Name: s.Name, Host: s.Host, Port: s.Port, TLS: s.TLS, Username: s.Username, Password: s.Password,
			MaxConns: s.MaxConns, PipelineDepth: s.PipelineDepth, Priority: s.Priority, Role: s.Role, Enabled: s.Enabled,
			RetentionDays: s.RetentionDays, Required: s.Required, Optional: s.Optional, ProviderGroup: s.ProviderGroup, Account: s.Account, AccountMaxConns: s.AccountMaxConns, QuotaBytes: s.QuotaBytes,
			QuotaPeriod: s.QuotaPeriod, QuotaResetDay: s.QuotaResetDay, UpdatedAt: now, IPVersion: s.IPVersion}
		action, why := "created", ""
		if extra {
			row.Name, why = uniqueServerName(existing, row.Name), "added next to the server with the same host and user"
		}
		if cur != nil {
			row.ID, row.CreatedAt = cur.ID, cur.CreatedAt
			row.ProviderGroup = cur.ProviderGroup // SABnzbd has no such setting: keep the user's
			if row.IPVersion == servers.IPAuto || row.IPVersion == "" {
				// The switch only restricts: leave the family the user chose on the existing server.
				row.IPVersion = cur.IPVersion
			}
			action = "updated"
			if err := writeServer(ctx, tx, row, true); err != nil {
				return nil, err
			}
			*cur = row
		} else {
			row.ID, row.CreatedAt = newID()[:16], now
			if err := writeServer(ctx, tx, row, false); err != nil {
				return nil, err
			}
			existing = append(existing, row)
		}
		s.ID = row.ID
		applied = append(applied, s)
		res.Servers = append(res.Servers, AppliedItem{Name: row.Name, Action: action, Reason: why})
	}
	return applied, nil
}

func skipReason(sp ServerPlan) string {
	switch {
	case !sp.Importable:
		return sp.Problem
	case sp.Duplicate:
		return "duplicate of " + sp.DuplicateOf + "; not selected"
	}
	return "not selected"
}

func writeServer(ctx context.Context, tx *sql.Tx, s snapServer, update bool) error {
	q := `INSERT INTO servers (` + serverCols + `) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`
	if update {
		q += ` ON CONFLICT(id) DO UPDATE SET name=excluded.name, host=excluded.host, port=excluded.port, tls=excluded.tls,
			username=excluded.username, password=excluded.password, max_conns=excluded.max_conns,
			pipeline_depth=excluded.pipeline_depth, priority=excluded.priority, role=excluded.role,
			enabled=excluded.enabled, retention_days=excluded.retention_days, required=excluded.required,
			optional=excluded.optional, provider_group=excluded.provider_group, account=excluded.account,
			account_max_conns=excluded.account_max_conns, quota_bytes=excluded.quota_bytes,
			quota_period=excluded.quota_period, quota_reset_day=excluded.quota_reset_day,
			created_at=excluded.created_at, updated_at=excluded.updated_at, ip_version=excluded.ip_version`
	}
	_, err := tx.ExecContext(ctx, q, s.ID, s.Name, s.Host, s.Port, s.TLS, s.Username, s.Password, s.MaxConns, s.PipelineDepth,
		s.Priority, s.Role, s.Enabled, s.RetentionDays, s.Required, s.Optional, s.ProviderGroup, s.Account, s.AccountMaxConns, s.QuotaBytes, s.QuotaPeriod,
		s.QuotaResetDay, s.CreatedAt, s.UpdatedAt, firstNonEmpty(s.IPVersion, servers.IPAuto))
	if err != nil {
		return err
	}
	// One SABnzbd server is one endpoint of one server entry (GONZBD-247):
	// the entry's primary endpoint is the address just written. Alternative
	// endpoints the user added to an existing server stay.
	if err := servers.SyncPrimaryEndpoint(ctx, tx, s.ID, s.Host, s.Port, s.TLS); err != nil {
		return err
	}
	return linkAccount(ctx, tx, s)
}

// linkAccount joins the server to the shared account its snapshot names,
// creating the account or updating its allowance, or detaches it.
func linkAccount(ctx context.Context, tx *sql.Tx, s snapServer) error {
	id := ""
	if s.Account != "" {
		err := tx.QueryRowContext(ctx, `SELECT id FROM accounts WHERE name = ?`, s.Account).Scan(&id)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			id = newID()
			if _, err := tx.ExecContext(ctx, `INSERT INTO accounts (id, name, max_conns) VALUES (?,?,?)`, id, s.Account, max(s.AccountMaxConns, 1)); err != nil {
				return err
			}
		case err != nil:
			return err
		default:
			if _, err := tx.ExecContext(ctx, `UPDATE accounts SET max_conns = ? WHERE id = ?`, max(s.AccountMaxConns, 1), id); err != nil {
				return err
			}
		}
	}
	_, err := tx.ExecContext(ctx, `UPDATE servers SET account_id = ? WHERE id = ?`, id, s.ID)
	return err
}

func (im *Importer) applyCategories(ctx context.Context, tx *sql.Tx, plans []CategoryPlan, sel, second map[string]bool, pathMap []PathMapping, res *ApplyResult) ([]string, error) {
	var picked []CategoryPlan
	for _, c := range plans {
		if sel[c.Name] {
			picked = append(picked, c)
		} else {
			res.Categories = append(res.Categories, AppliedItem{Name: c.Name, Action: "skipped", Reason: "not selected"})
		}
	}
	// SABnzbd's own order keeps the display order.
	for i := 1; i < len(picked); i++ {
		for j := i; j > 0 && picked[j].order < picked[j-1].order; j-- {
			picked[j], picked[j-1] = picked[j-1], picked[j]
		}
	}
	var dirs []string
	now := nowStr()
	for _, c := range picked {
		dir := im.mapCategoryDir(c.Dir, pathMap)
		name, extra := c.Name, second["category:"+c.Name]
		if extra {
			var err error
			if name, err = uniqueCategoryName(ctx, tx, c.Name); err != nil {
				return nil, err
			}
		}
		action, why := "updated", ""
		n := int64(0)
		aliases := encodeAliases(c.Aliases)
		if !extra {
			r, err := tx.ExecContext(ctx, `UPDATE categories SET name = ?, dir = ?, priority = ?, post_process = ?, updated_at = ? WHERE name = ? COLLATE NOCASE`,
				name, dir, c.Priority, c.PostProcess, now, name)
			if err != nil {
				return nil, err
			}
			n, _ = r.RowsAffected()
			if n > 0 && len(c.Aliases) > 0 {
				// SABnzbd's indexer categories replace the aliases; without
				// any the category keeps its own.
				if _, err := tx.ExecContext(ctx, `UPDATE categories SET aliases = ? WHERE name = ? COLLATE NOCASE`, aliases, name); err != nil {
					return nil, err
				}
			}
		} else {
			why = "added next to the category with the same name"
		}
		if n == 0 {
			action = "created"
			if _, err := tx.ExecContext(ctx, `INSERT INTO categories(name, dir, priority, post_process, aliases, position, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, (SELECT COALESCE(MAX(position), 0) + 1 FROM categories), ?, ?)`, name, dir, c.Priority, c.PostProcess, aliases, now, now); err != nil {
				return nil, err
			}
		}
		res.Categories = append(res.Categories, AppliedItem{Name: name, Action: action, Reason: why})
		if isAbs(dir) {
			dirs = append(dirs, dir)
		}
	}
	return dirs, nil
}

// mapCategoryDir rewrites an absolute category folder with the path map; a
// result inside the complete folder is stored relative to it.
func (im *Importer) mapCategoryDir(dir string, m []PathMapping) string {
	if !isAbs(dir) || len(m) == 0 {
		return dir
	}
	mapped, ok := mapDir(dir, m)
	if !ok {
		return dir
	}
	if complete, _ := im.dirs(); strings.TrimRight(complete, "/") != "" {
		base := strings.TrimRight(complete, "/")
		if mapped == base {
			return ""
		}
		if rel, under := strings.CutPrefix(mapped, base+"/"); under {
			return rel
		}
	}
	return mapped
}

// uniqueCategoryName returns name, or name (2), name (3) ... when taken.
func uniqueCategoryName(ctx context.Context, tx *sql.Tx, name string) (string, error) {
	cand := name
	for i := 2; ; i++ {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM categories WHERE name = ? COLLATE NOCASE`, cand).Scan(&n); err != nil {
			return "", err
		}
		if n == 0 {
			return cand, nil
		}
		cand = fmt.Sprintf("%s (%d)", name, i)
	}
}

func uniqueServerName(existing []snapServer, name string) string {
	taken := func(n string) bool {
		for _, e := range existing {
			if strings.EqualFold(e.Name, n) {
				return true
			}
		}
		return false
	}
	base := name
	for i := 2; taken(name); i++ {
		name = fmt.Sprintf("%s (%d)", base, i)
	}
	return name
}

// applyActions applies the per-item actions of the choices to the selected
// sets and returns the items to add as a second entry ("server:<key>" and
// "category:<name>").
func applyActions(ch Choices, pv Preview, selServers, selCats map[string]bool) (map[string]bool, error) {
	second := map[string]bool{}
	servers, cats := map[string]bool{}, map[string]bool{}
	for _, s := range pv.Servers {
		servers[s.Key] = true
	}
	for _, c := range pv.Categories {
		cats[c.Name] = true
	}
	for key, act := range ch.Actions {
		kind, id, _ := strings.Cut(key, ":")
		var sel map[string]bool
		switch {
		case kind == "server" && servers[id]:
			sel = selServers
		case kind == "category" && cats[id]:
			sel = selCats
		default:
			return nil, fmt.Errorf("%w: unknown item %q", ErrBadChoice, key)
		}
		switch act {
		case ActionSkip:
			delete(sel, id)
		case ActionReplace:
			sel[id] = true
		case ActionAddSecond:
			sel[id] = true
			second[key] = true
		default:
			return nil, fmt.Errorf("%w: unknown action %q for %s (use skip, replace or add_second)", ErrBadChoice, act, key)
		}
	}
	return second, nil
}

// checkPathMap refuses mappings that are not absolute folders or climb out
// of their folder.
func checkPathMap(m []PathMapping) error {
	for _, pm := range m {
		if strings.TrimSpace(pm.From) == "" {
			return fmt.Errorf("%w: a path mapping has no source folder", ErrBadChoice)
		}
		if pm.To == "" {
			continue // unmapped
		}
		if !strings.HasPrefix(pm.To, "/") || strings.ContainsRune(pm.To, 0) {
			return fmt.Errorf("%w: %q is not an absolute folder", ErrBadChoice, pm.To)
		}
		for _, seg := range strings.Split(pm.To, "/") {
			if seg == ".." {
				return fmt.Errorf("%w: %q must not climb out of its folder", ErrBadChoice, pm.To)
			}
		}
	}
	return nil
}

func isAbs(p string) bool { return strings.HasPrefix(p, "/") || winDrive.MatchString(p) }

func applyKeys(ctx context.Context, tx *sql.Tx, plans []KeyPlan, replace bool, res *ApplyResult) error {
	for _, k := range plans {
		var cur string
		err := tx.QueryRowContext(ctx, `SELECT key FROM api_keys WHERE scope = ?`, k.Scope).Scan(&cur)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		name := k.Scope + " API key"
		switch {
		case cur == k.key:
			res.APIKeys = append(res.APIKeys, AppliedItem{Name: name, Action: "skipped", Reason: "already in use"})
		case cur != "" && !replace:
			res.APIKeys = append(res.APIKeys, AppliedItem{Name: name, Action: "skipped", Reason: "differs from the key in use; not replaced"})
		default:
			if _, err := tx.ExecContext(ctx, `INSERT INTO api_keys(scope, key, updated_at) VALUES (?, ?, ?)
ON CONFLICT(scope) DO UPDATE SET key = excluded.key, updated_at = excluded.updated_at`, k.Scope, k.key, nowStr()); err != nil {
				return err
			}
			action := "created"
			if cur != "" {
				action = "updated"
			}
			res.APIKeys = append(res.APIKeys, AppliedItem{Name: name, Action: action})
		}
	}
	return nil
}

// applyHistoryArchive stores history_keep_deleted from SABnzbd's
// disable_archive. It is a switch with no conflict to choose, so it is applied
// whenever the file carries it.
func applyHistoryArchive(ctx context.Context, tx *sql.Tx, hp *HistoryArchivePlan, res *ApplyResult) error {
	if hp == nil {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO settings(key, value, updated_at) VALUES (?, ?, ?)
ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		settings.KeyHistoryKeepDeleted, strconv.FormatBool(hp.KeepDeleted), nowStr()); err != nil {
		return err
	}
	res.HistoryArchive = &AppliedItem{Name: "keep deleted jobs in the archive", Action: "updated"}
	return nil
}

// applyFailHopeless stores fail_hopeless_jobs from SABnzbd's switch of the same
// name; no conflict to choose, so it is applied whenever the file carries it.
func applyFailHopeless(ctx context.Context, tx *sql.Tx, fp *FailHopelessPlan, res *ApplyResult) error {
	if fp == nil {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO settings(key, value, updated_at) VALUES (?, ?, ?)
ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		settings.KeyFailHopeless, strconv.FormatBool(fp.Enabled), nowStr()); err != nil {
		return err
	}
	res.FailHopeless = &AppliedItem{Name: "fail jobs that cannot complete", Action: "updated"}
	return nil
}

func applyBandwidth(ctx context.Context, tx *sql.Tx, bp *BandwidthPlan, choice *bool, res *ApplyResult) error {
	if bp == nil {
		return nil
	}
	want := bp.Selected
	if choice != nil {
		want = *choice
	}
	if !want {
		res.Bandwidth = &AppliedItem{Name: "bandwidth limit", Action: "skipped", Reason: "not selected"}
		return nil
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO settings(key, value, updated_at) VALUES (?, ?, ?)
ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		settings.KeyBandwidthLimit, strconv.FormatInt(bp.BytesPerSecond, 10), nowStr()); err != nil {
		return err
	}
	res.Bandwidth = &AppliedItem{Name: "bandwidth limit", Action: "updated"}
	return nil
}

// ---- post-import checks ----

func (im *Importer) checkServers(ctx context.Context, applied []servers.Server) []ServerCheck {
	out := make([]ServerCheck, len(applied))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	for i, s := range applied {
		out[i] = ServerCheck{Name: s.Name, Host: s.Host, Port: s.Port}
		if !s.Enabled {
			out[i].Skipped, out[i].Message = true, "the server is disabled, so it was not tested"
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			r := im.o.TestServer(ctx, s)
			out[i].OK, out[i].Stage, out[i].Message = r.OK, r.Stage, r.Message
		}()
	}
	wg.Wait()
	return out
}

func (im *Importer) checkPaths(pv Preview, categoryDirs []string) []PathCheck {
	seen := map[string]bool{}
	var out []PathCheck
	add := func(role, p string, mustExist bool) {
		if p == "" || seen[role+"|"+p] {
			return
		}
		seen[role+"|"+p] = true
		pc := PathCheck{Role: role, Path: p}
		if !isAbs(p) {
			pc.Skipped, pc.Message = true, "relative to SABnzbd's own folders; it cannot be checked here"
			out = append(out, pc)
			return
		}
		if err := storage.ValidateDir(p, storage.ValidateOptions{MustExist: mustExist}); err != nil {
			pc.Message = err.Error()
		} else {
			pc.OK, pc.Message = true, "exists and is writable"
		}
		out = append(out, pc)
	}
	complete, incomplete := im.dirs()
	add("complete directory (running)", complete, true)
	add("incomplete directory (running)", incomplete, true)
	for _, p := range pv.Paths {
		add("imported "+p.Setting, p.Value, true)
	}
	for _, d := range categoryDirs {
		add("imported category folder", d, true)
	}
	if out == nil {
		out = []PathCheck{}
	}
	return out
}

// ---- snapshot and rollback ----

type snapServer struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Host            string `json:"host"`
	Port            int    `json:"port"`
	TLS             bool   `json:"tls"`
	Username        string `json:"username"`
	Password        string `json:"password"`
	MaxConns        int    `json:"max_conns"`
	PipelineDepth   int    `json:"pipeline_depth"`
	Priority        int    `json:"priority"`
	Role            string `json:"role"`
	Enabled         bool   `json:"enabled"`
	RetentionDays   int    `json:"retention_days"`
	Required        bool   `json:"required"`
	Optional        bool   `json:"optional"`
	ProviderGroup   string `json:"provider_group"`
	Account         string `json:"account"`
	AccountMaxConns int    `json:"account_max_conns"`
	QuotaBytes      int64  `json:"quota_bytes"`
	QuotaPeriod     string `json:"quota_period"`
	QuotaResetDay   int    `json:"quota_reset_day"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
	// IPVersion is the address family; empty in a snapshot taken before the
	// field existed, which restores as automatic.
	IPVersion string `json:"ip_version,omitempty"`
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

type snapCategory struct {
	Name        string `json:"name"`
	Dir         string `json:"dir"`
	Priority    int    `json:"priority"`
	PostProcess int    `json:"post_process"`
	Position    int    `json:"position"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
	// GONZBD-137 columns.
	SpeedCap         int64  `json:"speed_cap"`
	DirectUnpack     int    `json:"direct_unpack"`
	MatchPatterns    string `json:"match_patterns"`
	StartBeforeLower bool   `json:"start_before_lower"`
	// GONZBD-175 and GONZBD-177 columns; nil (a snapshot from before) is -1,
	// follow the default.
	Deobfuscate   *int `json:"deobfuscate,omitempty"`
	RemoveSamples *int `json:"remove_samples,omitempty"`
	// Aliases is the JSON array of GONZBD-187; "" (a snapshot from before) is none.
	Aliases string `json:"aliases,omitempty"`
}

// encodeAliases is the JSON array stored in categories.aliases.
func encodeAliases(in []string) string {
	if in == nil {
		in = []string{}
	}
	b, _ := json.Marshal(in)
	return string(b)
}

func orFollow(p *int) int {
	if p == nil {
		return -1
	}
	return *p
}

type snapKey struct {
	Scope     string `json:"scope"`
	Key       string `json:"key"`
	UpdatedAt string `json:"updated_at"`
}

type snapSetting struct {
	Present   bool   `json:"present"`
	Value     string `json:"value"`
	UpdatedAt string `json:"updated_at"`
}

// snapStorage is the stored storage-settings row before an import changed the
// folders (GONZBD-153); Present is false when there was none.
type snapStorage struct {
	Present  bool             `json:"present"`
	Settings storage.Settings `json:"settings"`
	Prev     []string         `json:"prev"`
	Scanned  time.Time        `json:"scanned"`
	Found    int              `json:"found"`
	Bytes    int64            `json:"bytes"`
}

func snapStorageOf(ctx context.Context, tx *sql.Tx) (*snapStorage, error) {
	s, ok, err := storage.Load(ctx, tx)
	if err != nil {
		return nil, err
	}
	return &snapStorage{Present: ok, Settings: s, Prev: s.PrevIncomplete, Scanned: s.OrphanScannedAt, Found: s.OrphanFound, Bytes: s.OrphanBytes}, nil
}

type snapshot struct {
	// Storage is set only when the import changed the folders.
	Storage    *snapStorage   `json:"storage,omitempty"`
	Servers    []snapServer   `json:"servers"`
	Categories []snapCategory `json:"categories"`
	// ServerRows and CategoryRows are the whole rows of both tables, every
	// column by name. They win over the typed copies above, which stay for the
	// rollback copies written before them.
	ServerRows   []rawRow    `json:"server_rows,omitempty"`
	CategoryRows []rawRow    `json:"category_rows,omitempty"`
	APIKeys      []snapKey   `json:"api_keys"`
	Bandwidth    snapSetting `json:"bandwidth"`
	// KeepDeleted is history_keep_deleted before the import.
	KeepDeleted snapSetting `json:"keep_deleted"`
	// FailHopeless is fail_hopeless_jobs before the import.
	FailHopeless snapSetting `json:"fail_hopeless"`
	// Feeds are the RSS feeds the import created; a rollback removes them.
	Feeds []string `json:"feeds,omitempty"`
	// Sorters are the sorters the import created; a rollback removes them.
	Sorters []string `json:"sorters,omitempty"`
}

func scanServer(sc interface{ Scan(...any) error }) (snapServer, error) {
	var s snapServer
	err := sc.Scan(&s.ID, &s.Name, &s.Host, &s.Port, &s.TLS, &s.Username, &s.Password, &s.MaxConns, &s.PipelineDepth,
		&s.Priority, &s.Role, &s.Enabled, &s.RetentionDays, &s.Required, &s.Optional, &s.ProviderGroup, &s.Account, &s.AccountMaxConns, &s.QuotaBytes,
		&s.QuotaPeriod, &s.QuotaResetDay, &s.CreatedAt, &s.UpdatedAt, &s.IPVersion)
	return s, err
}

func takeSnapshot(ctx context.Context, tx *sql.Tx) (snapshot, error) {
	snap := snapshot{Servers: []snapServer{}, Categories: []snapCategory{}, APIKeys: []snapKey{}}
	rows, err := tx.QueryContext(ctx, serverSelect+` ORDER BY s.id`)
	if err != nil {
		return snap, err
	}
	for rows.Next() {
		s, err := scanServer(rows)
		if err != nil {
			_ = rows.Close()
			return snap, err
		}
		snap.Servers = append(snap.Servers, s)
	}
	if err := rows.Close(); err != nil {
		return snap, err
	}
	if snap.ServerRows, err = dumpRows(ctx, tx, "servers", "id"); err != nil {
		return snap, err
	}
	if snap.CategoryRows, err = dumpRows(ctx, tx, "categories", "name"); err != nil {
		return snap, err
	}
	crows, err := tx.QueryContext(ctx, `SELECT name, dir, priority, post_process, position, created_at, updated_at, speed_cap, direct_unpack, match_patterns, start_before_lower, deobfuscate, remove_samples, aliases FROM categories ORDER BY name`)
	if err != nil {
		return snap, err
	}
	for crows.Next() {
		var c snapCategory
		var deob, samples int
		if err := crows.Scan(&c.Name, &c.Dir, &c.Priority, &c.PostProcess, &c.Position, &c.CreatedAt, &c.UpdatedAt, &c.SpeedCap, &c.DirectUnpack, &c.MatchPatterns, &c.StartBeforeLower, &deob, &samples, &c.Aliases); err != nil {
			_ = crows.Close()
			return snap, err
		}
		c.Deobfuscate, c.RemoveSamples = &deob, &samples
		snap.Categories = append(snap.Categories, c)
	}
	if err := crows.Close(); err != nil {
		return snap, err
	}
	krows, err := tx.QueryContext(ctx, `SELECT scope, key, updated_at FROM api_keys ORDER BY scope`)
	if err != nil {
		return snap, err
	}
	for krows.Next() {
		var k snapKey
		if err := krows.Scan(&k.Scope, &k.Key, &k.UpdatedAt); err != nil {
			_ = krows.Close()
			return snap, err
		}
		snap.APIKeys = append(snap.APIKeys, k)
	}
	if err := krows.Close(); err != nil {
		return snap, err
	}
	err = tx.QueryRowContext(ctx, `SELECT value, updated_at FROM settings WHERE key = ?`, settings.KeyBandwidthLimit).
		Scan(&snap.Bandwidth.Value, &snap.Bandwidth.UpdatedAt)
	switch {
	case err == nil:
		snap.Bandwidth.Present = true
	case !errors.Is(err, sql.ErrNoRows):
		return snap, err
	}
	err = tx.QueryRowContext(ctx, `SELECT value, updated_at FROM settings WHERE key = ?`, settings.KeyHistoryKeepDeleted).
		Scan(&snap.KeepDeleted.Value, &snap.KeepDeleted.UpdatedAt)
	switch {
	case err == nil:
		snap.KeepDeleted.Present = true
	case !errors.Is(err, sql.ErrNoRows):
		return snap, err
	}
	err = tx.QueryRowContext(ctx, `SELECT value, updated_at FROM settings WHERE key = ?`, settings.KeyFailHopeless).
		Scan(&snap.FailHopeless.Value, &snap.FailHopeless.UpdatedAt)
	switch {
	case err == nil:
		snap.FailHopeless.Present = true
	case !errors.Is(err, sql.ErrNoRows):
		return snap, err
	}
	return snap, nil
}

// Record describes an applied import.
type Record struct {
	ID                string          `json:"id"`
	AppliedAt         string          `json:"applied_at"`
	RolledBackAt      string          `json:"rolled_back_at,omitempty"`
	Summary           json.RawMessage `json:"summary"`
	RollbackAvailable bool            `json:"rollback_available"`
}

// Last returns the most recent applied import, or nil when there is none.
func (im *Importer) Last(ctx context.Context) (*Record, error) {
	var r Record
	var sum, snap string
	err := im.o.Store.Read().QueryRowContext(ctx,
		`SELECT id, applied_at, rolled_back_at, summary, snapshot FROM sab_imports ORDER BY applied_at DESC, rowid DESC LIMIT 1`).
		Scan(&r.ID, &r.AppliedAt, &r.RolledBackAt, &sum, &snap)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("sabimport: last import: %w", err)
	}
	r.Summary = json.RawMessage(sum)
	r.RollbackAvailable = r.RolledBackAt == "" && snap != ""
	return &r, nil
}

// RollbackResult reports a rollback.
type RollbackResult struct {
	ImportID     string `json:"import_id"`
	RolledBackAt string `json:"rolled_back_at"`
}

// Rollback restores servers, categories, API keys and the bandwidth limit to
// exactly what they were before the import id was applied. Changes made to
// those since the import are discarded. Only the most recent import can be
// rolled back; an empty id means that one.
func (im *Importer) Rollback(ctx context.Context, id string) (RollbackResult, error) {
	im.applyMu.Lock()
	defer im.applyMu.Unlock()
	var res RollbackResult
	err := im.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		var curID, rolled, snapJSON string
		err := tx.QueryRowContext(ctx, `SELECT id, rolled_back_at, snapshot FROM sab_imports ORDER BY applied_at DESC, rowid DESC LIMIT 1`).
			Scan(&curID, &rolled, &snapJSON)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNoImport
		}
		if err != nil {
			return err
		}
		switch {
		case id != "" && id != curID:
			return ErrNotLatest
		case rolled != "":
			return ErrAlreadyRolledBack
		case snapJSON == "":
			return ErrNoSnapshot
		}
		var snap snapshot
		if err := json.Unmarshal([]byte(snapJSON), &snap); err != nil {
			return fmt.Errorf("rollback copy is unreadable: %w", err)
		}
		if err := restore(ctx, tx, snap); err != nil {
			return err
		}
		res = RollbackResult{ImportID: curID, RolledBackAt: nowStr()}
		_, err = tx.ExecContext(ctx, `UPDATE sab_imports SET rolled_back_at = ?, snapshot = '' WHERE id = ?`, res.RolledBackAt, curID)
		return err
	})
	if err != nil {
		if errors.Is(err, ErrNoImport) || errors.Is(err, ErrNotLatest) || errors.Is(err, ErrAlreadyRolledBack) || errors.Is(err, ErrNoSnapshot) {
			return RollbackResult{}, err
		}
		return RollbackResult{}, fmt.Errorf("sabimport: rollback: %w", err)
	}
	im.reloadFolders(ctx)
	if im.o.OnChange != nil {
		if err := im.o.OnChange(ctx); err != nil {
			im.o.Logger.Warn("reload after sabnzbd rollback failed", "err", err)
		}
	}
	im.o.Logger.Info("sabnzbd import rolled back", "import", res.ImportID)
	return res, nil
}

func restore(ctx context.Context, tx *sql.Tx, snap snapshot) error {
	if err := dropFeeds(ctx, tx, snap.Feeds); err != nil {
		return err
	}
	if err := dropSorters(ctx, tx, snap.Sorters); err != nil {
		return err
	}
	if ss := snap.Storage; ss != nil {
		if ss.Present {
			s := ss.Settings
			s.PrevIncomplete, s.OrphanScannedAt, s.OrphanFound, s.OrphanBytes = ss.Prev, ss.Scanned, ss.Found, ss.Bytes
			if err := storage.SaveTx(ctx, tx, s); err != nil {
				return err
			}
		} else if err := storage.DeleteTx(ctx, tx); err != nil {
			return err
		}
	}
	// Servers that existed before keep their rows (and so their statistics);
	// only servers the import created are deleted.
	keep := map[string]bool{}
	srvCols, err := tableColumns(ctx, tx, "servers")
	if err != nil {
		return err
	}
	rawByID := map[string]rawRow{}
	for _, rr := range snap.ServerRows {
		rawByID[rr["id"].V] = rr
	}
	for _, s := range snap.Servers {
		keep[s.ID] = true
		if err := writeServer(ctx, tx, s, true); err != nil {
			return err
		}
		// Every other column comes back as it was (the account link was
		// restored by name above).
		if rr, ok := rawByID[s.ID]; ok {
			if err := updateRaw(ctx, tx, "servers", s.ID, srvCols, rr, "account_id"); err != nil {
				return err
			}
		}
	}
	rows, err := tx.QueryContext(ctx, `SELECT id FROM servers`)
	if err != nil {
		return err
	}
	var drop []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return err
		}
		if !keep[id] {
			drop = append(drop, id)
		}
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, id := range drop {
		if _, err := tx.ExecContext(ctx, `DELETE FROM servers WHERE id = ?`, id); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM categories`); err != nil {
		return err
	}
	if len(snap.CategoryRows) > 0 {
		catCols, err := tableColumns(ctx, tx, "categories")
		if err != nil {
			return err
		}
		for _, rr := range snap.CategoryRows {
			if err := insertRaw(ctx, tx, "categories", catCols, rr); err != nil {
				return err
			}
		}
		snap.Categories = nil
	}
	for _, c := range snap.Categories {
		pat := c.MatchPatterns
		if pat == "" {
			pat = "[]"
		}
		aliases := c.Aliases
		if aliases == "" {
			aliases = "[]"
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO categories(name, dir, priority, post_process, position, created_at, updated_at, speed_cap, direct_unpack, match_patterns, start_before_lower, deobfuscate, remove_samples, aliases) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			c.Name, c.Dir, c.Priority, c.PostProcess, c.Position, c.CreatedAt, c.UpdatedAt, c.SpeedCap, c.DirectUnpack, pat, c.StartBeforeLower,
			orFollow(c.Deobfuscate), orFollow(c.RemoveSamples), aliases); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM api_keys`); err != nil {
		return err
	}
	for _, k := range snap.APIKeys {
		if _, err := tx.ExecContext(ctx, `INSERT INTO api_keys(scope, key, updated_at) VALUES (?,?,?)`, k.Scope, k.Key, k.UpdatedAt); err != nil {
			return err
		}
	}
	if snap.Bandwidth.Present {
		_, err = tx.ExecContext(ctx, `INSERT INTO settings(key, value, updated_at) VALUES (?,?,?)
ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			settings.KeyBandwidthLimit, snap.Bandwidth.Value, snap.Bandwidth.UpdatedAt)
	} else {
		_, err = tx.ExecContext(ctx, `DELETE FROM settings WHERE key = ?`, settings.KeyBandwidthLimit)
	}
	if err != nil {
		return err
	}
	if snap.KeepDeleted.Present {
		_, err = tx.ExecContext(ctx, `INSERT INTO settings(key, value, updated_at) VALUES (?,?,?)
ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			settings.KeyHistoryKeepDeleted, snap.KeepDeleted.Value, snap.KeepDeleted.UpdatedAt)
	} else {
		_, err = tx.ExecContext(ctx, `DELETE FROM settings WHERE key = ?`, settings.KeyHistoryKeepDeleted)
	}
	if err != nil {
		return err
	}
	if snap.FailHopeless.Present {
		_, err = tx.ExecContext(ctx, `INSERT INTO settings(key, value, updated_at) VALUES (?,?,?)
ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			settings.KeyFailHopeless, snap.FailHopeless.Value, snap.FailHopeless.UpdatedAt)
	} else {
		_, err = tx.ExecContext(ctx, `DELETE FROM settings WHERE key = ?`, settings.KeyFailHopeless)
	}
	return err
}
