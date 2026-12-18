package api

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/privdrop"
	"github.com/piwi3910/gonzbd/internal/storage"
)

// SpaceWaiver is the optional part of the Controller behind "Resume anyway":
// it lets intake go on below the pause threshold, down to the hard floor,
// until free space is above the threshold again (GONZBD-153).
type SpaceWaiver interface {
	ResumeAnyway()
	IntakeWaived() bool
}

func (a *API) storageSettingsRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/storage/settings", a.getStorageSettings)
	h("PUT /api/v1/storage/settings", a.putStorageSettings)
	h("POST /api/v1/storage/intake/resume", a.postIntakeResume)
}

// ---- accessors: the live folders, or the fixed ones the API was built with ----

func (a *API) complete() string {
	if a.folders != nil {
		return a.folders.Complete()
	}
	return a.completeDir
}

func (a *API) incomplete() string {
	if a.folders != nil {
		return a.folders.Incomplete()
	}
	return a.incompleteDir
}

// incompleteRoots lists the incomplete folder and the earlier ones that may
// still hold the files of jobs that were running when the setting changed.
func (a *API) incompleteRoots() []string {
	if a.folders != nil {
		return a.folders.IncompleteRoots()
	}
	if a.incompleteDir == "" {
		return nil
	}
	return []string{a.incompleteDir}
}

// reserveFactor is the extraction reserve of the storage settings; 0 reads as
// the default.
func (a *API) reserveFactor() float64 {
	if a.folders != nil {
		return a.folders.ReserveFactor()
	}
	return 0
}

// dirs lists the managed directories with their live paths and thresholds.
func (a *API) dirs() []StorageDir {
	if a.folders == nil {
		return a.storageDirs
	}
	set := a.folders.Get()
	out := make([]StorageDir, len(a.storageDirs))
	for i, d := range a.storageDirs {
		switch d.Role {
		case "incomplete":
			d.Path = set.IncompleteDir
			var total uint64
			if set.MinFreePercent > 0 {
				total, _ = a.stor.total(d.Path)
			}
			d.MinFree = set.Floor(total)
		case "complete":
			d.Path = set.CompleteDir
			d.MinFree = set.MinFreeCompleteBytes
		}
		out[i] = d
	}
	return out
}

// ---- GET and PUT /api/v1/storage/settings ----

type ownershipDTO struct {
	// CanChangeOwner says gonzbd may change the owner of published files
	// (root or CAP_CHOWN). The mode can always be set.
	CanChangeOwner bool `json:"can_change_owner"`
	// Note says in words what applies when it cannot.
	Note string `json:"note,omitempty"`
	// RunsAs is the user:group gonzbd runs as.
	RunsAs string `json:"runs_as"`
}

type orphanScanDTO struct {
	LastScanAt *time.Time `json:"last_scan_at,omitempty"`
	NextScanAt *time.Time `json:"next_scan_at,omitempty"`
	Found      int        `json:"found"`
	Bytes      int64      `json:"bytes"`
}

type storageSettingsResp struct {
	Settings storage.Settings `json:"settings"`
	// Defaults are the values the environment gave at start-up
	// (GONZBD_INCOMPLETE_DIR and the others): what is in force until a save.
	Defaults storage.Settings `json:"defaults"`
	// PreviousIncomplete are earlier incomplete folders that may still hold
	// running jobs' files; they keep being used by those jobs.
	PreviousIncomplete []string      `json:"previous_incomplete"`
	Ownership          ownershipDTO  `json:"ownership"`
	Orphans            orphanScanDTO `json:"orphans"`
	// Warnings are things that were saved but do not take full effect.
	Warnings []string `json:"warnings,omitempty"`
}

func (a *API) canChown() bool {
	if a.chownCheck != nil {
		return a.chownCheck()
	}
	return privdrop.CanChown()
}

func (a *API) storageSettingsBody(warnings []string) storageSettingsResp {
	cur := a.folders.Get()
	resp := storageSettingsResp{Settings: cur, Defaults: a.folders.Defaults(), PreviousIncomplete: cur.PrevIncomplete, Warnings: warnings}
	if resp.PreviousIncomplete == nil {
		resp.PreviousIncomplete = []string{}
	}
	can := a.canChown()
	resp.Ownership = ownershipDTO{CanChangeOwner: can, RunsAs: fmt.Sprintf("%d:%d", os.Geteuid(), os.Getegid())}
	if !can {
		resp.Ownership.Note = storage.NoChownReason()
	}
	if cur.OrphanFound > 0 || !cur.OrphanScannedAt.IsZero() {
		at := cur.OrphanScannedAt
		resp.Orphans.LastScanAt = &at
		resp.Orphans.Found, resp.Orphans.Bytes = cur.OrphanFound, cur.OrphanBytes
	}
	if cur.OrphanScan {
		next := cur.OrphanScannedAt.Add(orphanScanPeriod)
		if cur.OrphanScannedAt.IsZero() {
			next = a.stor.now()
		}
		resp.Orphans.NextScanAt = &next
	}
	return resp
}

