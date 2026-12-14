package api

import (
	"os"
	"strings"
	"testing"
)

// TestHardLinkNeedsSameFS: GONZBD-188. Hard links cannot cross filesystems,
// so the switch is refused with the reason when the incomplete and the
// complete folder (or the category's destination) have different device ids,
// here simulated through the injectable device lookup. On one filesystem it
// is accepted and kept, and the pane reports whether it is possible.
// Fails if a switch that could never work is saved, the reason is missing or
// does not name the folders, or the check wrongly refuses one filesystem.
func TestHardLinkNeedsSameFS(t *testing.T) {
	other := map[string]bool{}
	dev := func(p string) (uint64, error) {
		for prefix := range other {
			if strings.HasPrefix(p, prefix) {
				return 2, nil
			}
		}
		return 1, nil
	}
	e, inc, comp := newPanesEnv(t, func(o *Options) { o.HardLinkDev = dev })

	type pane struct {
		HardLink bool   `json:"hardlink"`
		Possible bool   `json:"hardlink_possible"`
		Reason   string `json:"hardlink_reason"`
	}
	var p pane
	e.json(t, "GET", "/api/v1/settings/postprocess", "", 200, &p)
	if p.HardLink || !p.Possible || p.Reason != "" {
		t.Fatalf("one filesystem: %+v", p)
	}
	e.json(t, "PUT", "/api/v1/settings/postprocess", `{"hardlink":true}`, 200, &p)
	if !p.HardLink {
		t.Fatalf("not kept on one filesystem: %+v", p)
	}
	e.json(t, "PUT", "/api/v1/settings/postprocess", `{"hardlink":false}`, 200, &p)

	// The complete folder moves to another device.
	other[comp] = true
	e.json(t, "GET", "/api/v1/settings/postprocess", "", 200, &p)
	if p.Possible || !strings.Contains(p.Reason, "different filesystem") {
		t.Fatalf("different devices: %+v", p)
	}
	var eb struct {
		Error  string `json:"error"`
		Detail string `json:"detail"`
		Field  string `json:"field"`
	}
	e.json(t, "PUT", "/api/v1/settings/postprocess", `{"hardlink":true}`, 400, &eb)
	if eb.Field != "hardlink" || !strings.Contains(eb.Detail, "different filesystem") || !strings.Contains(eb.Detail, inc) || !strings.Contains(eb.Detail, comp) {
		t.Fatalf("refusal: %+v", eb)
	}
	e.json(t, "GET", "/api/v1/settings/postprocess", "", 200, &p)
	if p.HardLink {
		t.Fatal("the refused switch was saved")
	}
	// Switching off is always allowed, other fields still save.
	e.json(t, "PUT", "/api/v1/settings/postprocess", `{"hardlink":false,"sample_rate":0.05}`, 200, nil)

	// A category is refused the same way.
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"tv","hardlink":true}`, 400, &eb)
	if eb.Field != "hardlink" || !strings.Contains(eb.Detail, "different filesystem") {
		t.Fatalf("category refusal: %+v", eb)
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"tv","hardlink":null}`, 200, nil)

	// Back on one filesystem, only the category's destination is elsewhere.
	delete(other, comp)
	other[comp+"/movies"] = true
	if err := os.MkdirAll(comp+"/movies", 0o750); err != nil {
		t.Fatal(err)
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"tv","hardlink":true}`, 200, nil)
	e.json(t, "PUT", "/api/v1/categories/movies", `{"dir":"movies","hardlink":true}`, 400, &eb)
	if !strings.Contains(eb.Detail, "output folder") {
		t.Fatalf("destination refusal: %+v", eb)
	}
	var c struct {
		HardLink *bool `json:"hardlink"`
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"tv2"}`, 200, &c)
	if c.HardLink == nil || !*c.HardLink {
		t.Fatalf("a PUT without the switch reset it: %+v", c)
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"hardlink":null}`, 200, &c)
	if c.HardLink != nil {
		t.Fatalf("null must follow the default: %+v", c)
	}
}
