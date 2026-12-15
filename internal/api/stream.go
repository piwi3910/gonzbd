package api

import (
	"errors"
	"mime"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/auth"
	"github.com/piwi3910/gonzbd/internal/stream"
)

// Streaming a job's media files while they download (GONZBD-205).
//
// GET /api/v1/jobs/{id}/stream lists the files that can be played, GET (and HEAD)
// /api/v1/jobs/{id}/stream/file?name= serves one with range requests, and
// GET /api/v1/jobs/{id}/stream-link and /stream-playlist make a signed, expiring link to
// one for a player that cannot send a credential. A session, a token or key with the stream
// scope (or more), or the signed link itself opens the file endpoint; see package auth.

func (a *API) streamRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/jobs/{id}/stream", a.streamList)
	h("GET /api/v1/jobs/{id}/stream/file", a.streamFile)
	h("GET /api/v1/jobs/{id}/stream-link", a.streamLink)
	h("GET /api/v1/jobs/{id}/stream-playlist", a.streamPlaylist)
}

func (a *API) streamReady(w http.ResponseWriter) bool {
	if a.stream == nil {
		writeErr(w, http.StatusNotImplemented, "streaming is not available", "")
		return false
	}
	return true
}

// streamList serves GET /api/v1/jobs/{id}/stream.
func (a *API) streamList(w http.ResponseWriter, r *http.Request) {
	if !a.streamReady(w) {
		return
	}
	l, err := a.stream.List(r.Context(), r.PathValue("id"))
	if err != nil {
		a.streamFail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, l)
}

// streamFile serves GET and HEAD /api/v1/jobs/{id}/stream/file.
func (a *API) streamFile(w http.ResponseWriter, r *http.Request) {
	if !a.streamReady(w) {
		return
	}
	a.stream.Serve(w, r, r.PathValue("id"), r.URL.Query().Get("name"))
}

func (a *API) streamFail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, stream.ErrNotFound):
		writeErr(w, http.StatusNotFound, "job not found", "")
	default:
		a.fail(w, err)
	}
}

// streamLinkDTO is the answer of GET /api/v1/jobs/{id}/stream-link.
type streamLinkDTO struct {
	Name string `json:"name"`
	// URL is the signed link as a path of this server (it starts with the base URL, if any);
	// AbsoluteURL is the same with the address of this server in front, for a player on
	// another machine; PlaylistURL downloads a one-entry .m3u that points at it.
	URL         string `json:"url"`
	AbsoluteURL string `json:"absolute_url"`
	PlaylistURL string `json:"playlist_url"`
	ExpiresAt   string `json:"expires_at"`
}

// mintLink makes the signed link for the file of the request. ok is false when the
// response has been written.
func (a *API) mintLink(w http.ResponseWriter, r *http.Request) (dto streamLinkDTO, ok bool) {
	if !a.streamReady(w) {
		return dto, false
	}
	if a.streamSigner == nil {
		writeErr(w, http.StatusNotImplemented, "signed links are not available", "")
		return dto, false
	}
	q := r.URL.Query()
	name := q.Get("name")
	if err := stream.CheckName(name); err != nil {
		if errors.Is(err, stream.ErrUnsupported) {
			writeErr(w, http.StatusUnsupportedMediaType, "only media files can be streamed", "")
		} else {
			writeErr(w, http.StatusBadRequest, "invalid file name", "")
		}
		return dto, false
	}
	ttl := time.Duration(0)
	if v := q.Get("ttl_seconds"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < int(auth.StreamLinkMinTTL/time.Second) || n > int(auth.StreamLinkMaxTTL/time.Second) {
			writeErr(w, http.StatusBadRequest, "invalid ttl_seconds",
				"ttl_seconds must be "+strconv.Itoa(int(auth.StreamLinkMinTTL/time.Second))+".."+strconv.Itoa(int(auth.StreamLinkMaxTTL/time.Second)))
			return dto, false
		}
		ttl = time.Duration(n) * time.Second
	}
	id := r.PathValue("id")
	if _, err := a.jobs.Get(r.Context(), id); err != nil {
		a.fail(w, err)
		return dto, false
	}
	exp, sig := a.streamSigner.Sign(id, name, ttl)
	base := a.runtime.BaseURL
	path := base + "/api/v1/jobs/" + url.PathEscape(id)
	v := url.Values{"name": {name}, "exp": {strconv.FormatInt(exp, 10)}, "sig": {sig}}
	dto = streamLinkDTO{
		Name:      name,
		URL:       path + "/stream/file?" + v.Encode(),
		ExpiresAt: time.Unix(exp, 0).UTC().Format(time.RFC3339),
	}
	dto.AbsoluteURL = a.origin(r) + dto.URL
	dto.PlaylistURL = path + "/stream-playlist?" + url.Values{"name": {name}, "ttl_seconds": {strconv.Itoa(int(clampedSeconds(ttl)))}}.Encode()
	return dto, true
}

// clampedSeconds is the lifetime a link gets for a requested ttl, in seconds.
func clampedSeconds(ttl time.Duration) int64 { return int64(auth.ClampTTL(ttl) / time.Second) }

// origin is scheme://host[:port] of this server: the configured public address, else the
// one the request came to.
func (a *API) origin(r *http.Request) string {
	if p := strings.TrimRight(a.runtime.PublicURL, "/"); p != "" {
		return p
	}
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

// streamLink serves GET /api/v1/jobs/{id}/stream-link.
func (a *API) streamLink(w http.ResponseWriter, r *http.Request) {
	dto, ok := a.mintLink(w, r)
	if !ok {
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, dto)
}

// streamPlaylist serves GET /api/v1/jobs/{id}/stream-playlist: an .m3u with one entry, the
// signed link, that VLC and most players open.
func (a *API) streamPlaylist(w http.ResponseWriter, r *http.Request) {
	dto, ok := a.mintLink(w, r)
	if !ok {
		return
	}
	title := strings.Map(func(c rune) rune {
		if c < ' ' || c == 0x7f {
			return ' '
		}
		return c
	}, filepath.Base(dto.Name))
	h := w.Header()
	h.Set("Content-Type", "audio/x-mpegurl")
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": strings.TrimSuffix(title, filepath.Ext(title)) + ".m3u"}))
	_, _ = w.Write([]byte("#EXTM3U\n#EXTINF:-1," + title + "\n" + dto.AbsoluteURL + "\n"))
}
