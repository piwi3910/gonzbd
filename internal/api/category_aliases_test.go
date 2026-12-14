package api

import (
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/categories"
)

// TestCategoryAliasesAPI: GONZBD-187. The aliases field of a category
// round-trips, a PUT without it keeps it, [] clears it, and bad aliases are
// refused with 400.
// Fails if the field is dropped, reset by an unrelated PUT, or unvalidated.
func TestCategoryAliasesAPI(t *testing.T) {
	e, _, _ := newPanesEnv(t, nil)
	var got categories.Category
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"tv","aliases":["tv*"," 5030 ","TV*"]}`, 200, &got)
	if strings.Join(got.Aliases, ",") != "tv*,5030" {
		t.Fatalf("aliases = %q", got.Aliases)
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"tv2"}`, 200, &got)
	if strings.Join(got.Aliases, ",") != "tv*,5030" {
		t.Fatalf("a PUT without aliases reset them: %q", got.Aliases)
	}
	e.json(t, "GET", "/api/v1/categories/tv", "", 200, &got)
	if strings.Join(got.Aliases, ",") != "tv*,5030" {
		t.Fatalf("GET aliases = %q", got.Aliases)
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"tv2","aliases":[]}`, 200, &got)
	if len(got.Aliases) != 0 {
		t.Fatalf("[] did not clear: %q", got.Aliases)
	}
	for _, body := range []string{`{"aliases":[""]}`, `{"aliases":["a,b"]}`, `{"aliases":["` + strings.Repeat("a", 101) + `"]}`, `{"aliases":"tv"}`} {
		e.json(t, "PUT", "/api/v1/categories/bad", body, 400, nil)
	}
}
