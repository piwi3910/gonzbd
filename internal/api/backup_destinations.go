package api

// Backup destinations (GONZBD-213): places the backups are copied to after
// they are written locally. The credentials of a destination are secrets:
// they are sealed in backups, never returned by these routes (a set one is
// shown as the mask) and never written to a log.

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/backup"
	"github.com/piwi3910/gonzbd/internal/backup/remote"
)

func (a *API) destinationRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/backup-destinations", a.listDestinations)
	h("POST /api/v1/backup-destinations", a.createDestination)
	h("POST /api/v1/backup-destinations/test", a.testDestination)
	h("PUT /api/v1/backup-destinations/{id}", a.updateDestination)
	h("DELETE /api/v1/backup-destinations/{id}", a.deleteDestination)
	h("POST /api/v1/backup-destinations/{id}/upload", a.uploadToDestination)
	h("GET /api/v1/backup-destinations/{id}/backups", a.listDestinationBackups)
	h("POST /api/v1/backup-destinations/{id}/backups/{name}/fetch", a.fetchDestinationBackup)
}

// secretsDTO carries the credentials in a request and, masked, in a response.
type secretsDTO struct {
	Password      string `json:"password"`
	PrivateKey    string `json:"private_key"`
	KeyPassphrase string `json:"key_passphrase"`
	SecretKey     string `json:"secret_key"`
}

func maskOne(v string) string {
	if v == "" {
		return ""
	}
	return backup.MaskedSecret
}

func maskedSecrets(s remote.Secrets) secretsDTO {
	return secretsDTO{maskOne(s.Password), maskOne(s.PrivateKey), maskOne(s.KeyPassphrase), maskOne(s.SecretKey)}
}

// keep returns the stored value when the client sent the mask back, and what
// the client sent otherwise (an empty value clears it).
func keep(sent, stored string) string {
	if sent == backup.MaskedSecret {
		return stored
	}
	return sent
}

func (s secretsDTO) over(stored remote.Secrets) remote.Secrets {
	return remote.Secrets{
		Password:      keep(s.Password, stored.Password),
		PrivateKey:    keep(s.PrivateKey, stored.PrivateKey),
		KeyPassphrase: keep(s.KeyPassphrase, stored.KeyPassphrase),
		SecretKey:     keep(s.SecretKey, stored.SecretKey),
	}
}

type destinationDTO struct {
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	Kind          string        `json:"kind"`
	Enabled       bool          `json:"enabled"`
	BeforeUpgrade bool          `json:"before_upgrade"`
	KeepCount     int           `json:"keep_count"`
	KeepDays      int           `json:"keep_days"`
	Config        remote.Config `json:"config"`
	Secrets       secretsDTO    `json:"secrets"`
	Location      string        `json:"location"`
	CreatedAt     time.Time     `json:"created_at"`
	Last          backup.Result `json:"last"`
	Proxy         bool          `json:"uses_proxy"`
}

func destDTO(d backup.Destination) destinationDTO {
	return destinationDTO{
		ID: d.ID, Name: d.Name, Kind: d.Kind, Enabled: d.Enabled, BeforeUpgrade: d.BeforeUpgrade,
		KeepCount: d.KeepCount, KeepDays: d.KeepDays, Config: d.Config, Secrets: maskedSecrets(d.Secrets),
		Location: remote.Location(d.Kind, d.Config), CreatedAt: d.CreatedAt, Last: d.Last,
		Proxy: d.Kind == remote.KindS3 || d.Kind == remote.KindWebDAV,
	}
}

// destinationBody is what the create, update and test routes read.
type destinationBody struct {
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	Kind          string        `json:"kind"`
	Enabled       *bool         `json:"enabled"`
	BeforeUpgrade bool          `json:"before_upgrade"`
	KeepCount     int           `json:"keep_count"`
	KeepDays      int           `json:"keep_days"`
	Config        remote.Config `json:"config"`
	Secrets       secretsDTO    `json:"secrets"`
}

func (a *API) destinationsOr501(w http.ResponseWriter) bool {
	if a.destinations == nil || a.uploader == nil || a.backups == nil {
		writeErr(w, http.StatusNotImplemented, "backup destinations are not available", "")
		return false
	}
	return true
}

