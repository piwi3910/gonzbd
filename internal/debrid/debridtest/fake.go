// Package debridtest is a fake of the four debrid services for tests: an httptest server that
// answers the calls internal/debrid makes with the request and response shapes of each service's
// documentation, serves the files of a finished item, and records what was asked. No real service or
// account is involved.
package debridtest

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/debrid"
)

// Token is the API token the fake accepts.
const Token = "debrid-test-token" //nolint:gosec // a fake service accepts it; it is no credential

// Fake is one service.
type Fake struct {
	Svc    debrid.Service
	Server *httptest.Server

	mu sync.Mutex
	// Files are the files every item of the fake serves, by name.
	Files map[string][]byte
	// Hosters maps a hoster link to the file name it unlocks to.
	Hosters map[string]string
	// QueuedPolls and DownloadingPolls say how many polls of an item answer "queued" and
	// "downloading" before it is ready (default 1 and 1).
	QueuedPolls, DownloadingPolls int
	// FailItems makes items end in the service's error state.
	FailItems bool
	// CachedHashes are the info hashes (lower-case hex) the service has cached; CacheFail makes its
	// cache check answer a server error (GONZBD-293). Real-Debrid and AllDebrid have no cache check
	// and answer "not found", as the real services do.
	CachedHashes map[string]bool
	CacheFail    bool
	// Calls lists "METHOD path" of every request, in order; Added holds what was added (a magnet
	// link, "torrent:<bytes>" or a hoster link); Deleted the ids of deleted items.
	Calls   []string
	Added   []string
	Deleted []string
	// Auth is every Authorization header received.
	Auth []string
	// Expiry is the end of the premium the account reports (2030-01-01 when zero); Free makes the
	// account report no premium at all. Set them with SetPlan.
	Expiry time.Time
	// NoExpiry makes TorBox leave premium_expires_at out of the account call, as a service that does
	// not say when the premium ends (GONZBD-328).
	NoExpiry bool
	Free     bool
	// fault answers every request with an HTTP status instead of serving it (SetFault).
	fault      int
	retryAfter int
	dlStatus   int
	polls      map[string]int
	next       int
}

// New starts a fake of svc; it stops with the test.
func New(t testing.TB, svc debrid.Service) *Fake {
	f := &Fake{Svc: svc, Files: map[string][]byte{}, Hosters: map[string]string{}, QueuedPolls: 1, DownloadingPolls: 1, polls: map[string]int{}}
	f.Server = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.Server.Close)
	return f
}

// SetCached replaces the info hashes the service has cached.
func (f *Fake) SetCached(hashes ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.CachedHashes = map[string]bool{}
	for _, h := range hashes {
		f.CachedHashes[strings.ToLower(h)] = true
	}
}

// SetCacheFail makes the cache check fail (or work again).
func (f *Fake) SetCacheFail(fail bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.CacheFail = fail
}

// BaseURL is the address to give the debrid package for this service.
func (f *Fake) BaseURL() string {
	switch f.Svc {
	case debrid.RealDebrid:
		return f.Server.URL + "/rest/1.0"
	case debrid.Premiumize:
		return f.Server.URL + "/api"
	case debrid.TorBox:
		return f.Server.URL + "/v1/api"
	}
	return f.Server.URL
}

// Calls returns a copy of the recorded calls.
func (f *Fake) CallList() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.Calls...)
}

// SetQueuedPolls changes how many polls answer queued while the service is being polled: a test
// that does it after the server started must use this, not assign the field.
func (f *Fake) SetQueuedPolls(n int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.QueuedPolls = n
}

// SetDownloadStatus makes the file downloads (the /dl/ addresses the service hands out) answer with
// an HTTP status instead of the file; 0 serves them normally again.
func (f *Fake) SetDownloadStatus(status int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.dlStatus = status
}

// SetPlan changes the premium the account reports: its end, and whether it has none.
func (f *Fake) SetPlan(expiry time.Time, free bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Expiry, f.Free = expiry, free
}

// SetNoExpiry makes TorBox leave the end of the premium out of its account call (or serve it again).
func (f *Fake) SetNoExpiry(v bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.NoExpiry = v
}

// SetFault makes every request answer with HTTP status (429, 503 ...) and a Retry-After of
// retryAfter seconds when positive; status 0 serves normally again.
func (f *Fake) SetFault(status, retryAfter int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fault, f.retryAfter = status, retryAfter
}

