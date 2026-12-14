package sabimport

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"
)

// fillEveryColumn sets a value that is not the default in every column of
// every row of table, found through the schema, so a column added by a later
// migration is covered without this test knowing it. skip lists columns that
// are keys or links.
func fillEveryColumn(t *testing.T, tx *sql.Tx, table string, skip ...string) {
	t.Helper()
	ctx := context.Background()
	rows, err := tx.QueryContext(ctx, `SELECT name, type, COALESCE(dflt_value, '') FROM pragma_table_info(?) WHERE pk = 0`, table)
	if err != nil {
		t.Fatal(err)
	}
	skipped := map[string]bool{}
	for _, s := range skip {
		skipped[s] = true
	}
	var sets []string
	var args []any
	for rows.Next() {
		var name, typ, dflt string
		if err := rows.Scan(&name, &typ, &dflt); err != nil {
			t.Fatal(err)
		}
		if skipped[name] {
			continue
		}
		var v any
		switch strings.ToUpper(typ) {
		case "INTEGER":
			// 0 and 1 are valid for the flag columns; pick the one that is not the default.
			v = 1
			if dflt == "1" {
				v = 0
			}
		case "REAL":
			v = 2.5
		default:
			v = "x-" + name
		}
		sets, args = append(sets, `"`+name+`" = ?`), append(args, v)
	}
	_ = rows.Close()
	if _, err := tx.ExecContext(ctx, `UPDATE `+table+` SET `+strings.Join(sets, ", "), args...); err != nil { //nolint:gosec // names come from the schema
		t.Fatalf("filling %s: %v", table, err)
	}
}

func dumpTable(t *testing.T, st interface {
	Read() *sql.DB
}, table, order string) string {
	t.Helper()
	rows, err := st.Read().Query(`SELECT * FROM ` + table + ` ORDER BY ` + order) //nolint:gosec // fixed names
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	cols, _ := rows.Columns()
	var b strings.Builder
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			t.Fatal(err)
		}
		for i, c := range cols {
			fmt.Fprintf(&b, "%s=%T:%v|", c, vals[i], vals[i])
		}
		b.WriteString("\n")
	}
	return b.String()
}

func rollbackKeeps(t *testing.T, table, order string, skip ...string) {
	t.Helper()
	ctx := context.Background()
	st, dir := openStore(t)
	seed(t, st)
	im := newImporter(t, st, dir, nil)
	if err := st.Tx(ctx, func(tx *sql.Tx) error {
		fillEveryColumn(t, tx, table, skip...)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	before := dumpTable(t, st, table, order)
	if strings.Count(before, "\n") < 2 {
		t.Fatalf("%s: too few seeded rows:\n%s", table, before)
	}
	token, _, err := im.Preview(ctx, fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := im.Apply(ctx, token, Choices{}); err != nil {
		t.Fatal(err)
	}
	if dumpTable(t, st, table, order) == before {
		t.Fatalf("%s: the import changed nothing, the test proves nothing", table)
	}
	if _, err := im.Rollback(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if after := dumpTable(t, st, table, order); after != before {
		t.Fatalf("%s: rollback is not exact\nbefore:\n%s\nafter:\n%s", table, before, after)
	}
}

// TestImportRollbackRestoresEveryCategoryColumn: every column of every
// category, found through the schema and set to a non-default value, is
// restored byte for byte by a rollback. Fails when a column, such as one a
// later migration adds, is left out of the rollback copy.
func TestImportRollbackRestoresEveryCategoryColumn(t *testing.T) {
	rollbackKeeps(t, "categories", "name")
}

// TestImportRollbackRestoresEveryServerColumn is the same for servers. The
// account link is a key (restored by account name) and is left as it is.
func TestImportRollbackRestoresEveryServerColumn(t *testing.T) {
	rollbackKeeps(t, "servers", "id", "account_id")
}
