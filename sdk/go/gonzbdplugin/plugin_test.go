package gonzbdplugin

import (
	"errors"
	"testing"
)

// TestCallEnvelope fails if the helper does not decode the host's answer, loses
// a refusal's code, or runs without a host without saying so.
func TestCallEnvelope(t *testing.T) {
	t.Cleanup(func() { Transport = nil })
	if _, err := GetJob("j"); err == nil {
		t.Fatal("a call without a host succeeded")
	}
	Transport = func(op string, args []byte) ([]byte, error) {
		switch op {
		case "job.get":
			return []byte(`{"ok":{"id":"j","name":"Show","priority":1}}`), nil
		case "kv.get":
			return []byte(`{"ok":{"found":true,"value":"v"}}`), nil
		case "http.fetch":
			return []byte(`{"error":{"code":"capability_denied","message":"no"}}`), nil
		}
		return nil, errors.New("unexpected " + op)
	}
	if j, err := GetJob("j"); err != nil || j.Name != "Show" || j.Priority != 1 {
		t.Fatalf("GetJob = %+v %v", j, err)
	}
	if v, found, err := KVGet("k"); err != nil || !found || v != "v" {
		t.Fatalf("KVGet = %q %v %v", v, found, err)
	}
	_, err := Fetch(Request{URL: "https://example.org"})
	var e *Error
	if !errors.As(err, &e) || e.Code != CodeDenied || !Denied(err) {
		t.Fatalf("Fetch = %v", err)
	}
}
