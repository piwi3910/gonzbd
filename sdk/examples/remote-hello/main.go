// Command remote-hello is an example remote gonzbd plugin: a small HTTP service.
//
// gonzbd POSTs each event to this service as JSON, signed like a custom webhook,
// and for the hooks that can change a job it waits (at most the plugin's time
// limit) for the reply. This service files jobs whose name says "audiobook" under
// the category "audiobooks" before they start, and, when a job completes, reads the
// job back from gonzbd's native API with the plugin's own key.
//
//	GONZBD_PLUGIN_SECRET   the signing secret shown when the plugin was enabled
//	GONZBD_API             gonzbd's address, for example http://gonzbd:8080 (optional)
//	GONZBD_PLUGIN_KEY      the plugin's API key, shown when the plugin was enabled (optional)
//	LISTEN                 the address to listen on (default :8099)
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

func main() {
	secret := os.Getenv("GONZBD_PLUGIN_SECRET")
	if secret == "" {
		log.Fatal("GONZBD_PLUGIN_SECRET is not set")
	}
	addr := os.Getenv("LISTEN")
	if addr == "" {
		addr = ":8099"
	}
	h := &handler{secret: secret, api: os.Getenv("GONZBD_API"), key: os.Getenv("GONZBD_PLUGIN_KEY")}
	log.Fatal(http.ListenAndServe(addr, h)) //nolint:gosec // an example service
}

type event struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Job  *struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Category string `json:"category"`
	} `json:"job"`
}

type handler struct {
	secret, api, key string
}

// verify checks the X-Gonzbd-Signature header: "sha256=" and the hex HMAC-SHA256
// of the raw body with the signing secret.
func verify(secret string, body []byte, header string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	want := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(want), []byte(header))
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil || !verify(h.secret, body, r.Header.Get("X-Gonzbd-Signature")) {
		http.Error(w, "bad signature", http.StatusUnauthorized)
		return
	}
	var ev event
	if err := json.Unmarshal(body, &ev); err != nil {
		http.Error(w, "bad event", http.StatusBadRequest)
		return
	}
	switch {
	case ev.Type == "job.added" && ev.Job != nil && strings.Contains(strings.ToLower(ev.Job.Name), "audiobook") && ev.Job.Category != "audiobooks":
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"change":{"category":"audiobooks"}}`))
	case ev.Type == "job.completed" && ev.Job != nil && h.api != "" && h.key != "":
		h.readJob(ev.Job.ID)
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusNoContent) // no change
	}
}

// readJob calls gonzbd's native API with the plugin's key. The key is scoped to
// the plugin's capabilities: with "job.read" it reads, with "job.write" it also
// manages jobs, and nothing else of the API is reachable.
func (h *handler) readJob(id string) {
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(h.api, "/")+"/api/v1/jobs/"+id, nil)
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "Bearer "+h.key)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Println("reading the job:", err)
		return
	}
	defer func() { _ = resp.Body.Close() }()
	log.Printf("job %s: gonzbd answered %d", id, resp.StatusCode)
}
