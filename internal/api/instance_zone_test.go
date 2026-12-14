package api

import "testing"

// TestHostTimeZone covers the "use the host's time zone" switch.
// Fails if: the flag is ignored (the scheduler keeps the chosen zone while it
// is on), turning it off loses the zone chosen by hand, a zone that Go cannot
// load is accepted, a stored state without the flag changes behaviour, or the
// scheduler needs a restart to follow the switch.
func TestHostTimeZone(t *testing.T) {
	t.Setenv("TZ", "Asia/Tokyo")
	e, _, sched := instanceEnv(t, Runtime{})

	var g generalDTO
	e.json(t, "GET", "/api/v1/settings/general", "", 200, &g)
	if g.UseHost || g.HostTimeZone != "Asia/Tokyo" {
		t.Fatalf("defaults = %+v, want the flag off and host Asia/Tokyo", g)
	}
	e.json(t, "PUT", "/api/v1/settings/general", `{"time_zone":"Europe/Brussels"}`, 200, &g)
	if g.TimeZone != "Europe/Brussels" || g.UseHost {
		t.Fatalf("a chosen zone without the flag = %+v", g)
	}

	e.json(t, "PUT", "/api/v1/settings/general", `{"use_host":true}`, 200, &g)
	if !g.UseHost || g.TimeZone != "Asia/Tokyo" || g.ChosenTimeZone != "Europe/Brussels" {
		t.Fatalf("host zone on = %+v, want in force Asia/Tokyo, chosen Europe/Brussels kept", g)
	}
	st, err := sched.State(t.Context())
	if err != nil || st.Timezone != "Asia/Tokyo" || !st.UseHost {
		t.Fatalf("scheduler zone = %q host=%v (%v), want Asia/Tokyo without a restart", st.Timezone, st.UseHost, err)
	}
	// The Scheduler page hands the resolved zone back on every save.
	e.json(t, "PUT", "/api/v1/schedules", `{"timezone":"Asia/Tokyo","rules":[]}`, 200, &st)
	e.json(t, "GET", "/api/v1/settings/general", "", 200, &g)
	if !g.UseHost || g.ChosenTimeZone != "Europe/Brussels" {
		t.Fatalf("a schedule save while the host zone is on lost the choice: %+v", g)
	}

	e.json(t, "PUT", "/api/v1/settings/general", `{"use_host":false}`, 200, &g)
	if g.UseHost || g.TimeZone != "Europe/Brussels" {
		t.Fatalf("host zone off = %+v, want Europe/Brussels back", g)
	}
	if st, _ = sched.State(t.Context()); st.Timezone != "Europe/Brussels" {
		t.Fatalf("scheduler zone after off = %q", st.Timezone)
	}
}

// TestTimeZoneRefused: Fails if a zone Go cannot load, "Local" or an empty
// name is stored, or a refused save still flips the host flag.
func TestTimeZoneRefused(t *testing.T) {
	e, _, _ := instanceEnv(t, Runtime{})
	for _, body := range []string{
		`{"time_zone":"Nowhere/City","use_host":true}`,
		`{"time_zone":"Local"}`,
		`{"time_zone":""}`,
	} {
		var out struct{ Field string }
		e.json(t, "PUT", "/api/v1/settings/general", body, 400, &out)
		if out.Field != "time_zone" {
			t.Errorf("%s: field %q, want time_zone", body, out.Field)
		}
	}
	var g generalDTO
	e.json(t, "GET", "/api/v1/settings/general", "", 200, &g)
	if g.UseHost {
		t.Error("a refused save switched the host zone on")
	}
}