func (f *Fake) expiry() time.Time {
	if f.Expiry.IsZero() {
		return time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	return f.Expiry
}

// Snapshot returns copies of what was added and deleted.
func (f *Fake) Snapshot() (added, deleted []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.Added...), append([]string(nil), f.Deleted...)
}

func (f *Fake) names() []string {
	var n []string
	for k := range f.Files {
		n = append(n, k)
	}
	sortStrings(n)
	return n
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

func (f *Fake) dl(name string) string { return f.Server.URL + "/dl/" + url.PathEscape(name) }

func (f *Fake) newID(prefix string) string {
	f.next++
	return prefix + strconv.Itoa(f.next)
}

// phase says what the poll of item id answers: 0 queued, 1 downloading, 2 ready, 3 failed.
func (f *Fake) phase(id string) int {
	f.polls[id]++
	n := f.polls[id]
	switch {
	case f.FailItems && n > f.QueuedPolls:
		return 3
	case n <= f.QueuedPolls:
		return 0
	case n <= f.QueuedPolls+f.DownloadingPolls:
		return 1
	}
	return 2
}

func (f *Fake) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if strings.HasPrefix(r.URL.Path, "/dl/") { // the files: a plain, public address
		if f.dlStatus != 0 {
			http.Error(w, "unavailable", f.dlStatus)
			return
		}
		name, _ := url.PathUnescape(strings.TrimPrefix(r.URL.Path, "/dl/"))
		data, ok := f.Files[name]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
		http.ServeContent(w, r, name, timeZero, strings.NewReader(string(data)))
		return
	}
	f.Calls = append(f.Calls, r.Method+" "+r.URL.Path)
	if f.fault != 0 {
		if f.retryAfter > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(f.retryAfter))
		}
		writeJSON(w, f.fault, map[string]any{"error": "unavailable"})
		return
	}
	f.Auth = append(f.Auth, r.Header.Get("Authorization"))
	_ = r.ParseForm()
	if r.URL.Query().Get("token") == Token {
		// TorBox requestdl carries the key in the query.
	} else if r.Header.Get("Authorization") != "Bearer "+Token {
		f.denied(w)
		return
	}
	switch f.Svc {
	case debrid.RealDebrid:
		f.realDebrid(w, r)
	case debrid.AllDebrid:
		f.allDebrid(w, r)
	case debrid.Premiumize:
		f.premiumize(w, r)
	case debrid.TorBox:
		f.torBox(w, r)
	}
}

