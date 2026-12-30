package clientimport

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/piwi3910/gonzo/internal/storage"
)

// snapshot is the rollback copy: whole rows of every table an import writes,
// every column by name, so a column a later migration adds is saved and
// restored without this package knowing it.
type snapshot struct {
	Servers    []RawRow `json:"servers"`
	Endpoints  []RawRow `json:"endpoints"`
	Accounts   []RawRow `json:"accounts"`
	Categories []RawRow `json:"categories"`
	APIKeys    []RawRow `json:"api_keys"`
	// Settings are the few settings rows an import may write (speed and
	// seeding limits, the port), only those; SettingsTaken is false in a copy
	// made before they were part of it.
	Settings      map[string]string `json:"settings,omitempty"`
	SettingsTaken bool              `json:"settings_taken,omitempty"`
	// Schedules are the scheduler's rules before an import added one; set
	// only when it did (SchedulesTaken), so a rollback of any other import
	// leaves the rules alone.
	Schedules      []RawRow `json:"schedules,omitempty"`
	SchedulesTaken bool     `json:"schedules_taken,omitempty"`
	// Storage is set only when the import changed the folders.
	Storage *snapStorage `json:"storage,omitempty"`
}

// snapStorage is the stored storage-settings row before an import changed the
// folders; Present is false when there was none.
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

func takeSnapshot(ctx context.Context, tx *sql.Tx) (snapshot, error) {
	var s snapshot
	var err error
	for _, t := range []struct {
		dst   *[]RawRow
		table string
		order string
	}{
		{&s.Servers, "servers", "id"},
		{&s.Endpoints, "server_endpoints", "server_id, position"},
		{&s.Accounts, "accounts", "id"},
		{&s.Categories, "categories", "name"},
		{&s.APIKeys, "api_keys", "scope"},
	} {
		if *t.dst, err = DumpRows(ctx, tx, t.table, t.order); err != nil {
			return s, fmt.Errorf("rollback copy of %s: %w", t.table, err)
		}
	}
	if s.Settings, err = readSettingRows(ctx, tx); err != nil {
		return s, fmt.Errorf("rollback copy of settings: %w", err)
	}
	s.SettingsTaken = true
	return s, nil
}

func (r RawRow) text(col string) string { return r[col].V }

