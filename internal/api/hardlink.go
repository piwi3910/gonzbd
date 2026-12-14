package api

import (
	"github.com/piwi3910/gonzbd/internal/settings"
	"github.com/piwi3910/gonzbd/internal/storage"
)

// hardLinkRefusal says why verified files cannot be hard-linked into the
// output folder while a job downloads, or nil when they can: the incomplete
// folder, the complete folder and the category's destination (dir, relative
// to the complete folder; "" for the complete folder itself) must be on one
// filesystem (GONZBD-188).
func (a *API) hardLinkRefusal(dir string) error {
	out, err := storage.OutputParent(a.complete(), dir)
	if err != nil {
		return err
	}
	return storage.CheckHardLinks(a.hardLinkDev, a.incomplete(), a.complete(), out)
}

// postProcessDTO is the post-processing pane with what the page needs to show
// the hard link switch: whether the folders allow it, and if not, why.
type postProcessDTO struct {
	settings.PostProcess
	HardLinkPossible bool   `json:"hardlink_possible"`
	HardLinkReason   string `json:"hardlink_reason"`
}

func (a *API) postProcessView(p settings.PostProcess) postProcessDTO {
	d := postProcessDTO{PostProcess: p, HardLinkPossible: true}
	if err := a.hardLinkRefusal(""); err != nil {
		d.HardLinkPossible, d.HardLinkReason = false, err.Error()
	}
	return d
}
