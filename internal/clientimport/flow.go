package clientimport

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/servers"
	"github.com/piwi3910/gonzo/internal/storage"
	"github.com/piwi3910/gonzo/internal/store"
)

// maxItems bounds what one file may map to; real settings are dozens.
const maxItems = 2000

// Options configures a Flow.
type Options struct {
	Store *store.Store
	// Folders, when set, is the live storage settings; the other client's
	// complete and incomplete folders are only imported when it is.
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
	// Notify, when set, is told of every applied import and rollback. The
	// event carries counts and names only, never a secret.
	Notify func(ctx context.Context, e Event)
	// TorrentPortFixed is set when the environment fixes the listening port
	// of the torrent client; an imported port is then not applied.
	TorrentPortFixed bool
	// OnSchedule runs after an apply or rollback changed the scheduler's
	// rules, so the running scheduler reads them again.
	OnSchedule func(ctx context.Context) error
	Logger     *slog.Logger

	// failAt, for tests, fails the apply at the item with this key after the
	// items before it were written.
	failAt string
}

// Event describes an applied import or a rollback for the activity feed.
type Event struct {
	Client    string
	Type      string // "applied" or "rolled_back"
	ImportID  string
	Created   int
	Updated   int
	Skipped   int
	Unchanged int
}

// Flow is the shared preview, apply and rollback of a Parser's client. It
// implements Engine.
type Flow struct {
	p       Parser
	o       Options
	pending *Pending[*held]
	applyMu sync.Mutex
}

// held is a preview waiting to be applied: the mapped items with their
// secrets, which never leave memory except into the tables they belong in.
type held struct {
	items []Item
	view  []PreviewItem
	// same marks items identical to what is here: nothing to import.
	same map[string]bool
}

// NewFlow returns the Engine for p.
func NewFlow(p Parser, o Options) *Flow {
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	return &Flow{p: p, o: o, pending: NewPending[*held](o.TTL)}
}

// Client is the id of the client the flow imports from.
func (f *Flow) Client() string { return f.p.Client() }

// MaxFile implements Engine.
func (f *Flow) MaxFile() int64 { return f.p.MaxFile() }

// MultiFile reports whether the client's settings are in several files, which
// the upload then carries as several "file" parts (see MultiFile).
func (f *Flow) MultiFile() bool {
	m, ok := f.p.(interface{ MultiFile() bool })
	return ok && m.MultiFile()
}

// PreviewItem is one setting in a preview. Details never hold a secret: a
// password is only "has_password", a key is masked to its last four
// characters.
type PreviewItem struct {
	Key      string         `json:"key"`
	Kind     string         `json:"kind"`
	Name     string         `json:"name"`
	Status   Status         `json:"status"`
	Selected bool           `json:"selected"`
	Conflict *Message       `json:"conflict,omitempty"`
	Details  map[string]any `json:"details,omitempty"`
	Messages []Message      `json:"messages"`
}

// Preview is what importing a file would do.
type Preview struct {
	Client    string        `json:"client"`
	Token     string        `json:"token"`
	ExpiresAt string        `json:"expires_at"`
	Items     []PreviewItem `json:"items"`
	Counts    Counts        `json:"counts"`
}

// Counts totals a preview by status.
type Counts struct {
	Supported   int `json:"supported"`
	Changed     int `json:"changed"`
	Unsupported int `json:"unsupported"`
}

// Preview implements Engine. Nothing in the configuration changes.
func (f *Flow) Preview(ctx context.Context, file []byte) (any, error) {
	if int64(len(file)) > f.p.MaxFile() {
		return nil, NewProblem(http.StatusBadRequest, "import.upload_unreadable",
			fmt.Sprintf("the file is larger than %d KiB", f.p.MaxFile()>>10), map[string]any{"limit": fmt.Sprintf("%d KiB", f.p.MaxFile()>>10)})
	}
	m, err := f.p.Parse(file)
	if err != nil {
		return nil, err
	}
	if len(m.Items) > maxItems {
		return nil, NewProblem(http.StatusUnprocessableEntity, "import.too_many_items", "the file maps to too many settings", map[string]any{"limit": maxItems})
	}
	cur, err := f.loadState(ctx)
	if err != nil {
		return nil, err
	}
	h := plan(m, cur, f.o.Folders != nil)
	token, exp := f.pending.Put(h)
	pv := Preview{Client: f.p.Client(), Token: token, ExpiresAt: exp.UTC().Format(time.RFC3339), Items: h.view}
	for _, it := range h.view {
		switch it.Status {
		case StatusSupported:
			pv.Counts.Supported++
		case StatusChanged:
			pv.Counts.Changed++
		default:
			pv.Counts.Unsupported++
		}
	}
	return pv, nil
}

