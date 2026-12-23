package intake

import (
	"context"
	"net/url"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/torrentmeta"
)

// Torrents (GONZBD-228, GONZBD-ADR-19). A torrent, a magnet link or an address of a .torrent file
// becomes a job of kind torrent when this installation has a torrent downloader (Options.Torrents),
// the submission is not routed to a debrid account, and it comes from a route where the user chose to
// add it: the web interface and the native API (Kind auto or torrent). The SABnzbd API, the feeds and
// the watched folder stay NZB-only, so a torrent that turns up in a feed never makes gonzbd join a swarm
// and show the server's address to peers without being asked.
//
// A .torrent file is read when it is submitted, so a file with an unsafe path, too many files or a size
// beyond the limits is refused at once and the job knows its name, size and file list. A magnet link
// has only its info hash (and a name, if it gives one) until its metadata arrives from the swarm.

// SubmitTorrent says a URL or upload is a torrent whatever it looks like.
const SubmitTorrent = "torrent"

// torrentRoute reports whether a submission comes from a route that may add a torrent.
func torrentRoute(sub Submission) bool {
	return sub.Kind == KindAuto || sub.Kind == SubmitTorrent
}

// isTorrentJob reports whether sub becomes a job of kind torrent here.
func (s *Service) isTorrentJob(sub Submission) bool {
	return s.o.Torrents && sub.Debrid == "" && sub.Remote == nil && torrentRoute(sub) && DetectKind(sub) == job.KindTorrent
}

// prepareTorrent builds the job of a torrent. The magnet link and the .torrent file are kept as given
// (they may carry a tracker passkey) and the job shows a redacted source.
func (s *Service) prepareTorrent(ctx context.Context, sub Submission) (job.NewJob, error) {
	raw := strings.TrimSpace(sub.URL)
	src := job.TorrentSource{Sequential: sub.Sequential}
	display, name := "", ""
	var bytes int64
	var body []byte
	switch {
	case len(sub.NZB) > 0:
		body, display, name = sub.NZB, "torrent file", NameFromFilename(sub.Filename)
	case torrentmeta.LooksLikeMagnet(raw):
		m, err := torrentmeta.ParseMagnet(raw)
		if err != nil {
			return job.NewJob{}, &InputError{Title: "invalid magnet link", Detail: err.Error()}
		}
		src.Input, src.Magnet, src.InfoHash = job.TorrentMagnet, raw, m.InfoHash
		display, name = torrentmeta.Redacted(m.InfoHash), torrentmeta.MagnetName(m)
	default:
		u, err := url.Parse(raw)
		if err != nil || !strings.HasSuffix(strings.ToLower(u.Path), ".torrent") {
			return job.NewJob{}, &InputError{Title: "not a torrent", Detail: "a torrent is a magnet link, a .torrent file or the address of one"}
		}
		b, fname, err := s.FetchNZB(ctx, raw)
		if err != nil {
			return job.NewJob{}, &InputError{Title: "cannot fetch the torrent file", Detail: err.Error()}
		}
		body, display, name = b, RedactURL(raw), NameFromFilename(fname)
	}
	if body != nil {
		if !looksLikeTorrent(body) {
			return job.NewJob{}, &InputError{Title: "not a torrent file", Detail: "the file is not a .torrent file"}
		}
		_, sum, err := torrentmeta.ParseTorrent(body, s.o.TorrentLimits)
		if err != nil {
			return job.NewJob{}, &InputError{Title: "invalid torrent file", Detail: err.Error()}
		}
		src.Input, src.Torrent, src.InfoHash = job.TorrentFile, body, sum.InfoHash
		for _, f := range sum.Files {
			src.Files = append(src.Files, job.TorrentFileInfo{Index: f.Index, Path: f.Path, Size: f.Size})
		}
		bytes = sum.Total
		if sum.Name != "" {
			name = sum.Name
		}
	}
	if sub.Files != nil {
		sel, err := torrentmeta.CleanSelection(sub.Files)
		if err != nil || len(sel) == 0 {
			detail := "name at least one file"
			if err != nil {
				detail = err.Error()
			}
			return job.NewJob{}, &InputError{Title: "invalid file selection", Detail: detail}
		}
		if src.Files != nil {
			size, ok := int64(0), map[int]int64{}
			for _, f := range src.Files {
				ok[f.Index] = f.Size
			}
			for _, i := range sel {
				sz, found := ok[i]
				if !found {
					return job.NewJob{}, &InputError{Title: "invalid file selection", Detail: "the torrent has no file " + strconv.Itoa(i)}
				}
				size += sz
			}
			bytes = size
		}
		src.Selected = sel
	}
	category, dir, prio, pp, err := s.options(ctx, sub, nil)
	if err != nil {
		return job.NewJob{}, err
	}
	n := strings.TrimSpace(sub.Name)
	if n == "" {
		n = cleanName(name)
	}
	jn, pw := jobName(Submission{Name: n, Password: sub.Password})
	return job.NewJob{
		Name: jn, Category: category, Password: pw, Priority: prio, Kind: job.KindTorrent, Bytes: bytes,
		OutputDir: dir, PostProcess: &pp, Source: display, NZBHash: job.TorrentHash(src.InfoHash),
		StartPaused: sub.StartPaused, ViaAPI: sub.ViaAPI, Client: sub.Client,
		Torrent: &src,
	}, nil
}
