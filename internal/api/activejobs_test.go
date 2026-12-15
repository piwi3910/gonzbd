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
