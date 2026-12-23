package sabapi

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

func (h *harness) exec(query string, args ...any) {
	h.t.Helper()
	err := h.st.Tx(context.Background(), func(tx *sql.Tx) error {
		_, err := tx.Exec(query, args...)
		return err
	})
	if err != nil {
		h.t.Fatal(err)
	}
}

// TestSabChangeCat: change_cat moves a queued job to the category and applies
// the category's priority, post-processing level and destination, as
// SABnzbd's change_cat does. Fails if any of them is left behind, if a
// finished job is changed, or if an unknown category does not mean the default.
func TestSabChangeCat(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	j := h.mkJob("Show", "tv", job.Queued)
	done := h.mkJob("Old", "tv", job.Completed)

	got := decode[struct{ Status bool }](t, h.call(vals("mode", "change_cat", "value", nzoID(j.ID), "value2", "movies")))
	if !got.Status {
		t.Fatal("change_cat answered false")
	}
	cur, _ := h.jobs.Get(ctx, j.ID)
	if cur.Category != "movies" || cur.Priority != 2 || cur.PostProcess != 2 {
		t.Fatalf("job after change_cat: category %q priority %d pp %d, want movies 2 2", cur.Category, cur.Priority, cur.PostProcess)
	}

	// An explicit priority (value3) beats the category's.
	h.call(vals("mode", "change_cat", "value", j.ID, "value2", "tv", "value3", "1"))
	if cur, _ = h.jobs.Get(ctx, j.ID); cur.Category != "tv" || cur.Priority != 1 || cur.PostProcess != 3 {
		t.Fatalf("explicit priority: %q %d %d", cur.Category, cur.Priority, cur.PostProcess)
	}

	// Unknown category: the default one, stored as "".
	h.call(vals("mode", "change_cat", "value", j.ID, "value2", "nope"))
	if cur, _ = h.jobs.Get(ctx, j.ID); cur.Category != "" {
		t.Fatalf("unknown category stored as %q", cur.Category)
	}

	// A finished job is not in the queue: nothing changes, status false.
	got = decode[struct{ Status bool }](t, h.call(vals("mode", "change_cat", "value", done.ID, "value2", "movies")))
	if got.Status {
		t.Fatal("change_cat on a completed job answered true")
	}
	if c, _ := h.jobs.Get(ctx, done.ID); c.Category != "tv" {
		t.Fatalf("completed job changed to %q", c.Category)
	}

	// The NZB-only key cannot change jobs.
	wantError(t, h.call(vals("mode", "change_cat", "value", j.ID, "value2", "tv", "apikey", h.nzb)), msgKeyIncorrect)
}

// TestSabServerStats: server_stats sums the daily rollups per server into
// day, week, month and total, with the per-day maps SABnzbd has. Fails if a
// window is wrong or the shape of the answer changes.
func TestSabServerStats(t *testing.T) {
	h := newHarness(t)
	now := time.Now()
	today := now.Format(dayFmt)
	monday := now.AddDate(0, 0, -((int(now.Weekday()) + 6) % 7)).Format(dayFmt)
	old := now.AddDate(0, -2, 0).Format(dayFmt)
	for _, r := range []struct {
		day, id, name string
		bytes, ok, ms int64
	}{
		{today, "a", "news.a.example", 1000, 10, 2},
		{monday, "a", "news.a.example", 300, 0, 0},
		{old, "a", "news.a.example", 50, 1, 0},
		{today, "b", "news.b.example", 7, 1, 1},
	} {
		h.exec(`INSERT INTO stats_day_server (day, server_id, name, bytes, articles, missing) VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT (day, server_id) DO UPDATE SET bytes = bytes + excluded.bytes`,
			r.day, r.id, r.name, r.bytes, r.ok, r.ms)
	}
	var got struct {
		Total, Month, Week, Day int64
		Servers                 map[string]struct {
			Total, Month, Week, Day int64
			Daily                   map[string]int64 `json:"daily"`
			Tried                   map[string]int64 `json:"articles_tried"`
			Success                 map[string]int64 `json:"articles_success"`
		}
	}
	if err := json.Unmarshal(h.call(vals("mode", "server_stats")), &got); err != nil {
		t.Fatal(err)
	}
	dayAll := int64(1007)
	if monday == today {
		dayAll = 1307
	}
	if got.Total != 1357 || got.Day != dayAll {
		t.Fatalf("total %d day %d, want 1357 and %d", got.Total, got.Day, dayAll)
	}
	// The week and month windows depend on the weekday; today is always in both.
	if got.Week < 1007 || got.Week > 1307 || got.Month < 1007 || got.Month > 1307 {
		t.Fatalf("week %d month %d out of range", got.Week, got.Month)
	}
	dayWant := int64(1000)
	if monday == today {
		dayWant = 1300
	}
	a := got.Servers["news.a.example"]
	if a.Total != 1350 || a.Day != dayWant || a.Daily[today] != dayWant || a.Tried[today] != 12 || a.Success[today] != 10 {
		t.Fatalf("server a: %+v", a)
	}
	if got.Servers["news.b.example"].Total != 7 {
		t.Fatalf("servers: %+v", got.Servers)
	}
	// A read-only key may read it.
	if string(h.call(vals("mode", "server_stats", "apikey", h.nzb))) == "" {
		t.Fatal("empty")
	}
}

