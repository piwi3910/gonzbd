package apispec

import (
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	openapi "github.com/piwi3910/gonzbd/api"
)

// deprecationsYAML is the reference: the same result from a full parse of the document.
func deprecationsYAML(t *testing.T, spec []byte) []Deprecation {
	t.Helper()
	paths, err := parse(spec)
	if err != nil {
		t.Fatal(err)
	}
	var out []Deprecation
	for p, item := range paths {
		for m, v := range item {
			op, ok := v.(map[string]any)
			if !methods[m] || !ok {
				continue
			}
			if dep, _ := op["deprecated"].(bool); !dep {
				continue
			}
			since, _ := op["x-deprecated-since"].(string)
			at, err := time.Parse(time.DateOnly, since)
			if err != nil {
				t.Fatal(err)
			}
			succ, _ := op["x-successor"].(string)
			out = append(out, Deprecation{Method: strings.ToUpper(m), Path: p, Since: at, Successor: succ})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path+out[i].Method < out[j].Path+out[j].Method })
	return out
}

func TestDeprecationsMatchFullParse(t *testing.T) {
	// Fails if the line reader of Deprecations drifts from what a YAML parser reads out of
	// api/openapi.yaml (a deprecation it misses would ship without its header), or if the
	// document stops marking any operation deprecated and the comparison goes vacuous.
	got, err := Deprecations(openapi.Spec)
	if err != nil {
		t.Fatal(err)
	}
	want := deprecationsYAML(t, openapi.Spec)
	if len(want) == 0 {
		t.Fatal("the document deprecates nothing: this test compares nothing")
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("line reader read\n%+v\nfull parse read\n%+v", got, want)
	}
}

func TestDeprecationsFromSmallDocument(t *testing.T) {
	// Fails if the line reader mishandles quoting, a deprecated operation among live ones, a
	// path item with shared parameters, text after the paths section, or a missing date.
	doc := "info:\n  title: x\npaths:\n" +
		"  \"/api/v1/a\":\n    parameters:\n      - name: id\n" +
		"    get:\n      deprecated: true\n      x-deprecated-since: '2026-01-02'\n      x-successor: /api/v1/b\n" +
		"    post:\n      summary: live\n" +
		"  /api/v1/c:\n    delete:\n      x-deprecated-since: \"2026-01-03\"\n      deprecated: true\n" +
		"components:\n  deprecated: true\n"
	got, err := Deprecations([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	want := []Deprecation{
		{Method: "GET", Path: "/api/v1/a", Since: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC), Successor: "/api/v1/b"},
		{Method: "DELETE", Path: "/api/v1/c", Since: time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if _, err := Deprecations([]byte("paths:\n  /x:\n    get:\n      deprecated: true\n")); err == nil {
		t.Error("a deprecation without a date was accepted")
	}
}