func (f *Fake) denied(w http.ResponseWriter) {
	switch f.Svc {
	case debrid.RealDebrid:
		writeJSON(w, 401, map[string]any{"error": "bad_token", "error_code": 8})
	case debrid.AllDebrid:
		writeJSON(w, 200, map[string]any{"status": "error", "error": map[string]string{"code": "AUTH_BAD_APIKEY", "message": "The auth apikey is invalid"}})
	case debrid.Premiumize:
		writeJSON(w, 200, map[string]any{"status": "error", "message": "Human-readable description.", "code": "authentication_failed"})
	default:
		writeJSON(w, 401, map[string]any{"success": false, "error": "BAD_TOKEN", "detail": "Invalid token", "data": nil})
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

var timeZero time.Time

func readBody(r *http.Request) []byte {
	b, _ := io.ReadAll(r.Body)
	return b
}

func (f *Fake) formFile(r *http.Request, field string) []byte {
	r.Body = http.MaxBytesReader(nil, r.Body, 8<<20)
	if err := r.ParseMultipartForm(8 << 20); err != nil { //nolint:gosec // the body is capped by MaxBytesReader above
		return nil
	}
	hs := r.MultipartForm.File[field]
	if len(hs) == 0 {
		return nil
	}
	fo, err := hs[0].Open()
	if err != nil {
		return nil
	}
	defer func() { _ = fo.Close() }()
	b, _ := io.ReadAll(fo)
	return b
}

func (f *Fake) addedTorrent(b []byte) { f.Added = append(f.Added, "torrent:"+strconv.Itoa(len(b))) }

// ---- Real-Debrid -------------------------------------------------------------------------

func (f *Fake) realDebrid(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(r.URL.Path, "/rest/1.0")
	switch {
	case p == "/user":
		typ := "premium"
		if f.Free {
			typ = "free"
		}
		writeJSON(w, 200, map[string]any{"id": 1, "username": "alice", "type": typ, "premium": 86400, "expiration": f.expiry().UTC().Format("2006-01-02T15:04:05.000Z")})
	case p == "/torrents/addMagnet":
		f.Added = append(f.Added, r.PostFormValue("magnet"))
		writeJSON(w, 201, map[string]any{"id": f.newID("RD"), "uri": "https://api.real-debrid.com/rest/1.0/torrents/info/x"})
	case p == "/torrents/addTorrent":
		f.addedTorrent(readBody(r))
		writeJSON(w, 201, map[string]any{"id": f.newID("RD"), "uri": "x"})
	case strings.HasPrefix(p, "/torrents/selectFiles/"):
		w.WriteHeader(204)
	case strings.HasPrefix(p, "/torrents/info/"):
		id := strings.TrimPrefix(p, "/torrents/info/")
		t := map[string]any{"id": id, "filename": "Release", "bytes": 0, "progress": 0, "status": "magnet_conversion"}
		switch f.phase(id) {
		case 0:
			if f.polls[id] == 1 {
				t["status"] = "waiting_files_selection"
			}
		case 1:
			t["status"], t["progress"] = "downloading", 50
		case 3:
			t["status"] = "dead"
		case 2:
			var files, links []any
			for _, n := range f.names() {
				files = append(files, map[string]any{"id": len(files) + 1, "path": "/Release/" + n, "bytes": len(f.Files[n]), "selected": 1})
				links = append(links, "https://hoster.invalid/d/"+url.PathEscape(n))
			}
			t["status"], t["progress"], t["files"], t["links"] = "downloaded", 100, files, links
		}
		writeJSON(w, 200, t)
	case p == "/unrestrict/link":
		link := r.PostFormValue("link")
		name, ok := f.Hosters[link]
		if !ok {
			name = strings.TrimPrefix(link, "https://hoster.invalid/d/")
			name, _ = url.PathUnescape(name)
		}
		data, found := f.Files[name]
		if !found {
			writeJSON(w, 503, map[string]any{"error": "hoster_not_supported", "error_code": 16})
			return
		}
		writeJSON(w, 200, map[string]any{"id": "U1", "filename": name, "filesize": len(data), "link": link, "download": f.dl(name)})
	case strings.HasPrefix(p, "/torrents/delete/"):
		f.Deleted = append(f.Deleted, strings.TrimPrefix(p, "/torrents/delete/"))
		w.WriteHeader(204)
	default:
		writeJSON(w, 404, map[string]any{"error": "unknown_ressource", "error_code": 3})
	}
}

// ---- AllDebrid ---------------------------------------------------------------------------

func adOK(w http.ResponseWriter, data any) {
	writeJSON(w, 200, map[string]any{"status": "success", "data": data})
}

func (f *Fake) allDebrid(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/v4/user":
		adOK(w, map[string]any{"user": map[string]any{"username": "alice", "isPremium": !f.Free, "premiumUntil": f.expiry().Unix()}})
	case "/v4/magnet/upload":
		m := r.PostForm["magnets[]"]
		f.Added = append(f.Added, m...)
		adOK(w, map[string]any{"magnets": []any{map[string]any{"magnet": m[0], "hash": "h", "name": "Release", "id": 4242 + f.next, "ready": false}}})
		f.next++
	case "/v4/magnet/upload/file":
		b := f.formFile(r, "files[]")
		f.addedTorrent(b)
		adOK(w, map[string]any{"files": []any{map[string]any{"file": "x.torrent", "id": 4242 + f.next}}})
		f.next++
	case "/v4.1/magnet/status":
		id := r.PostFormValue("id")
		m := map[string]any{"id": id, "filename": "Release", "size": 100, "downloaded": 0, "statusCode": 0, "status": "In Queue"}
		switch f.phase(id) {
		case 1:
			m["statusCode"], m["downloaded"], m["status"] = 1, 40, "Downloading"
		case 2:
			m["statusCode"], m["downloaded"], m["status"] = 4, 100, "Ready"
		case 3:
			m["statusCode"], m["status"] = 15, "No peer after 30 minutes"
		}
		adOK(w, map[string]any{"magnets": m})
	case "/v4/magnet/files":
		var nodes []any
		for _, n := range f.names() {
			nodes = append(nodes, map[string]any{"n": n, "s": len(f.Files[n]), "l": "https://hoster.invalid/d/" + url.PathEscape(n)})
		}
		adOK(w, map[string]any{"magnets": []any{map[string]any{"id": "1", "files": []any{map[string]any{"n": "Release", "e": nodes}}}}})
	case "/v4/magnet/delete":
		f.Deleted = append(f.Deleted, r.PostFormValue("id"))
		adOK(w, map[string]any{"message": "Magnet was successfully deleted"})
	case "/v4/link/unlock":
		link := r.PostFormValue("link")
		name, ok := f.Hosters[link]
		if !ok {
			name, _ = url.PathUnescape(strings.TrimPrefix(link, "https://hoster.invalid/d/"))
		}
		data, found := f.Files[name]
		if !found {
			writeJSON(w, 200, map[string]any{"status": "error", "error": map[string]string{"code": "LINK_HOST_NOT_SUPPORTED", "message": "This host or link is not supported"}})
			return
		}
		adOK(w, map[string]any{"link": f.dl(name), "filename": name, "filesize": len(data), "host": "x", "id": "u"})
	default:
		writeJSON(w, 404, map[string]any{"status": "error", "error": map[string]string{"code": "ENDPOINT_NOT_FOUND", "message": "x"}})
	}
}

// ---- Premiumize --------------------------------------------------------------------------

func (f *Fake) premiumize(w http.ResponseWriter, r *http.Request) {
	switch strings.TrimPrefix(r.URL.Path, "/api") {
	case "/account/info":
		writeJSON(w, 200, map[string]any{"status": "success", "customer_id": "314159", "premium_until": f.expiry().Unix(), "limit_used": 0.1})
	case "/transfer/create":
		if b := f.formFile(r, "src"); b != nil {
			f.addedTorrent(b)
		} else {
			f.Added = append(f.Added, r.PostFormValue("src"))
		}
		writeJSON(w, 200, map[string]any{"status": "success", "id": f.newID("PM"), "name": "Release", "type": "torrent"})
	case "/transfer/list":
		var ts []any
		for id := range f.polls {
			ts = append(ts, f.pmTransfer(id))
		}
		for i := 1; i <= f.next; i++ {
			id := "PM" + strconv.Itoa(i)
			if _, seen := f.polls[id]; !seen {
				ts = append(ts, f.pmTransferNoPoll(id))
			}
		}
		writeJSON(w, 200, map[string]any{"status": "success", "transfers": ts})
	case "/cache/check":
		if f.CacheFail {
			writeJSON(w, 500, map[string]any{"status": "error", "message": "cache unavailable"})
			return
		}
		var res []bool
		var names []any
		for _, item := range r.PostForm["items[]"] {
			h := strings.ToLower(strings.TrimPrefix(item, "magnet:?xt=urn:btih:"))
			res = append(res, f.CachedHashes[h])
			names = append(names, nil)
		}
		writeJSON(w, 200, map[string]any{"status": "success", "response": res, "filename": names, "filesize": names})
	case "/folder/list":
		var c []any
		for _, n := range f.names() {
			c = append(c, map[string]any{"id": "F" + n, "name": n, "type": "file", "size": len(f.Files[n]), "link": f.dl(n)})
		}
		writeJSON(w, 200, map[string]any{"status": "success", "content": c, "name": "Release"})
	case "/transfer/delete":
		f.Deleted = append(f.Deleted, r.PostFormValue("id"))
		writeJSON(w, 200, map[string]any{"status": "success"})
	case "/folder/delete":
		f.Calls = append(f.Calls, "folder/delete "+r.PostFormValue("id"))
		writeJSON(w, 200, map[string]any{"status": "success"})
	case "/transfer/directdl":
		link := r.PostFormValue("src")
		name, ok := f.Hosters[link]
		data, found := f.Files[name]
		if !ok || !found {
			writeJSON(w, 200, map[string]any{"status": "error", "message": "Link is not supported"})
			return
		}
		f.Added = append(f.Added, link)
		writeJSON(w, 200, map[string]any{"status": "success", "location": "x", "content": []any{map[string]any{"path": "dir/" + name, "size": len(data), "link": f.dl(name)}}})
	default:
		writeJSON(w, 200, map[string]any{"status": "error", "message": "unknown endpoint"})
	}
}

func (f *Fake) pmTransfer(id string) map[string]any {
	t := map[string]any{"id": id, "name": "Release", "status": "queued", "progress": 0}
	// The poll count is advanced only by /transfer/list; one list call is one poll of every transfer.
	switch f.phaseNoAdvance(id) {
	case 1:
		t["status"], t["progress"] = "running", 0.5
	case 2:
		t["status"], t["progress"], t["folder_id"] = "finished", 1, "FOLDER"+id
	case 3:
		t["status"], t["message"] = "error", "Transfer failed: no seeders"
	}
	return t
}

func (f *Fake) pmTransferNoPoll(id string) map[string]any { return f.pmTransfer(id) }

func (f *Fake) phaseNoAdvance(id string) int {
	f.polls[id]++ // a transfer list is one poll
	n := f.polls[id]
	switch {
	case f.FailItems && n > f.QueuedPolls:
		return 3
	case n <= f.QueuedPolls:
		return 0
	case n <= f.QueuedPolls+f.DownloadingPolls:
		return 1
	}
	return 2
}

// ---- TorBox ------------------------------------------------------------------------------

func tbOK(w http.ResponseWriter, data any) {
	writeJSON(w, 200, map[string]any{"success": true, "error": nil, "detail": "ok", "data": data})
}

func (f *Fake) torBox(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(r.URL.Path, "/v1/api")
	if f.torBoxUsenet(w, r, p) {
		return
	}
	switch p {
	case "/user/me":
		plan := 2
		if f.Free {
			plan = 0
		}
		user := map[string]any{"id": 1, "email": "alice@example.org", "plan": plan}
		if !f.NoExpiry {
			user["premium_expires_at"] = f.expiry().UTC().Format(time.RFC3339)
		}
		tbOK(w, user)
	case "/torrents/createtorrent":
		if b := f.formFile(r, "file"); b != nil {
			f.addedTorrent(b)
		} else {
			f.Added = append(f.Added, r.FormValue("magnet"))
		}
		f.next++
		tbOK(w, map[string]any{"hash": "h", "torrent_id": 700 + f.next, "auth_id": "a"})
	case "/torrents/checkcached":
		if f.CacheFail {
			writeJSON(w, 500, map[string]any{"success": false, "error": "UNKNOWN_ERROR", "detail": "cache unavailable"})
			return
		}
		var body struct {
			Hashes []string `json:"hashes"`
		}
		_ = json.Unmarshal(readBody(r), &body)
		var have []any
		for _, h := range body.Hashes {
			if f.CachedHashes[strings.ToLower(h)] {
				have = append(have, map[string]any{"name": "Release", "size": 100, "hash": h})
			}
		}
		if have == nil {
			tbOK(w, nil)
			return
		}
		tbOK(w, have)
	case "/webdl/createwebdownload":
		f.Added = append(f.Added, r.PostFormValue("link"))
		f.next++
		tbOK(w, map[string]any{"hash": "h", "webdownload_id": 800 + f.next, "auth_id": "a"})
	case "/torrents/myitem", "/webdl/myitem":
		id := r.URL.Query().Get("id")
		it := map[string]any{"id": id, "name": "Release", "size": 100, "download_state": "metaDL", "progress": 0, "download_finished": false, "download_present": false}
		switch f.phase(id) {
		case 1:
			it["download_state"], it["progress"] = "downloading", 0.5
		case 3:
			it["download_state"] = "error"
		case 2:
			var files []any
			for i, n := range f.names() {
				files = append(files, map[string]any{"id": i, "name": "Release/" + n, "short_name": n, "size": len(f.Files[n])})
			}
			it["download_state"], it["progress"], it["download_finished"], it["download_present"], it["files"] = "cached", 1, true, true, files
		}
		tbOK(w, it)
	case "/torrents/requestdl", "/webdl/requestdl":
		names := f.names()
		i, _ := strconv.Atoi(r.URL.Query().Get("file_id"))
		if i < 0 || i >= len(names) {
			i = 0
		}
		tbOK(w, f.dl(names[i])+"?auth=cdn")
	case "/torrents/controltorrent", "/webdl/controlwebdownload":
		var body map[string]any
		_ = json.Unmarshal(readBody(r), &body)
		f.Deleted = append(f.Deleted, fmt.Sprint(body["torrent_id"], body["webdl_id"]))
		tbOK(w, nil)
	default:
		writeJSON(w, 404, map[string]any{"success": false, "error": "ENDPOINT_NOT_FOUND", "detail": "x"})
	}
}

// Routes turns the three plain choices of a category (what to do with an uncached torrent, what to do
// with one the check cannot place: "debrid", "torrent" or "refuse"; "" follows the default) into the
// ordered route lists the categories hold (GONZBD-293).
func Routes(uncached, unknown string) (routes, unknownRoutes []string) {
	switch uncached {
	case "debrid":
		routes = []string{"debrid_cached", "debrid_uncached"}
	case "torrent":
		routes = []string{"debrid_cached", "torrent"}
	case "refuse":
		routes = []string{"debrid_cached", "refuse"}
	}
	switch unknown {
	case "debrid":
		unknownRoutes = []string{"debrid_uncached"}
	case "torrent":
		unknownRoutes = []string{"torrent"}
	case "refuse":
		unknownRoutes = []string{"refuse"}
	}
	return routes, unknownRoutes
}
