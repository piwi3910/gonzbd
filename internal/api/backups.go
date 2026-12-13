package api

import (
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/audit"
	"github.com/piwi3910/gonzbd/internal/backup"
	"github.com/piwi3910/gonzbd/internal/settings"
)

func (a *API) backupRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/backups", a.listBackups)
	h("POST /api/v1/backups", a.createBackup)
	h("GET /api/v1/backups/{name}", a.downloadBackup)
	h("DELETE /api/v1/backups/{name}", a.deleteBackup)
	h("POST /api/v1/backups/{name}/restore", a.restoreBackup)
	h("GET /api/v1/settings/backup", a.getBackupSettings)
	h("PUT /api/v1/settings/backup", a.putBackupSettings)
}

// backups returns the backup service or answers 501.
func (a *API) backupService(w http.ResponseWriter) *backup.Service {
	if a.backups == nil {
		writeErr(w, http.StatusNotImplemented, "backups are not available", "")
	}
	return a.backups
}

func (a *API) backupFail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, backup.ErrBadName):
		writeErr(w, http.StatusBadRequest, "invalid backup name", "")
	case errors.Is(err, backup.ErrNotFound):
		writeErr(w, http.StatusNotFound, "backup not found", "")
	default:
		a.log.Error("api: backup operation failed", "err", err)
		writeErr(w, http.StatusInternalServerError, "the backup operation failed", err.Error())
	}
}

func (a *API) listBackups(w http.ResponseWriter, r *http.Request) {
	svc := a.backupService(w)
	if svc == nil {
		return
	}
	items, err := svc.List()
	if err != nil {
		a.backupFail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Backups []backup.Item `json:"backups"`
	}{items})
}

func (a *API) createBackup(w http.ResponseWriter, r *http.Request) {
	svc := a.backupService(w)
	if svc == nil {
		return
	}
	// include_secrets defaults to the stored setting (off unless turned on in
	// Settings). Secrets need a passphrase, given here and used for this
	// request only: it is never stored or logged.
	var body struct {
		IncludeSecrets *bool  `json:"include_secrets"`
		Passphrase     string `json:"passphrase"`
	}
	if r.ContentLength != 0 && !decodeBody(w, r, &body) {
		return
	}
	include := false
	if body.IncludeSecrets != nil {
		include = *body.IncludeSecrets
	} else if a.settings != nil {
		if cur, err := a.settings.BackupSchedule(r.Context()); err == nil {
			include = cur.IncludeSecrets
		}
	}
	if include && len(body.Passphrase) < backup.MinPassphrase {
		writeFieldErr(w, "a passphrase is needed", "secrets are encrypted with a passphrase of at least 8 characters that you give now; gonzbd does not store it, so keep it safe", "passphrase")
		return
	}
	it, err := svc.CreateWith(r.Context(), backup.KindManual, backup.CreateOptions{IncludeSecrets: include, Passphrase: body.Passphrase})
	if err != nil {
		a.backupFail(w, err)
		return
	}
	a.auditBackup(r, "backup.create", it.Name)
	writeJSON(w, http.StatusCreated, it)
}

// downloadBackup serves the archive. It holds the secrets of the system, so
// it is never cached and says so in a header.
func (a *API) downloadBackup(w http.ResponseWriter, r *http.Request) {
	svc := a.backupService(w)
	if svc == nil {
		return
	}
	name := r.PathValue("name")
	p, err := svc.Path(name)
	if err != nil {
		a.backupFail(w, err)
		return
	}
	f, err := os.Open(p) //nolint:gosec // the name was validated against the backup name pattern
	if err != nil {
		a.backupFail(w, backup.ErrNotFound)
		return
	}
	defer func() { _ = f.Close() }()
	fi, err := f.Stat()
	if err != nil {
		a.backupFail(w, err)
		return
	}
	secrets := string(backup.SecretsNone)
	if m, err := backup.ReadManifest(p); err == nil {
		secrets = string(m.SecretsState())
	}
	a.auditBackup(r, "backup.download", name)
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", `attachment; filename=`+strconv.Quote(name))
	w.Header().Set("Cache-Control", "no-store")
	// "true" only for an old archive that holds secrets in the clear.
	w.Header().Set("X-Gonzbd-Backup-Contains-Secrets", strconv.FormatBool(secrets == string(backup.SecretsPlain)))
	w.Header().Set("X-Gonzbd-Backup-Secrets", secrets)
	http.ServeContent(w, r, name, fi.ModTime(), f)
}

func (a *API) deleteBackup(w http.ResponseWriter, r *http.Request) {
	svc := a.backupService(w)
	if svc == nil {
		return
	}
	name := r.PathValue("name")
	if err := svc.Delete(name); err != nil {
		a.backupFail(w, err)
		return
	}
	a.auditBackup(r, "backup.delete", name)
	writeJSON(w, http.StatusOK, struct {
		Deleted string `json:"deleted"`
	}{name})
}

