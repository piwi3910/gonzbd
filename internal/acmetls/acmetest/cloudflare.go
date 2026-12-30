package acmetest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// CloudflareToken is the only API token the fake Cloudflare accepts. It is obviously fake.
const CloudflareToken = "FAKE-CLOUDFLARE-TOKEN-0123456789abcdef" //nolint:gosec // obviously fake

// Cloudflare is the part of the Cloudflare API the DNS-01 provider uses (find a zone, add and delete a
// TXT record), over an in-memory record set.
type Cloudflare struct {
	*httptest.Server
	zone string
	// Fail, when set, may answer a request itself: a non-zero status ends it with that status and body.
	Fail func(r *http.Request) (status int, body string)

	mu      sync.Mutex
	records map[string]struct{ name, value string }
	next    int
	adds    int
	removes int
}

// NewCloudflare starts the fake for one zone; it is closed with the test.
func NewCloudflare(t *testing.T, zone string) *Cloudflare {
	t.Helper()
	f := &Cloudflare{zone: zone, records: map[string]struct{ name, value string }{}}
	f.Server = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.Close)
	return f
}

func (f *Cloudflare) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fail := f.Fail
	reply := func(status int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
	}
	errBody := func(code int, msg string) map[string]any {
		return map[string]any{"success": false, "errors": []map[string]any{{"code": code, "message": msg}}}
	}
	if r.Header.Get("Authorization") != "Bearer "+CloudflareToken {
		reply(403, errBody(9109, "Invalid access token"))
		return
	}
	if fail != nil {
		if status, body := fail(r); status != 0 {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
			return
		}
	}
	path := r.URL.Path
	switch {
	case r.Method == http.MethodGet && path == "/zones":
		var res []map[string]string
		if r.URL.Query().Get("name") == f.zone {
			res = append(res, map[string]string{"id": "zone1", "name": f.zone})
		}
		reply(200, map[string]any{"success": true, "result": res})
	case r.Method == http.MethodPost && path == "/zones/zone1/dns_records":
		var in struct{ Type, Name, Content string }
		_ = json.NewDecoder(r.Body).Decode(&in)
		if in.Type != "TXT" {
			reply(400, errBody(1, "only TXT here"))
			return
		}
		f.next++
		f.adds++
		id := fmt.Sprintf("rec%d", f.next)
		f.records[id] = struct{ name, value string }{in.Name, in.Content}
		reply(200, map[string]any{"success": true, "result": map[string]string{"id": id}})
	case r.Method == http.MethodDelete && strings.HasPrefix(path, "/zones/zone1/dns_records/"):
		id := strings.TrimPrefix(path, "/zones/zone1/dns_records/")
		if _, ok := f.records[id]; !ok {
			reply(404, errBody(81044, "Record does not exist"))
			return
		}
		delete(f.records, id)
		f.removes++
		reply(200, map[string]any{"success": true, "result": map[string]string{"id": id}})
	default:
		reply(404, errBody(7003, "no route"))
	}
}

// TXT returns the values of the TXT records at name, which is also what DNS lookup of the fake
// authority needs: pass it to Server.SetDNS.
func (f *Cloudflare) TXT(name string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, r := range f.records {
		if r.name == name {
			out = append(out, r.value)
		}
	}
	return out
}

// Count is the number of TXT records now in the zone.
func (f *Cloudflare) Count() int { f.mu.Lock(); defer f.mu.Unlock(); return len(f.records) }

// Adds is the number of records ever added.
func (f *Cloudflare) Adds() int { f.mu.Lock(); defer f.mu.Unlock(); return f.adds }

// Removes is the number of records ever removed.
func (f *Cloudflare) Removes() int { f.mu.Lock(); defer f.mu.Unlock(); return f.removes }