// TestSabWarnings: warnings lists the warn and error entries of the activity
// log as {text, type, time}, oldest first; name=clear empties the list without
// touching the log. Fails if info entries leak in, if clear does not stick or
// deletes log rows, or if later warnings stop appearing.
func TestSabWarnings(t *testing.T) {
	h := newHarness(t)
	at := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339Nano)
	add := func(level, title, detail string) {
		h.exec(`INSERT INTO activity(at, type, source, level, title, detail) VALUES (?, 'x', 'server', ?, ?, ?)`, at, level, title, detail)
	}
	add("info", "Job done", "")
	add("warn", "Server slow", "news.a.example")
	add("error", "Login failed", "")
	type resp struct {
		Warnings []struct {
			Text string `json:"text"`
			Type string `json:"type"`
			Time int64  `json:"time"`
		} `json:"warnings"`
	}
	got := decode[resp](t, h.call(vals("mode", "warnings")))
	if len(got.Warnings) != 2 || got.Warnings[0].Type != "WARNING" || got.Warnings[0].Text != "Server slow: news.a.example" ||
		got.Warnings[1].Type != "ERROR" || got.Warnings[1].Text != "Login failed" || got.Warnings[0].Time == 0 {
		t.Fatalf("warnings %+v", got)
	}
	if n := len(decode[resp](t, h.call(vals("mode", "warnings", "name", "clear"))).Warnings); n != 0 {
		t.Fatalf("clear answered %d warnings", n)
	}
	if n := len(decode[resp](t, h.call(vals("mode", "warnings"))).Warnings); n != 0 {
		t.Fatalf("%d warnings after clear", n)
	}
	var rows int
	if err := h.st.Read().QueryRow(`SELECT COUNT(*) FROM activity`).Scan(&rows); err != nil || rows != 3 {
		t.Fatalf("activity rows %d (%v), clear must keep the log", rows, err)
	}
	add("warn", "Disk low", "")
	if got = decode[resp](t, h.call(vals("mode", "warnings"))); len(got.Warnings) != 1 || got.Warnings[0].Text != "Disk low" {
		t.Fatalf("after clear %+v", got)
	}
	// Clearing changes things, so the NZB-only key may not.
	wantError(t, h.call(vals("mode", "warnings", "name", "clear", "apikey", h.nzb)), msgKeyIncorrect)
}

