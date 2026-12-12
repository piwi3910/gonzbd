package api

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/schedule"
)

func schedEnv(t *testing.T) *env {
	t.Helper()
	e := newEnv(t, 0)
	sched := schedule.New(schedule.Options{Repo: schedule.NewRepo(e.st), Apply: e.ctl, Settings: e.set})
	e.mux = http.NewServeMux()
	e.api = New(Options{
		Jobs: e.jobs, Control: e.ctl, Settings: e.set, Schedule: sched,
		StorageDirs: []StorageDir{{Role: "complete", Path: t.TempDir(), MinFree: 1 << 30}, {Role: "temp", Path: filepath.Join(t.TempDir(), "missing")}},
	})
	e.api.Routes(e.mux)
	return e
}

func TestSchedulesAPIRoundTrip(t *testing.T) {
	// Fails if PUT does not persist the zone and rules, or GET does not return them with ids.
	e := schedEnv(t)
	var got schedule.State
	e.json(t, "PUT", "/api/v1/schedules", `{"timezone":"Europe/Brussels","rules":[
		{"days":["mon","fri"],"time":"07:30","action":"resume"},
		{"days":["sat"],"time":"23:00","action":"bandwidth","value":1000000}]}`, 200, &got)
	if got.Timezone != "Europe/Brussels" || len(got.Rules) != 2 || got.Rules[0].ID == "" {
		t.Fatalf("PUT returned %+v", got)
	}
	var again schedule.State
	e.json(t, "GET", "/api/v1/schedules", "", 200, &again)
	if len(again.Rules) != 2 || again.Rules[1].Value == nil || *again.Rules[1].Value != 1000000 || again.Next == nil {
		t.Fatalf("GET returned %+v", again)
	}
}

func TestSchedulesAPIValidationNamesTheField(t *testing.T) {
	// Fails if a bad rule is stored, or the 400 does not carry the field the UI shows the error at.
	e := schedEnv(t)
	for body, field := range map[string]string{
		`{"timezone":"Nowhere/City","rules":[]}`:                                            "timezone",
		`{"timezone":"UTC","rules":[{"days":["mon"],"time":"7am","action":"pause"}]}`:       "rules[0].from",
		`{"timezone":"UTC","rules":[{"days":["mon"],"time":"07:00","action":"bandwidth"}]}`: "rules[0].value",
	} {
		var out struct{ Error, Detail, Field string }
		e.json(t, "PUT", "/api/v1/schedules", body, 400, &out)
		if out.Field != field || out.Detail == "" {
			t.Errorf("%s: got %+v, want field %s", body, out, field)
		}
	}
}

func TestDownloadSettingsCancelPolicy(t *testing.T) {
	// Fails if the cancel policy is not persisted (cancel then ignores it) or an unknown value is accepted without naming the field.
	e := schedEnv(t)
	var got downloadSettingsDTO
	e.json(t, "GET", "/api/v1/settings/downloads", "", 200, &got)
	if got.CancelPolicy != "retain" {
		t.Fatalf("default = %q, want retain", got.CancelPolicy)
	}
	e.json(t, "PUT", "/api/v1/settings/downloads", `{"cancel_policy":"delete"}`, 200, &got)
	e.json(t, "GET", "/api/v1/settings/downloads", "", 200, &got)
	if got.CancelPolicy != "delete" {
		t.Fatalf("after PUT = %q", got.CancelPolicy)
	}
	var bad struct{ Field string }
	e.json(t, "PUT", "/api/v1/settings/downloads", `{"cancel_policy":"shred"}`, 400, &bad)
	if bad.Field != "cancel_policy" {
		t.Fatalf("field = %q", bad.Field)
	}
}

func TestStorageEndpoint(t *testing.T) {
	// Fails if the free space of a readable directory is missing or an unreadable one is not flagged.
	e := schedEnv(t)
	rec := httptest.NewRecorder()
	e.mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/storage", nil))
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, `"free_bytes"`) || !strings.Contains(body, `"error"`) || !strings.Contains(body, `"min_free_bytes":1073741824`) {
		t.Fatalf("%d %s", rec.Code, body)
	}
}
