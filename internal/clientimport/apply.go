package clientimport

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"

	"github.com/piwi3910/gonzo/internal/servers"
	"github.com/piwi3910/gonzo/internal/storage"
)

// Choices selects what an apply imports.
type Choices struct {
	Token string `json:"token"`
	// Items lists the item keys to import. Naming a changed item is consent
	// to change the one here. Nil takes the preview's default selection: the
	// supported items that are not already here, plus the changed ones when
	// Replace is set.
	Items   *[]string `json:"items"`
	Replace bool      `json:"replace"`
}

// AppliedItem is what happened to one item.
type AppliedItem struct {
	Key     string   `json:"key"`
	Kind    string   `json:"kind"`
	Name    string   `json:"name"`
	Action  string   `json:"action"` // created, updated or skipped
	Message *Message `json:"message,omitempty"`
}

// ApplyResult is what an apply did. It is also what the rollback record
// keeps, so it never holds a secret.
type ApplyResult struct {
	ImportID          string        `json:"import_id"`
	Client            string        `json:"client"`
	Items             []AppliedItem `json:"items"`
	Backup            string        `json:"backup,omitempty"`
	RollbackAvailable bool          `json:"rollback_available"`
	Warnings          []Message     `json:"warnings"`
}

func (f *Flow) selection(h *held, ch Choices) (map[string]bool, error) {
	byKey := map[string]int{}
	for i, it := range h.view {
		byKey[it.Key] = i
	}
	sel := map[string]bool{}
	if ch.Items == nil {
		for _, it := range h.view {
			if (it.Status == StatusSupported && !h.same[it.Key]) || (it.Status == StatusChanged && ch.Replace) {
				sel[it.Key] = true
			}
		}
		return sel, nil
	}
	for _, k := range *ch.Items {
		i, ok := byKey[k]
		if !ok {
			return nil, BadChoice("import.unknown_item", "this item is not in the preview", map[string]any{"key": k})
		}
		if h.view[i].Status == StatusUnsupported {
			return nil, BadChoice("import.item_unsupported", "this item cannot be imported", map[string]any{"key": k})
		}
		sel[k] = true
	}
	return sel, nil
}