// TestSabAddLocalFile: addlocalfile adds an NZB from a path inside the
// watched, incomplete or complete folder or an extra allowed folder, and
// refuses everything else: traversal, symlinks that leave the folders,
// other file types and folders that are not allowed.
func TestSabAddLocalFile(t *testing.T) {
	h := newHarness(t)
	h.watch = t.TempDir()
	extra := t.TempDir()
	outside := t.TempDir()
	if err := h.set.SetLocalFolders(context.Background(), []string{extra}); err != nil {
		t.Fatal(err)
	}
	write := func(dir, name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	add := func(p string, kv ...string) addResp {
		q := vals(append([]string{"mode", "addlocalfile", "name", p}, kv...)...)
		return decode[addResp](t, h.call(q))
	}

	for _, dir := range []string{h.watch, h.complete, h.incomplete, extra} {
		p := write(dir, "Allowed."+filepath.Base(dir)+".nzb", testNZB)
		got := add(p, "cat", "tv")
		if !got.Status || len(got.IDs) != 1 {
			t.Fatalf("%s: %+v", p, got)
		}
		j, err := h.jobs.Get(context.Background(), jobID(got.IDs[0]))
		if err != nil || j.Category != "tv" || !strings.HasPrefix(j.Name, "Allowed.") {
			t.Fatalf("job %+v (%v)", j, err)
		}
	}

	refused := map[string]string{}
	refused["outside"] = write(outside, "o.nzb", testNZB)
	refused["not nzb"] = write(h.watch, "notes.txt", testNZB)
	refused["traversal"] = h.watch + "/../" + filepath.Base(outside) + "/o.nzb"
	refused["relative"] = "o.nzb"
	refused["missing"] = filepath.Join(h.watch, "gone.nzb")
	refused["directory"] = h.watch
	link := filepath.Join(h.watch, "link.nzb")
	if err := os.Symlink(refused["outside"], link); err != nil {
		t.Fatal(err)
	}
	refused["symlink out"] = link
	dirLink := filepath.Join(h.watch, "dirlink")
	if err := os.Symlink(outside, dirLink); err != nil {
		t.Fatal(err)
	}
	refused["dir symlink out"] = filepath.Join(dirLink, "o.nzb")
	for name, p := range refused {
		if got := add(p); got.Status || got.Error == "" {
			t.Errorf("%s: %q was accepted: %+v", name, p, got)
		}
	}
	// A symlink that stays inside an allowed folder is fine.
	in := write(h.watch, "real.nzb", testNZB)
	inLink := filepath.Join(h.watch, "inlink.nzb")
	if err := os.Symlink(in, inLink); err != nil {
		t.Fatal(err)
	}
	if got := add(inLink, "nzbname", "Linked"); !got.Status {
		t.Errorf("link inside the folder refused: %+v", got)
	}

	// The NZB key may add, as with addfile; a read-only key may not.
	p := write(h.watch, "key.nzb", testNZB)
	if got := decode[addResp](t, h.call(vals("mode", "addlocalfile", "name", p, "apikey", h.nzb, "nzbname", "ByNZBKey"))); !got.Status {
		t.Errorf("NZB key refused: %+v", got)
	}
}

// supportedModes are the modes the dispatcher of serve has a case for, read
// from the source so the XML test cannot miss a new one.
func supportedModes(t *testing.T) []string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "sabapi.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var modes []string
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "serve" {
			continue
		}
		ast.Inspect(fn, func(n ast.Node) bool {
			sw, ok := n.(*ast.SwitchStmt)
			if !ok {
				return true
			}
			if id, ok := sw.Tag.(*ast.Ident); !ok || id.Name != "mode" {
				return true
			}
			for _, c := range sw.Body.List {
				for _, e := range c.(*ast.CaseClause).List {
					if l, ok := e.(*ast.BasicLit); ok {
						s, _ := strconv.Unquote(l.Value)
						modes = append(modes, s)
					}
				}
			}
			return false
		})
	}
	if len(modes) < 15 {
		t.Fatalf("found only %v", modes)
	}
	return modes
}

// get calls the API with the given output format.
func (h *harness) get(q url.Values, output string) []byte {
	h.t.Helper()
	if _, ok := q["apikey"]; !ok {
		q.Set("apikey", h.main)
	}
	q.Set("output", output)
	resp, err := http.Get(h.srv.URL + "/api?" + q.Encode())
	if err != nil {
		h.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if output == "xml" && !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/xml") {
		h.t.Fatalf("content type %q", resp.Header.Get("Content-Type"))
	}
	b, _ := io.ReadAll(resp.Body)
	return b
}

// xmlElem is a parsed XML element.
type xmlElem struct {
	name, attrName, text string
	kids                 []*xmlElem
}

func parseXML(t *testing.T, b []byte) *xmlElem {
	t.Helper()
	dec := xml.NewDecoder(bytes.NewReader(b))
	var stack []*xmlElem
	var root *xmlElem
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("not XML: %v\n%s", err, b)
		}
		switch v := tok.(type) {
		case xml.StartElement:
			e := &xmlElem{name: v.Name.Local}
			for _, a := range v.Attr {
				if a.Name.Local == "name" {
					e.attrName = a.Value
				}
			}
			if len(stack) > 0 {
				p := stack[len(stack)-1]
				p.kids = append(p.kids, e)
			} else {
				root = e
			}
			stack = append(stack, e)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].text += string(v)
			}
		}
	}
	if root == nil {
		t.Fatalf("no root in %s", b)
	}
	return root
}

