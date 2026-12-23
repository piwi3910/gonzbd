package api

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/torrentdl"
	"github.com/piwi3910/gonzbd/internal/torrentmeta"
	"github.com/piwi3910/gonzbd/internal/unwanted"
)

// The file choice of a torrent (GONZBD-250). The add dialog shows the files of a torrent before it
// becomes a job, so the person can take some of them. POST /api/v1/torrents/preview answers the file
// tree of a .torrent file (read here, with the limits and the path rules of a submission: this is the
// authority, not the browser) or of a magnet link, whose metadata comes from the swarm through the
// torrent client and its network path, with the kill switch in force. Nothing is stored: no job, and no
// payload is fetched. Everything else that adds a torrent (the API without a choice, Sonarr and Radarr,
// feeds, Torznab grabs) never calls this: it takes every file the unwanted-extension rules do not
// refuse.

func (a *API) torrentFilesRoutes(h func(string, http.HandlerFunc)) {
	h("POST /api/v1/torrents/preview", a.previewTorrent)
}

// TorrentLookup is what the API needs of the torrent downloader to list the files of a magnet link.
type TorrentLookup interface {
	Metadata(ctx context.Context, magnet string) (torrentdl.Preview, error)
}

type previewFileDTO struct {
	Index int    `json:"index"`
	Path  string `json:"path"`
	Size  int64  `json:"size"`
	// Unwanted says the unwanted-extension rules would leave this file out; the dialog unselects it.
	Unwanted bool `json:"unwanted"`
}

type previewRulesDTO struct {
	Mode       string   `json:"mode"`
	Extensions []string `json:"extensions"`
}

type torrentPreviewDTO struct {
	// Source is "file" for a .torrent file and "magnet" for a magnet link.
	Source   string           `json:"source"`
	InfoHash string           `json:"info_hash"`
	Name     string           `json:"name"`
	Total    int64            `json:"total"`
	Files    []previewFileDTO `json:"files"`
	// Rules are the unwanted-extension rules that marked files unwanted; absent when none is on.
	Rules *previewRulesDTO `json:"rules,omitempty"`
}

func (a *API) previewTorrent(w http.ResponseWriter, r *http.Request) {
	if !a.parseMultipart(w, r) {
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	var raw []byte
	var link string
	switch files, urls := r.MultipartForm.File["nzb"], r.MultipartForm.Value["url"]; {
	case len(files)+len(urls) != 1:
		writeErr(w, http.StatusBadRequest, "send one torrent", `send one .torrent file in "nzb", or one magnet link or address in "url"`)
		return
	case len(files) == 1:
		f, err := files[0].Open()
		if err != nil {
			writeErr(w, http.StatusBadRequest, "cannot read upload", err.Error())
			return
		}
		raw, err = io.ReadAll(io.LimitReader(f, torrentmeta.MaxTorrentFile+1))
		_ = f.Close()
		if err != nil {
			writeErr(w, http.StatusBadRequest, "cannot read upload", err.Error())
			return
		}
	default:
		link = strings.TrimSpace(urls[0])
	}
	if link != "" && !torrentmeta.LooksLikeMagnet(link) { // the address of a .torrent file: fetched like a submission does
		if u, err := url.Parse(link); err != nil || (u.Scheme != "http" && u.Scheme != "https") {
			writeErr(w, http.StatusBadRequest, "not a torrent", "send a magnet link, or an http(s) address of a .torrent file")
			return
		}
		tl, err := a.intake.ResolveTorrentLink(r.Context(), link, nil)
		if err != nil {
			var in *intake.InputError
			if errors.As(err, &in) {
				writeErr(w, http.StatusBadRequest, in.Title, in.Detail)
				return
			}
			writeErr(w, http.StatusBadGateway, "cannot fetch the torrent file", err.Error())
			return
		}
		raw, link = tl.File, tl.Magnet
	}
	var out torrentPreviewDTO
	if link != "" {
		sum, ok := a.previewMagnet(w, r, link)
		if !ok {
			return
		}
		out = torrentPreviewDTO{Source: "magnet", InfoHash: sum.InfoHash, Name: sum.Name, Total: sum.Total}
		out.Files = previewFiles(sum.Files)
	} else {
		_, sum, err := torrentmeta.ParseTorrent(raw, torrentmeta.Limits{})
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid torrent file", err.Error())
			return
		}
		out = torrentPreviewDTO{Source: "file", InfoHash: sum.InfoHash, Name: sum.Name, Total: sum.Total, Files: previewFiles(sum.Files)}
	}
	if a.settings != nil {
		rules, err := a.settings.Unwanted(r.Context())
		if err != nil {
			a.fail(w, err)
			return
		}
		markUnwanted(&out, rules)
	}
	writeJSON(w, http.StatusOK, out)
}

// previewMagnet asks the downloader for the metadata of a magnet link and answers the failures itself;
// ok is false when it did.
func (a *API) previewMagnet(w http.ResponseWriter, r *http.Request, magnet string) (torrentmeta.Summary, bool) {
	if _, err := torrentmeta.ParseMagnet(magnet); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid magnet link", err.Error())
		return torrentmeta.Summary{}, false
	}
	lk, _ := a.torrent.(TorrentLookup)
	if lk == nil {
		writeErr(w, http.StatusNotImplemented, "torrent downloads are not available", "")
		return torrentmeta.Summary{}, false
	}
	pv, err := lk.Metadata(r.Context(), magnet)
	var held *torrentdl.HeldError
	switch {
	case err == nil:
		return pv.Summary, true
	case r.Context().Err() != nil:
		// The person closed the dialog; the lookup has ended and let the swarm go.
	case errors.As(err, &held):
		writeErr(w, http.StatusServiceUnavailable, "the torrent network is down", held.Reason)
	case errors.Is(err, torrentdl.ErrNoMetadata):
		writeErr(w, http.StatusGatewayTimeout, "no metadata arrived", err.Error())
	case errors.Is(err, torrentdl.ErrBusy):
		writeErr(w, http.StatusTooManyRequests, "too many lookups", err.Error())
	default:
		writeErr(w, http.StatusUnprocessableEntity, "the magnet link cannot be used", err.Error())
	}
	return torrentmeta.Summary{}, false
}

func previewFiles(in []torrentmeta.File) []previewFileDTO {
	out := make([]previewFileDTO, len(in))
	for i, f := range in {
		out[i] = previewFileDTO{Index: f.Index, Path: f.Path, Size: f.Size}
	}
	return out
}

// markUnwanted flags the files the rules refuse and names the rules, when they refuse any.
func markUnwanted(p *torrentPreviewDTO, rules unwanted.Rules) {
	if !rules.Active() {
		return
	}
	p.Rules = &previewRulesDTO{Mode: rules.Mode, Extensions: rules.Extensions}
	for i := range p.Files {
		p.Files[i].Unwanted = rules.UnwantedListed(p.Files[i].Path)
	}
}
