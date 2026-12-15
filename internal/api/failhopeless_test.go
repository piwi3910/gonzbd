package api

import "testing"

// TestFailHopelessJobsSetting: the download settings carry fail_hopeless_jobs,
// on by default, and a PUT naming only it keeps the other fields.
// Fails if: the default is off, the switch is not stored, or saving it resets
// the cancel policy.
func TestFailHopelessJobsSetting(t *testing.T) {
	e := newEnv(t, 0)
	var got struct {
		CancelPolicy string `json:"cancel_policy"`
		Fail         bool   `json:"fail_hopeless_jobs"`
	}
	e.json(t, "GET", "/api/v1/settings/downloads", "", 200, &got)
	if !got.Fail {
		t.Fatal("fail_hopeless_jobs is off by default")
	}
	e.json(t, "PUT", "/api/v1/settings/downloads", `{"cancel_policy":"delete"}`, 200, &got)
	e.json(t, "PUT", "/api/v1/settings/downloads", `{"fail_hopeless_jobs":false}`, 200, &got)
	if got.Fail || got.CancelPolicy != "delete" {
		t.Fatalf("after saving: %+v", got)
	}
	e.json(t, "GET", "/api/v1/settings/downloads", "", 200, &got)
	if got.Fail {
		t.Fatal("not stored")
	}
}