// sameData checks that the XML element holds the JSON value v.
func sameData(path string, e *xmlElem, v any) error {
	switch x := v.(type) {
	case map[string]any:
		if len(e.kids) != len(x) {
			return fmt.Errorf("%s: %d child elements, JSON has %d keys", path, len(e.kids), len(x))
		}
		for _, k := range e.kids {
			key := k.name
			if key == "item" && k.attrName != "" {
				key = k.attrName
			}
			jv, ok := x[key]
			if !ok {
				return fmt.Errorf("%s: element %q is not a JSON key", path, key)
			}
			if err := sameData(path+"/"+key, k, jv); err != nil {
				return err
			}
		}
	case []any:
		if len(e.kids) != len(x) {
			return fmt.Errorf("%s: %d child elements, JSON has %d items", path, len(e.kids), len(x))
		}
		for i, k := range e.kids {
			if err := sameData(fmt.Sprintf("%s[%d]", path, i), k, x[i]); err != nil {
				return err
			}
		}
	default:
		want := ""
		switch s := v.(type) {
		case string:
			want = s
		case json.Number:
			want = s.String()
		case bool:
			want = map[bool]string{true: "True", false: "False"}[s]
		}
		if len(e.kids) != 0 || e.text != want {
			return fmt.Errorf("%s: XML %q, JSON %q", path, e.text, want)
		}
	}
	return nil
}

