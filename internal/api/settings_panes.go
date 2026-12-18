package api

// The routes behind the Settings panes (GONZBD-137): the storage check, the
// post-processing and watched folder settings, and the clients seen on the
// SABnzbd API. Backups are in backups.go.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/settings"
	"github.com/piwi3910/gonzbd/internal/storage"
	"github.com/piwi3910/gonzbd/internal/unwanted"
)

func (a *API) settingsPaneRoutes(h func(string, http.HandlerFunc)) {
	h("POST /api/v1/storage/check", a.checkStorage)
	h("GET /api/v1/settings/postprocess", a.getPostProcess)
	h("PUT /api/v1/settings/postprocess", a.putPostProcess)
	h("GET /api/v1/settings/postprocess/passwords", a.revealPasswordList)
	h("GET /api/v1/settings/watch", a.getWatch)
	h("PUT /api/v1/settings/watch", a.putWatch)
	h("POST /api/v1/watch/scan", a.scanWatch)
	h("GET /api/v1/integrations/clients", a.listClients)
	a.backupRoutes(h)
}

func decodeBody(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return false
	}
	return true
}

// ---- storage check ----

type storageCheckDTO struct {
	storage.CheckResult
	// SameFilesystemAsIncomplete and ...AsComplete say whether a move
	// between the folder and the incomplete or complete directory is a
	// rename; null when either side could not be looked at.
	SameFilesystemAsIncomplete *bool `json:"same_filesystem_as_incomplete"`
	SameFilesystemAsComplete   *bool `json:"same_filesystem_as_complete"`
}

