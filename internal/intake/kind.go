package intake

import (
	"bytes"
	"net/url"
	"strings"

	"github.com/piwi3910/gonzo/internal/backup/remote"
	"github.com/piwi3910/gonzo/internal/httpdl"
	"github.com/piwi3910/gonzo/internal/job"
)

// Source kinds (GONZBD-223, GONZBD-ADR-19). Every job has one. Only nzb has a downloader today, so
// a submission of another kind is refused clearly (CodeKindNotSupported) instead of becoming a job
// that can never run, and a magnet link or a .torrent file is never taken for an NZB. A web file
// (GONZBD-224) is the one other kind that has a downloader: see Submission.Kind.

// CodeKindNotSupported is the machine code (InputError.Code, the "reason" of the API's error body) of
// a submission whose kind has no downloader yet.
const CodeKindNotSupported = "kind_not_supported"

// kindName says a kind in words, for the refusal.
var kindName = map[job.Kind]string{
	job.KindTorrent: "torrent",
	job.KindRemote:  "remote file",
	job.KindDebrid:  "debrid",
}

// DetectKind says which source kind a submission is, from what it holds and without any I/O:
//
//   - a magnet link, a URL whose path ends in .torrent, an upload named .torrent or one that holds
//     a bencoded torrent: torrent;
//   - an ftp, ftps, sftp, webdav, webdavs or s3 URL: remote;
//   - a Metalink (GONZBD-225): an upload named .meta4 or .metalink or one that opens as a Metalink
//     document, or a URL whose path ends in .meta4 or .metalink: http (its files are web files, with
//     mirrors);
//   - everything else: nzb. That includes any http or https URL: whether it is an NZB or a plain file
//     is decided by what the server answers (Submission.Kind, KindAuto), not by the address.
func DetectKind(sub Submission) job.Kind {
	if sub.Remote != nil {
		return job.KindRemote
	}
	if isMetalink(sub) {
		return job.KindHTTP
	}
	if raw := strings.TrimSpace(sub.URL); raw != "" && len(sub.NZB) == 0 {
		return kindOfURL(raw)
	}
	if strings.HasSuffix(strings.ToLower(sub.Filename), ".torrent") || looksLikeTorrent(sub.NZB) {
		return job.KindTorrent
	}
	return job.KindNZB
}

// isMetalink reports whether the submission is a Metalink file or the address of one.
func isMetalink(sub Submission) bool {
	if sub.Metalink != nil {
		return false // already read: it is one file of a Metalink, with its mirrors
	}
	if len(sub.NZB) > 0 {
		return httpdl.IsMetalinkName(sub.Filename) || httpdl.LooksLikeMetalink(sub.NZB)
	}
	if raw := strings.TrimSpace(sub.URL); raw != "" {
		if u, err := url.Parse(raw); err == nil && (strings.EqualFold(u.Scheme, "http") || strings.EqualFold(u.Scheme, "https")) {
			return httpdl.IsMetalinkName(u.Path)
		}
	}
	return false
}

func kindOfURL(raw string) job.Kind {
	if strings.HasPrefix(strings.ToLower(raw), "magnet:") {
		return job.KindTorrent
	}
	u, err := url.Parse(raw)
	if err != nil {
		return job.KindNZB // not parseable: the fetch reports it
	}
	switch strings.ToLower(u.Scheme) {
	case "ftp", "ftps", "sftp", "webdav", "webdavs", "s3":
		return job.KindRemote
	}
	if strings.HasSuffix(strings.ToLower(u.Path), ".torrent") {
		return job.KindTorrent
	}
	return job.KindNZB
}

// looksLikeTorrent reports whether raw is a bencoded torrent: a dictionary with an info key near
// its start. An NZB starts with XML or a gzip, bzip2 or zip header, never with "d".
func looksLikeTorrent(raw []byte) bool {
	return len(raw) > 8 && raw[0] == 'd' && bytes.Contains(raw[:min(len(raw), 8192)], []byte("4:info"))
}

// Values of Submission.Kind.
const (
	// KindAuto decides from the server's answer: a response that is an NZB (an NZB content type,
	// a .nzb name, or a body that opens like one) is the NZB-URL path, anything else a web file.
	KindAuto = "auto"
	// SubmitNZB is the NZB-URL path whatever the server answers; it is what "" means.
	SubmitNZB = "nzb"
	// SubmitHTTP downloads the address as a web file, whatever the server answers.
	SubmitHTTP = "http"
	// SubmitRemote pulls a file or folder of a saved remote source (GONZBD-226): Submission.Remote, or
	// an ftp, ftps, sftp, webdav, webdavs or s3 address that names a saved source.
	SubmitRemote = "remote"
)