func (a *API) destFail(w http.ResponseWriter, err error) {
	var fe *remote.FieldError
	var fo *backup.FolderError
	switch {
	case errors.As(err, &fe):
		writeFieldErr(w, "invalid destination", fe.Msg, fe.Field)
	case errors.As(err, &fo):
		writeFieldErr(w, "invalid destination", fo.Reason, "path")
	case errors.Is(err, backup.ErrNoDestination):
		writeErr(w, http.StatusNotFound, "no such destination", "")
	case errors.Is(err, backup.ErrBadName):
		writeErr(w, http.StatusBadRequest, "invalid backup name", "")
	default:
		// The error text is scrubbed of the destination's credentials where it is made.
		a.log.Warn("api: backup destination operation failed", "err", err)
		writeErr(w, http.StatusBadGateway, "the destination could not be reached", err.Error())
	}
}

func (a *API) listDestinations(w http.ResponseWriter, r *http.Request) {
	if !a.destinationsOr501(w) {
		return
	}
	ds, err := a.destinations.List(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	out := make([]destinationDTO, 0, len(ds))
	for _, d := range ds {
		out = append(out, destDTO(d))
	}
	writeJSON(w, http.StatusOK, struct {
		Destinations []destinationDTO `json:"destinations"`
		Kinds        []string         `json:"kinds"`
	}{out, remote.Kinds})
}

// build turns a request body into a destination, taking the credentials the
// client sent back masked from the stored one.
func (a *API) build(r *http.Request, b destinationBody, id string) (backup.Destination, error) {
	var stored backup.Destination
	if id != "" {
		var err error
		if stored, err = a.destinations.Get(r.Context(), id); err != nil {
			return backup.Destination{}, err
		}
	}
	d := backup.Destination{
		ID: id, Name: b.Name, Kind: b.Kind, Enabled: b.Enabled == nil || *b.Enabled,
		BeforeUpgrade: b.BeforeUpgrade, KeepCount: b.KeepCount, KeepDays: b.KeepDays, Config: b.Config,
		Secrets: b.Secrets.over(stored.Secrets), CreatedAt: stored.CreatedAt,
	}
	d.Config.Path = strings.TrimSpace(d.Config.Path)
	if d.Kind == remote.KindFolder {
		if err := a.backups.CheckDestinationFolder(d.Config.Path); err != nil {
			return d, err
		}
	}
	return d, nil
}

func (a *API) createDestination(w http.ResponseWriter, r *http.Request) {
	if !a.destinationsOr501(w) {
		return
	}
	var body destinationBody
	if !decodeBody(w, r, &body) {
		return
	}
	d, err := a.build(r, body, "")
	if err == nil && d.Kind == remote.KindSFTP && d.Config.HostKey == "" {
		err = &remote.FieldError{Field: "host_key", Msg: "test the connection first, and keep the host key it shows: it is pinned so a different server is refused"}
	}
	if err == nil {
		err = a.destinations.Save(r.Context(), &d)
	}
	if err != nil {
		a.destFail(w, err)
		return
	}
	a.auditBackup(r, "backup.destination.create", d.Name)
	a.uploader.Kick()
	writeJSON(w, http.StatusCreated, destDTO(d))
}

func (a *API) updateDestination(w http.ResponseWriter, r *http.Request) {
	if !a.destinationsOr501(w) {
		return
	}
	var body destinationBody
	if !decodeBody(w, r, &body) {
		return
	}
	d, err := a.build(r, body, r.PathValue("id"))
	if err == nil && d.Kind == remote.KindSFTP && d.Config.HostKey == "" {
		err = &remote.FieldError{Field: "host_key", Msg: "test the connection first, and keep the host key it shows: it is pinned so a different server is refused"}
	}
	if err == nil {
		err = a.destinations.Save(r.Context(), &d)
	}
	if err != nil {
		a.destFail(w, err)
		return
	}
	a.auditBackup(r, "backup.destination.update", d.Name)
	a.uploader.Kick()
	got, err := a.destinations.Get(r.Context(), d.ID)
	if err != nil {
		a.destFail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, destDTO(got))
}

func (a *API) deleteDestination(w http.ResponseWriter, r *http.Request) {
	if !a.destinationsOr501(w) {
		return
	}
	id := r.PathValue("id")
	d, err := a.destinations.Get(r.Context(), id)
	if err == nil {
		err = a.destinations.Delete(r.Context(), id)
	}
	if err != nil {
		a.destFail(w, err)
		return
	}
	a.auditBackup(r, "backup.destination.delete", d.Name)
	writeJSON(w, http.StatusOK, struct {
		Deleted string `json:"deleted"`
	}{id})
}

// testDestination writes, reads back and deletes a probe file on the
// destination described by the body (not stored). For SFTP it reports the
// host key the server presented, which the client keeps to pin; for TLS it
// reports the certificate fingerprint.
func (a *API) testDestination(w http.ResponseWriter, r *http.Request) {
	if !a.destinationsOr501(w) {
		return
	}
	var body destinationBody
	if !decodeBody(w, r, &body) {
		return
	}
	d, err := a.build(r, body, body.ID)
	if err != nil {
		a.destFail(w, err)
		return
	}
	steps, observed, err := a.uploader.Test(r.Context(), d)
	if err != nil {
		a.destFail(w, err)
		return
	}
	ok := len(steps) > 0
	for _, s := range steps {
		ok = ok && s.OK
	}
	hostKeyMatches := d.Config.HostKey == "" || observed[remote.ObservedHostKey] == "" ||
		strings.TrimPrefix(d.Config.HostKey, "SHA256:") == strings.TrimPrefix(observed[remote.ObservedHostKey], "SHA256:")
	writeJSON(w, http.StatusOK, struct {
		OK          bool          `json:"ok"`
		Steps       []remote.Step `json:"steps"`
		HostKey     string        `json:"host_key,omitempty"`
		Certificate string        `json:"certificate,omitempty"`
		Pinned      bool          `json:"host_key_matches_pin"`
	}{ok, steps, observed[remote.ObservedHostKey], observed[remote.ObservedCert], hostKeyMatches})
}

// uploadToDestination queues the upload of one local backup (the newest when
// none is named) to a destination, whether or not it was sent before.
func (a *API) uploadToDestination(w http.ResponseWriter, r *http.Request) {
	if !a.destinationsOr501(w) {
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if r.ContentLength != 0 && !decodeBody(w, r, &body) {
		return
	}
	d, err := a.destinations.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.destFail(w, err)
		return
	}
	if body.Name != "" {
		if _, err := a.backups.Path(body.Name); err != nil {
			a.backupFail(w, err)
			return
		}
	} else if items, err := a.backups.List(); err != nil || len(items) == 0 {
		writeErr(w, http.StatusConflict, "there is no backup to upload yet", "Back up now makes one.")
		return
	}
	a.uploader.UploadNow(d.ID, body.Name)
	a.auditBackup(r, "backup.destination.upload", d.Name)
	writeJSON(w, http.StatusAccepted, struct {
		Queued bool `json:"queued"`
	}{true})
}

func (a *API) listDestinationBackups(w http.ResponseWriter, r *http.Request) {
	if !a.destinationsOr501(w) {
		return
	}
	items, err := a.uploader.ListRemote(r.Context(), r.PathValue("id"))
	if err != nil {
		a.destFail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Backups []backup.RemoteItem `json:"backups"`
	}{items})
}

// fetchDestinationBackup copies a backup from a destination into the local
// backup folder. The restore itself is the normal one (POST
// /api/v1/backups/{name}/restore).
func (a *API) fetchDestinationBackup(w http.ResponseWriter, r *http.Request) {
	if !a.destinationsOr501(w) {
		return
	}
	it, err := a.uploader.Fetch(r.Context(), r.PathValue("id"), r.PathValue("name"))
	if err != nil {
		a.destFail(w, err)
		return
	}
	a.auditBackup(r, "backup.destination.fetch", it.Name)
	writeJSON(w, http.StatusOK, it)
}
