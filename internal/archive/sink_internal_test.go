package archive

import (
	"encoding/hex"
	"testing"
)

func TestIsTempName(t *testing.T) {
	var tag tempTag
	own := tempPrefix + hex.EncodeToString(tag[:]) + tempSuffix // what the sink writes
	for name, want := range map[string]bool{
		own:                         true,
		".gonzo-e7e17208f288.part":  true,
		".gonzo-e7e17208f28.part":   false, // too short
		".gonzo-e7e17208f288x.part": false,
		".gonzo-zzzzzzzzzzzz.part":  false, // not hex
		"gonzo-e7e17208f288.part":   false,
		".gonzo-e7e17208f288":       false,
		"Movie.mkv":                 false,
	} {
		if got := IsTempName(name); got != want {
			t.Errorf("IsTempName(%q) = %v, want %v", name, got, want)
		}
	}
}
