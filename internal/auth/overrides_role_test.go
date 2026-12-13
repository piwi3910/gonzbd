package auth

import (
	"net/http"
	"testing"
)

// TestSchedulerOverridesAreAdminOnly: GONZBD-145. A viewer reads the
// scheduler overrides but cannot change them; the role middleware is the one
// place that decides, so the PUT needs no check of its own.
// Fails if: the write is open to viewers, or the read is closed to them.
func TestSchedulerOverridesAreAdminOnly(t *testing.T) {
	if viewerMay(http.MethodPut, "/api/v1/schedule/overrides") {
		t.Fatal("a viewer may change the scheduler overrides")
	}
	if !viewerMay(http.MethodGet, "/api/v1/schedule/overrides") {
		t.Fatal("a viewer may not read the scheduler overrides")
	}
}