// Apply implements Engine.
func (f *Flow) Apply(ctx context.Context, body json.RawMessage) (any, error) {
	var ch Choices
	if err := json.Unmarshal(body, &ch); err != nil {
		return nil, NewProblem(http.StatusBadRequest, "import.bad_json", "the request body is not valid JSON", nil)
	}
	f.applyMu.Lock()
	defer f.applyMu.Unlock()
	h, ok := f.pending.Get(ch.Token)
	if !ok {
		return nil, ErrUnknownToken
	}
	sel, err := f.selection(h, ch)
	if err != nil {
		return nil, err
	}
	res := ApplyResult{ImportID: NewToken(), Client: f.p.Client(), Items: []AppliedItem{}, Warnings: []Message{}}
	if f.o.BackupFirst != nil {
		name, berr := f.o.BackupFirst(ctx)
		if berr != nil {
			f.o.Logger.Error("settings import: the backup before the import failed", "client", f.p.Client(), "err", scrub(berr.Error(), h.items))
			return nil, NewProblem(http.StatusInternalServerError, "import.backup_failed", "the backup before the import failed, nothing was imported", nil)
		}
		res.Backup = name
	}
	var next *storage.Settings
	touchedSchedule := false
	err = f.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		res.Items, next, touchedSchedule = res.Items[:0], nil, false
		snap, err := takeSnapshot(ctx, tx)
		if err != nil {
			return err
		}
		repo := servers.NewRepo(f.o.Store)
		// Folders last: a failure before them leaves nothing to undo.
		for _, kind := range []string{KindServer, KindCategory, KindAPIKey, KindSetting, KindSchedule, KindFolder} {
			for i, it := range h.items {
				if it.Kind != kind {
					continue
				}
				pi := h.view[i]
				if !sel[it.Key] {
					res.Items = append(res.Items, skipped(pi, "import.not_selected"))
					continue
				}
				if h.same[it.Key] {
					res.Items = append(res.Items, skipped(pi, "import.same_as_existing"))
					continue
				}
				if f.o.failAt == it.Key {
					return errors.New("injected failure")
				}
				var ai AppliedItem
				var err error
				switch kind {
				case KindServer:
					ai, err = f.applyServer(ctx, tx, repo, it, pi)
				case KindCategory:
					ai, err = applyCategory(ctx, tx, it, pi)
				case KindAPIKey:
					ai, err = applyKey(ctx, tx, it, pi)
				case KindSetting:
					ai, err = applySetting(ctx, tx, it, pi)
				case KindSchedule:
					ai, err = applySchedule(ctx, tx, it, pi, &snap)
					touchedSchedule = true
				case KindFolder:
					ai, err = f.applyFolder(ctx, tx, it, pi, &next, &snap)
				}
				if err != nil {
					return fmt.Errorf("%s %q: %w", kind, it.Name, err)
				}
				res.Items = append(res.Items, ai)
			}
		}
		sum, err := json.Marshal(res)
		if err != nil {
			return err
		}
		sj, err := json.Marshal(snap)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE client_imports SET snapshot = '' WHERE client = ?`, f.p.Client()); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO client_imports(id, client, applied_at, summary, snapshot) VALUES (?, ?, ?, ?, ?)`,
			res.ImportID, f.p.Client(), nowStr(), string(sum), string(sj))
		return err
	})
	if err != nil {
		if p, ok := asProblem(err); ok {
			return nil, p
		}
		return nil, fmt.Errorf("clientimport: apply: %w", errors.New(scrub(err.Error(), h.items)))
	}
	f.pending.Drop(ch.Token)
	if next != nil && f.o.Folders != nil {
		f.o.Folders.Set(*next) // new jobs use the folders; running jobs keep theirs
	}
	res.RollbackAvailable = true
	if touchedSchedule && f.o.OnSchedule != nil {
		if err := f.o.OnSchedule(ctx); err != nil {
			f.o.Logger.Warn("settings import: the imported schedule rules were saved but could not be loaded", "client", f.p.Client(), "err", err)
			res.Warnings = append(res.Warnings, Msg("import.reload_failed"))
		}
	}
	if f.o.OnChange != nil {
		if err := f.o.OnChange(ctx); err != nil {
			f.o.Logger.Warn("settings import: the imported servers were saved but could not be loaded", "client", f.p.Client(), "err", scrub(err.Error(), h.items))
			res.Warnings = append(res.Warnings, Msg("import.reload_failed"))
		}
	}
	ev := Event{Client: f.p.Client(), Type: "applied", ImportID: res.ImportID}
	for _, ai := range res.Items {
		switch ai.Action {
		case "created":
			ev.Created++
		case "updated":
			ev.Updated++
		default:
			ev.Skipped++
		}
	}
	f.o.Logger.Info("settings import applied", "client", ev.Client, "import", ev.ImportID, "created", ev.Created, "updated", ev.Updated, "skipped", ev.Skipped)
	if f.o.Notify != nil {
		f.o.Notify(ctx, ev)
	}
	return res, nil
}

func skipped(pi PreviewItem, code string) AppliedItem {
	m := Msg(code)
	return AppliedItem{Key: pi.Key, Kind: pi.Kind, Name: pi.Name, Action: "skipped", Message: &m}
}

func (f *Flow) applyServer(ctx context.Context, tx *sql.Tx, repo *servers.Repo, it Item, pi PreviewItem) (AppliedItem, error) {
	s := *it.Server
	ai := AppliedItem{Key: pi.Key, Kind: pi.Kind, Name: pi.Name}
	var ex *servers.Server
	var id string
	err := tx.QueryRowContext(ctx, `SELECT id FROM servers WHERE lower(host) = lower(?) AND port = ? AND username = ?`, s.Host, s.Port, s.Username).Scan(&id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return ai, err
	}
	if id != "" {
		cur, err := repo.GetTx(ctx, tx, id)
		if err != nil {
			return ai, err
		}
		ex = &cur
	}
	if ex == nil {
		if _, err := repo.CreateTx(ctx, tx, s); err != nil {
			return ai, err
		}
		ai.Action = "created"
		return ai, nil
	}
	// Only what the other client has a setting for changes; the rest of the
	// server (provider group, quota, cost, proxy, addresses) stays.
	u := *ex
	u.TLS, u.MaxConns, u.Priority, u.Role, u.Enabled, u.RetentionDays = s.TLS, s.MaxConns, s.Priority, s.Role, s.Enabled, s.RetentionDays
	if s.Password != "" {
		u.Password = s.Password
	}
	// TLS belongs to the address: the primary endpoint carries it.
	u.Endpoints = append([]servers.Endpoint(nil), ex.Endpoints...)
	if len(u.Endpoints) > 0 {
		u.Endpoints[0].TLS = s.TLS
	}
	if _, err := repo.UpdateTx(ctx, tx, u); err != nil {
		return ai, err
	}
	ai.Action = "updated"
	return ai, nil
}

