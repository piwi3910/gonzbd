package api

import (
	"errors"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/linespeed"
	"github.com/piwi3910/gonzbd/internal/queuepolicy"
	"github.com/piwi3910/gonzbd/internal/settings"
)

// GONZBD-157: the Queue order card, the measured line speed and importing a
// server-side folder of NZBs.

func (a *API) queueOrderRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/queue/order", a.getQueueOrder)
	h("PUT /api/v1/queue/order", a.putQueueOrder)
	h("GET /api/v1/line-speed", a.getLineSpeed)
	h("POST /api/v1/queue/import-folder", a.importFolder)
}

func (a *API) getQueueOrder(w http.ResponseWriter, r *http.Request) {
	if a.queuePolicy == nil {
		writeErr(w, http.StatusNotImplemented, "the queue order is not available", "")
		return
	}
	p, err := a.queuePolicy.Get(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (a *API) putQueueOrder(w http.ResponseWriter, r *http.Request) {
	if a.queuePolicy == nil {
		writeErr(w, http.StatusNotImplemented, "the queue order is not available", "")
		return
	}
	cur, err := a.queuePolicy.Get(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	// Fields left out keep their stored value.
	body := struct {
		Placement    *string `json:"placement"`
		SmallFirst   *bool   `json:"small_first"`
		SmallSeconds *int    `json:"small_seconds"`
		OwnerOrder   *string `json:"owner_order"`
	}{}
	if !decodeBody(w, r, &body) {
		return
	}
	if body.Placement != nil {
		cur.Placement = *body.Placement
	}
	if body.SmallFirst != nil {
		cur.SmallFirst = *body.SmallFirst
	}
	if body.SmallSeconds != nil {
		cur.SmallSeconds = *body.SmallSeconds
	}
	if body.OwnerOrder != nil {
		cur.OwnerOrder = *body.OwnerOrder
	}
	if err := a.queuePolicy.Set(r.Context(), cur); err != nil {
		var ve *queuepolicy.ValidationError
		if errors.As(err, &ve) {
			writeFieldErr(w, "invalid queue order", ve.Detail, ve.Field)
			return
		}
		a.fail(w, err)
		return
	}
	detail := "New jobs go: " + cur.Placement
	if cur.SmallFirst {
		detail += "; small jobs first (under " + strconv.Itoa(cur.SmallSeconds) + " s)"
	}
	if cur.OwnerOrder == queuepolicy.OrderUsers {
		detail += "; the jobs of different users start in turns"
	}
	a.note(r, "settings.queue_order", "settings", "info", "Queue order changed", detail)
	if a.bus != nil {
		a.bus.Publish("queue", "order", cur)
	}
	writeJSON(w, http.StatusOK, cur)
}

// lineSpeedDTO is the measured line speed.
type lineSpeedDTO struct {
	linespeed.Figure
	// SmallBytes is the size up to which "start small jobs first" moves a job
	// ahead, 0 while it is off or nothing is measured.
	SmallBytes int64 `json:"small_bytes"`
}

func (a *API) lineSpeedFigure() linespeed.Figure {
	if a.lineSpeed == nil {
		return linespeed.Figure{}
	}
	return a.lineSpeed.Figure()
}

func (a *API) getLineSpeed(w http.ResponseWriter, r *http.Request) {
	f := a.lineSpeedFigure()
	d := lineSpeedDTO{Figure: f}
	if a.queuePolicy != nil && f.Measured {
		if p, err := a.queuePolicy.Get(r.Context()); err == nil && p.SmallFirst {
			d.SmallBytes = f.BytesPerSec * int64(p.SmallSeconds)
		}
	}
	writeJSON(w, http.StatusOK, d)
}

// resolvePercent turns a percent of the line speed into bytes per second. It
// is 0 while nothing is measured: the limit then does nothing, and known is
// false so the answer can say so.
func (a *API) resolvePercent(pct int) (bytesPerSec int64, known bool) {
	if a.lineSpeed == nil {
		return 0, false
	}
	return a.lineSpeed.Resolve(pct)
}

// setPercentLimit applies a limit given as a share of the line speed.
func (a *API) setPercentLimit(r *http.Request, pct int) error {
	bps, _ := a.resolvePercent(pct)
	if err := a.settings.SetBandwidthPercentFrom(r.Context(), pct, bps, settings.LimitManual); err != nil {
		return err
	}
	if a.control != nil {
		a.control.SetBandwidthLimit(bps)
	}
	return nil
}

// ---- import a folder ----

func (a *API) importFolder(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Path                  string `json:"path"`
		CategoryFromSubfolder *bool  `json:"category_from_subfolder"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	path, err := intake.ValidateImportPath(body.Path)
	if err != nil {
		writeFieldErr(w, "cannot import this folder", trimImportErr(err), "path")
		return
	}
	watched, _, werr := EffectiveWatch(r.Context(), a.settings, a.configWatchDir)
	if werr != nil {
		a.fail(w, werr)
		return
	}
	sub := watched.CategoryFromSubfolder
	if body.CategoryFromSubfolder != nil {
		sub = *body.CategoryFromSubfolder
	}
	var res intake.ImportResult
	if watched.Path != "" && filepath.Clean(watched.Path) == path && a.watch != nil {
		// The watched folder: the watcher's own scan, which moves what it takes
		// aside like it always does, and runs one at a time.
		sr, err := a.watch.Scan(r.Context())
		if err != nil {
			a.log.Warn("api: importing the watched folder", "err", err)
			writeErr(w, http.StatusInternalServerError, "the import failed", "")
			return
		}
		res = intake.ImportResult{Path: path, Added: sr.Added, Failed: sr.Failed, Failures: []intake.ImportFailure{}, Moved: true}
	} else {
		res, err = intake.ImportFolder(r.Context(), a.intake, path, intake.ImportOptions{CategoryFromSubfolder: sub, Logger: a.log})
		if errors.Is(err, intake.ErrImportPath) {
			writeFieldErr(w, "cannot import this folder", trimImportErr(err), "path")
			return
		}
		if err != nil {
			a.log.Warn("api: importing a folder", "err", err)
			writeErr(w, http.StatusInternalServerError, "the import failed", "")
			return
		}
	}
	a.qs.Invalidate()
	a.note(r, "queue.import_folder", "queue", "info", "Imported an NZB folder",
		strconv.Itoa(res.Added)+" added, "+strconv.Itoa(res.Failed)+" not added from "+res.Path)
	writeJSON(w, http.StatusOK, res)
}

// trimImportErr drops the package prefix of an import path error.
func trimImportErr(err error) string {
	s := err.Error()
	if p := intake.ErrImportPath.Error() + ": "; len(s) > len(p) && s[:len(p)] == p {
		return s[len(p):]
	}
	return s
}
