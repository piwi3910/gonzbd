package plugins

import (
	"context"
	"strings"
	"testing"
)

// TestPluginRemoteScopedKey fails if a plugin's API key is stored in the clear,
// works for a plugin that is switched off or has no job capability, carries
// more than the plugin's capabilities (read for job.read, write for job.write),
// or still works after it was rotated or revoked.
func TestPluginRemoteScopedKey(t *testing.T) {
	ctx := context.Background()
	rs := newRemote(t)
	e := newEnv(t)
	e.write("reader", remoteManifest(rs, CapEvents, CapJobRead), map[string][]byte{})
	e.write("writer", remoteManifest(rs, CapEvents, CapJobRead, CapJobWrite), map[string][]byte{})
	e.write("blind", remoteManifest(rs, CapEvents), map[string][]byte{})
	keys := map[string]string{}
	for _, id := range []string{"reader", "writer", "blind"} {
		_, c := e.enable(id)
		keys[id] = c.APIKey
	}

	// Only the hash is stored.
	var n int
	if err := e.st.Read().QueryRow(`SELECT COUNT(*) FROM plugin_keys WHERE key_hash = ? OR prefix = ? OR signing_secret = ?`, keys["reader"], keys["reader"], keys["reader"]).Scan(&n); err != nil || n != 0 {
		t.Fatalf("the key is stored in the clear: %d %v", n, err)
	}

	ident := func(key string) (id, scope string, ok bool) {
		id, _, _, scope, ok, err := e.mgr.IdentifyPluginKey(ctx, key)
		if err != nil {
			t.Fatal(err)
		}
		return id, scope, ok
	}
	if id, scope, ok := ident(keys["reader"]); !ok || id != "reader" || scope != "read" {
		t.Fatalf("reader key = %s %s %v", id, scope, ok)
	}
	if id, scope, ok := ident(keys["writer"]); !ok || id != "writer" || scope != "write" {
		t.Fatalf("writer key = %s %s %v", id, scope, ok)
	}
	if _, _, ok := ident(keys["blind"]); ok {
		t.Fatal("a plugin without a job capability has a working key")
	}
	if _, _, ok := ident("gzp_nope"); ok {
		t.Fatal("an unknown key was accepted")
	}
	// The prefix is shown, the secret is not.
	if i, _ := e.mgr.Get(ctx, "reader"); i.Key == nil || !strings.HasPrefix(keys["reader"], i.Key.Prefix) || i.Key.Prefix == keys["reader"] {
		t.Fatalf("key info = %+v", i.Key)
	}

	// Switched off: no key works.
	if _, err := e.mgr.Disable(ctx, "writer"); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := ident(keys["writer"]); ok {
		t.Fatal("the key of a disabled plugin works")
	}
	if _, _, err := e.mgr.Enable(ctx, "writer"); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := ident(keys["writer"]); !ok {
		t.Fatal("the key does not work after enabling again")
	}

	// Rotating replaces the key; revoking removes it.
	c, err := e.mgr.RotateKey(ctx, "writer")
	if err != nil || c.APIKey == keys["writer"] {
		t.Fatalf("rotate: %+v %v", c, err)
	}
	if _, _, ok := ident(keys["writer"]); ok {
		t.Fatal("the old key still works after a rotation")
	}
	if _, _, ok := ident(c.APIKey); !ok {
		t.Fatal("the new key does not work")
	}
	if err := e.mgr.RevokeKey(ctx, "writer"); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := ident(c.APIKey); ok {
		t.Fatal("the key works after it was revoked")
	}
	// Only a remote plugin has a key.
	e.write("js-x", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapLog}}, map[string][]byte{"index.js": []byte("function onEvent(){}")})
	_ = e.mgr.Scan(ctx)
	if _, err := e.mgr.RotateKey(ctx, "js-x"); err == nil {
		t.Fatal("a JavaScript plugin was given an API key")
	}
}