func applyCategory(ctx context.Context, tx *sql.Tx, it Item, pi PreviewItem) (AppliedItem, error) {
	c := *it.Category
	ai := AppliedItem{Key: pi.Key, Kind: pi.Kind, Name: pi.Name}
	now := nowStr()
	if c.DirOnly {
		r, err := tx.ExecContext(ctx, `UPDATE categories SET dir = ?, updated_at = ? WHERE name = ? COLLATE NOCASE`, c.Dir, now, c.Name)
		if err != nil {
			return ai, err
		}
		if n, _ := r.RowsAffected(); n > 0 {
			ai.Action = "updated"
			return ai, nil
		}
	}
	r, err := tx.ExecContext(ctx, `UPDATE categories SET dir = ?, priority = ?, post_process = ?, updated_at = ? WHERE name = ? COLLATE NOCASE`,
		c.Dir, c.Priority, c.PostProcess, now, c.Name)
	if err != nil {
		return ai, err
	}
	if n, _ := r.RowsAffected(); n > 0 {
		ai.Action = "updated"
		return ai, nil
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO categories(name, dir, priority, post_process, aliases, position, created_at, updated_at)
VALUES (?, ?, ?, ?, '[]', (SELECT COALESCE(MAX(position), 0) + 1 FROM categories), ?, ?)`, c.Name, c.Dir, c.Priority, c.PostProcess, now, now)
	ai.Action = "created"
	return ai, err
}

func applyKey(ctx context.Context, tx *sql.Tx, it Item, pi PreviewItem) (AppliedItem, error) {
	k := *it.APIKey
	ai := AppliedItem{Key: pi.Key, Kind: pi.Kind, Name: pi.Name, Action: "created"}
	var cur string
	err := tx.QueryRowContext(ctx, `SELECT key FROM api_keys WHERE scope = ?`, k.Scope).Scan(&cur)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return ai, err
	}
	if cur != "" {
		ai.Action = "updated"
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO api_keys(scope, key, updated_at) VALUES (?, ?, ?)
ON CONFLICT(scope) DO UPDATE SET key = excluded.key, updated_at = excluded.updated_at`, k.Scope, k.Value, nowStr())
	return ai, err
}

// applyFolder sets the incomplete or complete folder in the storage settings
// the way the Storage screen does: the two stay separate folders, and the old
// incomplete folder is remembered for the jobs still in it.
func (f *Flow) applyFolder(ctx context.Context, tx *sql.Tx, it Item, pi PreviewItem, next **storage.Settings, snap *snapshot) (AppliedItem, error) {
	fo := *it.Folder
	ai := AppliedItem{Key: pi.Key, Kind: pi.Kind, Name: pi.Name}
	if f.o.Folders == nil {
		return ai, errors.New("folders are not available")
	}
	cand := f.o.Folders.Get()
	if *next != nil {
		cand = **next
	}
	clean := filepath.Clean(fo.Path)
	if fo.Role == RoleComplete {
		cand.CompleteDir = clean
	} else {
		cand.IncompleteDir = clean
	}
	if storage.Nested(cand.IncompleteDir, cand.CompleteDir) {
		m := Msg("import.folder_nested", "role", fo.Role)
		ai.Action, ai.Message = "skipped", &m
		return ai, nil
	}
	if snap.Storage == nil {
		ss, err := snapStorageOf(ctx, tx)
		if err != nil {
			return ai, err
		}
		snap.Storage = ss
	}
	if fo.Role == RoleIncomplete {
		cand.PrevIncomplete = storage.Remember(cand.PrevIncomplete, f.o.Folders.Incomplete(), cand.IncompleteDir)
	}
	if err := storage.SaveTx(ctx, tx, cand); err != nil {
		return ai, err
	}
	*next = &cand
	ai.Action = "updated"
	return ai, nil
}