// checkStorage reports whether a folder exists, is writable and how much
// room it has, without creating or writing anything.
func (a *API) checkStorage(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Path string `json:"path"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	if err := storage.ValidateCheckPath(body.Path); err != nil {
		writeFieldErr(w, "invalid path", err.Error(), "path")
		return
	}
	res := storage.Check(strings.TrimSpace(body.Path), a.complete())
	dto := storageCheckDTO{CheckResult: res}
	same := func(other string) *bool {
		if res.Anchor == "" || other == "" {
			return nil
		}
		ok, err := storage.SameFilesystem(res.Anchor, other)
		if err != nil {
			return nil
		}
		return &ok
	}
	dto.SameFilesystemAsIncomplete = same(a.incomplete())
	dto.SameFilesystemAsComplete = same(a.complete())
	a.noteStorageChecked(r.Context(), res.Resolved, res.Writable && res.Error == "") // GONZBD-140
	writeJSON(w, http.StatusOK, dto)
}

// ---- post-processing ----

func (a *API) getPostProcess(w http.ResponseWriter, r *http.Request) {
	if a.settings == nil {
		writeErr(w, http.StatusNotImplemented, "settings are not available", "")
		return
	}
	p, err := a.settings.PostProcess(r.Context(), a.directUnpackDefault)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a.postProcessView(p))
}

func (a *API) putPostProcess(w http.ResponseWriter, r *http.Request) {
	if a.settings == nil {
		writeErr(w, http.StatusNotImplemented, "settings are not available", "")
		return
	}
	// A field the body leaves out keeps its stored value.
	p, err := a.settings.PostProcess(r.Context(), a.directUnpackDefault)
	if err != nil {
		a.fail(w, err)
		return
	}
	var body struct {
		HealthCheckOnIntake  *bool     `json:"health_check_on_intake"`
		SampleRate           *float64  `json:"sample_rate"`
		FailEarlyThreshold   *float64  `json:"fail_early_threshold"`
		IncompleteAction     *string   `json:"incomplete_action"`
		DirectUnpack         *bool     `json:"direct_unpack"`
		DirectUnpackArchives *bool     `json:"direct_unpack_archives"`
		Deobfuscate          *bool     `json:"deobfuscate"`
		DeobfuscateSkipExt   *string   `json:"deobfuscate_skip_ext"`
		RemoveSamples        *bool     `json:"remove_samples"`
		HardLink             *bool     `json:"hardlink"`
		SampleMin            *int      `json:"sample_min"`     // read-only: accepted and ignored
		PasswordCount        *int      `json:"password_count"` // read-only: accepted and ignored
		PasswordAttempts     *int      `json:"password_attempts"`
		UnwantedMode         *string   `json:"unwanted_mode"`
		UnwantedExtensions   *[]string `json:"unwanted_extensions"`
		UnwantedAction       *string   `json:"unwanted_action"`
		EncryptedAction      *string   `json:"encrypted_action"`
		DuplicateAction      *string   `json:"duplicate_action"`
		// Passwords replaces the password list (GONZBD-174); left out keeps it.
		Passwords *[]string `json:"passwords"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	if body.PasswordAttempts != nil {
		p.PasswordAttempts = *body.PasswordAttempts
	}
	if body.UnwantedMode != nil {
		p.UnwantedMode = *body.UnwantedMode
	}
	if body.UnwantedExtensions != nil {
		p.UnwantedExtensions = *body.UnwantedExtensions
	}
	if body.UnwantedAction != nil {
		p.UnwantedAction = *body.UnwantedAction
	}
	if body.EncryptedAction != nil {
		p.EncryptedAction = *body.EncryptedAction
	}
	if body.DuplicateAction != nil {
		p.DuplicateAction = *body.DuplicateAction
	}
	var list []string
	if body.Passwords != nil {
		var err error
		if list, err = settings.CleanPasswords(*body.Passwords); err != nil {
			writeFieldErr(w, "invalid passwords", err.Error(), "passwords")
			return
		}
	}
	if body.HealthCheckOnIntake != nil {
		p.HealthCheckOnIntake = *body.HealthCheckOnIntake
	}
	if body.SampleRate != nil {
		p.SampleRate = *body.SampleRate
	}
	if body.FailEarlyThreshold != nil {
		p.FailEarlyThreshold = *body.FailEarlyThreshold
	}
	if body.IncompleteAction != nil {
		p.IncompleteAction = *body.IncompleteAction
	}
	if body.DirectUnpack != nil {
		p.DirectUnpack = *body.DirectUnpack
	}
	if body.DirectUnpackArchives != nil {
		p.DirectUnpackArchives = *body.DirectUnpackArchives
	}
	if body.Deobfuscate != nil {
		p.Deobfuscate = *body.Deobfuscate
	}
	if body.DeobfuscateSkipExt != nil {
		p.DeobfuscateSkipExt = *body.DeobfuscateSkipExt
	}
	if body.RemoveSamples != nil {
		p.RemoveSamples = *body.RemoveSamples
	}
	if body.HardLink != nil {
		p.HardLink = *body.HardLink
	}
	if field, msg := p.Validate(); field != "" {
		writeFieldErr(w, "invalid "+strings.ReplaceAll(field, "_", " "), msg, field)
		return
	}
	if body.HardLink != nil && *body.HardLink {
		// Refused with the reason, as saving the switch could never take effect.
		if err := a.hardLinkRefusal(""); err != nil {
			writeFieldErr(w, "hard links are not possible", err.Error(), "hardlink")
			return
		}
	}
	p.UnwantedExtensions = unwanted.Clean(p.UnwantedExtensions)
	if err := a.settings.SetPostProcess(r.Context(), p); err != nil {
		a.fail(w, err)
		return
	}
	if body.Passwords != nil {
		if err := a.settings.SetPasswords(r.Context(), list); err != nil {
			a.fail(w, err)
			return
		}
		a.log.Info("password list replaced", "passwords", len(list), "actor", "user")
		p.PasswordCount = len(list)
	}
	writeJSON(w, http.StatusOK, a.postProcessView(p))
}

// ---- watched folder ----

type watchDTO struct {
	Path string `json:"path"`
	// Source is where the folder comes from: "settings" (stored here),
	// "config" (GONZBD_WATCH_DIR or the config file) or "" for none.
	Source                string             `json:"source"`
	IntervalSeconds       int                `json:"interval_seconds"`
	CategoryFromSubfolder bool               `json:"category_from_subfolder"`
	Enabled               bool               `json:"enabled"`
	LastScan              *intake.ScanResult `json:"last_scan"`
	ScannedAt             *time.Time         `json:"scanned_at"`
}

// EffectiveWatch resolves the watched folder: the stored setting wins, even
// an empty one (which disables watching); without one the configured folder
// applies. source is "settings", "config" or "".
func EffectiveWatch(ctx context.Context, sets *settings.Store, configDir string) (intake.WatchSettings, string, error) {
	w, err := sets.Watch(ctx)
	if err != nil {
		return intake.WatchSettings{}, "", err
	}
	s := intake.WatchSettings{
		Path: w.Path, Interval: time.Duration(w.IntervalSeconds) * time.Second, CategoryFromSubfolder: w.CategoryFromSubfolder,
	}
	switch {
	case w.Set && w.Path != "":
		return s, "settings", nil
	case w.Set:
		return s, "", nil
	case configDir != "":
		s.Path = configDir
		return s, "config", nil
	}
	return s, "", nil
}

