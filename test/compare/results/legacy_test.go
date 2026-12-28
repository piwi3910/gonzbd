package results

import "testing"

func TestNormalizeLegacy(t *testing.T) {
	old := []byte(`{"client": "` + legacyClient + `", "software": {` + legacyCommitKey + `: "abc"}}`)
	got, changed := normalizeLegacy(old)
	if !changed || string(got) != `{"client": "gonzo", "software": {"gonzo_commit": "abc"}}` {
		t.Errorf("normalizeLegacy = %q, %v", got, changed)
	}
	if _, changed := normalizeLegacy(got); changed {
		t.Error("a current file is reported as legacy")
	}
	if n := legacyFileName("healthy__gonzo__run1.json"); n != "healthy__"+legacyClient+"__run1.json" {
		t.Errorf("legacyFileName = %q", n)
	}
}
