package sabimport

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/clientimport"
)

// TestSabImportRoutesUnchanged records what /api/v1/import/sabnzbd/* answers
// (status and body, for success and for every failure) and requires the shared
// flow to answer the same, both on those routes and on the generic
// /api/v1/import/{client}/... ones. Fails if moving SABnzbd onto the shared
// flow changed an answer.
func TestSabImportRoutesUnchanged(t *testing.T) {
	multi := func(field string, data []byte) (string, string) {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		fw, _ := mw.CreateFormFile(field, "sabnzbd.ini")
		_, _ = fw.Write(data)
		_ = mw.Close()
		return mw.FormDataContentType(), buf.String()
	}
	type result struct {
		code int
		body string
	}
	call := func(mux http.Handler, method, path, ct, body string) result {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if ct != "" {
			req.Header.Set("Content-Type", ct)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if got := rec.Header().Get("Content-Type"); got != "application/json" {
			t.Errorf("%s %s: content type %q", method, path, got)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("%s %s: cache control %q", method, path, got)
		}
		return result{rec.Code, rec.Body.String()}
	}
	callMulti := func(mux http.Handler, path, field string, data []byte) result {
		ct, body := multi(field, data)
		return call(mux, "POST", path, ct, body)
	}
	idRe := regexp.MustCompile(`"(token|expires_at|import_id|id|applied_at|rolled_back_at|backup)":"[^"]*"`)
	norm := func(s string) string { return idRe.ReplaceAllString(s, `"$1":"X"`) }

	// What the routes answered before the shared flow, written down.
	steps := func(mux http.Handler, base string) []result {
		var out []result
		ct, body := multi("file", fixture(t))
		pv := call(mux, "POST", base+"/preview", ct, body)
		out = append(out, pv)
		var parsed struct {
			Token string `json:"token"`
		}
		_ = json.Unmarshal([]byte(pv.body), &parsed)
		out = append(out,
			call(mux, "GET", base, "", ""),
			call(mux, "POST", base+"/preview", "text/plain", "x"),
			callMulti(mux, base+"/preview", "other", []byte("x")),
			callMulti(mux, base+"/preview", "file", []byte("this is not an ini file at all\n")),
			call(mux, "POST", base+"/apply", "application/json", `{`),
			call(mux, "POST", base+"/apply", "application/json", `{"token":"nope"}`),
			call(mux, "POST", base+"/apply", "application/json", `{"token":"`+parsed.Token+`","servers":["no-such-server"]}`),
			call(mux, "POST", base+"/cancel", "application/json", `{"token":"nope"}`),
			call(mux, "POST", base+"/rollback", "application/json", `{}`),
			call(mux, "POST", base+"/apply", "application/json", `{"token":"`+parsed.Token+`"}`),
			call(mux, "GET", base, "", ""),
			call(mux, "POST", base+"/rollback", "application/json", `{"id":"older"}`),
			call(mux, "POST", base+"/rollback", "application/json", `{}`),
			call(mux, "POST", base+"/rollback", "application/json", `{}`),
			call(mux, "GET", base, "", ""),
		)
		return out
	}

	var want []result
	for i, c := range []struct {
		name string
		mux  http.Handler
		base string
	}{{"explicit", nil, "/api/v1/import/sabnzbd"}, {"generic", nil, "/api/v1/import/sabnzbd"}} {
		// Each pass starts from an empty configuration.
		st2, dir2 := openStore(t)
		im2 := newImporter(t, st2, dir2, nil)
		m := http.NewServeMux()
		if i == 0 {
			im2.Routes(m)
		} else {
			h := clientimport.NewHub(nil)
			h.Register(Client, im2.Engine())
			h.Routes(m)
		}
		got := steps(m, c.base)
		for n := range got {
			got[n].body = strings.ReplaceAll(got[n].body, dir2, "DIR")
		}
		if i == 0 {
			want = got
			// The answers themselves, as the old routes gave them.
			expect := map[int]struct {
				code int
				sub  string
			}{
				1:  {200, `{"last":null,"rollback_available":false}`},
				2:  {400, `{"error":"send the file as multipart/form-data in the field \"file\""}`},
				3:  {400, `{"error":"the upload has no \"file\" field"}`},
				4:  {422, `{"error":"sabimport: this does not look like a sabnzbd.ini (no [misc] or [servers] section)"}`},
				5:  {400, `{"error":"the request body is not valid JSON"}`},
				6:  {404, `{"error":"sabimport: the preview token is unknown or has expired; upload the file again"}`},
				7:  {400, `no-such-server`},
				8:  {404, `{"error":"sabimport: the preview token is unknown or has expired; upload the file again"}`},
				9:  {404, `{"error":"sabimport: there is no import to roll back"}`},
				10: {200, `"import_id"`},
				12: {409, `{"error":"sabimport: only the most recent import can be rolled back"}`},
				13: {200, `"rolled_back_at"`},
				14: {409, `{"error":"sabimport: this import was already rolled back"}`},
			}
			for n, e := range expect {
				if got[n].code != e.code || !strings.Contains(got[n].body, e.sub) {
					t.Errorf("step %d answered %d %s; want %d containing %s", n, got[n].code, got[n].body, e.code, e.sub)
				}
			}
			if got[0].code != 200 || !strings.Contains(got[0].body, `"token"`) {
				t.Errorf("preview: %d %s", got[0].code, got[0].body)
			}
			if !strings.Contains(got[11].body, `"rollback_available":true`) {
				t.Errorf("last after apply: %s", got[11].body)
			}
			if !strings.Contains(got[15].body, `"rollback_available":false`) {
				t.Errorf("last after rollback: %s", got[15].body)
			}
			continue
		}
		for n := range got {
			if got[n].code != want[n].code || norm(got[n].body) != norm(want[n].body) {
				t.Errorf("%s routes, step %d: %d %s\nexplicit routes: %d %s", c.name, n, got[n].code, norm(got[n].body), want[n].code, norm(want[n].body))
			}
		}
	}
}
