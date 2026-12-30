package intake

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/torrentmeta"
)

// Torrents (GONZBD-228, GONZBD-ADR-19). A torrent, a magnet link or an address of a .torrent file
// becomes a job of kind torrent when this installation has a torrent downloader (Options.Torrents),
// the submission is not routed to a debrid account, and it comes from a route where the user chose to
// add it: the web interface, the native API (Kind auto or torrent) and the watched folder, which the user
// points at a folder to take torrents from (GONZBD-291). The SABnzbd API and the feeds stay NZB-only, so a
// torrent that turns up in a feed never makes Gonzo join a swarm and show the server's address to peers
// without being asked.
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
	fetched := false // body is the metainfo of a magnet link, not a file that was given
	switch {
	case len(sub.NZB) > 0:
		body, display, name = sub.NZB, "torrent file", NameFromFilename(sub.Filename)
		if sub.display != "" {
			display = sub.display
		}
	case torrentmeta.LooksLikeMagnet(raw):
		m, err := torrentmeta.ParseMagnet(raw)
		if err != nil {
			return job.NewJob{}, &InputError{Title: "invalid magnet link", Detail: err.Error()}
		}
		src.Input, src.Magnet, src.InfoHash = job.TorrentMagnet, raw, m.InfoHash
		display, name = torrentmeta.Redacted(m.InfoHash), torrentmeta.MagnetName(m)
		if s.o.TorrentMeta != nil { // the file list was fetched while the person chose the files
			if meta, ok := s.o.TorrentMeta(m.InfoHash); ok {
				body, fetched = meta, true
			}
		}
	default:
		u, err := url.Parse(raw)
		if err != nil || !strings.HasSuffix(strings.ToLower(u.Path), ".torrent") {
			return job.NewJob{}, &InputError{Title: "not a torrent", Detail: "a torrent is a magnet link, a .torrent file or the address of one"}
		}
		b, fname, err := s.fetchTorrentFile(ctx, raw)
		if err != nil {
			return job.NewJob{}, err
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
		src.Torrent, src.InfoHash = body, sum.InfoHash
		if !fetched {
			src.Input = job.TorrentFile
		}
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
	if sub.Files == nil && src.Files != nil && s.o.UnwantedRules != nil {
		var err error
		if bytes, err = s.applyUnwanted(ctx, &src, bytes); err != nil {
			return job.NewJob{}, err
		}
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
		StartPaused: sub.StartPaused, ViaAPI: sub.ViaAPI, Client: sub.Client, Origin: sub.Origin,
		Torrent: &src, Route: sub.route,
	}, nil
}

// applyUnwanted narrows a torrent that comes without a choice of files to the files the unwanted-extension
// rules do not refuse (GONZBD-250): the API, a feed, a Torznab grab and Sonarr or Radarr never wait for a
// dialog, so this is the choice they make. It returns the size of what is left. A torrent of nothing but
// unwanted files is refused, since taking it whole would defeat the rules. A magnet link whose file list is
// not known yet is narrowed by the downloader when it is (torrentdl.Options.Unwanted).
func (s *Service) applyUnwanted(ctx context.Context, src *job.TorrentSource, total int64) (int64, error) {
	rules := s.o.UnwantedRules(ctx)
	if !rules.Active() {
		return total, nil
	}
	files := make([]torrentmeta.File, len(src.Files))
	for i, f := range src.Files {
		files[i] = torrentmeta.File{Index: f.Index, Path: f.Path, Size: f.Size}
	}
	sel, skipped := torrentmeta.Wanted(files, rules.UnwantedListed)
	if len(skipped) == 0 {
		return total, nil
	}
	if len(sel) == 0 {
		return 0, &InputError{Title: "every file of the torrent is unwanted", Detail: rules.Describe(skipped[0].Path)}
	}
	src.Selected = sel
	var size int64
	for _, i := range sel {
		for _, f := range files {
			if f.Index == i {
				size += f.Size
			}
		}
	}
	return size, nil
}

// TorrentLink is what the address of a torrent (an indexer's download link, a feed item) comes to: a magnet link,
// or the .torrent file the address serves.
type TorrentLink struct {
	Magnet   string
	File     []byte
	Filename string
}

// magnetRedirect is the error of a redirect to a magnet link: the http client cannot follow it, and the address
// of a download that Prowlarr answers for a torrent indexer without a .torrent file is exactly that. The text
// does not repeat the link, which may carry a tracker passkey.
type magnetRedirect struct{ magnet string }

func (*magnetRedirect) Error() string { return "the server redirected to a magnet link" }

// ResolveTorrentLink turns a magnet link or an http(s) address that serves a torrent into a TorrentLink. The
// address does not have to end in .torrent: an indexer's download link rarely does. The fetch goes through the
// outbound proxy under the address policy like any URL submission, trustHosts (see HostPort) being the hosts of
// the indexer that gave the link, and a redirect to a magnet link is returned as the magnet link.
func (s *Service) ResolveTorrentLink(ctx context.Context, raw string, trustHosts []string) (TorrentLink, error) {
	raw = strings.TrimSpace(raw)
	if torrentmeta.LooksLikeMagnet(raw) {
		if _, err := torrentmeta.ParseMagnet(raw); err != nil {
			return TorrentLink{}, &InputError{Title: "invalid magnet link", Detail: err.Error()}
		}
		return TorrentLink{Magnet: raw}, nil
	}
	clean := func(err error) error {
		return errors.New(RedactText(strings.ReplaceAll(err.Error(), raw, RedactURL(raw))))
	}
	u, err := url.Parse(raw)
	if err != nil {
		return TorrentLink{}, &InputError{Title: "cannot fetch the torrent file", Detail: "the address cannot be parsed"}
	}
	if err := checkScheme(u); err != nil {
		return TorrentLink{}, &InputError{Title: "cannot fetch the torrent file", Detail: err.Error()}
	}
	ctx, cancel := context.WithTimeout(WithTrustedHosts(ctx, trustHosts...), s.o.FetchTimeout)
	defer cancel()
	body, name, err := s.download(ctx, u, false)
	var mr *magnetRedirect
	if errors.As(err, &mr) {
		if _, perr := torrentmeta.ParseMagnet(mr.magnet); perr != nil {
			return TorrentLink{}, &InputError{Title: "invalid magnet link", Detail: "the download redirected to " + perr.Error()}
		}
		return TorrentLink{Magnet: mr.magnet}, nil
	}
	if err != nil {
		return TorrentLink{}, &InputError{Title: "cannot fetch the torrent file", Detail: clean(err).Error()}
	}
	if !looksLikeTorrent(body) {
		return TorrentLink{}, &InputError{Title: "not a torrent file", Detail: "the address did not answer a .torrent file"}
	}
	return TorrentLink{File: body, Filename: name}, nil
}

// TorrentSubmission fills a submission with a resolved torrent: its magnet link, or the .torrent file. The
// submission is a torrent whatever route made it (Kind torrent), so it is the caller that decides a torrent
// may be added: the web interface and the native API for their users, a feed that the user set to take
// torrents.
func TorrentSubmission(sub Submission, tl TorrentLink) Submission {
	sub.Kind = SubmitTorrent
	if tl.Magnet != "" {
		sub.URL, sub.NZB, sub.Filename = tl.Magnet, nil, ""
		return sub
	}
	sub.URL, sub.NZB, sub.Filename = "", tl.File, tl.Filename
	return sub
}

// TorrentsEnabled reports whether this installation has a torrent downloader, so a caller can leave
// out a search for torrents it could not add.
func (s *Service) TorrentsEnabled() bool { return s.o.Torrents }
