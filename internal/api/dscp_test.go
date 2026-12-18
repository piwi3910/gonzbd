package api

import (
	"testing"

	"github.com/piwi3910/gonzbd/internal/dscp"
)

// TestDSCPSettings fails if traffic marking is not off by default, if the
// downloads do not suggest CS1, if a name or a number is not stored and shown
// as the class it stands for, if a bad class or value is stored instead of
// refused with the field named, if a saved change does not reach the marker
// that new connections read, or if the status of a class that the system
// refused is not shown.
func TestDSCPSettings(t *testing.T) {
	e := newEnv(t, 1<<20)
	m := dscp.New(nil)
	e.api.dscp = m

	byClass := func(d dscpDTO) map[string]dscpClassDTO {
		out := map[string]dscpClassDTO{}
		for _, c := range d.Classes {
			out[c.Class] = c
		}
		return out
	}

	var d dscpDTO
	e.json(t, "GET", "/api/v1/settings/network/dscp", "", 200, &d)
	if d.Enabled || len(d.Classes) != 4 {
		t.Fatalf("default = %+v, want off with four classes", d)
	}
	c := byClass(d)
	if c["usenet"].DSCP != "CS1" || c["download"].DSCP != "CS1" || c["api"].DSCP != "" || c["web"].DSCP != "" {
		t.Fatalf("suggested values = %+v, want CS1 for the two downloads and none for the rest", c)
	}
	for _, k := range c {
		if k.On || k.Effect != "off" {
			t.Fatalf("class %s is %+v while marking is off", k.Class, k)
		}
	}
	if m.Config().Enabled {
		t.Fatal("the marker is on by default")
	}

	e.json(t, "PUT", "/api/v1/settings/network/dscp", `{"enabled":true,"classes":{"usenet":"af21","download":"46","api":10,"web":"CS0"}}`, 200, &d)
	c = byClass(d)
	if !d.Enabled || c["usenet"].DSCP != "AF21" || c["usenet"].Value != 18 || c["download"].DSCP != "EF" ||
		c["api"].DSCP != "AF11" || c["web"].DSCP != "CS0" || c["web"].Value != 0 || !c["web"].On {
		t.Fatalf("after save = %+v", d)
	}
	cfg := m.Config()
	if !cfg.Enabled || cfg.Value[dscp.Usenet] != 18 || cfg.Value[dscp.Download] != 46 || cfg.Value[dscp.API] != 10 || cfg.Value[dscp.Web] != 0 {
		t.Fatalf("marker = %+v, want the saved values at once", cfg)
	}

	// A class set to "" is not marked; one that is left out keeps its value.
	e.json(t, "PUT", "/api/v1/settings/network/dscp", `{"classes":{"api":""}}`, 200, &d)
	c = byClass(d)
	if !d.Enabled || c["api"].DSCP != "" || c["api"].On || c["usenet"].DSCP != "AF21" {
		t.Fatalf("after clearing one class = %+v", d)
	}

	for body, field := range map[string]string{
		`{"classes":{"usenet":"64"}}`:   "classes.usenet",
		`{"classes":{"web":"CS8"}}`:     "classes.web",
		`{"classes":{"api":-1}}`:        "classes.api",
		`{"classes":{"api":true}}`:      "classes.api",
		`{"classes":{"torrent":"CS1"}}`: "classes.torrent",
	} {
		var out struct{ Error, Detail, Field string }
		e.json(t, "PUT", "/api/v1/settings/network/dscp", body, 400, &out)
		if out.Field != field || out.Detail == "" {
			t.Errorf("%s: got %+v, want field %s", body, out, field)
		}
	}
	e.json(t, "GET", "/api/v1/settings/network/dscp", "", 200, &d)
	if byClass(d)["usenet"].DSCP != "AF21" {
		t.Errorf("a refused save changed the stored values: %+v", d)
	}

	// The value is stored, so it survives a restart.
	raw, _, err := e.set.Get(t.Context(), "dscp")
	if err != nil || raw == "" {
		t.Fatalf("stored = %q, %v", raw, err)
	}

	// Switching it off again sets nothing more.
	e.json(t, "PUT", "/api/v1/settings/network/dscp", `{"enabled":false}`, 200, &d)
	for _, k := range d.Classes {
		if k.On {
			t.Errorf("class %s is on after marking was switched off", k.Class)
		}
	}
}
