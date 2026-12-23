package intake

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/debrid"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/owner"
)

// Debrid routing (GONZBD-227, GONZBD-ADR-19). A torrent, a magnet link or a hoster link goes to a
// debrid account instead of being refused when
//
//   - the submission names the account (Submission.Debrid): a torrent, a magnet link, a .torrent
//     file, or an http(s) link to a file hoster the service supports; or
//   - it is a torrent or magnet link and the category it is filed under (or, when the category says
//     nothing, the default category) sends torrents to an account (Category.DebridAccount).
//
// Without either, a torrent is downloaded by the torrent engine (torrent.go) when there is one, and refused
// with kind_not_supported when there is not.

// maxTorrentBytes caps a .torrent file sent to a service.
const maxTorrentBytes = 8 << 20

// debridTarget returns the account sub goes to, "" when it goes to none. A submission that names an
// account the user may not use, or cannot go to debrid at all, is an InputError.
func (s *Service) debridTarget(ctx context.Context, sub Submission) (string, error) {
	if s.o.DebridAccounts == nil {
		if sub.Debrid != "" {
			return "", &InputError{Title: "debrid is not available", Detail: "no debrid accounts can be used here"}
		}
		return "", nil
	}
	if id := strings.TrimSpace(sub.Debrid); id != "" {
		if _, scoped := owner.Scope(ctx); scoped {
			// The accounts are the admin's: a user's torrents go where their category sends them.
			return "", &InputError{Title: "debrid account not allowed", Detail: "an admin decides which debrid account fetches downloads: torrents follow the category's setting", Forbidden: true}
		}
		if _, err := s.o.DebridAccounts.Get(ctx, id); err != nil {
			if errors.Is(err, debrid.ErrAccountNotFound) {
				return "", &InputError{Title: "unknown debrid account", Detail: "the debrid account of the submission does not exist"}
			}
			return "", err
		}
		if !debridable(sub) {
			return "", &InputError{Title: "not for a debrid service", Detail: "only a torrent, a magnet link or an http(s) link to a hoster can be sent to a debrid account"}
		}
		return id, nil
	}
	if DetectKind(sub) != job.KindTorrent {
		return "", nil
	}
	_, cat, err := s.resolveCategory(ctx, sub, nil)
	if err != nil {
		return "", err
	}
	id := cat.DebridAccount
	if id == "" && cat.Name != categories.Default && s.o.Categories != nil {
		if def, derr := s.o.Categories.Get(ctx, ""); derr == nil {
			id = def.DebridAccount
		}
	}
	if id == "" || id == categories.DebridNone {
		return "", nil
	}
	if _, err := s.o.DebridAccounts.Get(ctx, id); err != nil {
		if errors.Is(err, debrid.ErrAccountNotFound) {
			return "", nil // the account was removed: the route is gone
		}
		return "", err
	}
	return id, nil
}

// debridable reports whether a submission is something a debrid service takes.
func debridable(sub Submission) bool {
	if len(sub.NZB) > 0 {
		return strings.HasSuffix(strings.ToLower(sub.Filename), ".torrent") || looksLikeTorrent(sub.NZB)
	}
	raw := strings.TrimSpace(sub.URL)
	if strings.HasPrefix(strings.ToLower(raw), "magnet:") {
		return true
	}
	u, err := url.Parse(raw)
	return err == nil && (strings.EqualFold(u.Scheme, "http") || strings.EqualFold(u.Scheme, "https")) && u.Hostname() != ""
}

// checkKinds is CheckKinds that lets a submission through that goes to a debrid account, and records
// the account in the submission.
func (s *Service) checkKinds(ctx context.Context, subs []Submission) error {
	for i := range subs {
		acct, err := s.debridTarget(ctx, subs[i])
		if err != nil {
			return err
		}
		if acct != "" {
			subs[i].Debrid = acct
			continue
		}
		if err := checkKinds(subs[i:i+1], s.o.Torrents); err != nil {
			return err
		}
	}
	return nil
}

// prepareDebrid builds the job of a submission that goes to the debrid account acct. The magnet link,
// the .torrent file and the hoster link are kept as given (they may carry a passkey or a token) and
// the job shows a redacted source.
func (s *Service) prepareDebrid(ctx context.Context, sub Submission, acct string) (job.NewJob, error) {
	raw := strings.TrimSpace(sub.URL)
	src := job.DebridSource{AccountID: acct}
	display, name := "", ""
	switch {
	case len(sub.NZB) > 0:
		if int64(len(sub.NZB)) > maxTorrentBytes {
			return job.NewJob{}, &InputError{Title: "torrent file too large", Detail: "limit is 8 MiB"}
		}
		src.Input, src.Torrent, display = job.DebridTorrent, sub.NZB, "torrent file"
		name = NameFromFilename(sub.Filename)
	case strings.HasPrefix(strings.ToLower(raw), "magnet:"):
		hash := job.MagnetHash(raw)
		if hash == "" {
			return job.NewJob{}, &InputError{Title: "invalid magnet link", Detail: "the magnet link has no info hash (xt=urn:btih:)"}
		}
		src.Input, src.Magnet, display = job.DebridMagnet, raw, "magnet:?xt=urn:btih:"+hash
		if u, err := url.Parse(raw); err == nil {
			name = u.Query().Get("dn")
		}
		if name == "" {
			name = hash
		}
	default:
		u, err := url.Parse(raw)
		if err != nil {
			return job.NewJob{}, &InputError{Title: "not a web address", Detail: "the address cannot be parsed"}
		}
		if strings.HasSuffix(strings.ToLower(u.Path), ".torrent") {
			body, fname, err := s.FetchNZB(ctx, raw)
			if err != nil {
				return job.NewJob{}, &InputError{Title: "cannot fetch the torrent file", Detail: err.Error()}
			}
			if !looksLikeTorrent(body) {
				return job.NewJob{}, &InputError{Title: "not a torrent file", Detail: "the address did not answer a .torrent file"}
			}
			src.Input, src.Torrent, display = job.DebridTorrent, body, RedactURL(raw)
			name = NameFromFilename(fname)
		} else {
			src.Input, src.Magnet, display = job.DebridLink, raw, RedactURL(raw)
			name = httpName(u)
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
		Name: jn, Category: category, Password: pw, Priority: prio, Kind: job.KindDebrid,
		OutputDir: dir, PostProcess: &pp, Source: display, NZBHash: job.DebridHash(src),
		StartPaused: sub.StartPaused, ViaAPI: sub.ViaAPI, Client: sub.Client,
		Debrid: &src,
	}, nil
}

// cleanName makes a name from text of the outside: no control characters, at most 200 of them.
func cleanName(n string) string {
	n = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, n)
	n = strings.TrimSpace(n)
	for len(n) > 200 {
		_, size := utf8.DecodeLastRuneInString(n)
		n = n[:len(n)-size]
	}
	if n == "" {
		return "Debrid download"
	}
	return n
}
