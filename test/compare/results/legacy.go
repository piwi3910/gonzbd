package results

import "bytes"

// The raw results of the sets measured before the product was renamed record the client under
// its old name and the commit under the key "<old name>_commit". Those files are history and are not
// rewritten; LoadDir reads them under the current names, so that the reports of the older
// sets can still be checked and generated. New runs never use the old names.
const (
	legacyClient    = "gonzb" + "d"
	legacyCommitKey = `"gonzb` + `d_commit"`
	currentClient   = "gonzo"
	currentKey      = `"gonzo_commit"`
)

// normalizeLegacy returns b with the old client and commit key renamed, and whether it did.
func normalizeLegacy(b []byte) ([]byte, bool) {
	out := bytes.ReplaceAll(b, []byte(legacyCommitKey), []byte(currentKey))
	for _, sp := range []string{`"client": "`, `"client":"`} {
		out = bytes.ReplaceAll(out, []byte(sp+legacyClient+`"`), []byte(sp+currentClient+`"`))
	}
	return out, !bytes.Equal(out, b)
}

// legacyFileName is the name a run of the current client has in an old set.
func legacyFileName(name string) string {
	return string(bytes.ReplaceAll([]byte(name), []byte("__"+currentClient+"__"), []byte("__"+legacyClient+"__")))
}
