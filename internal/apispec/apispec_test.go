package apispec

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	openapi "github.com/piwi3910/gonzbd/api"
)

func serve(t *testing.T, spec []byte, base, method, target string) http.Header {
	t.Helper()
	mw, err := Middleware(spec, base)
	if err != nil {
		t.Fatal(err)
	}
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec.Result().Header
}

func TestDeprecationHeader(t *testing.T) {
	// Fails if an operation marked deprecated in api/openapi.yaml answers without a Deprecation
	// header in the RFC 9745 Date form, loses its successor Link, or an operation that is not
	// deprecated gets the header.
	since := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC).Unix()
	want := "@" + strconv.FormatInt(since, 10)
	for _, base := range []string{"", "/gonzbd"} {
		for _, c := range []struct{ method, path string }{
			{"GET", "/api/v1/webhooks"},
			{"POST", "/api/v1/webhooks"},
			{"GET", "/api/v1/webhooks/abc"},
			{"DELETE", "/api/v1/webhooks/abc"},
			{"GET", "/api/v1/webhooks/secrets"},
			{"POST", "/api/v1/webhooks/abc/test"},
		} {
			h := serve(t, openapi.Spec, base, c.method, base+c.path)
			if got := h.Get("Deprecation"); got != want {
				t.Errorf("%s %s%s: Deprecation %q, want %q", c.method, base, c.path, got, want)
			}
			if got := h.Get("Link"); got != "<"+base+`/api/v1/integrations>; rel="successor-version"` {
				t.Errorf("%s %s%s: Link %q", c.method, base, c.path, got)
			}
		}
	}
	for _, c := range []struct{ method, path string }{
		{"GET", "/api/v1/integrations"},
		{"GET", "/api/v1/queue"},
		{"GET", "/api/v1/webhooks/abc/deliveries/extra"}, // no such operation
		{"PATCH", "/api/v1/webhooks"},                    // a method the document does not deprecate here
		{"GET", "/webhooks"},                             // outside /api
		{"GET", "/"},
	} {
		if got := serve(t, openapi.Spec, "", c.method, c.path).Get("Deprecation"); got != "" {
			t.Errorf("%s %s: Deprecation %q on an operation that is not deprecated", c.method, c.path, got)
		}
	}
}

func TestDeprecatedNeedsSince(t *testing.T) {
	// Fails if the document can mark an operation deprecated without saying since when, which
	// the policy (one minor release of notice) is measured from.
	_, err := Middleware([]byte("paths:\n  /api/v1/old:\n    get:\n      deprecated: true\n"), "")
	if err == nil {
		t.Fatal("a deprecated operation without x-deprecated-since was accepted")
	}
	deps, err := Deprecations(openapi.Spec)
	if err != nil || len(deps) < 12 {
		t.Fatalf("the document's deprecations: %d, %v", len(deps), err)
	}
}

func TestPreferLiteralSegments(t *testing.T) {
	// Fails if a template with a parameter wins over a fixed path of the same shape, as the mux
	// would route it the other way: /webhooks/secrets is not a webhook id.
	spec := []byte(`paths:
  /api/v1/things/{id}:
    get:
      deprecated: true
      x-deprecated-since: "2026-01-02"
  /api/v1/things/fixed:
    get:
      deprecated: true
      x-deprecated-since: "2026-03-04"
`)
	want := "@" + strconv.FormatInt(time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC).Unix(), 10)
	if got := serve(t, spec, "", "GET", "/api/v1/things/fixed").Get("Deprecation"); got != want {
		t.Fatalf("Deprecation %q, want %q", got, want)
	}
}