// CheckKinds refuses the first submission that cannot be accepted: one whose kind has no downloader
// yet, an unknown Kind, a web file that is not an http or https address, or a checksum that is not
// one. The error never repeats the submission's URL, which may carry a key.
func CheckKinds(subs []Submission) error { return checkKinds(subs, false) }

// checkKinds is CheckKinds; torrents says whether a torrent downloader exists, which accepts a
// torrent from a route that may add one (see torrent.go).
func checkKinds(subs []Submission, torrents bool) error {
	for _, sub := range subs {
		if sub.Remote != nil {
			if sub.Remote.SourceID == "" {
				return &InputError{Title: "no remote source", Detail: "a remote download needs the id of a saved remote source"}
			}
			if _, err := remote.CleanRel(sub.Remote.Path); err != nil {
				return &InputError{Title: "invalid remote path", Detail: err.Error()}
			}
			if len(sub.NZB) > 0 || sub.URL != "" || (sub.Kind != "" && sub.Kind != SubmitRemote && sub.Kind != KindAuto) {
				return &InputError{Title: "invalid remote download", Detail: "a remote download is a saved source and a path, nothing else"}
			}
			continue
		}
		switch sub.Kind {
		case SubmitRemote:
			return &InputError{Title: "no remote source", Detail: "a remote download needs a saved remote source and a path, or an address of a server with a saved source"}
		case "", SubmitNZB, KindAuto:
		case SubmitTorrent:
			if DetectKind(sub) != job.KindTorrent {
				return &InputError{Title: "not a torrent", Detail: "a torrent is a magnet link, a .torrent file or the address of one"}
			}
		case SubmitHTTP:
			if len(sub.NZB) > 0 && isMetalink(sub) {
				break // an uploaded Metalink
			}
			u, err := url.Parse(strings.TrimSpace(sub.URL))
			if err != nil || len(sub.NZB) > 0 || (!strings.EqualFold(u.Scheme, "http") && !strings.EqualFold(u.Scheme, "https")) || u.Hostname() == "" {
				return &InputError{Title: "not a web address", Detail: "a web file download needs an http or https address"}
			}
		default:
			return &InputError{Title: "unknown kind", Detail: `use "auto", "nzb", "http" or "torrent"`}
		}
		if sub.Checksum != "" {
			if _, err := httpdl.ParseChecksum(sub.Checksum); err != nil {
				return &InputError{Title: "invalid checksum", Detail: err.Error()}
			}
			if sub.Kind == "" || sub.Kind == SubmitNZB || len(sub.NZB) > 0 {
				return &InputError{Title: "invalid checksum", Detail: "a checksum belongs to a web file download"}
			}
		}
		if isMetalink(sub) {
			// A Metalink is added through the native API and the web interface, which say so with the
			// kind; the SABnzbd API and feeds stay NZB-only (the watched folder sends Kind auto).
			if sub.Kind != KindAuto && sub.Kind != SubmitHTTP {
				return &InputError{Title: "Metalink not accepted here", Detail: "a Metalink file is added through the web interface or the native API (POST /api/v1/jobs); this route takes NZB files only"}
			}
			continue
		}
		if k := DetectKind(sub); k != job.KindNZB {
			if k == job.KindTorrent && torrents {
				if torrentRoute(sub) {
					continue
				}
				return &InputError{
					Title:  "torrents are not accepted here",
					Detail: "a torrent or magnet link is added through the web interface or the native API (POST /api/v1/jobs); this route takes NZB files only",
					Code:   CodeKindNotSupported,
					Params: map[string]string{"kind": string(k)},
				}
			}
			return &InputError{
				Title:  kindName[k] + " downloads are not supported yet",
				Detail: "the submission is a " + kindName[k] + " source (" + kindHint[k] + "); only NZB downloads are supported yet",
				Code:   CodeKindNotSupported,
				Params: map[string]string{"kind": string(k)},
			}
		}
	}
	return nil
}

var kindHint = map[job.Kind]string{
	job.KindTorrent: "a magnet link or a .torrent file",
	job.KindRemote:  "FTP, FTPS, SFTP, WebDAV or S3",
	job.KindDebrid:  "a link resolved by a debrid service",
}
