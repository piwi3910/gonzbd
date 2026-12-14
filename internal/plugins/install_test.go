package plugins

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const helloJS = `function onEvent(ev) { return null }`

func manifestJSON(t *testing.T, m Manifest) []byte {
	t.Helper()
	if m.Name == "" {
		m.Name = m.ID
	}
	if m.Version == "" {
		m.Version = "1.0.0"
	}
	if m.Kind == "" {
		m.Kind, m.Entry = KindJS, "index.js"
	}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func makeZip(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, data := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(data)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func makeTarGz(t *testing.T, entries []tar.Header, data map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, h := range entries {
		h := h
		h.Size = int64(len(data[h.Name]))
		if h.Typeflag == 0 {
			h.Typeflag = tar.TypeReg
		}
		if h.Typeflag != tar.TypeReg {
			h.Size = 0
		}
		h.Mode = 0o644
		if err := tw.WriteHeader(&h); err != nil {
			t.Fatal(err)
		}
		if h.Typeflag == tar.TypeReg {
			_, _ = tw.Write(data[h.Name])
		}
	}
	_ = tw.Close()
	_ = gz.Close()
	return buf.Bytes()
}

func pluginZip(t *testing.T, m Manifest, js string) []byte {
	return makeZip(t, map[string][]byte{ManifestFile: manifestJSON(t, m), "index.js": []byte(js)})
}

func sha(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

type signer struct {
	pub  ed25519.PublicKey
	priv ed25519.PrivateKey
}

func newSigner(t *testing.T) signer {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	return signer{pub, priv}
}

func (s signer) trust(t *testing.T, e *testEnv) {
	t.Helper()
	if _, err := e.mgr.AddTrustedKey(context.Background(), base64.StdEncoding.EncodeToString(s.pub), "tests"); err != nil {
		t.Fatal(err)
	}
}

func (s signer) sig(t *testing.T, pkg []byte) []byte {
	b, err := json.Marshal(Sign(s.priv, sha(pkg)))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func approveAll(s Staged) Confirmation {
	return Confirmation{AcceptUnsigned: true, Approve: s.Requested}
}

// TestPluginInstallVerifiesSignature installs packages that are signed correctly,
// signed wrongly, not signed and changed after signing: only the first needs no
// warning, the unsigned one needs the admin's confirmation, and the others are
// refused.
func TestPluginInstallVerifiesSignature(t *testing.T) {
	ctx := context.Background()
	key := newSigner(t)

	t.Run("good", func(t *testing.T) {
		e := newEnv(t)
		key.trust(t, e)
		pkg := pluginZip(t, Manifest{ID: "good", Capabilities: []Capability{CapLog}}, helloJS)
		st, err := e.mgr.StageFile(ctx, bytes.NewReader(pkg), key.sig(t, pkg))
		if err != nil {
			t.Fatal(err)
		}
		if st.Signature.State != SigValid || st.NeedsUnsignedConfirm || st.Signature.Signer != "tests" {
			t.Fatalf("signature = %+v, needs confirm %v", st.Signature, st.NeedsUnsignedConfirm)
		}
		if len(st.Requested.Capabilities) != 1 || st.Requested.Capabilities[0] != CapLog {
			t.Errorf("requested = %+v", st.Requested)
		}
		// The capabilities must be approved: confirming without them is refused.
		if _, err := e.mgr.Confirm(ctx, st.Token, Confirmation{}); !errors.Is(err, ErrApprovalRequired) {
			t.Fatalf("confirm without approval: %v", err)
		}
		in, err := e.mgr.Confirm(ctx, st.Token, Confirmation{Approve: st.Requested})
		if err != nil {
			t.Fatal(err)
		}
		if in.Info.ID != "good" || in.Info.Install == nil || in.Info.Install.Signature != SigValid || in.Info.Enabled {
			t.Errorf("installed = %+v", in.Info)
		}
		if _, err := os.Stat(filepath.Join(e.dir, "good", ManifestFile)); err != nil {
			t.Error(err)
		}
	})

	t.Run("bad", func(t *testing.T) {
		e := newEnv(t)
		key.trust(t, e)
		pkg := pluginZip(t, Manifest{ID: "bad"}, helloJS)
		doc := Sign(key.priv, sha(pkg))
		raw, _ := base64.StdEncoding.DecodeString(doc.Signature)
		raw[0] ^= 0xff
		doc.Signature = base64.StdEncoding.EncodeToString(raw)
		sig, _ := json.Marshal(doc)
		_, err := e.mgr.StageFile(ctx, bytes.NewReader(pkg), sig)
		if !errors.Is(err, ErrBadSignature) {
			t.Fatalf("err = %v, want ErrBadSignature", err)
		}
		if _, serr := os.Stat(filepath.Join(e.dir, "bad")); serr == nil {
			t.Error("a package with a bad signature was installed")
		}
		if ents, _ := os.ReadDir(filepath.Join(e.dir, stagingDir)); len(ents) != 0 {
			t.Errorf("staging holds %d leftovers", len(ents))
		}
	})

	t.Run("unsigned", func(t *testing.T) {
		e := newEnv(t)
		pkg := pluginZip(t, Manifest{ID: "plain"}, helloJS)
		st, err := e.mgr.StageFile(ctx, bytes.NewReader(pkg), nil)
		if err != nil {
			t.Fatal(err)
		}
		if st.Signature.State != SigUnsigned || !st.NeedsUnsignedConfirm {
			t.Fatalf("signature = %+v", st.Signature)
		}
		if _, err := e.mgr.Confirm(ctx, st.Token, Confirmation{Approve: st.Requested}); !errors.Is(err, ErrUnsignedConfirm) {
			t.Fatalf("confirm without the unsigned confirmation: %v", err)
		}
		if _, err := e.mgr.Confirm(ctx, st.Token, approveAll(st)); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("unknown key", func(t *testing.T) {
		e := newEnv(t) // the key is not trusted here
		pkg := pluginZip(t, Manifest{ID: "stranger"}, helloJS)
		st, err := e.mgr.StageFile(ctx, bytes.NewReader(pkg), key.sig(t, pkg))
		if err != nil {
			t.Fatal(err)
		}
		if st.Signature.State != SigUnknownKey || !st.NeedsUnsignedConfirm {
			t.Fatalf("signature = %+v", st.Signature)
		}
	})

	t.Run("tampered", func(t *testing.T) {
		e := newEnv(t)
		key.trust(t, e)
		orig := pluginZip(t, Manifest{ID: "tamper"}, helloJS)
		sig := key.sig(t, orig)
		changed := pluginZip(t, Manifest{ID: "tamper"}, helloJS+"\n// a backdoor")
		if _, err := e.mgr.StageFile(ctx, bytes.NewReader(changed), sig); !errors.Is(err, ErrBadSignature) {
			t.Fatalf("a changed package with the old signature: %v", err)
		}
		// The same through a catalogue: the download does not match the listed checksum.
		cat := catalogueServer(t, key, "tamper", "1.0.0", orig, changed, true)
		if _, err := e.mgr.StageCatalogue(ctx, cat.URL+"/catalogue.json", "tamper", ""); !errors.Is(err, ErrChecksum) {
			t.Fatalf("a changed download: %v", err)
		}
	})

	t.Run("first party key is built in", func(t *testing.T) {
		e := newEnv(t)
		keys, err := e.mgr.TrustedKeys(ctx)
		if err != nil || len(keys) != 1 || !keys[0].Built || keys[0].ID != "15cc10cfaf0fcba5" {
			t.Fatalf("keys = %+v, %v", keys, err)
		}
		if err := e.mgr.RemoveTrustedKey(ctx, keys[0].ID); !errors.Is(err, ErrBuiltInKey) {
			t.Errorf("removing the built-in key: %v", err)
		}
	})
}

// catalogueServer serves a catalogue that lists the plugin with the checksum and
// signature of listed, and serves served as its download.
func catalogueServer(t *testing.T, key signer, id, version string, listed, served []byte, signed bool) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("/catalogue.json", func(w http.ResponseWriter, _ *http.Request) {
		v := CatalogueVersion{Version: version, URL: "dl/" + id + ".zip", SHA256: sha(listed)}
		if signed {
			d := Sign(key.priv, sha(listed))
			v.Signature, v.KeyID = d.Signature, d.KeyID
		}
		_ = json.NewEncoder(w).Encode(Catalogue{Format: CatalogueFormat, Version: 1, Name: "test", Plugins: []CatalogueEntry{{ID: id, Name: id, Versions: []CatalogueVersion{v}}}})
	})
	mux.HandleFunc("/dl/"+id+".zip", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(served) })
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestPluginInstallCatalogueAndUpdate(t *testing.T) {
	ctx := context.Background()
	key := newSigner(t)
	e := newEnv(t)
	key.trust(t, e)
	v1 := pluginZip(t, Manifest{ID: "cat", Version: "1.0.0", Capabilities: []Capability{CapLog}}, helloJS)
	srv := catalogueServer(t, key, "cat", "1.0.0", v1, v1, true)
	url := srv.URL + "/catalogue.json"

	view, err := e.mgr.ReadCatalogue(ctx, url)
	if err != nil || len(view.Plugins) != 1 || view.Plugins[0].Latest.Version != "1.0.0" || !view.Plugins[0].Latest.Signed {
		t.Fatalf("catalogue = %+v, %v", view, err)
	}
	st, err := e.mgr.StageCatalogue(ctx, url, "cat", "")
	if err != nil {
		t.Fatal(err)
	}
	if st.Signature.State != SigValid {
		t.Fatalf("signature = %+v", st.Signature)
	}
	if _, err := e.mgr.Confirm(ctx, st.Token, Confirmation{Approve: st.Requested, Enable: true}); err != nil {
		t.Fatal(err)
	}
	if i, _ := e.mgr.Get(ctx, "cat"); !i.Enabled || i.Install == nil || i.Install.Source != SourceCatalogue {
		t.Fatalf("plugin = %+v", i)
	}

	// Version 2 asks for http and a host: that needs approval again, and the plugin
	// keeps its data. The enabled plugin runs the new version afterwards.
	if err := e.mgr.repo.kvSet(ctx, "cat", "k", "v"); err != nil {
		t.Fatal(err)
	}
	v2 := pluginZip(t, Manifest{ID: "cat", Version: "2.0.0", Capabilities: []Capability{CapLog, CapHTTP}, Hosts: []string{"example.com"}}, helloJS)
	srv2 := catalogueServer(t, key, "cat", "2.0.0", v2, v2, true)
	if _, err := e.mgr.StageCatalogue(ctx, srv2.URL+"/catalogue.json", "cat", ""); err != nil {
		t.Fatal(err)
	}
	// Update goes to the catalogue the plugin was installed from (srv), which still lists 1.0.0.
	st2, err := e.mgr.StageCatalogue(ctx, srv2.URL+"/catalogue.json", "cat", "2.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if !st2.Update || st2.PreviousVersion != "1.0.0" || !st2.WasEnabled {
		t.Fatalf("staged = %+v", st2)
	}
	if len(st2.NewlyRequested.Capabilities) != 1 || st2.NewlyRequested.Capabilities[0] != CapHTTP || len(st2.NewlyRequested.Hosts) != 1 {
		t.Fatalf("newly requested = %+v", st2.NewlyRequested)
	}
	if _, err := e.mgr.Confirm(ctx, st2.Token, Confirmation{}); !errors.Is(err, ErrApprovalRequired) {
		t.Fatalf("an update that asks for more without approval: %v", err)
	}
	if _, err := e.mgr.Confirm(ctx, st2.Token, Confirmation{Approve: st2.NewlyRequested}); err != nil {
		t.Fatal(err)
	}
	i, _ := e.mgr.Get(ctx, "cat")
	if i.Version != "2.0.0" || !i.Enabled {
		t.Errorf("after the update: version %s, enabled %v", i.Version, i.Enabled)
	}
	if v, ok, _ := e.mgr.repo.kvGet(ctx, "cat", "k"); !ok || v != "v" {
		t.Error("the update lost the plugin's data")
	}
}

// TestPluginUpdateRollsBack: a new version that does not start puts the old one back.
func TestPluginUpdateRollsBack(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t, func(o *Options) {
		o.Loaders = map[Kind]Loader{KindJS: func(_ context.Context, _ *Manager, p *plugin) (Instance, error) {
			b, err := os.ReadFile(filepath.Join(p.dir, "index.js")) //nolint:gosec // a test fixture
			if err != nil {
				return nil, err
			}
			if bytes.Contains(b, []byte("BROKEN-ON-START")) && !strings.Contains(p.dir, stagingDir) {
				return nil, errors.New("the new version cannot start")
			}
			return stubInstance{}, nil
		}}
	})
	e.write("roll", Manifest{Kind: KindJS, Entry: "index.js", Version: "1.0.0"}, map[string][]byte{"index.js": []byte(helloJS)})
	e.enable("roll")
	if err := e.mgr.repo.kvSet(ctx, "roll", "k", "v"); err != nil {
		t.Fatal(err)
	}
	pkg := pluginZip(t, Manifest{ID: "roll", Version: "2.0.0"}, "BROKEN-ON-START")
	st, err := e.mgr.StageFile(ctx, bytes.NewReader(pkg), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.mgr.Confirm(ctx, st.Token, approveAll(st)); !errors.Is(err, ErrUpdateFailed) {
		t.Fatalf("confirm: %v", err)
	}
	i, _ := e.mgr.Get(ctx, "roll")
	if i.Version != "1.0.0" || !i.Enabled {
		t.Errorf("after the rollback: version %s, enabled %v, reason %q", i.Version, i.Enabled, i.DisabledReason)
	}
	if v, ok, _ := e.mgr.repo.kvGet(ctx, "roll", "k"); !ok || v != "v" {
		t.Error("the rollback lost the plugin's data")
	}
}

type stubInstance struct{}

func (stubInstance) Handle(context.Context, *Host, Event) (*Reply, error) { return nil, nil }
func (stubInstance) Close() error                                         { return nil }

// TestPluginInstallRemote installs a remote plugin from the address of its
// manifest: unsigned, so the admin must confirm, and its credentials are made
// when it is switched on.
func TestPluginInstallRemote(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	var srvURL string
	manifest := func() []byte {
		u := strings.TrimPrefix(srvURL, "http://")
		return manifestJSON(t, Manifest{ID: "remote-hi", Kind: KindRemote, Entry: srvURL + "/events", Hosts: []string{u},
			Capabilities: []Capability{CapEvents, CapJobRead}, Hooks: []string{HookJobCompleted}})
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/gonzbd-plugin.json" {
			_, _ = w.Write(manifest())
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	srvURL = srv.URL

	st, err := e.mgr.StageURL(ctx, srv.URL+"/gonzbd-plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	if st.Kind != KindRemote || st.Signature.State != SigUnsigned || !st.NeedsUnsignedConfirm || st.Entry != srv.URL+"/events" {
		t.Fatalf("staged = %+v", st)
	}
	if len(st.Requested.Hosts) != 1 || len(st.Requested.Hooks) != 1 || len(st.Requested.Capabilities) != 2 {
		t.Errorf("requested = %+v", st.Requested)
	}
	if _, err := e.mgr.Confirm(ctx, st.Token, Confirmation{Approve: st.Requested}); !errors.Is(err, ErrUnsignedConfirm) {
		t.Fatalf("unsigned without confirmation: %v", err)
	}
	in, err := e.mgr.Confirm(ctx, st.Token, Confirmation{AcceptUnsigned: true, Approve: st.Requested, Enable: true})
	if err != nil {
		t.Fatal(err)
	}
	if !in.Info.Enabled || in.Credentials == nil || in.Credentials.APIKey == "" || in.Info.Install.Source != SourceURL {
		t.Fatalf("installed = %+v creds %v", in.Info, in.Credentials)
	}
	// A package of another kind does not install from an address.
	jsm := manifestJSON(t, Manifest{ID: "not-remote"})
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(jsm) }))
	defer srv2.Close()
	if _, err := e.mgr.StageURL(ctx, srv2.URL); err == nil {
		t.Error("a js manifest installed from an address")
	}
	if _, err := e.mgr.StageURL(ctx, "ftp://example.com/x"); err == nil {
		t.Error("a non-http address was accepted")
	}
}

func TestPluginRemoveDeletesFilesAndData(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	pkg := pluginZip(t, Manifest{ID: "gone", Capabilities: []Capability{CapKV}}, helloJS)
	st, err := e.mgr.StageFile(ctx, bytes.NewReader(pkg), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.mgr.Confirm(ctx, st.Token, approveAll(st)); err != nil {
		t.Fatal(err)
	}
	_, _, _ = e.mgr.Enable(ctx, "gone")
	_ = e.mgr.repo.kvSet(ctx, "gone", "k", "v")
	if err := e.mgr.Remove(ctx, "gone"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(e.dir, "gone")); !os.IsNotExist(err) {
		t.Error("the files are still there")
	}
	if _, ok, _ := e.mgr.repo.kvGet(ctx, "gone", "k"); ok {
		t.Error("the data is still there")
	}
	if _, found, _ := e.mgr.repo.install(ctx, "gone"); found {
		t.Error("the install record is still there")
	}
	if _, err := e.mgr.Get(ctx, "gone"); !errors.Is(err, ErrNotFound) {
		t.Errorf("get after remove: %v", err)
	}
	if err := e.mgr.Remove(ctx, "gone"); !errors.Is(err, ErrNotFound) {
		t.Errorf("second remove: %v", err)
	}
}

// TestPluginPackageIsGuarded: traversal, absolute paths, links, bombs and bad
// shapes are refused, and nothing is written outside the staging folder.
func TestPluginPackageIsGuarded(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	man := manifestJSON(t, Manifest{ID: "evil"})
	cases := map[string][]byte{
		"zip traversal":    makeZip(t, map[string][]byte{ManifestFile: man, "index.js": []byte(helloJS), "../escape.txt": []byte("x")}),
		"zip absolute":     makeZip(t, map[string][]byte{ManifestFile: man, "/etc/escape": []byte("x")}),
		"zip backslash":    makeZip(t, map[string][]byte{ManifestFile: man, `..\escape`: []byte("x")}),
		"tar traversal":    makeTarGz(t, []tar.Header{{Name: ManifestFile}, {Name: "../escape.txt"}}, map[string][]byte{ManifestFile: man, "../escape.txt": []byte("x")}),
		"tar symlink":      makeTarGz(t, []tar.Header{{Name: ManifestFile}, {Name: "index.js", Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd"}}, map[string][]byte{ManifestFile: man}),
		"tar hardlink":     makeTarGz(t, []tar.Header{{Name: ManifestFile}, {Name: "index.js", Typeflag: tar.TypeLink, Linkname: ManifestFile}}, map[string][]byte{ManifestFile: man}),
		"tar device":       makeTarGz(t, []tar.Header{{Name: ManifestFile}, {Name: "dev", Typeflag: tar.TypeChar}}, map[string][]byte{ManifestFile: man}),
		"no manifest":      makeZip(t, map[string][]byte{"index.js": []byte(helloJS)}),
		"not an archive":   []byte("just some text"),
		"too many files":   manyFiles(t, MaxPackageFiles+10),
		"entry missing":    makeZip(t, map[string][]byte{ManifestFile: man}),
		"js does not load": pluginZip(t, Manifest{ID: "evil"}, "function ("),
	}
	for name, pkg := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := e.mgr.StageFile(ctx, bytes.NewReader(pkg), nil); err == nil {
				t.Fatal("the package was accepted")
			}
			for _, p := range []string{filepath.Join(filepath.Dir(e.dir), "escape.txt"), filepath.Join(e.dir, "escape.txt"), filepath.Join(e.dir, stagingDir, "escape.txt")} {
				if _, err := os.Stat(p); err == nil {
					t.Fatalf("%s was written", p)
				}
			}
			if ents, _ := os.ReadDir(filepath.Join(e.dir, stagingDir)); len(ents) != 0 {
				t.Errorf("staging holds leftovers: %d", len(ents))
			}
		})
	}
	t.Run("wrapped in a folder", func(t *testing.T) {
		pkg := makeZip(t, map[string][]byte{"wrap/" + ManifestFile: manifestJSON(t, Manifest{ID: "wrapped"}), "wrap/index.js": []byte(helloJS)})
		st, err := e.mgr.StageFile(ctx, bytes.NewReader(pkg), nil)
		if err != nil {
			t.Fatal(err)
		}
		e.mgr.Discard(st.Token)
	})
	t.Run("too large", func(t *testing.T) {
		big := bytes.NewReader(make([]byte, MaxPackageBytes+1))
		if _, err := e.mgr.StageFile(ctx, big, nil); err == nil {
			t.Fatal("an oversized package was accepted")
		}
	})
}

func manyFiles(t *testing.T, n int) []byte {
	files := map[string][]byte{ManifestFile: manifestJSON(t, Manifest{ID: "evil"}), "index.js": []byte(helloJS)}
	for i := range n {
		files["f/"+strings.Repeat("a", 3)+string(rune('a'+i%26))+string(rune('a'+i/26%26))+string(rune('a'+i/676))] = []byte("x")
	}
	return makeZip(t, files)
}

func TestPluginStagedExpiresAndDiscards(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	pkg := pluginZip(t, Manifest{ID: "temp"}, helloJS)
	st, _ := e.mgr.StageFile(ctx, bytes.NewReader(pkg), nil)
	e.mgr.Discard(st.Token)
	if _, err := e.mgr.Confirm(ctx, st.Token, approveAll(st)); !errors.Is(err, ErrStagedGone) {
		t.Errorf("confirm after discard: %v", err)
	}
	if ents, _ := os.ReadDir(filepath.Join(e.dir, stagingDir)); len(ents) != 0 {
		t.Errorf("staging holds %d leftovers", len(ents))
	}
}

func TestPluginStatsCountCalls(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.write("busy", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapEvents}, Hooks: []string{HookJobAdded}},
		map[string][]byte{"index.js": []byte(`function onEvent(ev) { if (ev.job.name === "boom") throw new Error("x"); return null }`)})
	e.enable("busy")
	for _, n := range []string{"a", "b", "boom"} {
		_, _ = e.invoke("busy", addedEvent(JobInfo{ID: "j1", Name: n}))
	}
	i, err := e.mgr.Get(ctx, "busy")
	if err != nil || i.Stats == nil {
		t.Fatal(err)
	}
	if i.Stats.Calls != 3 || i.Stats.Failures != 1 || i.Stats.FileBytes <= 0 || i.Stats.MemoryHighBytes < 0 {
		t.Errorf("stats = %+v", i.Stats)
	}
	// The counters survive a restart.
	e.mgr.Close()
	e.start()
	if err := e.mgr.Scan(ctx); err != nil {
		t.Fatal(err)
	}
	i, _ = e.mgr.Get(ctx, "busy")
	if i.Stats.Calls != 3 {
		t.Errorf("stats after a restart = %+v", i.Stats)
	}
}
