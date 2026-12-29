package api

import "testing"

// TestMaxActiveJobsSetting: the download settings carry max_active_jobs
// (default 1, 1 to 8), a PUT naming only it keeps the other fields, and a
// value outside the range is refused with its field.
// Fails if: the default is not 1, the value is not stored, or a bad value is
// accepted.
func TestMaxActiveJobsSetting(t *testing.T) {
	e := newEnv(t, 0)
	var got struct {
		Jobs int  `json:"max_active_jobs"`
		Fail bool `json:"fail_hopeless_jobs"`
	}
	e.json(t, "GET", "/api/v1/settings/downloads", "", 200, &got)
	if got.Jobs != 1 {
		t.Fatalf("default %d jobs, want 1", got.Jobs)
	}
	e.json(t, "PUT", "/api/v1/settings/downloads", `{"fail_hopeless_jobs":false}`, 200, &got)
	e.json(t, "PUT", "/api/v1/settings/downloads", `{"max_active_jobs":3}`, 200, &got)
	if got.Jobs != 3 || got.Fail {
		t.Fatalf("after saving: %+v", got)
	}
	e.json(t, "PUT", "/api/v1/settings/downloads", `{"max_active_jobs":0}`, 400, nil)
	e.json(t, "PUT", "/api/v1/settings/downloads", `{"max_active_jobs":9}`, 400, nil)
	e.json(t, "GET", "/api/v1/settings/downloads", "", 200, &got)
	if got.Jobs != 3 {
		t.Fatalf("stored %d, want 3", got.Jobs)
	}
}

// TestDownloadsSettingsMaxJobsByProtocol: GONZBD-307. The download settings carry
// max_active_jobs_by_protocol (protocol to a number, 0 or absent for no cap), a PUT replaces the map
// and keeps the other fields, and an unknown protocol or a number out of range is refused with its
// field.
// Fails if: the map is not stored or returned, a zero is kept as a cap, or a bad value is accepted.
func TestDownloadsSettingsMaxJobsByProtocol(t *testing.T) {
	e := newEnv(t, 0)
	var got struct {
		Jobs    int            `json:"max_active_jobs"`
		ByProto map[string]int `json:"max_active_jobs_by_protocol"`
	}
	e.json(t, "GET", "/api/v1/settings/downloads", "", 200, &got)
	if got.ByProto == nil || len(got.ByProto) != 0 {
		t.Fatalf("default %#v, want an empty map", got.ByProto)
	}
	e.json(t, "PUT", "/api/v1/settings/downloads", `{"max_active_jobs":4}`, 200, &got)
	e.json(t, "PUT", "/api/v1/settings/downloads", `{"max_active_jobs_by_protocol":{"torrent":2,"nzb":0}}`, 200, &got)
	if got.Jobs != 4 || len(got.ByProto) != 1 || got.ByProto["torrent"] != 2 {
		t.Fatalf("after saving: %+v", got)
	}
	e.json(t, "PUT", "/api/v1/settings/downloads", `{"max_active_jobs_by_protocol":{"gopher":1}}`, 400, nil)
	e.json(t, "PUT", "/api/v1/settings/downloads", `{"max_active_jobs_by_protocol":{"http":9}}`, 400, nil)
	e.json(t, "PUT", "/api/v1/settings/downloads", `{"max_active_jobs_by_protocol":{"http":-1}}`, 400, nil)
	e.json(t, "GET", "/api/v1/settings/downloads", "", 200, &got)
	if len(got.ByProto) != 1 || got.ByProto["torrent"] != 2 {
		t.Fatalf("a refused PUT changed the caps: %+v", got.ByProto)
	}
	e.json(t, "PUT", "/api/v1/settings/downloads", `{"max_active_jobs_by_protocol":{}}`, 200, nil)
	got.ByProto = nil
	e.json(t, "GET", "/api/v1/settings/downloads", "", 200, &got)
	if len(got.ByProto) != 0 {
		t.Fatalf("an empty map did not clear the caps: %+v", got.ByProto)
	}
}
