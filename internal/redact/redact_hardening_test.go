package redact

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"
)

// TestRedact fails if a credential survives in a URL, free text or a log
// attribute, or if ordinary values are altered.
func TestRedact(t *testing.T) {
	const secret = "fake-secret-for-tests-01"
	for _, in := range []string{
		"https://user:" + secret + "@host.example/get?apikey=" + secret + "&id=5",
		"https://host.example/x?token=" + secret,
	} {
		if got := URL(in); strings.Contains(got, secret) {
			t.Errorf("URL(%q) = %q leaks", in, got)
		}
	}
	if got := URL("https://host.example/x?id=5&t=tv"); got != "https://host.example/x?id=5&t=tv" {
		t.Errorf("benign URL altered: %q", got)
	}
	if got := String("fetch https://h.example/a?r=" + secret + " failed"); strings.Contains(got, secret) {
		t.Errorf("String leaks: %q", got)
	}
	// A credential inside another parameter's value (SABnzbd addurl).
	nested := "apikey=k&mode=addurl&name=" + "http%3A%2F%2Fh%2Fx%3Fapikey%3D" + secret + "%26token%3D" + secret
	if got := Query(nested); strings.Contains(got, secret) || !strings.Contains(got, "mode=addurl") {
		t.Errorf("Query leaks or mangles: %q", got)
	}
	var buf bytes.Buffer
	l := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{ReplaceAttr: ReplaceAttr}))
	l.Info("x", "password", secret, "url", "http://h/?apikey="+secret, "err", errors.New("GET http://h/?token="+secret))
	if strings.Contains(buf.String(), secret) {
		t.Errorf("log leaks: %s", buf.String())
	}
}