// getStorageSettings serves GET /api/v1/storage/settings: the folders, the
// pause-intake threshold, the extraction reserve, the weekly orphan scan and
// the owner and mode of published files, with the values the environment gave
// and what the process can do about file owners.
func (a *API) getStorageSettings(w http.ResponseWriter, _ *http.Request) {
	if a.folders == nil {
		writeErr(w, http.StatusNotImplemented, "storage settings are not available", "")
		return
	}
	writeJSON(w, http.StatusOK, a.storageSettingsBody(nil))
}

// putStorageSettings serves PUT /api/v1/storage/settings. Fields left out keep
// their value. A folder that changed must exist and be writable; running jobs
// keep the folders their files are in and new jobs use the new ones. Only
// administrators may write.
func (a *API) putStorageSettings(w http.ResponseWriter, r *http.Request) {
	if a.folders == nil || a.storageSvc == nil {
		writeErr(w, http.StatusNotImplemented, "storage settings are not available", "")
		return
	}
	in := a.folders.Get()
	if !decodeBody(w, r, &in) {
		return
	}
	prev := a.folders.Get()
	saved, err := a.storageSvc.Save(r.Context(), in)
	if err != nil {
		if fe, ok := storage.IsFieldError(err); ok {
			writeFieldErr(w, fe.Message, "", fe.Field)
			return
		}
		a.fail(w, err)
		return
	}
	var warnings []string
	if saved.FileOwner != "" && !a.canChown() {
		warnings = append(warnings, storage.NoChownReason())
	}
	a.noteStorageSettings(r, prev, saved)
	writeJSON(w, http.StatusOK, a.storageSettingsBody(warnings))
}

// noteStorageSettings records in the activity log what a save changed.
func (a *API) noteStorageSettings(r *http.Request, was, now storage.Settings) {
	var parts []string
	add := func(changed bool, s string) {
		if changed {
			parts = append(parts, s)
		}
	}
	add(was.IncompleteDir != now.IncompleteDir, "incomplete folder "+now.IncompleteDir+" (running jobs keep theirs)")
	add(was.CompleteDir != now.CompleteDir, "complete folder "+now.CompleteDir)
	add(was.MinFreeBytes != now.MinFreeBytes || was.MinFreePercent != now.MinFreePercent, "pause-intake threshold")
	add(was.ReserveFactor != now.ReserveFactor, "extraction reserve "+strconv.FormatFloat(now.ReserveFactor, 'g', 4, 64)+"x")
	add(was.OrphanScan != now.OrphanScan || was.OrphanCleanup != now.OrphanCleanup, "weekly orphan scan")
	add(was.FileOwner != now.FileOwner || was.FileMode != now.FileMode, "owner and mode of published files")
	add(was.UnimportedAfterMinutes != now.UnimportedAfterMinutes, "time before finished output counts as not imported")
	if len(parts) > 0 {
		a.note(r, "storage.settings", "storage", "info", "Storage settings changed", strings.Join(parts, "; "))
	}
}

// ---- POST /api/v1/storage/intake/resume ----

// postIntakeResume serves POST /api/v1/storage/intake/resume, "Resume anyway":
// intake goes on below the pause threshold, down to the hard floor (a quarter
// of it), until free space is above the threshold again. Nothing is deleted.
func (a *API) postIntakeResume(w http.ResponseWriter, r *http.Request) {
	wv, ok := a.control.(SpaceWaiver)
	if !ok {
		writeErr(w, http.StatusNotImplemented, "resuming below the threshold is not available", "")
		return
	}
	wv.ResumeAnyway()
	a.note(r, "storage.intake_waived", "storage", "warn", "Intake resumed below the free-space threshold",
		"only the hard floor, a quarter of the threshold, holds downloads until space returns")
	fc, err := a.stor.forecast(r.Context(), 0, time.Minute)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a.stor.intake(r.Context(), fc))
}

// ---- the intake state the queue shows ----

type intakeDTO struct {
	// Paused is true while intake is held for lack of space and nothing waived
	// it; Waived is true after "Resume anyway", until space returns.
	Paused bool   `json:"paused"`
	Waived bool   `json:"waived"`
	Reason string `json:"reason,omitempty"`
	// Path, Role and the numbers describe the folder that is short.
	Path        string `json:"path,omitempty"`
	Role        string `json:"role,omitempty"`
	FreeBytes   int64  `json:"free_bytes"`
	TotalBytes  int64  `json:"total_bytes"`
	UsedPercent int    `json:"used_percent"`
	// ThresholdBytes is the free space intake resumes above; NeededBytes what
	// the jobs in progress still need, extraction included.
	ThresholdBytes int64 `json:"threshold_bytes"`
	NeededBytes    int64 `json:"needed_bytes"`
	// OrphanBytes and OrphanCount are the files no job owns that "Clean N GB
	// of orphans" would remove; only filled while paused.
	OrphanBytes int64 `json:"orphan_bytes"`
	OrphanCount int   `json:"orphan_count"`
}