func (a *API) watchView(ctx context.Context) (watchDTO, error) {
	s, source, err := EffectiveWatch(ctx, a.settings, a.configWatchDir)
	if err != nil {
		return watchDTO{}, err
	}
	d := watchDTO{
		Path: s.Path, Source: source, IntervalSeconds: int(s.Interval / time.Second),
		CategoryFromSubfolder: s.CategoryFromSubfolder, Enabled: s.Path != "",
	}
	if a.watch != nil {
		last, scanned := a.watch.Last()
		d.LastScan = last
		if !scanned.IsZero() {
			d.ScannedAt = &scanned
		}
	}
	return d, nil
}

func (a *API) getWatch(w http.ResponseWriter, r *http.Request) {
	if a.settings == nil {
		writeErr(w, http.StatusNotImplemented, "settings are not available", "")
		return
	}
	d, err := a.watchView(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (a *API) putWatch(w http.ResponseWriter, r *http.Request) {
	if a.settings == nil {
		writeErr(w, http.StatusNotImplemented, "settings are not available", "")
		return
	}
	cur, err := a.settings.Watch(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	var body struct {
		Path                  *string `json:"path"`
		IntervalSeconds       *int    `json:"interval_seconds"`
		CategoryFromSubfolder *bool   `json:"category_from_subfolder"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	if body.Path != nil {
		cur.Path = strings.TrimSpace(*body.Path)
		cur.Set = true
	}
	if body.IntervalSeconds != nil {
		cur.IntervalSeconds = *body.IntervalSeconds
	}
	if body.CategoryFromSubfolder != nil {
		cur.CategoryFromSubfolder = *body.CategoryFromSubfolder
	}
	if cur.IntervalSeconds < 1 || cur.IntervalSeconds > 3600 {
		writeFieldErr(w, "invalid interval", "scan every 1 to 3600 seconds", "interval_seconds")
		return
	}
	if cur.Path != "" {
		if err := storage.ValidateCheckPath(cur.Path); err != nil {
			writeFieldErr(w, "invalid folder", err.Error(), "path")
			return
		}
		if !strings.HasPrefix(cur.Path, "/") {
			writeFieldErr(w, "invalid folder", "use an absolute path", "path")
			return
		}
		if err := storage.ValidateDir(cur.Path, storage.ValidateOptions{MustExist: true}); err != nil {
			writeFieldErr(w, "invalid folder", err.Error(), "path")
			return
		}
	}
	if err := a.settings.SetWatch(r.Context(), cur); err != nil {
		a.fail(w, err)
		return
	}
	if a.watch != nil {
		s, _, err := EffectiveWatch(r.Context(), a.settings, a.configWatchDir)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.watch.Apply(s)
	}
	d, err := a.watchView(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

// scanWatch scans the watched folder now.
func (a *API) scanWatch(w http.ResponseWriter, r *http.Request) {
	if a.watch == nil {
		writeErr(w, http.StatusNotImplemented, "the watched folder is not available", "")
		return
	}
	res, err := a.watch.Scan(r.Context())
	switch {
	case errors.Is(err, intake.ErrNotWatching):
		writeErr(w, http.StatusConflict, "no folder is watched", "set a watched folder first")
	case err != nil:
		a.log.Warn("api: scanning the watched folder", "err", err)
		writeErr(w, http.StatusInternalServerError, "the scan failed", "")
	default:
		writeJSON(w, http.StatusOK, res)
	}
}

// ---- clients seen on the SABnzbd API ----

// clientWindowHours is the span the UI calls "seen recently".
const clientWindowHours = 24

func (a *API) listClients(w http.ResponseWriter, r *http.Request) {
	if a.clients == nil {
		writeJSON(w, http.StatusOK, struct {
			Clients     []struct{} `json:"clients"`
			WindowHours int        `json:"window_hours"`
		}{[]struct{}{}, clientWindowHours})
		return
	}
	list, err := a.clients.List(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Clients     any `json:"clients"`
		WindowHours int `json:"window_hours"`
	}{list, clientWindowHours})
}
