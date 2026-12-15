package api

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/diagnose"
	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/mcp"
	"github.com/piwi3910/gonzbd/internal/passwordsrc"
	"github.com/piwi3910/gonzbd/internal/redact"
)

type pwFetcher struct {
	mu    sync.Mutex
	body  string
	err   error
	calls []intake.FeedRequest
}

func (f *pwFetcher) FetchFeed(_ context.Context, r intake.FeedRequest) (intake.FeedResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, r)
	if f.err != nil {
		return intake.FeedResponse{}, f.err
	}
	return intake.FeedResponse{Body: []byte(f.body)}, nil
}

func (f *pwFetcher) set(body string, err error) {
	f.mu.Lock()
	f.body, f.err = body, err
	f.mu.Unlock()
}

type pwEnv struct {
	*env
	fetch *pwFetcher
	dir   string
	logs  *bytes.Buffer
}

func newPWEnv(t *testing.T) *pwEnv {
	t.Helper()
	e := newEnv(t, 0)
	p := &pwEnv{env: e, fetch: &pwFetcher{}, dir: t.TempDir(), logs: &bytes.Buffer{}}
	log := slog.New(redact.NewHandler(p.logs, "text", slog.LevelDebug))
	e.api.log = log
	e.api.passwords = passwordsrc.New(passwordsrc.Options{
		Repo: passwordsrc.NewRepo(e.st), Fetcher: p.fetch, Settings: e.set, ConfigDir: p.dir, Logger: log,
	})
	return p
}

