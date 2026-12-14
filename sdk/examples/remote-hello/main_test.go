package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func sign(secret, body string) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(body))
	return "sha256=" + hex.EncodeToString(m.Sum(nil))
}

// TestRemoteHello fails if the service accepts an unsigned or wrongly signed
// event, misses an audiobook, or changes a job it should leave alone.
func TestRemoteHello(t *testing.T) {
	h := &handler{secret: "s3cret"}
	post := func(body, sig string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(body))
		r.Header.Set("X-Gonzbd-Signature", sig)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	ab := `{"type":"job.added","job":{"id":"1","name":"Some.Audiobook.2024","category":""}}`
	if w := post(ab, sign("s3cret", ab)); w.Code != 200 || !strings.Contains(w.Body.String(), `"category":"audiobooks"`) {
		t.Fatalf("audiobook: %d %s", w.Code, w.Body.String())
	}
	other := `{"type":"job.added","job":{"id":"2","name":"Show.S01E01","category":""}}`
	if w := post(other, sign("s3cret", other)); w.Code != http.StatusNoContent {
		t.Fatalf("other job: %d", w.Code)
	}
	if w := post(ab, sign("wrong", ab)); w.Code != http.StatusUnauthorized {
		t.Fatalf("wrong secret: %d", w.Code)
	}
	if w := post(ab, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("unsigned: %d", w.Code)
	}
}
