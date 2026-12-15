package owner

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/piwi3910/gonzbd/internal/store"
)

// DefaultCategory is how the allowed list names the default category (categories.Default); it is
// repeated here so this package stays below the categories package.
const DefaultCategory = "*"

// Categories stores which categories each user may add jobs to (GONZBD-241): an admin's choice,
// because a category decides where the output goes. A user without an entry may add to none.
type Categories struct{ st *store.Store }

// NewCategories returns the repository on st.
func NewCategories(st *store.Store) *Categories { return &Categories{st: st} }

// Allowed returns the categories of a user, sorted. The default category is "*".
func (c *Categories) Allowed(ctx context.Context, userID int64) ([]string, error) {
	rows, err := c.st.Read().QueryContext(ctx, `SELECT category FROM user_categories WHERE user_id = ?`, userID)
	if err != nil {
		return nil, fmt.Errorf("owner: allowed categories: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []string{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i]) < strings.ToLower(out[j]) })
	return out, rows.Err()
}

// AllowedAll returns the categories of every user that has any, keyed by user id.
func (c *Categories) AllowedAll(ctx context.Context) (map[int64][]string, error) {
	rows, err := c.st.Read().QueryContext(ctx, `SELECT user_id, category FROM user_categories ORDER BY user_id, category COLLATE NOCASE`)
	if err != nil {
		return nil, fmt.Errorf("owner: allowed categories: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[int64][]string{}
	for rows.Next() {
		var id int64
		var n string
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = append(out[id], n)
	}
	return out, rows.Err()
}

// Set replaces the categories of a user. Names are trimmed and compared without case; an empty
// name is the default category.
func (c *Categories) Set(ctx context.Context, userID int64, names []string) error {
	seen := map[string]bool{}
	var clean []string
	for _, n := range names {
		n = strings.TrimSpace(n)
		if n == "" {
			n = DefaultCategory
		}
		if k := strings.ToLower(n); !seen[k] {
			seen[k] = true
			clean = append(clean, n)
		}
	}
	return c.st.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM user_categories WHERE user_id = ?`, userID); err != nil {
			return err
		}
		for _, n := range clean {
			if _, err := tx.ExecContext(ctx, `INSERT INTO user_categories(user_id, category) VALUES (?, ?)`, userID, n); err != nil {
				return err
			}
		}
		return nil
	})
}

// Allows reports whether the actor of ctx may add a job to the category ("" and "*" are the
// default category). An actor that is not scoped may add to any.
func (c *Categories) Allows(ctx context.Context, category string) (bool, error) {
	id, scoped := Scope(ctx)
	if !scoped {
		return true, nil
	}
	if category == "" {
		category = DefaultCategory
	}
	var n int
	err := c.st.Read().QueryRowContext(ctx, `SELECT 1 FROM user_categories WHERE user_id = ? AND category = ?`, id, category).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("owner: allowed category: %w", err)
	}
	return true, nil
}