// intake works out whether intake is held for lack of space and, when it is,
// which folder is short and what could be cleaned.
func (s *storageService) intake(ctx context.Context, fc storage.Forecast) intakeDTO {
	a := s.a
	var out intakeDTO
	if wv, ok := a.control.(SpaceWaiver); ok {
		out.Waived = wv.IntakeWaived()
	}
	byRole := map[string]storage.VolumeForecast{}
	for _, v := range fc.Volumes {
		for _, role := range v.Roles {
			byRole[role] = v
		}
	}
	dirs := map[string]StorageDir{}
	for _, d := range a.dirs() {
		dirs[d.Role] = d
	}
	fill := func(d StorageDir, v storage.VolumeForecast) {
		out.Path, out.Role = d.Path, d.Role
		out.ThresholdBytes, out.NeededBytes = v.PauseThresholdBytes, v.ProjectedNeedBytes
		if v.FreeBytes != nil {
			out.FreeBytes = *v.FreeBytes
		}
		if total, err := s.total(d.Path); err == nil && total > 0 {
			out.TotalBytes = int64(min(total, 1<<62)) //nolint:gosec // clamped
			out.UsedPercent = int(max(0, min(100, 100-100*out.FreeBytes/out.TotalBytes)))
		}
	}
	for _, role := range []string{"incomplete", "complete"} {
		if v, ok := byRole[role]; ok && v.Paused && !out.Paused {
			out.Paused = true
			fill(dirs[role], v)
			out.Reason = fmt.Sprintf("only %s free on %s, below the %s threshold",
				storage.FormatBytes(uint64(max(out.FreeBytes, 0))), out.Path, storage.FormatBytes(uint64(max(v.PauseThresholdBytes, 0)))) //nolint:gosec // clamped
		}
	}
	if !out.Paused {
		// The engine holds starting jobs by its own reading of the threshold.
		if sh, ok := a.control.(StartHolder); ok {
			if why, held := sh.StartHold(); held {
				out.Paused, out.Reason = true, why
				fill(dirs["incomplete"], byRole["incomplete"])
			}
		}
	}
	if out.Waived {
		out.Paused = false
	}
	if out.Paused {
		found, _ := s.find(ctx)
		for _, o := range found {
			out.OrphanBytes += o.Bytes
		}
		out.OrphanCount = len(found)
	}
	return out
}

// ---- the weekly orphan scan ----

func (s *storageService) runWeeklyScan(ctx context.Context, every time.Duration) {
	s.weeklyScan(ctx)
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.weeklyScan(ctx)
		}
	}
}

// weeklyScan looks for files no job owns when the setting is on and the last
// scan is a week old, records what it found and, when cleanup is on, removes
// exactly those (see storage.RemoveOrphans: only entries no job owns, judged
// at removal time). It reports whether it scanned.
func (s *storageService) weeklyScan(ctx context.Context) bool {
	a := s.a
	if a.folders == nil || a.storageSvc == nil {
		return false
	}
	cur := a.folders.Get()
	now := s.now()
	if !cur.OrphanScan || (!cur.OrphanScannedAt.IsZero() && now.Sub(cur.OrphanScannedAt) < orphanScanPeriod) {
		return false
	}
	found, err := s.find(ctx)
	if err != nil {
		a.log.Warn("weekly orphan scan: scanning failed in part", "err", err)
	}
	var total, freed int64
	for _, o := range found {
		total += o.Bytes
	}
	removed := 0
	if cur.OrphanCleanup && len(found) > 0 {
		paths := make([]string, 0, len(found))
		for _, o := range found {
			paths = append(paths, o.Path)
		}
		got, _, rerr := storage.RemoveOrphans(found, paths)
		if rerr != nil {
			a.log.Warn("weekly orphan scan: removing failed in part", "err", rerr)
		}
		for _, o := range got {
			freed += o.Bytes
			a.log.Info("weekly orphan scan removed an orphan", "path", o.Path, "role", o.Role, "bytes", o.Bytes)
		}
		removed = len(got)
	}
	left := len(found) - removed
	if err := a.storageSvc.NoteOrphanScan(ctx, now, left, total-freed); err != nil {
		a.log.Warn("weekly orphan scan: recording the result failed", "err", err)
	}
	if a.act != nil && (len(found) > 0) {
		e := activity.Event{Type: "storage.orphan_scan", Source: activity.SourceStorage, Level: activity.LevelInfo}
		if removed > 0 {
			e.Title = fmt.Sprintf("Weekly cleanup removed %d files no job owns", removed)
			e.Detail = storage.FormatBytes(uint64(max(freed, 0))) + " freed" //nolint:gosec // clamped
		} else {
			e.Title = fmt.Sprintf("Weekly scan found %d files no job owns", left)
			e.Detail = storage.FormatBytes(uint64(max(total, 0))) + " in Settings, Storage; nothing was removed" //nolint:gosec // clamped
		}
		a.act.Emit(e)
	}
	return true
}
