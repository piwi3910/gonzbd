package main

import (
	"bufio"
	"bytes"
	"os"
	"strings"
	"testing"
)

// TestNoticesListEveryModule fails when go.mod requires a module that
// THIRD_PARTY_NOTICES.md does not quote, so a dependency change cannot ship
// without its licence. Regenerate with scripts/gen-notices.sh.
func TestNoticesListEveryModule(t *testing.T) {
	notices, err := os.ReadFile("../../THIRD_PARTY_NOTICES.md")
	if err != nil {
		t.Fatal(err)
	}
	mod, err := os.ReadFile("../../go.mod")
	if err != nil {
		t.Fatal(err)
	}
	in := false
	sc := bufio.NewScanner(bytes.NewReader(mod))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		switch {
		case line == "require (":
			in = true
		case line == ")":
			in = false
		case in && !strings.Contains(line, "// indirect"):
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			if !strings.Contains(string(notices), "## "+fields[0]+" "+fields[1]+"\n") {
				t.Errorf("THIRD_PARTY_NOTICES.md does not list %s %s: run scripts/gen-notices.sh", fields[0], fields[1])
			}
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
}
