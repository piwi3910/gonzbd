package debridtest

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// usenetState is the Usenet downloader of the fake TorBox (GONZBD-296).
type usenetState struct {
	mu sync.Mutex
	// nzbs are the NZBs added, in order, with the name they were sent under.
	nzbs  []UsenetAdd
	fail  *UsenetFailure
	state map[string]string
}

// UsenetAdd is one NZB the fake TorBox received.
type UsenetAdd struct {
	Name string
	NZB  []byte
	// Fields are the other form fields of the request (post_processing, as_queued, ...).
	Fields map[string]string
}

// UsenetFailure makes createusenetdownload answer an error: the HTTP status, the error code and the
// detail TorBox's documentation shows for it.
type UsenetFailure struct {
	Status int
	Code   string
	Detail string
}

var usenet sync.Map // *Fake -> *usenetState

func (f *Fake) usenetOf() *usenetState {
	v, _ := usenet.LoadOrStore(f, &usenetState{state: map[string]string{}})
	return v.(*usenetState)
}

// FailUsenet makes every later createusenetdownload answer fail; nil restores the normal answer.
func (f *Fake) FailUsenet(fail *UsenetFailure) {
	u := f.usenetOf()
	u.mu.Lock()
	u.fail = fail
	u.mu.Unlock()
}

// UsenetAdded returns the NZBs the fake received.
func (f *Fake) UsenetAdded() []UsenetAdd {
	u := f.usenetOf()
	u.mu.Lock()
	defer u.mu.Unlock()
	return append([]UsenetAdd(nil), u.nzbs...)
}

// torBoxUsenet answers the Usenet endpoints of TorBox; it reports whether p was one. The caller holds
// f.mu.
func (f *Fake) torBoxUsenet(w http.ResponseWriter, r *http.Request, p string) bool {
	if !strings.HasPrefix(p, "/usenet/") {
		return false
	}
	u := f.usenetOf()
	switch p {
	case "/usenet/createusenetdownload":
		u.mu.Lock()
		fail := u.fail
		u.mu.Unlock()
		if fail != nil {
			writeJSON(w, fail.Status, map[string]any{"success": false, "error": fail.Code, "detail": fail.Detail, "data": nil})
			return true
		}
		nzb := f.formFile(r, "file")
		add := UsenetAdd{NZB: nzb, Fields: map[string]string{}}
		if r.MultipartForm != nil {
			for k, v := range r.MultipartForm.Value {
				if len(v) > 0 {
					add.Fields[k] = v[0]
				}
			}
			add.Name = add.Fields["name"]
		}
		u.mu.Lock()
		u.nzbs = append(u.nzbs, add)
		u.mu.Unlock()
		f.next++
		tbOK(w, map[string]any{"hash": "h", "usenetdownload_id": 900 + f.next, "auth_id": "a"})
	case "/usenet/myitem":
		id := r.URL.Query().Get("id")
		it := map[string]any{"id": id, "name": "Release", "size": 100, "download_state": "queued", "progress": 0, "download_finished": false, "download_present": false}
		switch f.phase(id) {
		case 1:
			it["download_state"], it["progress"] = "downloading", 0.5
		case 3:
			it["download_state"] = "failed"
		case 2:
			var files []any
			for i, n := range f.names() {
				files = append(files, map[string]any{"id": i, "name": "Release/" + n, "short_name": n, "size": len(f.Files[n])})
			}
			it["download_state"], it["progress"], it["download_finished"], it["download_present"], it["files"] = "completed", 1, true, true, files
		}
		tbOK(w, it)
	case "/usenet/requestdl":
		names := f.names()
		i, _ := strconv.Atoi(r.URL.Query().Get("file_id"))
		if i < 0 || i >= len(names) {
			i = 0
		}
		tbOK(w, f.dl(names[i])+"?auth=cdn")
	case "/usenet/controlusenetdownload":
		var body map[string]any
		_ = json.Unmarshal(readBody(r), &body)
		if n, ok := body["usenet_id"].(float64); ok {
			f.Deleted = append(f.Deleted, strconv.FormatFloat(n, 'f', -1, 64))
		}
		tbOK(w, nil)
	default:
		return false
	}
	return true
}
