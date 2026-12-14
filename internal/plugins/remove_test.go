package plugins

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

// rowsOf counts the rows a plugin has in a table, by the column that names it.
func rowsOf(t *testing.T, e *testEnv, table, col, id string) int {
	t.Helper()
	var n int
	q := "SELECT COUNT(*) FROM " + table + " WHERE " + col + " = ?" //nolint:gosec // table names come from sqlite_master
	if err := e.st.Read().QueryRowContext(context.Background(), q, id).Scan(&n); err != nil {
		t.Fatalf("%s: %v", table, err)
	}
	return n
}

// TestPluginRemoveDeletesData: removing a plugin deletes everything the database holds about it:
// its storage including the values of its settings form, the secret fields of that form, its
// install record with what was approved, and its resource use, in every plugin_* table, and
// leaves another plugin's rows alone; a plugin installed again under the same id starts without
// any of it. Fails if a row of the removed plugin is left in any table (a new table with a
// plugin column is found by name), if another plugin lost one, or if old settings or a secret
// show again after a new install.
func TestPluginRemoveDeletesData(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	form := json.RawMessage(`{"fields":[
 {"key":"webhook","type":"text","label":{"en":"Webhook"}},
 {"key":"token","type":"secret","label":{"en":"Token"}}]}`)
	install := func(id string, withData bool) {
		t.Helper()
		pkg := pluginZip(t, Manifest{ID: id, Capabilities: []Capability{CapKV}, Settings: form}, helloJS)
		st, err := e.mgr.StageFile(ctx, bytes.NewReader(pkg), nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.mgr.Confirm(ctx, st.Token, approveAll(st)); err != nil {
			t.Fatal(err)
		}
		if _, _, err := e.mgr.Enable(ctx, id); err != nil {
			t.Fatal(err)
		}
		if !withData {
			return
		}
		if _, err := e.mgr.SaveSettings(ctx, id, SettingsUpdate{
			"webhook": json.RawMessage(`"https://chat.example/hook"`),
			"token":   json.RawMessage(`"secret-` + id + `"`),
		}); err != nil {
			t.Fatal(err)
		}
		if err := e.mgr.repo.kvSet(ctx, id, "seen", "12"); err != nil {
			t.Fatal(err)
		}
		if err := e.mgr.repo.saveStats(ctx, id, Stats{Calls: 3, Failures: 1}); err != nil {
			t.Fatal(err)
		}
	}
	install("gone", true)
	install("stay", true)

	// Every plugin_* table that names a plugin, and the column that does.
	rows, err := e.st.Read().QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table' AND name LIKE 'plugin%'`)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		names = append(names, n)
	}
	_ = rows.Close()
	tables := map[string]string{}
	for _, n := range names {
		switch n {
		case "plugins":
			tables[n] = "id"
		case "plugin_trusted_keys", "plugin_job_added", "plugin_keys":
			// The keys that may sign packages, the jobs the job.added hook ran for, and the credentials of a
			// remote plugin (this test installs JavaScript plugins; TestPluginAPI covers those).
		default:
			tables[n] = "plugin_id"
		}
	}
	for _, want := range []string{"plugins", "plugin_kv", "plugin_secrets", "plugin_installs", "plugin_stats"} {
		if tables[want] == "" {
			t.Fatalf("the table %s is gone: update this test", want)
		}
	}
	for table, col := range tables {
		if rowsOf(t, e, table, col, "gone") == 0 {
			t.Errorf("setup: %s has no row of the plugin", table)
		}
	}
	if _, ok, _ := e.mgr.repo.kvGet(ctx, "gone", SettingsPrefix+"webhook"); !ok {
		t.Error("setup: the plugin's storage lacks the value of its settings form")
	}

	if err := e.mgr.Remove(ctx, "gone"); err != nil {
		t.Fatal(err)
	}
	for table, col := range tables {
		if n := rowsOf(t, e, table, col, "gone"); n != 0 {
			t.Errorf("%s still has %d row(s) of the removed plugin", table, n)
		}
		if rowsOf(t, e, table, col, "stay") == 0 {
			t.Errorf("%s lost the rows of another plugin", table)
		}
	}
	var secrets int
	if err := e.st.Read().QueryRowContext(ctx, `SELECT COUNT(*) FROM plugin_secrets WHERE ref LIKE 'gone/%' OR value LIKE '%secret-gone%'`).Scan(&secrets); err != nil || secrets != 0 {
		t.Errorf("a secret of the removed plugin is left: %d, %v", secrets, err)
	}

	// Installed again, the plugin starts without the old settings or secret.
	install("gone", false)
	v, err := e.mgr.Settings(ctx, "gone")
	if err != nil {
		t.Fatal(err)
	}
	if len(v.SecretsSet) != 0 || v.Values["webhook"] != nil {
		t.Errorf("settings after a new install = %+v", v)
	}
}
