package redact

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
)

func TestURLAndString(t *testing.T) {
	// Fails if a credential survives in a URL or in text that quotes one, or
	// if redaction eats ordinary parameters.
	cases := map[string]string{ //nolint:gosec // fake credentials, the point of the test
		"https://u:fakepw@news.example/x?apikey=FAKEKEY&keep=1&r=FAKER": "https://REDACTED@news.example/x?apikey=REDACTED&keep=1&r=REDACTED",
		"http://h/api?mode=queue&nzbkey=FAKE":                           "http://h/api?mode=queue&nzbkey=REDACTED",
		"plain text without secrets":                                    "plain text without secrets",
	}
	for in, want := range cases {
		if got := URL(in); got != want {
			t.Errorf("URL(%q) = %q, want %q", in, got, want)
		}
	}
	text := map[string]string{ //nolint:gosec // fake credentials, the point of the test
		`fetch https://u:fakepw@h/p?token=FAKETOK failed`: `fetch https://REDACTED@h/p?token=REDACTED failed`,
		`login failed password=fakepw for user bob`:       `login failed password=REDACTED for user bob`,
		`Authorization: Bearer abcdef0123456789`:          `Authorization: REDACTED`,
		`header bearer abcdef0123456789 sent`:             `header bearer REDACTED sent`,
		`api_key: "fake key" next`:                        `api_key: REDACTED next`,
	}
	for in, want := range text {
		if got := String(in); got != want {
			t.Errorf("String(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSensitiveKey(t *testing.T) {
	for _, k := range []string{"password", "Api-Key", "ma_password", "x-session-token", "authorization", "Cookie", "nzb_key", "pass", "key"} {
		if !SensitiveKey(k) {
			t.Errorf("%q should be sensitive", k)
		}
	}
	for _, k := range []string{"path", "server", "bytes", "job", "monkey_count", ""} {
		if SensitiveKey(k) {
			t.Errorf("%q should not be sensitive", k)
		}
	}
}

func TestHandlerMasksJSONAndText(t *testing.T) {
	// Fails if the JSON (or text) handler writes a secret attribute, a URL
	// secret inside a string, an error message secret, a secret in a group
	// or in the message itself.
	for _, format := range []string{FormatJSON, FormatText} {
		var buf bytes.Buffer
		l := slog.New(NewHandler(&buf, format, slog.LevelInfo)).With("api_key", "FAKEWITH")
		l.Info("fetching https://u:fakepw@h/x?apikey=FAKEMSG",
			"password", "fakepw1",
			"url", "https://h/x?token=FAKETOK&ok=1",
			"err", errors.New("dial failed: secret=FAKEERR"),
			slog.Group("g", slog.String("Authorization", "Bearer FAKEBEARER1"), slog.String("name", "visible")),
			"count", 3,
		)
		out := buf.String()
		for _, leak := range []string{"fakepw", "FAKEWITH", "FAKEMSG", "FAKETOK", "FAKEERR", "FAKEBEARER1", "fakepw1"} {
			if strings.Contains(out, leak) {
				t.Errorf("%s output leaks %q: %s", format, leak, out)
			}
		}
		for _, keep := range []string{"visible", "ok=1", "count"} {
			if !strings.Contains(out, keep) {
				t.Errorf("%s output lost %q: %s", format, keep, out)
			}
		}
		if format == FormatJSON {
			var m map[string]any
			if err := json.Unmarshal(buf.Bytes(), &m); err != nil {
				t.Fatalf("not JSON: %v: %s", err, out)
			}
			if m["password"] != Mask {
				t.Errorf("password = %v", m["password"])
			}
		}
	}
}

func TestQueryMasksKioskSignInToken(t *testing.T) {
	// The kiosk sign-in link is /login?token=...; its request log line must not keep the token.
	got := Query("token=3.AbCdEf&x=1")
	if strings.Contains(got, "AbCdEf") || !strings.Contains(got, "x=1") {
		t.Fatalf("Query = %q", got)
	}
}

// TestStringMasksPEMPrivateKey fails if a PEM private key (an ACME account key or a certificate key,
// GONZBD-350) survives String, whole or cut off.
func TestStringMasksPEMPrivateKey(t *testing.T) {
	// The label is joined so a secret scanner does not take this fake key for a real one.
	pemKey := "-----BEGIN EC " + "PRIVATE KEY-----\nMHcCAQEEIAbc123secretsecretsecret\nAAAA==\n-----END EC " + "PRIVATE KEY-----\n" //nolint:gosec // a made-up key
	for _, in := range []string{"key: " + pemKey + " after", "cut: " + pemKey[:60]} {
		got := String(in)
		if strings.Contains(got, "secretsecret") || strings.Contains(got, "BEGIN EC") {
			t.Errorf("String(%q) = %q", in, got)
		}
	}
	if got := String("hello -----BEGIN CERTIFICATE----- x"); !strings.Contains(got, "CERTIFICATE") {
		t.Errorf("a certificate is public and stays: %q", got)
	}
}