// Cancel implements Engine.
func (f *Flow) Cancel(_ context.Context, token string) error {
	if !f.pending.Drop(token) {
		return ErrUnknownToken
	}
	return nil
}

// Pending is the number of previews waiting to be applied.
func (f *Flow) Pending() int { return f.pending.Len() }

// state is the configuration the plan compares with.
type state struct {
	servers    []servers.Server
	categories map[string]catRow // lower-cased name
	keys       map[string]string // scope to key
	incomplete string
	complete   string
	// settings are the rows an import may write; portFixed as in Options.
	settings  map[string]string
	portFixed bool
	// altRules are the alternative-speed rules here, as dupKey strings.
	altRules map[string]bool
}

type catRow struct {
	Name        string
	Dir         string
	Priority    int
	PostProcess int
}

func (f *Flow) loadState(ctx context.Context) (state, error) {
	st := state{categories: map[string]catRow{}, keys: map[string]string{}}
	var err error
	if st.servers, err = servers.NewRepo(f.o.Store).List(ctx); err != nil {
		return st, err
	}
	db := f.o.Store.Read()
	rows, err := db.QueryContext(ctx, `SELECT name, dir, priority, post_process FROM categories`)
	if err != nil {
		return st, fmt.Errorf("clientimport: read categories: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var c catRow
		if err := rows.Scan(&c.Name, &c.Dir, &c.Priority, &c.PostProcess); err != nil {
			return st, err
		}
		st.categories[strings.ToLower(c.Name)] = c
	}
	if err := rows.Err(); err != nil {
		return st, err
	}
	krows, err := db.QueryContext(ctx, `SELECT scope, key FROM api_keys`)
	if err != nil {
		return st, fmt.Errorf("clientimport: read api keys: %w", err)
	}
	defer func() { _ = krows.Close() }()
	for krows.Next() {
		var scope, key string
		if err := krows.Scan(&scope, &key); err != nil {
			return st, err
		}
		st.keys[scope] = key
	}
	if err := krows.Err(); err != nil {
		return st, err
	}
	if st.settings, err = readSettingRows(ctx, db); err != nil {
		return st, err
	}
	st.portFixed = f.o.TorrentPortFixed
	if st.altRules, err = readAltRules(ctx, db); err != nil {
		return st, err
	}
	if f.o.Folders != nil {
		st.complete, st.incomplete = f.o.Folders.Complete(), f.o.Folders.Incomplete()
	}
	return st, nil
}

// Record describes an applied import.
type Record struct {
	ID                string          `json:"id"`
	AppliedAt         string          `json:"applied_at"`
	RolledBackAt      string          `json:"rolled_back_at,omitempty"`
	Summary           json.RawMessage `json:"summary"`
	RollbackAvailable bool            `json:"rollback_available"`
}

// Last implements Engine.
func (f *Flow) Last(ctx context.Context) (any, error) {
	var r Record
	var sum, snap string
	err := f.o.Store.Read().QueryRowContext(ctx,
		`SELECT id, applied_at, rolled_back_at, summary, snapshot FROM client_imports WHERE client = ? ORDER BY applied_at DESC, rowid DESC LIMIT 1`, f.p.Client()).
		Scan(&r.ID, &r.AppliedAt, &r.RolledBackAt, &sum, &snap)
	if errors.Is(err, sql.ErrNoRows) {
		return map[string]any{"last": nil, "rollback_available": false}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("clientimport: last import: %w", err)
	}
	r.Summary = json.RawMessage(sum)
	r.RollbackAvailable = r.RolledBackAt == "" && snap != ""
	return map[string]any{"last": r, "rollback_available": r.RollbackAvailable}, nil
}

// scrub removes every secret of the mapping from text that may be logged.
func scrub(text string, items []Item) string {
	for _, it := range items {
		for _, s := range secretsOf(it) {
			if len(s) >= 4 {
				text = strings.ReplaceAll(text, s, "***")
			}
		}
	}
	return text
}

func secretsOf(it Item) []string {
	var out []string
	if it.Server != nil {
		out = append(out, it.Server.Password, it.Server.Proxy)
	}
	if it.APIKey != nil {
		out = append(out, it.APIKey.Value)
	}
	return out
}

func nowStr() string { return time.Now().UTC().Format(time.RFC3339Nano) }
