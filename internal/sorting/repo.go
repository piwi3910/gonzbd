package sorting

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/piwi3910/gonzbd/internal/store"
)

// Repo stores the sorters. Only the main process writes.
type Repo struct{ st *store.Store }

// NewRepo returns a Repo on st.
func NewRepo(st *store.Store) *Repo { return &Repo{st: st} }

const cols = `id, name, position, enabled, categories, types, min_size, multipart_label, format, include_api`

func scan(sc interface{ Scan(...any) error }) (Sorter, error) {
	var s Sorter
	var en, api int
	var cats, types string
	if err := sc.Scan(&s.ID, &s.Name, &s.Position, &en, &cats, &types, &s.MinSize, &s.MultipartLabel, &s.Format, &api); err != nil {
		return Sorter{}, err
	}
	s.Enabled, s.IncludeAPI = en != 0, api != 0
	_ = json.Unmarshal([]byte(cats), &s.Categories)
	_ = json.Unmarshal([]byte(types), &s.Types)
	return s, nil
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func js(l []string) string {
	if l == nil {
		l = []string{}
	}
	b, _ := json.Marshal(l)
	return string(b)
}

// List returns every sorter in the order they are tried.
func (r *Repo) List(ctx context.Context) ([]Sorter, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT `+cols+` FROM sorters ORDER BY position, rowid`)
	if err != nil {
		return nil, fmt.Errorf("sorting: list: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Sorter
	for rows.Next() {
		s, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("sorting: list: %w", err)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// For returns the sorter that takes the job, nil when none does, with the name as it was read.
func (r *Repo) For(ctx context.Context, j Job) (*Sorter, Name, error) {
	n := NewName(j.Name)
	list, err := r.List(ctx)
	if err != nil || len(list) == 0 {
		return nil, n, err
	}
	return Select(list, j, n), n, nil
}

// Get returns one sorter.
func (r *Repo) Get(ctx context.Context, id string) (Sorter, error) {
	s, err := scan(r.st.Read().QueryRowContext(ctx, `SELECT `+cols+` FROM sorters WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Sorter{}, ErrNotFound
	}
	return s, err
}

// Add stores a new sorter at the end of the list.
func (r *Repo) Add(ctx context.Context, s Sorter) (Sorter, error) {
	if fe := s.Validate(); fe != nil {
		return Sorter{}, fe
	}
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		var n, pos int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(MAX(position), -1) + 1 FROM sorters`).Scan(&n, &pos); err != nil {
			return err
		}
		if n >= MaxSorters {
			return ErrTooMany
		}
		s.Position = pos
		id, err := Insert(ctx, tx, s, pos)
		s.ID = id
		return err
	})
	return s, err
}

// Insert writes a sorter at a position inside a transaction and returns its new id. The caller
// has validated it and checked the limit.
func Insert(ctx context.Context, tx *sql.Tx, s Sorter, position int) (string, error) {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	id := hex.EncodeToString(b)
	_, err := tx.ExecContext(ctx, `INSERT INTO sorters(`+cols+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, s.Name, position, b2i(s.Enabled), js(s.Categories), js(s.Types), s.MinSize, s.MultipartLabel, s.Format, b2i(s.IncludeAPI))
	return id, err
}

// Update replaces the fields a user sets; the position stays.
func (r *Repo) Update(ctx context.Context, s Sorter) (Sorter, error) {
	if fe := s.Validate(); fe != nil {
		return Sorter{}, fe
	}
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE sorters SET name = ?, enabled = ?, categories = ?, types = ?, min_size = ?,
			multipart_label = ?, format = ?, include_api = ? WHERE id = ?`,
			s.Name, b2i(s.Enabled), js(s.Categories), js(s.Types), s.MinSize, s.MultipartLabel, s.Format, b2i(s.IncludeAPI), s.ID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		return nil
	})
	if err != nil {
		return Sorter{}, err
	}
	return r.Get(ctx, s.ID)
}

// Delete removes a sorter.
func (r *Repo) Delete(ctx context.Context, id string) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM sorters WHERE id = ?`, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		return nil
	})
}

// Reorder sets the order from the ids given; a sorter not named goes last in its old order.
func (r *Repo) Reorder(ctx context.Context, ids []string) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `SELECT id FROM sorters ORDER BY position, rowid`)
		if err != nil {
			return err
		}
		var all []string
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				_ = rows.Close()
				return err
			}
			all = append(all, id)
		}
		_ = rows.Close()
		known := map[string]bool{}
		for _, id := range all {
			known[id] = true
		}
		var order []string
		seen := map[string]bool{}
		for _, id := range ids {
			if !known[id] {
				return ErrNotFound
			}
			if !seen[id] {
				seen[id] = true
				order = append(order, id)
			}
		}
		for _, id := range all {
			if !seen[id] {
				order = append(order, id)
			}
		}
		for i, id := range order {
			if _, err := tx.ExecContext(ctx, `UPDATE sorters SET position = ? WHERE id = ?`, i, id); err != nil {
				return err
			}
		}
		return nil
	})
}