// restoreBackup answers the dry run the dialog shows (dry_run true) or
// applies the restore: downloads pause, a backup of the current state is
// made, the database is replaced, the queue is re-checked as at start-up and
// downloads resume if they were running.
func (a *API) restoreBackup(w http.ResponseWriter, r *http.Request) {
	svc := a.backupService(w)
	if svc == nil {
		return
	}
	var body struct {
		DryRun bool `json:"dry_run"`
		// Passphrase opens the backup's encrypted secrets. Used for this
		// request only; never stored or logged.
		Passphrase string `json:"passphrase"`
	}
	if r.ContentLength != 0 && !decodeBody(w, r, &body) {
		return
	}
	name := r.PathValue("name")
	if body.DryRun {
		p, err := svc.DryRunWith(r.Context(), name, body.Passphrase)
		if err != nil {
			a.restoreFail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, p)
		return
	}
	res, err := svc.RestoreWith(r.Context(), name, body.Passphrase)
	if err != nil {
		a.restoreFail(w, err)
		return
	}
	// The replaced database has its own audit log: the entry goes in after.
	a.auditBackup(r, "backup.restore", name)
	writeJSON(w, http.StatusOK, res)
}

// restoreFail separates a backup that cannot be restored (400) from a
// failure of the operation.
func (a *API) restoreFail(w http.ResponseWriter, err error) {
	if errors.Is(err, backup.ErrBadName) || errors.Is(err, backup.ErrNotFound) {
		a.backupFail(w, err)
		return
	}
	if errors.Is(err, backup.ErrWrongPassphrase) {
		// Nothing was changed: the restore stops before it pauses anything.
		writeFieldErr(w, "wrong passphrase", err.Error(), "passphrase")
		return
	}
	a.log.Warn("api: restore failed", "err", err)
	writeErr(w, http.StatusUnprocessableEntity, "the backup cannot be restored", err.Error())
}

func (a *API) auditBackup(r *http.Request, action, name string) {
	if a.audit == nil {
		return
	}
	who, detail := actor(r)
	if err := a.audit.Append(r.Context(), audit.Entry{Actor: who, Action: action, TargetType: "backup", TargetID: name, Detail: detail}); err != nil {
		a.log.Warn("api: audit entry not written", "action", action, "err", err)
	}
}

type backupSettingsDTO struct {
	NightlyAt string `json:"nightly_at"`
	KeepDays  int    `json:"keep_days"`
	// Folder is where backups are kept now. DefaultFolder is where they go
	// when none is chosen (<state dir>/backups).
	Folder        string `json:"folder"`
	DefaultFolder string `json:"default_folder"`
	// IncludeSecrets: a backup made on request includes the secrets,
	// encrypted with a passphrase asked for each time. Off by default.
	// Automatic backups never include them.
	IncludeSecrets bool `json:"include_secrets"`
}

func (a *API) backupSettings(cur settings.BackupSchedule) backupSettingsDTO {
	return backupSettingsDTO{
		NightlyAt: cur.NightlyAt, KeepDays: cur.KeepDays, Folder: a.backups.Dir(),
		DefaultFolder: a.backups.DefaultDir(), IncludeSecrets: cur.IncludeSecrets,
	}
}

func (a *API) getBackupSettings(w http.ResponseWriter, r *http.Request) {
	if a.settings == nil || a.backups == nil {
		writeErr(w, http.StatusNotImplemented, "backups are not available", "")
		return
	}
	b, err := a.settings.BackupSchedule(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a.backupSettings(b))
}

func (a *API) putBackupSettings(w http.ResponseWriter, r *http.Request) {
	if a.settings == nil || a.backups == nil {
		writeErr(w, http.StatusNotImplemented, "backups are not available", "")
		return
	}
	cur, err := a.settings.BackupSchedule(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	var body struct {
		NightlyAt *string `json:"nightly_at"`
		KeepDays  *int    `json:"keep_days"`
		// Folder is an absolute path; "" goes back to the default.
		Folder         *string `json:"folder"`
		IncludeSecrets *bool   `json:"include_secrets"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	if body.NightlyAt != nil {
		cur.NightlyAt = *body.NightlyAt
	}
	if body.KeepDays != nil {
		cur.KeepDays = *body.KeepDays
	}
	if body.IncludeSecrets != nil {
		cur.IncludeSecrets = *body.IncludeSecrets
	}
	if cur.NightlyAt != "" {
		if _, err := backup.ParseClock(cur.NightlyAt); err != nil {
			writeFieldErr(w, "invalid time", "use a 24 hour time like 02:30, or leave it empty for no automatic backups", "nightly_at")
			return
		}
	}
	if cur.KeepDays < 1 || cur.KeepDays > 3650 {
		writeFieldErr(w, "invalid retention", "keep automatic backups for 1 to 3650 days", "keep_days")
		return
	}
	newDir := ""
	if body.Folder != nil {
		cur.Folder = strings.TrimSpace(*body.Folder)
		newDir = cur.Folder
		if newDir == "" {
			newDir = a.backups.DefaultDir()
		}
		if newDir != a.backups.Dir() {
			if _, err := a.backups.CheckFolder(newDir); err != nil {
				var fe *backup.FolderError
				if errors.As(err, &fe) {
					writeFieldErr(w, "invalid backup folder", fe.Reason, "folder")
					return
				}
				a.fail(w, err)
				return
			}
		}
	}
	if err := a.settings.SetBackupSchedule(r.Context(), cur); err != nil {
		a.fail(w, err)
		return
	}
	if newDir != "" && newDir != a.backups.Dir() {
		if err := a.backups.SetDir(newDir); err != nil {
			a.fail(w, err)
			return
		}
		a.auditBackup(r, "backup.folder", newDir)
	}
	writeJSON(w, http.StatusOK, a.backupSettings(cur))
}
