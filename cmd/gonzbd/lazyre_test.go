package main

import (
	"testing"

	"github.com/piwi3910/gonzbd/internal/lazyre"
)

// TestAllPatternsCompile fails if a lazily compiled regular expression of any package does not
// compile. They used to be compiled when the program started, so a typo failed at once; now it
// would fail the first time its feature runs, and this puts it back in the test suite.
func TestAllPatternsCompile(t *testing.T) {
	n := lazyre.CompileAll()
	if n < 50 {
		t.Fatalf("only %d patterns are registered; the packages that declare them are not linked in", n)
	}
	t.Logf("%d patterns compile", n)
}
