package api

// Remote sources (GONZBD-226): the saved FTP, FTPS, SFTP, WebDAV and S3 servers that remote file
// downloads pull from, and their optional watched folder. The credentials of a source are secrets like
// those of the backup destinations whose clients it reuses: they are sealed in backups, never returned by
// these routes (a set one is shown as the mask, which is not encryption) and never written to a log.

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/backup/remote"
	"github.com/piwi3910/gonzo/internal/remotedl"
)

func (a *API) remoteSourceRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/remote-sources", a.listRemoteSources)
	h("POST /api/v1/remote-sources", a.createRemoteSource)
	h("POST /api/v1/remote-sources/test", a.testRemoteSource)
	h("PUT /api/v1/remote-sources/{id}", a.updateRemoteSource)
	h("DELETE /api/v1/remote-sources/{id}", a.deleteRemoteSource)
}

type remoteSourceDTO struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Kind        string         `json:"kind"`
	Config      remote.Config  `json:"config"`
	Secrets     secretsDTO     `json:"secrets"`
	MaxParallel int            `json:"max_parallel"`
	Watch       remotedl.Watch `json:"watch"`
	Location    string         `json:"location"`
	CreatedAt   time.Time      `json:"created_at"`
	UsesProxy   bool           `json:"uses_proxy"`
}

func remoteDTO(s remotedl.Source) remoteSourceDTO {
	return remoteSourceDTO{
		ID: s.ID, Name: s.Name, Kind: s.Kind, Config: s.Config, Secrets: maskedSecrets(s.Secrets), MaxParallel: s.MaxParallel,
		Watch: s.Watch, Location: remote.Location(s.Kind, s.Config), CreatedAt: s.CreatedAt,
		UsesProxy: s.Kind == remote.KindS3 || s.Kind == remote.KindWebDAV,
	}
}

// remoteSourceBody is what the create, update and test routes read.
type remoteSourceBody struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Kind        string         `json:"kind"`
	Config      remote.Config  `json:"config"`
	Secrets     secretsDTO     `json:"secrets"`
	MaxParallel int            `json:"max_parallel"`
	Watch       remotedl.Watch `json:"watch"`
}

func (a *API) remoteSourcesOr501(w http.ResponseWriter) bool {
	if a.remoteSources == nil {
		writeErr(w, http.StatusNotImplemented, "remote sources are not available", "")
		return false
	}
	return true
}

func (a *API) remoteFail(w http.ResponseWriter, err error) {
	var fe *remote.FieldError
	switch {
	case errors.As(err, &fe):
		writeFieldErr(w, "invalid remote source", fe.Msg, fe.Field)
	case errors.Is(err, remotedl.ErrNoSource):
		writeErr(w, http.StatusNotFound, "no such remote source", "")
	default:
		a.fail(w, err)
	}
}

// build turns a request body into a source, taking the credentials the client sent back masked from the
// stored one.
func (a *API) buildRemoteSource(r *http.Request, b remoteSourceBody, id string) (remotedl.Source, error) {
	var stored remotedl.Source
	if id != "" {
		var err error
		if stored, err = a.remoteSources.Get(r.Context(), id); err != nil {
			return remotedl.Source{}, err
		}
	}
	s := remotedl.Source{
		ID: id, Name: b.Name, Kind: b.Kind, Config: b.Config, Secrets: b.Secrets.over(stored.Secrets),
		MaxParallel: b.MaxParallel, Watch: b.Watch, CreatedAt: stored.CreatedAt,
	}
	s.Config.Path = strings.TrimSpace(s.Config.Path)
	return s, nil
}