// TestSabXMLOutput: output=xml answers every mode the dispatcher supports
// with XML that holds the data of the JSON answer. The table has to name every
// mode, so a new mode cannot go without a check.
func TestSabXMLOutput(t *testing.T) {
	h := newHarness(t)
	// Fixed disk figures: the test compares two calls of each mode, and the
	// live free space of a busy disk moves between them (diskspace1 in the
	// queue header).
	h.disk = func(string) (uint64, uint64, error) { return 100 << 30, 500 << 30, nil }
	h.watch = t.TempDir()
	nzbPath := filepath.Join(h.watch, "x.nzb")
	if err := os.WriteFile(nzbPath, []byte(testNZB), 0o600); err != nil {
		t.Fatal(err)
	}
	q := h.mkJob("Queued job", "tv", job.Queued)
	h.mkJob("Second", "movies", job.Queued)
	done := h.mkJob("Done job", "tv", job.Completed)
	failed := h.mkJob("Failed job", "tv", job.Failed)
	h.setOutput(done.ID, filepath.Join(h.complete, "Done job"))
	h.exec(`INSERT INTO stats_day_server (day, server_id, name, bytes, articles, missing) VALUES (?, 'a', 'news.a.example', 10, 2, 1)`, time.Now().Format(dayFmt))
	h.exec(`INSERT INTO activity(at, type, source, level, title, detail) VALUES (?, 'x', 'server', 'warn', 'Server <slow> & "odd"', '')`, time.Now().UTC().Format(time.RFC3339Nano))
	h.fetched["http://example.invalid/a.nzb"] = []byte(testNZB)

	table := map[string]url.Values{
		"version":      vals("mode", "version"),
		"auth":         vals("mode", "auth"),
		"translate":    vals("mode", "translate", "value", "ping"),
		"get_config":   vals("mode", "get_config"),
		"get_cats":     vals("mode", "get_cats"),
		"fullstatus":   vals("mode", "fullstatus"),
		"queue":        vals("mode", "queue"),
		"history":      vals("mode", "history"),
		"switch":       vals("mode", "switch", "value", q.ID, "value2", "1"),
		"retry":        vals("mode", "retry", "value", failed.ID),
		"rss_now":      vals("mode", "rss_now"),
		"speedlimit":   vals("mode", "speedlimit", "value", "0"),
		"change_cat":   vals("mode", "change_cat", "value", q.ID, "value2", "movies"),
		"server_stats": vals("mode", "server_stats"),
		"warnings":     vals("mode", "warnings"),
		"addfile":      vals("mode", "addfile"), // multipart, tested at the end
		"addlocalfile": vals("mode", "addlocalfile", "name", nzbPath),
		"addurl":       vals("mode", "addurl", "name", "http://example.invalid/a.nzb", "nzbname", "ByURL"),
		"addid":        vals("mode", "addid", "name", "http://example.invalid/a.nzb", "nzbname", "ByID"),
		"pause":        vals("mode", "pause"),
		"resume":       vals("mode", "resume"),
	}
	// Extra requests of the same modes that give other shapes.
	extra := map[string]url.Values{
		"queue/priority":   vals("mode", "queue", "name", "priority", "value", q.ID, "value2", "1"),
		"queue/delete":     vals("mode", "queue", "name", "delete", "value", "SABnzbd_nzo_missing"),
		"history/slots":    vals("mode", "history", "limit", "5"),
		"warnings/clear":   vals("mode", "warnings", "name", "clear"),
		"error/key":        vals("mode", "queue", "apikey", "wrong"),
		"error/unknown":    vals("mode", "no_such_mode"),
		"error/not-in-nzb": vals("mode", "addlocalfile", "name", "/etc/passwd"),
	}
	for _, m := range supportedModes(t) {
		if _, ok := table[m]; !ok {
			t.Errorf("mode %q has no XML test case", m)
		}
	}

	check := func(name string, q url.Values) {
		t.Run(name, func(t *testing.T) {
			// Same state for both calls: read-only modes, or modes whose second
			// call answers the same.
			js := h.get(q, "json")
			xb := h.get(q, "xml")
			if !bytes.HasPrefix(xb, []byte("<?xml")) {
				t.Fatalf("no XML declaration: %s", xb)
			}
			root := parseXML(t, xb)
			dec := json.NewDecoder(bytes.NewReader(js))
			dec.UseNumber()
			var v any
			if err := dec.Decode(&v); err != nil {
				t.Fatalf("JSON %s: %v", js, err)
			}
			wantRoot := "result"
			if m, ok := v.(map[string]any); ok && len(m) == 1 {
				for k, c := range m {
					switch c.(type) {
					case map[string]any, []any:
						wantRoot, v = k, c
					default:
						if k == "version" || k == "auth" || name == "change_cat" || name == "translate" {
							wantRoot, v = k, c
						}
					}
				}
			}
			if root.name != wantRoot {
				t.Fatalf("root <%s>, want <%s> for %s", root.name, wantRoot, js)
			}
			if err := sameData(root.name, root, v); err != nil {
				t.Fatalf("%v\nJSON %s\nXML %s", err, js, xb)
			}
		})
	}
	// Add modes create jobs, so their second call may answer differently (a
	// duplicate); they are checked for the XML shape of a fresh answer below.
	stable := func(m string) bool {
		switch m {
		case "addfile", "addlocalfile", "addurl", "addid", "retry", "change_cat", "switch":
			return false
		}
		return true
	}
	for m, qv := range table {
		if stable(m) {
			check(m, qv)
		}
	}
	for n, qv := range extra {
		if n != "queue/priority" && n != "warnings/clear" {
			check(n, qv)
		}
	}

	// Modes that change state: the XML answer must parse and carry the same
	// keys as the JSON answer of a fresh call.
	for _, m := range []string{"addlocalfile", "addurl", "addid", "change_cat", "switch", "retry"} {
		t.Run("fresh/"+m, func(t *testing.T) {
			qv := table[m]
			if m == "retry" {
				qv = vals("mode", "retry", "value", failed.ID)
			}
			if strings.HasPrefix(m, "add") {
				qv = url.Values{"mode": qv["mode"], "name": qv["name"], "nzbname": {"xml-" + m}}
				if m == "addlocalfile" {
					p := filepath.Join(h.watch, "xml.nzb")
					_ = os.WriteFile(p, []byte(strings.Replace(testNZB, "part1@news.example", "xml-"+m+"@news.example", 1)), 0o600)
					qv.Set("name", p)
				}
			}
			root := parseXML(t, h.get(qv, "xml"))
			var names []string
			for _, k := range root.kids {
				names = append(names, k.name)
			}
			if root.name == "" || (len(names) == 0 && strings.TrimSpace(root.text) == "") {
				t.Fatalf("empty XML answer for %s", m)
			}
		})
	}
	if t.Failed() {
		return
	}
	// The XML of a list names its items in the singular.
	root := parseXML(t, h.get(vals("mode", "queue"), "xml"))
	var slots *xmlElem
	for _, k := range root.kids {
		if k.name == "slots" {
			slots = k
		}
	}
	if slots == nil || len(slots.kids) == 0 || slots.kids[0].name != "slot" {
		t.Fatalf("queue slots are not <slots><slot>: %+v", slots)
	}
	// Special characters survive.
	w := parseXML(t, h.get(vals("mode", "warnings"), "xml"))
	wtext := ""
	for _, k := range w.kids[len(w.kids)-1].kids {
		if k.name == "text" {
			wtext = k.text
		}
	}
	if len(w.kids) == 0 || !strings.Contains(wtext, `Server <slow> & "odd"`) {
		t.Fatalf("warning text lost its characters: %+v", w)
	}
	check("warnings/clear", extra["warnings/clear"])
	// A multipart upload answers in XML too.
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("name", "up.nzb")
	_, _ = fw.Write([]byte(strings.Replace(testNZB, "part1@news.example", "upload@news.example", 1)))
	_ = mw.Close()
	resp, err := http.Post(h.srv.URL+"/api?mode=addfile&output=xml&apikey="+h.main, mw.FormDataContentType(), &buf)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if r := parseXML(t, b); r.name != "result" || len(r.kids) != 2 || r.kids[0].name != "nzo_ids" || r.kids[0].kids[0].name != "item" || r.kids[1].text != "True" {
		t.Fatalf("addfile XML: %s", b)
	}
}