// GONZBD-235.1 (TestPasswordSources). Settings, Post-processing has password
// list sources: an https address with an optional sealed header, or a file in
// the config folder; each with an interval, a switch, a refresh now and its
// last fetch time, entry count and last error. The sources are for
// administrators, no answer holds a password, the address shows without its
// query string and the header value masked, and a saved form keeps both.
// Fails if a source cannot be added, edited, refreshed or removed, an answer
// shows a password, the query string, the token or the header value, saving
// the form as it was shown loses them, or a path outside the config folder is
// accepted.
func TestPasswordSources(t *testing.T) {
	p := newPWEnv(t)
	const base = "/api/v1/settings/postprocess/password-sources"
	const token, header = "fake-QUERY-TOKEN-AAAA", "Bearer fake-HEADER-VALUE-BBBB" //nolint:gosec // fake values for the redaction test
	p.fetch.set("# list\nalpha\nbeta\n", nil)

	var view passwordSourcesView
	p.json(t, "GET", base, "", 200, &view)
	if len(view.Sources) != 0 || view.RetryEncrypted || view.ConfigDir != p.dir || view.MaxEntries != 10000 || view.MaxBytes != 1<<20 {
		t.Fatalf("the empty list: %+v", view)
	}

	var src passwordSourceDTO
	p.json(t, "POST", base, fmt.Sprintf(`{"name":"Main list","kind":"url","url":"https://lists.example/pw.txt?t=%s","header_name":"Authorization","header_value":%q,"interval":"6h"}`, token, header), 201, &src)
	if src.Count != 2 || src.LastError != "" || src.FetchedAt.IsZero() || src.Interval != "6h" || !src.Enabled {
		t.Fatalf("created source: %+v", src)
	}
	if src.URL != "https://lists.example/pw.txt?REDACTED" || src.HeaderValue != passwordsrc.MaskedHeader || src.HeaderName != "Authorization" {
		t.Fatalf("the answer shows the address or header: %+v", src)
	}
	if got := p.fetch.calls[0].Header["Authorization"]; got != header || !strings.Contains(p.fetch.calls[0].URL, token) {
		t.Fatalf("the fetch did not carry the address and header: %+v", p.fetch.calls[0])
	}

	var file passwordSourceDTO
	if err := os.WriteFile(filepath.Join(p.dir, "mine.txt"), []byte("one\ntwo\nthree\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	p.json(t, "POST", base, `{"name":"My file","kind":"file","path":"mine.txt","interval":"weekly"}`, 201, &file)
	if file.Count != 3 || file.Kind != "file" || file.Path != "mine.txt" {
		t.Fatalf("file source: %+v", file)
	}

	// Saving the form as it was shown keeps the address and the header.
	p.json(t, "PUT", base+"/"+src.ID, fmt.Sprintf(`{"name":"Main list (renamed)","kind":"url","url":%q,"header_name":"Authorization","header_value":%q,"interval":"daily","enabled":true}`, src.URL, src.HeaderValue), 200, &src)
	if src.Name != "Main list (renamed)" || src.Interval != "daily" || src.Count != 2 {
		t.Fatalf("renamed source: %+v", src)
	}
	stored, _ := p.api.passwords.Repo().Get(context.Background(), src.ID)
	if !strings.Contains(stored.URL, token) || stored.HeaderValue != header {
		t.Fatalf("saving the shown form lost the address or the header: %+v", stored)
	}
	if len(p.fetch.calls) != 1 {
		t.Fatalf("a rename fetched again: %d calls", len(p.fetch.calls))
	}

	// A refresh now, one source and all; a failure is the source's last error, not the request's.
	p.fetch.set("", errors.New("the server answered 503 Service Unavailable"))
	p.json(t, "POST", base+"/"+src.ID+"/refresh", "", 200, &src)
	if src.LastError == "" || src.Count != 2 || src.AttemptedAt.IsZero() {
		t.Fatalf("a failed refresh: %+v", src)
	}
	p.fetch.set("alpha\nbeta\ngamma\n", nil)
	var res struct {
		Refreshed, Failed, Added int
		Sources                  []passwordSourceDTO
	}
	p.json(t, "POST", base+"/refresh", "", 200, &res)
	if res.Refreshed != 2 || res.Failed != 0 || len(res.Sources) != 2 || res.Sources[0].Count != 3 || res.Sources[0].LastError != "" {
		t.Fatalf("refresh all: %+v", res)
	}
	// A switched-off source is left out of a refresh of all.
	off := false
	b, _ := json.Marshal(map[string]any{"name": file.Name, "kind": "file", "path": file.Path, "interval": "weekly", "enabled": off})
	p.json(t, "PUT", base+"/"+file.ID, string(b), 200, &file)
	if file.Enabled {
		t.Fatal("the switch was not stored")
	}
	p.json(t, "POST", base+"/refresh", "", 200, &res)
	if res.Refreshed != 1 {
		t.Fatalf("a refresh of all included a disabled source: %+v", res)
	}

	// The options: the retry switch.
	p.json(t, "PUT", base+"/options", `{"retry_encrypted":true}`, 200, &view)
	if !view.RetryEncrypted || len(view.Sources) != 2 {
		t.Fatalf("options: %+v", view)
	}

	// Nothing in any answer is a password, the token or the header.
	rec := p.do("GET", base, nil, "")
	for _, secret := range []string{token, "fake-HEADER-VALUE-BBBB", "alpha", "beta", "gamma", "one", "two", "three"} {
		if strings.Contains(rec.Body.String(), `"`+secret+`"`) || strings.Contains(rec.Body.String(), secret+"\\n") || (len(secret) > 6 && strings.Contains(rec.Body.String(), secret)) {
			t.Errorf("the list shows %q: %s", secret, rec.Body)
		}
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control = %q", rec.Header().Get("Cache-Control"))
	}

	// What the form may not say.
	for name, body := range map[string]string{
		"an http address":     `{"name":"x","kind":"url","url":"http://lists.example/pw","interval":"daily"}`,
		"a masked header":     `{"name":"x","kind":"url","url":"https://lists.example/pw","header_name":"X-T","header_value":"********","interval":"daily"}`,
		"a path outside":      `{"name":"x","kind":"file","path":"/etc/passwd","interval":"daily"}`,
		"a path with dots":    `{"name":"x","kind":"file","path":"../x.txt","interval":"daily"}`,
		"the database":        `{"name":"x","kind":"file","path":"gonzbd.db","interval":"daily"}`,
		"an unknown interval": `{"name":"x","kind":"url","url":"https://lists.example/pw","interval":"minutely"}`,
		"an unknown field":    `{"name":"x","kind":"url","url":"https://lists.example/pw","interval":"daily","passwords":["a"]}`,
	} {
		p.json(t, "POST", base, body, 400, nil)
		_ = name
	}
	p.json(t, "PUT", base+"/nope", `{"name":"x","kind":"url","url":"https://lists.example/pw","interval":"daily"}`, 404, nil)
	p.json(t, "POST", base+"/nope/refresh", "", 404, nil)

	// Removing a source removes its passwords from use.
	p.json(t, "DELETE", base+"/"+src.ID, "", 204, nil)
	p.json(t, "DELETE", base+"/"+src.ID, "", 404, nil)
	if list, _ := p.api.passwords.Passwords(context.Background(), nil); len(list) != 0 {
		t.Fatalf("a removed source still contributes: %q", list)
	}
	p.json(t, "GET", base, "", 200, &view)
	if len(view.Sources) != 1 || view.Sources[0].ID != file.ID {
		t.Fatalf("after the removal: %+v", view.Sources)
	}
}

// GONZBD-235.7 (TestPasswordSourceRedaction). The subscribed passwords, the
// address of a source with its query string and its header value are secrets
// like the hand-kept list: they are in no log line, no activity entry, no API
// answer, no MCP tool answer and no file of the support bundle.
// Fails if any of them is shown anywhere, or the sources are not among the
// secrets the MCP server and the bundle scrub.
func TestPasswordSourceRedaction(t *testing.T) {
	ctx := context.Background()
	p := newPWEnv(t)
	const base = "/api/v1/settings/postprocess/password-sources"
	const token, header = "fake-QUERY-TOKEN-AAAA", "fake-HEADER-VALUE-BBBB" //nolint:gosec // fake values for the redaction test
	const pw1, pw2 = "subscribed-password-one", "subscribed-password-two"
	addr := "https://lists.example/pw.txt?download=" + token
	p.fetch.set("# list\n"+pw1+"\n"+pw2+"\n", nil)
	var src passwordSourceDTO
	body, _ := json.Marshal(map[string]any{"name": "tok", "kind": "url", "url": addr, "header_name": "X-Auth", "header_value": header, "interval": "daily"})
	p.json(t, "POST", base, string(body), 201, &src)
	// A refresh that fails with an error quoting the address and the header.
	p.fetch.set("", fmt.Errorf("Get %q: connection refused (sent %s)", addr, header))
	p.json(t, "POST", base+"/"+src.ID+"/refresh", "", 200, &src)

	secrets := []string{token, header, pw1, pw2}
	check := func(what, text string) {
		t.Helper()
		for _, s := range secrets {
			if strings.Contains(text, s) {
				t.Errorf("%s shows %q:\n%s", what, s, text)
			}
		}
	}

	// The API answers.
	for _, target := range []string{base} {
		check("GET "+target, p.do("GET", target, nil, "").Body.String())
	}
	check("the failed refresh", fmt.Sprint(src))
	// Logs.
	check("the log", p.logs.String())
	// The MCP server and the support bundle scrub what the schema says is secret.
	literal, err := mcp.Secrets(ctx, p.st.Read())
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, s := range literal {
		have[s] = true
	}
	for _, want := range []string{pw1, pw2, header} {
		if !have[want] {
			t.Errorf("%q is not among the secrets the MCP server and the bundle scrub (%d values)", want, len(literal))
		}
	}
	stored, _ := p.api.passwords.Repo().Get(ctx, src.ID)
	if !have[stored.URL] {
		t.Errorf("the source address is not among the secrets")
	}
	tool := map[string]any{"jobs": []any{map[string]any{"name": "x " + pw2 + " y", "note": "via " + stored.URL, "auth": header}}, "list": []any{pw1}}
	out, _ := json.Marshal(redact.JSON(tool, literal))
	check("an MCP tool answer", string(out))

	tail := diagnose.NewTail(0)
	_, _ = tail.Write([]byte("level=INFO msg=\"unpack opened with " + pw1 + "\"\nlevel=WARN msg=\"refresh " + addr + "\"\n"))
	var zbuf bytes.Buffer
	err = diagnose.WriteBundle(ctx, &zbuf, diagnose.BundleSources{
		Version: "v-test", Logs: tail,
		Secrets: func(context.Context) []string { return literal },
		Benchmark: func() any {
			return map[string]any{"note": "fetched " + stored.URL + " header " + header + " list " + pw2}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(zbuf.Bytes()), int64(zbuf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	logsSeen := false
	for _, f := range zr.File {
		r, _ := f.Open()
		data, _ := io.ReadAll(r)
		_ = r.Close()
		check("the bundle file "+f.Name, string(data))
		if strings.HasSuffix(f.Name, "gonzbd.log") && bytes.Contains(data, []byte("unpack opened")) {
			logsSeen = true
		}
	}
	if !logsSeen {
		t.Error("the bundle's log was not checked")
	}
	// The activity entry of a failed refresh.
	var ev passwordsrc.Event
	got := make(chan passwordsrc.Event, 1)
	p.api.passwords = passwordsrc.New(passwordsrc.Options{
		Repo: passwordsrc.NewRepo(p.st), Fetcher: p.fetch, Settings: p.set, ConfigDir: p.dir, Logger: p.api.log,
		Now:     func() time.Time { return time.Now().Add(48 * time.Hour) },
		OnEvent: func(e passwordsrc.Event) { got <- e },
	})
	if _, err := p.api.passwords.Refresh(ctx, src.ID); err != nil {
		t.Fatal(err)
	}
	select {
	case ev = <-got:
		check("the activity entry", ev.Title+" "+ev.Detail)
	default:
		t.Fatal("a failed refresh left no activity entry")
	}
}
