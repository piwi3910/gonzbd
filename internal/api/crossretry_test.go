package api

import (
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/categories"
)

// TestCrossProtocolRetrySettings (GONZBD-318): GET and PUT /settings/general carry cross_protocol_retry
// {enabled, from, to, max_attempts, compat_jobs}, off until set, with validation.
// Fails if the object is missing from GET or on by default, a save does not persist, a save of
// another field or a partial object changes the rest, a bad value is stored, or a refusal does not name
// its field.
func TestCrossProtocolRetrySettings(t *testing.T) {
	e, _, _ := instanceEnv(t, Runtime{})
	var g generalDTO
	e.json(t, "GET", "/api/v1/settings/general", "", 200, &g)
	c := g.CrossProtocolRetry
	if c.Enabled || c.CompatJobs || c.MaxAttempts != 1 || strings.Join(c.From, ",") != "nzb" || strings.Join(c.To, ",") != "torrent" {
		t.Fatalf("default = %+v", c)
	}
	var raw map[string]any
	e.json(t, "GET", "/api/v1/settings/general", "", 200, &raw)
	for _, k := range []string{"enabled", "from", "to", "max_attempts", "compat_jobs"} {
		if _, ok := raw["cross_protocol_retry"].(map[string]any)[k]; !ok {
			t.Errorf("GET lacks cross_protocol_retry.%s", k)
		}
	}

	e.json(t, "PUT", "/api/v1/settings/general", `{"cross_protocol_retry":{"enabled":true,"from":["nzb","debrid"],"to":["torrent"],"max_attempts":3}}`, 200, &g)
	c = g.CrossProtocolRetry
	if !c.Enabled || strings.Join(c.From, ",") != "nzb,debrid" || strings.Join(c.To, ",") != "torrent" || c.MaxAttempts != 3 {
		t.Fatalf("PUT answered %+v", c)
	}
	e.json(t, "PUT", "/api/v1/settings/general", `{"instance_name":"Box"}`, 200, &g)
	e.json(t, "PUT", "/api/v1/settings/general", `{"cross_protocol_retry":{"compat_jobs":true}}`, 200, &g)
	c = g.CrossProtocolRetry
	if !c.Enabled || !c.CompatJobs || c.MaxAttempts != 3 || len(c.From) != 2 {
		t.Fatalf("a partial object changed other fields: %+v", c)
	}
	e.json(t, "GET", "/api/v1/settings/general", "", 200, &g)
	if !g.CrossProtocolRetry.Enabled || g.InstanceName != "Box" {
		t.Fatalf("GET after save: %+v", g)
	}

	for field, body := range map[string]string{
		"cross_protocol_retry.from":         `{"cross_protocol_retry":{"from":["usenet"]}}`,
		"cross_protocol_retry.from ":        `{"cross_protocol_retry":{"from":[]}}`,
		"cross_protocol_retry.to":           `{"cross_protocol_retry":{"to":["debrid"]}}`,
		"cross_protocol_retry.to ":          `{"cross_protocol_retry":{"to":["nzb","nzb"]}}`,
		"cross_protocol_retry.max_attempts": `{"cross_protocol_retry":{"max_attempts":0}}`,
	} {
		var eb errorBody
		e.json(t, "PUT", "/api/v1/settings/general", body, 400, &eb)
		if eb.Field != strings.TrimSpace(field) {
			t.Errorf("%s: refused with field %q", body, eb.Field)
		}
	}
	// Nothing to try: every listed target is the protocol itself.
	var eb errorBody
	e.json(t, "PUT", "/api/v1/settings/general", `{"cross_protocol_retry":{"from":["nzb"],"to":["nzb"]}}`, 400, &eb)
	if eb.Field != "cross_protocol_retry.to" {
		t.Errorf("same protocol: field %q", eb.Field)
	}
	e.json(t, "PUT", "/api/v1/settings/general", `{"cross_protocol_retry":{"max_attempts":6}}`, 400, nil)
	e.json(t, "PUT", "/api/v1/settings/general", `{"cross_protocol_retry":{"enabled":"yes"}}`, 400, nil)
	e.json(t, "PUT", "/api/v1/settings/general", `{"cross_protocol_retry":{"nope":1}}`, 400, nil)
	e.json(t, "GET", "/api/v1/settings/general", "", 200, &g)
	if c = g.CrossProtocolRetry; c.MaxAttempts != 3 || strings.Join(c.To, ",") != "torrent" {
		t.Fatalf("a refused save changed the setting: %+v", c)
	}
	e.json(t, "PUT", "/api/v1/settings/general", `{"cross_protocol_retry":{"enabled":false}}`, 200, &g)
	if g.CrossProtocolRetry.Enabled {
		t.Fatal("still on after turning it off")
	}
}

// TestCategoryCrossRetryOff (GONZBD-318): a category carries cross_retry_off, kept by a save that leaves it out.
// Fails if the flag is not stored, is cleared by a save without it, or is on by default.
func TestCategoryCrossRetryOff(t *testing.T) {
	e := addEnv(t)
	var c categories.Category
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"tv"}`, 200, &c)
	if c.CrossRetryOff {
		t.Fatal("on by default")
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"cross_retry_off":true}`, 200, &c)
	if !c.CrossRetryOff {
		t.Fatalf("not stored: %+v", c)
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"priority":1}`, 200, &c)
	if !c.CrossRetryOff {
		t.Fatal("a save without the flag cleared it")
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"cross_retry_off":false}`, 200, &c)
	if c.CrossRetryOff {
		t.Fatal("not turned off")
	}
}
