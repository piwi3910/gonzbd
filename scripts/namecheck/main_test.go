package main

import "testing"

func TestScanFindsOldNameCaseInsensitively(t *testing.T) {
	for _, s := range []string{"run " + oldName + " now", "RUN " + "GONZB" + "D", "A" + "Gonzb" + "d" + "Z"} {
		if got := scan("x.md", []byte("ok\n"+s+"\n")); len(got) != 1 || got[0].line != 2 {
			t.Errorf("%q: hits = %+v", s, got)
		}
	}
}

func TestScanIgnoresBacklogIDsOnly(t *testing.T) {
	id := "GONZB" + "D"
	clean := []byte("see " + id + "-271, " + id + "-ADR-8 and " + id + "-*\n")
	if got := scan("x.md", clean); len(got) != 0 {
		t.Errorf("backlog ids reported: %+v", got)
	}
	mixed := []byte(id + "-271 and " + id + "_PORT\n")
	if got := scan("x.md", mixed); len(got) != 1 {
		t.Errorf("an environment variable next to an id: %+v", got)
	}
}

func TestScanFileNameAndBinary(t *testing.T) {
	if got := scan("web/"+oldName+"-logo.png", []byte{0, 1, 2}); len(got) != 1 || got[0].line != 0 {
		t.Errorf("file name: %+v", got)
	}
	if got := scan("a.bin", append([]byte(oldName), 0)); len(got) != 0 {
		t.Errorf("binary content reported: %+v", got)
	}
}

func TestAllowed(t *testing.T) {
	for path, want := range map[string]bool{
		"CHANGELOG.md":                     true,
		"docs/benchmarks/results/a/b.json": true,
		"docs/benchmarks-other.md":         false,
		"docs/upgrading-to-gonzo.md":       true,
		"cmd/gonzod/oldenv.go":             true,
		"cmd/gonzod/serve.go":              false,
		"README.md":                        false,
		"docs/upgrading-to-gonzo.md.bak":   false,
		".procoder/config.toml":            true,
		"internal/CHANGELOG.md":            false,
	} {
		if got := allowed(path); got != want {
			t.Errorf("allowed(%q) = %v, want %v", path, got, want)
		}
	}
}
