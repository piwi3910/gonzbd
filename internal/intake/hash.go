package intake

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"

	"github.com/piwi3910/gonzbd/internal/nzb"
)

// HashNZB identifies an NZB by what it downloads: the sha256 of its
// normalised article ids, sorted and one per line. File names, subjects,
// posters and the order of files do not matter, so a renamed or re-sorted
// copy of the same NZB has the same hash.
func HashNZB(d *nzb.NZB) string {
	var ids []string
	for i := range d.Files {
		for _, sg := range d.Files[i].Segments {
			id := strings.TrimSpace(sg.MessageID)
			id = strings.TrimSuffix(strings.TrimPrefix(id, "<"), ">")
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	h := sha256.New()
	for _, id := range ids {
		_, _ = h.Write([]byte(id))
		_, _ = h.Write([]byte{'\n'})
	}
	return hex.EncodeToString(h.Sum(nil))
}
