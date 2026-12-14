package backup

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/store"
)

const (
	fakeSigningSecret = "FAKE-PLUGIN-SIGNING-SECRET-0001" //nolint:gosec // obviously fake
	fakeFormSecret    = "FAKE-PLUGIN-FORM-SECRET-0002"    //nolint:gosec // obviously fake
)

func seedPlugin(t *testing.T, st *store.Store, pluginsDir string) {
	t.Helper()
	ctx := context.Background()
	dir := filepath.Join(pluginsDir, "hello-plugin")
	if err := os.MkdirAll(filepath.Join(dir, "lib"), 0o750); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{
		"gonzbd-plugin.json": `{"id":"hello-plugin"}`, "index.js": "function onEvent() {}", "lib/helper.js": "// helper",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// What must never travel: a link, and the staging folder.
	if err := os.Symlink("/etc/hostname", filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(pluginsDir, ".staging", "tok"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pluginsDir, ".staging", "tok", "x"), []byte("staged"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := st.Tx(ctx, func(tx *sql.Tx) error {
		for _, q := range []string{
			`INSERT INTO plugins(id, enabled, disabled_reason, failures, last_error, last_call_at, updated_at) VALUES ('hello-plugin', 1, '', 0, '', '', 'now')`,
			`INSERT INTO plugin_kv(plugin_id, key, value, updated_at) VALUES ('hello-plugin', 'counter', '41', 'now')`,
			`INSERT INTO plugin_kv(plugin_id, key, value, updated_at) VALUES ('hello-plugin', 'settings.webhook', '"https://chat.example/hook"', 'now')`,
			`INSERT INTO plugin_secrets(ref, plugin_id, key, value, updated_at) VALUES ('hello-plugin/token', 'hello-plugin', 'token', '` + fakeFormSecret + `', 'now')`,
			`INSERT INTO plugin_keys(plugin_id, key_hash, prefix, signing_secret, created_at) VALUES ('hello-plugin', 'hash', 'gzp_abcd', '` + fakeSigningSecret + `', 'now')`,
			`INSERT INTO plugin_installs(plugin_id, source, source_url, version, approved, installed_at, updated_at) VALUES ('hello-plugin', 'catalogue', 'https://cat.example.invalid/c.json?token=FAKE-TOKEN', '1.0.0', '{"capabilities":["kv"]}', 'now', 'now')`,
		} {
			if _, err := tx.ExecContext(ctx, q); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// TestPluginsInBackup: a backup carries the plugin files and their data
// (key-value storage, state, install record) and seals a remote plugin's
// credentials like every other secret; a restore, offline or in a running
// instance, puts all of it back, and an archive entry that tries to leave the
// plugin folder is refused.
// Every secret a plugin has is sealed: the signing secret of a remote plugin, the
// secret fields of a plugin's settings form, and the address a plugin was installed from.
// Fails if a file, the data or a sealed secret is missing after the restore,
// a secret is in the clear in the archive, a link or the staging
// folder travels, or a hostile entry is written.
func TestPluginsInBackup(t *testing.T) {
	ctx := context.Background()
	state := t.TempDir()
	pdir := filepath.Join(state, PluginsDir)
	key, err := LoadOrCreateKey(state)
	if err != nil {
		t.Fatal(err)
	}
	st := openStore(t, t.TempDir())
	seedPlugin(t, st, pdir)

	svc, err := NewService(ServiceOptions{Store: st, Dir: filepath.Join(t.TempDir(), "backups"), TempDir: t.TempDir(), Key: key, PluginsDir: pdir})
	if err != nil {
		t.Fatal(err)
	}
	it, err := svc.Create(ctx, KindManual)
	if err != nil {
		t.Fatal(err)
	}
	p, _ := svc.Path(it.Name)

	t.Run("archive", func(t *testing.T) {
		ents := entries(t, p)
		for _, want := range []string{"plugins/hello-plugin/gonzbd-plugin.json", "plugins/hello-plugin/index.js", "plugins/hello-plugin/lib/helper.js"} {
			if _, ok := ents[want]; !ok {
				t.Errorf("the archive lacks %s", want)
			}
		}
		for name, data := range ents {
			if strings.Contains(name, "link") || strings.Contains(name, ".staging") {
				t.Errorf("the archive holds %s", name)
			}
			if bytes.Contains(data, []byte(fakeSigningSecret)) || bytes.Contains(data, []byte(fakeFormSecret)) || bytes.Contains(data, []byte("FAKE-TOKEN")) {
				t.Errorf("a secret is in the clear in %s", name)
			}
		}
		m, err := ReadManifest(p)
		if err != nil || m.Plugins == nil || m.Plugins.Files != 3 || len(m.Plugins.IDs) != 1 {
			t.Fatalf("manifest = %+v, %v", m, err)
		}
	})

	t.Run("online restore", func(t *testing.T) {
		// Lose the plugin: its files, its data and its credentials.
		if err := os.RemoveAll(pdir); err != nil {
			t.Fatal(err)
		}
		if err := st.Tx(ctx, func(tx *sql.Tx) error {
			for _, q := range []string{`DELETE FROM plugin_kv`, `DELETE FROM plugin_secrets`, `DELETE FROM plugin_keys`, `DELETE FROM plugin_installs`, `DELETE FROM plugins`} {
				if _, err := tx.ExecContext(ctx, q); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		res, err := svc.Restore(ctx, it.Name)
		if err != nil || !res.SecretsOutcome.Restored {
			t.Fatalf("restore: %+v, %v", res, err)
		}
		checkPluginRestored(t, st, pdir)
	})

	t.Run("offline restore", func(t *testing.T) {
		dst := t.TempDir()
		// The key of the instance that made the backup is the one in dst.
		if err := os.WriteFile(filepath.Join(dst, KeyFile), key, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(dst, PluginsDir, "stale"), 0o750); err != nil {
			t.Fatal(err)
		}
		lock, err := LockState(dst)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = lock.Unlock() }()
		if _, err := RestoreWith(ctx, lock, dst, p, ""); err != nil {
			t.Fatal(err)
		}
		for _, f := range []string{"gonzbd-plugin.json", "index.js", "lib/helper.js"} {
			if _, err := os.Stat(filepath.Join(dst, PluginsDir, "hello-plugin", filepath.FromSlash(f))); err != nil {
				t.Errorf("%s: %v", f, err)
			}
		}
		if _, err := os.Stat(filepath.Join(dst, PluginsDir, "stale")); !os.IsNotExist(err) {
			t.Error("a plugin that is not in the backup was kept next to the restored ones")
		}
		if _, err := os.Stat(filepath.Join(dst, PluginsDir+".pre-restore", "stale")); err != nil {
			t.Error("the previous plugin folder was not kept:", err)
		}
	})

	t.Run("hostile entry", func(t *testing.T) {
		for _, name := range []string{"plugins/hello-plugin/../../escape", "plugins/../escape", "plugins/HELLO/x", "plugins/hello-plugin/a//b", "plugins/hello-plugin", "plugins/hello-plugin/./x", "plugins/hello-plugin/a\\b"} {
			dest := t.TempDir()
			if _, err := extractPluginEntry(dest, name, 1, strings.NewReader("x")); err == nil {
				t.Errorf("%q was accepted", name)
			}
			if _, err := os.Stat(filepath.Join(filepath.Dir(dest), "escape")); err == nil {
				t.Errorf("%q was written", name)
			}
		}
	})
}

func checkPluginRestored(t *testing.T, st *store.Store, pdir string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(pdir, "hello-plugin", "lib", "helper.js")) //nolint:gosec // test path
	if err != nil || string(b) != "// helper" {
		t.Errorf("helper.js = %q, %v", b, err)
	}
	if _, err := os.Lstat(filepath.Join(pdir, "hello-plugin", "link")); err == nil {
		t.Error("a link was restored")
	}
	var v, secret, src, form string
	if err := st.Read().QueryRow(`SELECT value FROM plugin_kv WHERE plugin_id = 'hello-plugin' AND key = 'counter'`).Scan(&v); err != nil || v != "41" {
		t.Errorf("kv = %q, %v", v, err)
	}
	if err := st.Read().QueryRow(`SELECT signing_secret FROM plugin_keys WHERE plugin_id = 'hello-plugin'`).Scan(&secret); err != nil || secret != fakeSigningSecret {
		t.Errorf("signing secret = %q, %v", secret, err)
	}
	if err := st.Read().QueryRow(`SELECT source_url FROM plugin_installs WHERE plugin_id = 'hello-plugin'`).Scan(&src); err != nil || !strings.Contains(src, "FAKE-TOKEN") {
		t.Errorf("source_url = %q, %v", src, err)
	}
	if err := st.Read().QueryRow(`SELECT value FROM plugin_secrets WHERE ref = 'hello-plugin/token'`).Scan(&form); err != nil || form != fakeFormSecret {
		t.Errorf("form secret = %q, %v", form, err)
	}
	if err := st.Read().QueryRow(`SELECT value FROM plugin_kv WHERE plugin_id = 'hello-plugin' AND key = 'settings.webhook'`).Scan(&v); err != nil || !strings.Contains(v, "chat.example") {
		t.Errorf("settings value = %q, %v", v, err)
	}
	var en int
	if err := st.Read().QueryRow(`SELECT enabled FROM plugins WHERE id = 'hello-plugin'`).Scan(&en); err != nil || en != 1 {
		t.Errorf("state: enabled = %d, %v", en, err)
	}
}

// TestPluginSecretsAreAllSealed: every column of the plugin tables that holds a secret is on the
// list of the secrets a backup seals (secretSpecs), so a new plugin secret is not saved in the
// clear. The three that exist: a remote plugin's signing secret, the secret fields of a settings
// form, and the install address (it can carry a token). Fails if one is missing, or if a plugin
// table has a column named like a secret that is on neither the list nor the known harmless ones.
func TestPluginSecretsAreAllSealed(t *testing.T) {
	sealed := map[string]bool{}
	for _, sp := range secretSpecs {
		sealed[sp.table+"."+sp.col] = true
	}
	for _, want := range []string{"plugin_keys.signing_secret", "plugin_secrets.value", "plugin_installs.source_url"} {
		if !sealed[want] {
			t.Errorf("%s is not sealed in a backup", want)
		}
	}
	// A column that is not a secret although its name could say so: the hash of a key is not the key, a key name is not a value,
	// and a public key is public.
	harmless := map[string]bool{"plugin_keys.key_hash": true, "plugin_keys.prefix": true, "plugin_trusted_keys.public_key": true, "plugin_trusted_keys.key_id": true, "plugin_installs.key_id": true, "plugin_kv.key": true, "plugin_secrets.key": true}
	st := openStore(t, t.TempDir())
	rows, err := st.Read().Query(`SELECT m.name, p.name FROM sqlite_master m, pragma_table_info(m.name) p WHERE m.type = 'table' AND m.name LIKE 'plugin%'`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var table, col string
		if err := rows.Scan(&table, &col); err != nil {
			t.Fatal(err)
		}
		name := table + "." + col
		l := strings.ToLower(col)
		if (strings.Contains(l, "secret") || strings.Contains(l, "token") || strings.Contains(l, "password") || strings.Contains(l, "key") || strings.HasSuffix(l, "_url")) && !sealed[name] && !harmless[name] {
			t.Errorf("%s may hold a secret and is neither sealed nor known to be harmless", name)
		}
	}
}
