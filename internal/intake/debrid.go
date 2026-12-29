package intake

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/owner"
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

// debridRoute is where a submission goes at a debrid service: the account, whether the submission
// named it, and the policies of the category that decide what an uncached torrent does.
type debridRoute struct {
	ID string
	// Chosen says the submission named the account, so the category's policies do not apply.
	Chosen bool
	// Routes is the ordered list of routes of the category (its own, else the default category's, else
	// debrid.DefaultRoutes); Unknown is the list for a torrent the check cannot place, empty to treat it
	// as not cached.
	Routes, Unknown []debrid.Step
	// Group is the accounts the category names in priority order, ID being the one chosen from them
	// (GONZBD-295); a job fails over within it.
	Group []string
}

// debridTarget returns the account sub goes to, "" when it goes to none. A submission that names an
// account the user may not use, or cannot go to debrid at all, is an InputError.
func (s *Service) debridTarget(ctx context.Context, sub Submission) (debridRoute, error) {
	if s.o.DebridAccounts == nil {
		if sub.Debrid != "" {
			return debridRoute{}, &InputError{Title: "debrid is not available", Detail: "no debrid accounts can be used here"}
		}
		return debridRoute{}, nil
	}
	if id := strings.TrimSpace(sub.Debrid); id != "" {
		if _, scoped := owner.Scope(ctx); scoped {
			// The accounts are the admin's: a user's torrents go where their category sends them.
			return debridRoute{}, &InputError{Title: "debrid account not allowed", Detail: "an admin decides which debrid account fetches downloads: torrents follow the category's setting", Forbidden: true}
		}
		if _, err := s.o.DebridAccounts.Get(ctx, id); err != nil {
			if errors.Is(err, debrid.ErrAccountNotFound) {
				return debridRoute{}, &InputError{Title: "unknown debrid account", Detail: "the debrid account of the submission does not exist"}
			}
			return debridRoute{}, err
		}
		if !debridable(sub) {
			return debridRoute{}, &InputError{Title: "not for a debrid service", Detail: "only a torrent, a magnet link or an http(s) link to a hoster can be sent to a debrid account"}
		}
		return debridRoute{ID: id, Chosen: true, Group: []string{id}}, nil
	}
	if DetectKind(sub) != job.KindTorrent {
		return debridRoute{}, nil
	}
	_, cat, err := s.resolveCategory(ctx, sub, nil)
	if err != nil {
		return debridRoute{}, err
	}
	id, routes, unknown, group := cat.DebridAccount, cat.DebridRoutes, cat.DebridUnknownRoutes, cat.DebridAccounts
	if cat.Name != categories.Default && s.o.Categories != nil {
		if def, derr := s.o.Categories.Get(ctx, ""); derr == nil {
			if id == "" {
				id, group = def.DebridAccount, def.DebridAccounts
			}
			if len(routes) == 0 {
				routes = def.DebridRoutes
			}
			if len(unknown) == 0 {
				unknown = def.DebridUnknownRoutes
			}
		}
	}
	if id == "" || id == categories.DebridNone {
		return debridRoute{}, nil
	}
	if len(group) == 0 {
		group = []string{id}
	}
	id, err = s.pickDebrid(ctx, group)
	if err != nil || id == "" {
		return debridRoute{}, err // an empty id: every account of the group was removed, the route is gone
	}
	return debridRoute{ID: id, Group: group, Routes: debrid.Steps(routes), Unknown: debrid.Steps(unknown)}, nil
}

// pickDebrid chooses the account of a group for a new job: the first healthy one with a free slot
// (GONZBD-295); when none is, the first that still exists, where the job waits or fails over. "" when
// none of the accounts exists.
func (s *Service) pickDebrid(ctx context.Context, group []string) (string, error) {
	if s.o.DebridPicker != nil {
		if a, _, err := s.o.DebridPicker.PickAccount(ctx, group); err == nil {
			return a.ID, nil
		} else if !errors.Is(err, debrid.ErrNoAccount) {
			return "", err
		}
	}
	for _, id := range group {
		if _, err := s.o.DebridAccounts.Get(ctx, id); err == nil {
			return id, nil
		} else if !errors.Is(err, debrid.ErrAccountNotFound) {
			return "", err
		}
	}
	return "", nil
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
// the account in the submission. A torrent that the category sends to an account is first routed
// (planRoutes): it may go to the BitTorrent client instead, or be refused.
func (s *Service) checkKinds(ctx context.Context, subs []Submission) error {
	errs := s.planRoutes(ctx, subs)
	for i := range subs {
		if errs[i] != nil {
			return errs[i]
		}
		if subs[i].Debrid != "" {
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
	src := job.DebridSource{AccountID: acct, Group: sub.DebridGroup}
	display, name := "", ""
	switch {
	case len(sub.NZB) > 0:
		if int64(len(sub.NZB)) > maxTorrentBytes {
			return job.NewJob{}, &InputError{Title: "torrent file too large", Detail: "limit is 8 MiB"}
		}
		src.Input, src.Torrent, display = job.DebridTorrent, sub.NZB, "torrent file"
		if sub.display != "" {
			display = sub.display
		}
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
			body, fname, err := s.fetchTorrentFile(ctx, raw)
			if err != nil {
				return job.NewJob{}, err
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
		Debrid: &src, Route: sub.route,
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
