package intake

import (
	"bytes"
	"net/url"
	"strings"

	"github.com/piwi3910/gonzbd/internal/job"
)

// Source kinds (GONZBD-223, GONZBD-ADR-19). Every job has one. Only nzb has a downloader today, so
// a submission of another kind is refused clearly (CodeKindNotSupported) instead of becoming a job
// that can never run, and a magnet link or a .torrent file is never taken for an NZB.

// CodeKindNotSupported is the machine code (InputError.Code, the "reason" of the API's error body) of
// a submission whose kind has no downloader yet.
const CodeKindNotSupported = "kind_not_supported"

// kindName says a kind in words, for the refusal.
var kindName = map[job.Kind]string{
	job.KindHTTP:    "web file",
	job.KindTorrent: "torrent",
	job.KindRemote:  "remote file",
	job.KindDebrid:  "debrid",
}

// DetectKind says which source kind a submission is, from what it holds and without any I/O:
//
//   - a magnet link, a URL whose path ends in .torrent, an upload named .torrent or one that holds
//     a bencoded torrent: torrent;
//   - an ftp, ftps, sftp, webdav, webdavs or s3 URL: remote;
//   - everything else: nzb. That includes any http or https URL, which stays the NZB-URL path
//     (the URL is fetched as an NZB); telling a plain file from an NZB by its content belongs to
//     the HTTP downloader.
func DetectKind(sub Submission) job.Kind {
	if raw := strings.TrimSpace(sub.URL); raw != "" && len(sub.NZB) == 0 {
		return kindOfURL(raw)
	}
	if strings.HasSuffix(strings.ToLower(sub.Filename), ".torrent") || looksLikeTorrent(sub.NZB) {
		return job.KindTorrent
	}
	return job.KindNZB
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

// CheckKinds refuses the first submission whose kind has no downloader yet. The error never repeats
// the submission's URL, which may carry a key.
func CheckKinds(subs []Submission) error {
	for _, sub := range subs {
		if k := DetectKind(sub); k != job.KindNZB {
			return &InputError{
				Title:  kindName[k] + " downloads are not supported yet",
				Detail: "the submission is a " + kindName[k] + " source (" + kindHint[k] + "); only NZB downloads are supported yet",
				Code:   CodeKindNotSupported,
			}
		}
	}
	return nil
}

var kindHint = map[job.Kind]string{
	job.KindHTTP:    "a plain file or Metalink over HTTP",
	job.KindTorrent: "a magnet link or a .torrent file",
	job.KindRemote:  "FTP, FTPS, SFTP, WebDAV or S3",
	job.KindDebrid:  "a link resolved by a debrid service",
}
