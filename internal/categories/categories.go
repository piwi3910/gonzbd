// Package categories stores job categories: a destination, a default
// priority and post-processing options assigned on submission (GONZBD-70).
// The SABnzbd API lists them, the config import writes them, and intake
// applies them to new jobs.
package categories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// Post-processing levels, as SABnzbd numbers them.
const (
	PPNone         = 0 // download only
	PPRepair       = 1 // + verify/repair
	PPUnpack       = 2 // + extract
	PPUnpackDelete = 3 // + delete archives after publication (default)
)

// Default is the implicit category of a job submitted without one. It always
// exists and cannot be deleted.
const Default = "*"

// Category is one category.
type Category struct {
	Name        string `json:"name"`
	Dir         string `json:"dir"`          // destination; "" = the complete dir
	Priority    int    `json:"priority"`     // default job priority
	PostProcess int    `json:"post_process"` // PP* level
}

var (
	// ErrNotFound means no category has that name.
	ErrNotFound = errors.New("categories: not found")
	// ErrExists means a category with that name (case-insensitive) exists.
	ErrExists = errors.New("categories: already exists")
	// ErrInvalid means the category's fields are not acceptable.
	ErrInvalid = errors.New("categories: invalid")
)

// Repo reads and writes categories.
type Repo struct{ st *store.Store }

// NewRepo returns a Repo on st.
func NewRepo(st *store.Store) *Repo { return &Repo{st: st} }

func validate(c Category) error {
	n := strings.TrimSpace(c.Name)
	if n == "" || n != c.Name || len(n) > 100 || strings.ContainsAny(n, "/\\\x00") {
		return fmt.Errorf("%w: name %q", ErrInvalid, c.Name)
	}
	if c.Priority < -1 || c.Priority > 2 {
		return fmt.Errorf("%w: priority %d", ErrInvalid, c.Priority)
	}
	if c.PostProcess < PPNone || c.PostProcess > PPUnpackDelete {
		return fmt.Errorf("%w: post_process %d", ErrInvalid, c.PostProcess)
	}
	if strings.Contains(c.Dir, "\x00") {
		return fmt.Errorf("%w: dir", ErrInvalid)
	}
	return nil
}

func now() string { return time.Now().UTC().Format(time.RFC3339Nano) }

// List returns every category in display order, the Default category first.
func (r *Repo) List(ctx context.Context) ([]Category, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT name, dir, priority, post_process FROM categories ORDER BY position, name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []Category{{Name: Default, PostProcess: PPUnpackDelete}}
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.Name, &c.Dir, &c.Priority, &c.PostProcess); err != nil {
			return nil, err
		}
		if c.Name == Default {
			out[0] = c
			continue
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// Get returns the category named name (case-insensitive). An empty name or
// Default returns the Default category.
func (r *Repo) Get(ctx context.Context, name string) (Category, error) {
	if name == "" || name == Default {
		cs, err := r.List(ctx)
		if err != nil {
			return Category{}, err
		}
		return cs[0], nil
	}
	var c Category
	err := r.st.Read().QueryRowContext(ctx, `SELECT name, dir, priority, post_process FROM categories WHERE name = ? COLLATE NOCASE`, name).
		Scan(&c.Name, &c.Dir, &c.Priority, &c.PostProcess)
	if errors.Is(err, sql.ErrNoRows) {
		return Category{}, ErrNotFound
	}
	return c, err
}

// Put creates or replaces a category (matched case-insensitively). Setting
// Default changes the default options.
func (r *Repo) Put(ctx context.Context, c Category) error {
	if err := validate(c); err != nil {
		return err
	}
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE categories SET name = ?, dir = ?, priority = ?, post_process = ?, updated_at = ? WHERE name = ? COLLATE NOCASE`,
			c.Name, c.Dir, c.Priority, c.PostProcess, now(), c.Name)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			return nil
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO categories(name, dir, priority, post_process, position, created_at, updated_at)
VALUES (?, ?, ?, ?, (SELECT COALESCE(MAX(position), 0) + 1 FROM categories), ?, ?)`, c.Name, c.Dir, c.Priority, c.PostProcess, now(), now())
		return err
	})
}

// Delete removes a category. Deleting Default is refused with ErrInvalid.
// Callers decide what happens to jobs that use it (GONZBD-70.2).
func (r *Repo) Delete(ctx context.Context, name string) error {
	if name == Default || name == "" {
		return fmt.Errorf("%w: the default category cannot be deleted", ErrInvalid)
	}
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM categories WHERE name = ? COLLATE NOCASE`, name)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		return nil
	})
}
