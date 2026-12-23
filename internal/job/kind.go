package job

import "fmt"

// Kind is the source kind of a job (GONZBD-ADR-19): where its data comes from. Everything after the
// download (categories, priorities, duplicates, sorting, extraction, plugins, integrations,
// notifications, history, statistics and the publish step) is the same for every kind.
type Kind string

// Source kinds.
const (
	// KindNZB is a Usenet download from an NZB (the default, and the only kind with a downloader
	// today).
	KindNZB Kind = "nzb"
	// KindHTTP is a plain file or Metalink fetched over HTTP or HTTPS.
	KindHTTP Kind = "http"
	// KindTorrent is a .torrent file or a magnet link.
	KindTorrent Kind = "torrent"
	// KindRemote is a file on an FTP, FTPS, SFTP, WebDAV or S3 server.
	KindRemote Kind = "remote"
	// KindDebrid is a link resolved through a debrid service.
	KindDebrid Kind = "debrid"
)

// AllKinds lists every source kind, the default first.
var AllKinds = []Kind{KindNZB, KindHTTP, KindRemote, KindDebrid, KindTorrent}

// ParseKind returns the kind named s; ok is false for an unknown name.
func ParseKind(s string) (Kind, bool) {
	for _, k := range AllKinds {
		if string(k) == s {
			return k, true
		}
	}
	return "", false
}

// Valid reports whether k is one of the kinds.
func (k Kind) Valid() bool {
	_, ok := ParseKind(string(k))
	return ok
}

// Usenet reports whether jobs of this kind download through the NNTP engine. The SABnzbd-compatible
// API lists only these.
func (k Kind) Usenet() bool { return k == KindNZB }

// OrNZB is k, or KindNZB for the zero value (a job that carries no kind is a Usenet job).
func (k Kind) OrNZB() Kind {
	if k == "" {
		return KindNZB
	}
	return k
}

func checkKind(k Kind) error {
	if !k.Valid() {
		return fmt.Errorf("job: unknown source kind %q", string(k))
	}
	return nil
}