func (a *API) listRemoteSources(w http.ResponseWriter, r *http.Request) {
	if !a.remoteSourcesOr501(w) {
		return
	}
	ss, err := a.remoteSources.List(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	out := make([]remoteSourceDTO, 0, len(ss))
	for _, s := range ss {
		out = append(out, remoteDTO(s))
	}
	writeJSON(w, http.StatusOK, struct {
		Sources []remoteSourceDTO `json:"sources"`
		Kinds   []string          `json:"kinds"`
	}{out, remote.TreeKinds})
}

func (a *API) saveRemoteSource(w http.ResponseWriter, r *http.Request, id string, status int, action string) {
	if !a.remoteSourcesOr501(w) {
		return
	}
	var body remoteSourceBody
	if !decodeBody(w, r, &body) {
		return
	}
	s, err := a.buildRemoteSource(r, body, id)
	if err == nil && s.Kind == remote.KindSFTP && s.Config.HostKey == "" {
		err = &remote.FieldError{Field: "host_key", Msg: "test the connection first, and keep the host key it shows: it is pinned so a different server is refused"}
	}
	if err == nil {
		err = a.remoteSources.Save(r.Context(), &s)
	}
	if err != nil {
		a.remoteFail(w, err)
		return
	}
	a.probes.forget("remote:" + s.ID)
	a.note(r, "settings.remote_source", "settings", "info", "Remote source "+action, s.Name)
	got, err := a.remoteSources.Get(r.Context(), s.ID)
	if err != nil {
		a.remoteFail(w, err)
		return
	}
	writeJSON(w, status, remoteDTO(got))
}

func (a *API) createRemoteSource(w http.ResponseWriter, r *http.Request) {
	a.saveRemoteSource(w, r, "", http.StatusCreated, "added")
}

func (a *API) updateRemoteSource(w http.ResponseWriter, r *http.Request) {
	a.saveRemoteSource(w, r, r.PathValue("id"), http.StatusOK, "changed")
}

func (a *API) deleteRemoteSource(w http.ResponseWriter, r *http.Request) {
	if !a.remoteSourcesOr501(w) {
		return
	}
	id := r.PathValue("id")
	s, err := a.remoteSources.Get(r.Context(), id)
	if err == nil {
		err = a.remoteSources.Delete(r.Context(), id)
	}
	a.probes.forget("remote:" + id)
	if err != nil {
		a.remoteFail(w, err)
		return
	}
	a.note(r, "settings.remote_source", "settings", "info", "Remote source removed", s.Name)
	writeJSON(w, http.StatusOK, struct {
		Deleted string `json:"deleted"`
	}{id})
}

// testRemoteSource checks access to the source described by the body (not stored): it connects, lists
// the folder the source names and, when a folder is watched, that one too. For SFTP it reports the host
// key the server presented, which the client keeps to pin; for TLS the certificate fingerprint. Nothing
// is written or deleted on the server.
func (a *API) testRemoteSource(w http.ResponseWriter, r *http.Request) {
	if !a.remoteSourcesOr501(w) {
		return
	}
	var body remoteSourceBody
	if !decodeBody(w, r, &body) {
		return
	}
	s, err := a.buildRemoteSource(r, body, body.ID)
	if err != nil {
		a.remoteFail(w, err)
		return
	}
	if s.Name == "" {
		s.Name = "test" // a connection test needs no name
	}
	if err := s.Validate(); err != nil {
		a.remoteFail(w, err)
		return
	}
	observed := map[string]string{}
	var env remote.Env
	if a.remoteEnv != nil {
		env = a.remoteEnv()
	}
	env.AcceptUnpinned = true
	env.Observed = func(kind, fp string) { observed[kind] = fp }
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	steps := testSteps(ctx, s, env, remotedl.OpenVia(a.tlsPolicy))
	ok := len(steps) > 0
	for _, st := range steps {
		ok = ok && st.OK
	}
	if body.ID != "" {
		// Only the test of the stored source says anything about it, not one of an edit not yet saved.
		if stored, err := a.remoteSources.Get(r.Context(), body.ID); err == nil && sameRemote(s, stored) {
			a.probes.record("remote:"+body.ID, ok)
		}
	}
	hostKeyMatches := s.Config.HostKey == "" || observed[remote.ObservedHostKey] == "" ||
		strings.TrimPrefix(s.Config.HostKey, "SHA256:") == strings.TrimPrefix(observed[remote.ObservedHostKey], "SHA256:")
	writeJSON(w, http.StatusOK, struct {
		OK          bool          `json:"ok"`
		Steps       []remote.Step `json:"steps"`
		HostKey     string        `json:"host_key,omitempty"`
		Certificate string        `json:"certificate,omitempty"`
		Pinned      bool          `json:"host_key_matches_pin"`
	}{ok, steps, observed[remote.ObservedHostKey], observed[remote.ObservedCert], hostKeyMatches})
}

func testSteps(ctx context.Context, s remotedl.Source, env remote.Env, open func(context.Context, string, remote.Config, remote.Secrets, remote.Env) (remote.Tree, error)) []remote.Step {
	scrub := func(err error) string { return remotedl.Scrub(err, s.Secrets).Error() }
	tr, err := open(ctx, s.Kind, s.Config, s.Secrets, env)
	if err != nil {
		return []remote.Step{{Name: "connect", Error: scrub(err)}}
	}
	defer func() { _ = tr.Close() }()
	steps := []remote.Step{{Name: "connect", OK: true}}
	if _, err := tr.List(ctx, ""); err != nil {
		return append(steps, remote.Step{Name: "list", Error: scrub(err)})
	}
	steps = append(steps, remote.Step{Name: "list", OK: true})
	if s.Watch.Enabled {
		if _, err := tr.List(ctx, s.Watch.Path); err != nil {
			return append(steps, remote.Step{Name: "watch", Error: scrub(err)})
		}
		steps = append(steps, remote.Step{Name: "watch", OK: true})
	}
	return steps
}