// restore puts every table back to the copy. Servers that existed before keep
// their rows (and so their statistics); only servers the import created are
// deleted.
func restore(ctx context.Context, tx *sql.Tx, snap snapshot) error {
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
	if snap.SettingsTaken {
		if err := restoreSettings(ctx, tx, snap.Settings); err != nil {
			return err
		}
	}
	if snap.SchedulesTaken {
		if err := restoreSchedules(ctx, tx, snap.Schedules); err != nil {
			return err
		}
	}
	keep := map[string]bool{}
	for _, r := range snap.Servers {
		keep[r.text("id")] = true
	}
	ids, err := column(ctx, tx, `SELECT id FROM servers`)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if !keep[id] {
			if _, err := tx.ExecContext(ctx, `DELETE FROM servers WHERE id = ?`, id); err != nil {
				return err
			}
		}
	}
	have := map[string]bool{}
	for _, id := range ids {
		have[id] = true
	}
	srvCols, err := TableColumns(ctx, tx, "servers")
	if err != nil {
		return err
	}
	for _, r := range snap.Servers {
		id := r.text("id")
		if have[id] {
			err = UpdateRaw(ctx, tx, "servers", id, srvCols, r)
		} else {
			err = InsertRaw(ctx, tx, "servers", srvCols, r)
		}
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM server_endpoints WHERE server_id = ?`, id); err != nil {
			return err
		}
	}
	epCols, err := TableColumns(ctx, tx, "server_endpoints")
	if err != nil {
		return err
	}
	for _, r := range snap.Endpoints {
		if err := InsertRaw(ctx, tx, "server_endpoints", epCols, r); err != nil {
			return err
		}
	}
	// Accounts the import created go once no server uses them.
	accCols, err := TableColumns(ctx, tx, "accounts")
	if err != nil {
		return err
	}
	keepAcc := map[string]bool{}
	for _, r := range snap.Accounts {
		id := r.text("id")
		keepAcc[id] = true
		var one int
		switch err := tx.QueryRowContext(ctx, `SELECT 1 FROM accounts WHERE id = ?`, id).Scan(&one); {
		case errors.Is(err, sql.ErrNoRows):
			err = InsertRaw(ctx, tx, "accounts", accCols, r)
			if err != nil {
				return err
			}
		case err != nil:
			return err
		default:
			if err := UpdateRaw(ctx, tx, "accounts", id, accCols, r); err != nil {
				return err
			}
		}
	}
	accs, err := column(ctx, tx, `SELECT id FROM accounts`)
	if err != nil {
		return err
	}
	for _, id := range accs {
		if !keepAcc[id] {
			if _, err := tx.ExecContext(ctx, `DELETE FROM accounts WHERE id = ?`, id); err != nil {
				return err
			}
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM categories`); err != nil {
		return err
	}
	catCols, err := TableColumns(ctx, tx, "categories")
	if err != nil {
		return err
	}
	for _, r := range snap.Categories {
		if err := InsertRaw(ctx, tx, "categories", catCols, r); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM api_keys`); err != nil {
		return err
	}
	keyCols, err := TableColumns(ctx, tx, "api_keys")
	if err != nil {
		return err
	}
	for _, r := range snap.APIKeys {
		if err := InsertRaw(ctx, tx, "api_keys", keyCols, r); err != nil {
			return err
		}
	}
	return nil
}

func column(ctx context.Context, tx *sql.Tx, q string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// RollbackResult reports a rollback.
type RollbackResult struct {
	ImportID     string `json:"import_id"`
	RolledBackAt string `json:"rolled_back_at"`
	schedules    bool   // the rollback restored the scheduler's rules
}

// Rollback implements Engine: it restores servers, categories, API keys and
// the folders to exactly what they were before the import was applied. Changes
// made to those since are discarded. Only the most recent import can be rolled
// back, once; an empty id means that one.
func (f *Flow) Rollback(ctx context.Context, id string) (any, error) {
	f.applyMu.Lock()
	defer f.applyMu.Unlock()
	var res RollbackResult
	err := f.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		var curID, rolled, snapJSON string
		err := tx.QueryRowContext(ctx, `SELECT id, rolled_back_at, snapshot FROM client_imports WHERE client = ? ORDER BY applied_at DESC, rowid DESC LIMIT 1`, f.p.Client()).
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
		res = RollbackResult{ImportID: curID, RolledBackAt: nowStr(), schedules: snap.SchedulesTaken}
		_, err = tx.ExecContext(ctx, `UPDATE client_imports SET rolled_back_at = ?, snapshot = '' WHERE id = ?`, res.RolledBackAt, curID)
		return err
	})
	if err != nil {
		if p, ok := asProblem(err); ok {
			return nil, p
		}
		return nil, fmt.Errorf("clientimport: rollback: %w", err)
	}
	f.reloadFolders(ctx)
	if f.o.OnSchedule != nil && res.schedules {
		if err := f.o.OnSchedule(ctx); err != nil {
			f.o.Logger.Warn("settings import: reload of the schedule after the rollback failed", "client", f.p.Client(), "err", err)
		}
	}
	if f.o.OnChange != nil {
		if err := f.o.OnChange(ctx); err != nil {
			f.o.Logger.Warn("settings import: reload after the rollback failed", "client", f.p.Client(), "err", err)
		}
	}
	f.o.Logger.Info("settings import rolled back", "client", f.p.Client(), "import", res.ImportID)
	if f.o.Notify != nil {
		f.o.Notify(ctx, Event{Client: f.p.Client(), Type: "rolled_back", ImportID: res.ImportID})
	}
	return res, nil
}

// reloadFolders puts the live folders back to what is stored (or to the
// environment's values when nothing is), after a rollback.
func (f *Flow) reloadFolders(ctx context.Context) {
	if f.o.Folders == nil {
		return
	}
	s, ok, err := storage.Load(ctx, f.o.Store.Read())
	if err != nil {
		f.o.Logger.Warn("settings import: reload of the storage folders failed", "client", f.p.Client(), "err", err)
		return
	}
	if !ok {
		s = f.o.Folders.Defaults()
	}
	f.o.Folders.Set(s)
}
