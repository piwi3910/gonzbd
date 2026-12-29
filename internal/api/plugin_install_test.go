package api

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/plugins"
)

func pluginPackage(t *testing.T, version, caps string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	man := `{"id":"managed","name":"Managed","version":"` + version + `","kind":"js","entry":"index.js","capabilities":` + caps + `}`
	for name, data := range map[string]string{plugins.ManifestFile: man, "index.js": "function onEvent(e) {}"} {
		w, _ := zw.Create(name)
		_, _ = w.Write([]byte(data))
	}
	_ = zw.Close()
	return buf.Bytes()
}

func uploadPackage(t *testing.T, pkg, sig []byte) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "plugin.zip")
	_, _ = fw.Write(pkg)
	if sig != nil {
		_ = mw.WriteField("signature", string(sig))
	}
	_ = mw.Close()
	return &buf, mw.FormDataContentType()
}

// TestPluginManagerAPI: install a package from an upload in two steps (stage,
// confirm), with a signature from a key the admin trusts, update it and see the
// new capabilities asked for again, read its resource use, remove it only with a
// confirmation, and manage the trusted keys.
// Fails if confirming skips an approval, a removal needs no confirmation, the
// built-in key can be removed, or a secret address shows in the plugin's record.
func TestPluginManagerAPI(t *testing.T) {
	e := sorterEnv(t)
	dir := filepath.Join(t.TempDir(), "plugins")
	m := plugins.NewManager(plugins.Options{Store: e.st, Dir: dir, Jobs: apiJobs{}, Version: "1.0.0", AllowUnsigned: func(context.Context) bool { return true }})
	t.Cleanup(m.Close)
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, Intake: e.api.intake, Plugins: m})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)

	// The keys: the built-in one is listed and cannot go; one is added and removed.
	var keys struct {
		Keys []plugins.TrustedKey `json:"keys"`
	}
	e.json(t, "GET", "/api/v1/plugin-trust-keys", "", 200, &keys)
	if len(keys.Keys) != 1 || !keys.Keys[0].Built {
		t.Fatalf("keys = %+v", keys)
	}
	e.json(t, "DELETE", "/api/v1/plugin-trust-keys/"+keys.Keys[0].ID, "", 422, nil)
	pub, priv, _ := ed25519.GenerateKey(nil)
	var added plugins.TrustedKey
	body, _ := json.Marshal(map[string]string{"public_key": base64.StdEncoding.EncodeToString(pub), "label": "me"})
	e.json(t, "POST", "/api/v1/plugin-trust-keys", string(body), 201, &added)
	e.json(t, "POST", "/api/v1/plugin-trust-keys", string(body), 409, nil)
	e.json(t, "POST", "/api/v1/plugin-trust-keys", `{"public_key":"nope"}`, 422, nil)

	// Install: stage a signed package, then confirm with the approval.
	pkg := pluginPackage(t, "1.0.0", `["log"]`)
	sum := sha256.Sum256(pkg)
	sig, _ := json.Marshal(plugins.Sign(priv, hex.EncodeToString(sum[:])))
	buf, ct := uploadPackage(t, pkg, sig)
	rec := e.do("POST", "/api/v1/plugin-installs", buf, ct)
	if rec.Code != 201 {
		t.Fatalf("stage = %d: %s", rec.Code, rec.Body)
	}
	var st plugins.Staged
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if st.ID != "managed" || st.Signature.State != plugins.SigValid || st.Signature.Signer != "me" || st.NeedsUnsignedConfirm || st.Token == "" {
		t.Fatalf("staged = %+v", st)
	}
	e.json(t, "POST", "/api/v1/plugin-installs/"+st.Token+"/confirm", `{}`, 409, nil) // the log capability is not approved
	var in plugins.Installed
	e.json(t, "POST", "/api/v1/plugin-installs/"+st.Token+"/confirm", `{"approve":{"capabilities":["log"]},"enable":true}`, 201, &in)
	if !in.Info.Enabled || in.Info.Install == nil || in.Info.Install.Signature != plugins.SigValid {
		t.Fatalf("installed = %+v", in)
	}
	e.json(t, "POST", "/api/v1/plugin-installs/"+st.Token+"/confirm", `{}`, 404, nil) // used up

	// A tampered upload and an unsigned one.
	bad := append([]byte(nil), pkg...)
	bad[len(bad)/2] ^= 0xff
	buf, ct = uploadPackage(t, bad, sig)
	if rec := e.do("POST", "/api/v1/plugin-installs", buf, ct); rec.Code != 422 {
		t.Fatalf("a changed package = %d: %s", rec.Code, rec.Body)
	}
	v2 := pluginPackage(t, "2.0.0", `["log","kv"]`)
	buf, ct = uploadPackage(t, v2, nil)
	rec = e.do("POST", "/api/v1/plugin-installs", buf, ct)
	if rec.Code != 201 {
		t.Fatalf("stage v2 = %d: %s", rec.Code, rec.Body)
	}
	var st2 plugins.Staged
	_ = json.Unmarshal(rec.Body.Bytes(), &st2)
	if !st2.Update || !st2.NeedsUnsignedConfirm || len(st2.NewlyRequested.Capabilities) != 1 || st2.NewlyRequested.Capabilities[0] != plugins.CapKV {
		t.Fatalf("v2 = %+v", st2)
	}
	e.json(t, "POST", "/api/v1/plugin-installs/"+st2.Token+"/confirm", `{"approve":{"capabilities":["kv"]}}`, 409, nil) // unsigned: needs the confirmation
	e.json(t, "POST", "/api/v1/plugin-installs/"+st2.Token+"/confirm", `{"accept_unsigned":true}`, 409, nil)            // kv not approved
	e.json(t, "POST", "/api/v1/plugin-installs/"+st2.Token+"/confirm", `{"accept_unsigned":true,"approve":{"capabilities":["kv"]}}`, 201, &in)
	if in.Info.Version != "2.0.0" || !in.Info.Enabled {
		t.Fatalf("after the update = %+v", in.Info)
	}

	// A discarded installation is gone.
	buf, ct = uploadPackage(t, pluginPackage(t, "3.0.0", `[]`), nil)
	rec = e.do("POST", "/api/v1/plugin-installs", buf, ct)
	var st3 plugins.Staged
	_ = json.Unmarshal(rec.Body.Bytes(), &st3)
	e.json(t, "DELETE", "/api/v1/plugin-installs/"+st3.Token, "", 204, nil)
	e.json(t, "POST", "/api/v1/plugin-installs/"+st3.Token+"/confirm", `{"accept_unsigned":true}`, 404, nil)

	// The detail carries the resource use; a package installed from a file has no source to update from.
	var info plugins.Info
	e.json(t, "GET", "/api/v1/plugins/managed", "", 200, &info)
	if info.Stats == nil || info.Stats.FileBytes == 0 {
		t.Errorf("stats = %+v", info.Stats)
	}
	e.json(t, "POST", "/api/v1/plugins/managed/update", "", 422, nil)

	// Removal needs the confirmation and deletes files and data.
	e.json(t, "DELETE", "/api/v1/plugins/managed", "", 400, nil)
	if _, err := os.Stat(filepath.Join(dir, "managed")); err != nil {
		t.Fatal("a removal without a confirmation deleted the files")
	}
	e.json(t, "DELETE", "/api/v1/plugins/managed?confirm=true", "", 204, nil)
	e.json(t, "GET", "/api/v1/plugins/managed", "", 404, nil)
	if _, err := os.Stat(filepath.Join(dir, "managed")); !os.IsNotExist(err) {
		t.Error("the files are still there")
	}

	// Remote plugin from an address: the record carries no query of the address.
	var man string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(man)) }))
	defer srv.Close()
	host := strings.TrimPrefix(srv.URL, "http://")
	man = `{"id":"far","name":"Far","version":"1.0.0","kind":"remote","entry":"` + srv.URL + `/ev","hosts":["` + host + `"],"capabilities":["events"],"hooks":["job.completed"]}`
	body, _ = json.Marshal(map[string]string{"source": "url", "url": srv.URL + "/m.json?token=SECRET-TOKEN"})
	rec = e.do("POST", "/api/v1/plugin-installs", bytes.NewReader(body), "application/json")
	if rec.Code != 201 || strings.Contains(rec.Body.String(), "SECRET-TOKEN") {
		t.Fatalf("stage url = %d: %s", rec.Code, rec.Body)
	}
	var st4 plugins.Staged
	_ = json.Unmarshal(rec.Body.Bytes(), &st4)
	e.json(t, "POST", "/api/v1/plugin-installs/"+st4.Token+"/confirm", `{"accept_unsigned":true,"approve":{"capabilities":["events"],"hosts":["`+host+`"],"hooks":["job.completed"]}}`, 201, nil)
	if body := e.get("/api/v1/plugins/far").Body.String(); strings.Contains(body, "SECRET-TOKEN") {
		t.Errorf("the address's token is in the record: %s", body)
	}
	e.json(t, "DELETE", "/api/v1/plugin-trust-keys/"+added.ID, "", 204, nil)
	e.json(t, "DELETE", "/api/v1/plugin-trust-keys/"+added.ID, "", 404, nil)
}
