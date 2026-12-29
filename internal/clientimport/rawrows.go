package clientimport

import (
	"context"
	"database/sql"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

// RawRow is one row of a table, column name to value. The rollback copy keeps
// whole rows of categories and servers this way, so a column a later
// migration adds is saved and restored without this package knowing it. A
// snapshot taken before a column existed simply lacks it, and the column
// keeps its default on restore.
type RawRow map[string]rawVal

// rawVal is one value with its SQLite type: "n" null, "i" integer, "f" real,
// "s" text, "b" blob (base64).
type rawVal struct {
	T string `json:"t"`
	V string `json:"v,omitempty"`
}

func toRaw(v any) rawVal {
	switch x := v.(type) {
	case nil:
		return rawVal{T: "n"}
	case int64:
		return rawVal{T: "i", V: strconv.FormatInt(x, 10)}
	case float64:
		return rawVal{T: "f", V: strconv.FormatFloat(x, 'g', -1, 64)}
	case bool:
		if x {
			return rawVal{T: "i", V: "1"}
		}
		return rawVal{T: "i", V: "0"}
	case []byte:
		return rawVal{T: "b", V: base64.StdEncoding.EncodeToString(x)}
	case string:
		return rawVal{T: "s", V: x}
	default:
		return rawVal{T: "s", V: fmt.Sprint(x)}
	}
}

func (r rawVal) arg() (any, error) {
	switch r.T {
	case "n":
		return nil, nil
	case "i":
		return strconv.ParseInt(r.V, 10, 64)
	case "f":
		return strconv.ParseFloat(r.V, 64)
	case "b":
		return base64.StdEncoding.DecodeString(r.V)
	default:
		return r.V, nil
	}
}

func q(name string) string { return `"` + strings.ReplaceAll(name, `"`, `""`) + `"` }

// DumpRows reads every column of every row of table.
func DumpRows(ctx context.Context, tx *sql.Tx, table, orderBy string) ([]RawRow, error) {
	rows, err := tx.QueryContext(ctx, `SELECT * FROM `+q(table)+` ORDER BY `+orderBy) //nolint:gosec // quoted schema names
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	out := []RawRow{}
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		r := RawRow{}
		for i, c := range cols {
			r[c] = toRaw(vals[i])
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// TableColumns lists the columns the table has now.
func TableColumns(ctx context.Context, tx *sql.Tx, table string) (map[string]bool, error) {
	rows, err := tx.QueryContext(ctx, `SELECT name FROM pragma_table_info(?)`, table)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[string]bool{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out[n] = true
	}
	return out, rows.Err()
}

// known returns the row's columns that the table still has, in a stable order,
// without the skipped ones, and their values.
func (r RawRow) known(cols map[string]bool, skip ...string) (names []string, args []any, err error) {
	skipped := map[string]bool{}
	for _, s := range skip {
		skipped[s] = true
	}
	for n, v := range r {
		if !cols[n] || skipped[n] {
			continue
		}
		a, err := v.arg()
		if err != nil {
			return nil, nil, fmt.Errorf("column %s: %w", n, err)
		}
		names, args = append(names, n), append(args, a)
	}
	return names, args, nil
}

// InsertRaw inserts the row into table by column name.
func InsertRaw(ctx context.Context, tx *sql.Tx, table string, cols map[string]bool, r RawRow) error {
	names, args, err := r.known(cols)
	if err != nil {
		return err
	}
	qs := make([]string, len(names))
	for i, n := range names {
		qs[i], names[i] = "?", q(n)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO `+q(table)+`(`+strings.Join(names, ",")+`) VALUES (`+strings.Join(qs, ",")+`)`, args...) //nolint:gosec // quoted schema names
	return err
}

// UpdateRaw sets every column of the row that the table has, except the
// skipped ones, on the row of table whose id column equals id.
func UpdateRaw(ctx context.Context, tx *sql.Tx, table, id string, cols map[string]bool, r RawRow, skip ...string) error {
	names, args, err := r.known(cols, append(skip, "id")...)
	if err != nil || len(names) == 0 {
		return err
	}
	sets := make([]string, len(names))
	for i, n := range names {
		sets[i] = q(n) + "=?"
	}
	_, err = tx.ExecContext(ctx, `UPDATE `+q(table)+` SET `+strings.Join(sets, ",")+` WHERE id = ?`, append(args, id)...) //nolint:gosec // quoted schema names
	return err
}
