package intake

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"sync"

	"github.com/piwi3910/gonzo/internal/job"
)

// Link list (GONZBD-254). A list of links is added line by line through the
// same fetch as a URL submission (download): the same scheme check, address
// policy, outbound proxy, redirect, size and time limits. Unlike a single URL
// submission, which records a job first and lets the fetch fail it, a link is
// fetched and validated first, so a bad line leaves no failed job behind and
// the answer can say for every line what happened. The category, its aliases
// and its duplicate action apply as they do for an upload.
//
// Pacing: at most as many links are fetched at once as URL fetches are allowed
// (Options.MaxFetches, 4 by default; the slots are shared with background URL
// fetches), and the NZBs of one group are stored in list order before the next
// group is fetched, so memory holds at most MaxFetches NZBs at a time and the
// first of two identical links is the original.

// Link statuses.
const (
	LinkAdded       = "added"
	LinkDuplicate   = "duplicate"
	LinkInvalid     = "invalid"
	LinkUnsupported = "unsupported"
)

// LinkResult is what happened to one link.
type LinkResult struct {
	// Status is one of the Link* values.
	Status string
	// Job is the job that was recorded; its ID is empty when none was (an
	// invalid or unsupported link, or a duplicate that the action "refuse"
	// declined).
	Job job.Job
	// Reason says why a link is invalid, unsupported or a duplicate.
	Reason string
	// Code and Params say it as a code and its facts when the link is refused for a reason a client
	// words itself (protocol_disabled, with the protocol); empty otherwise.
	Code   string
	Params map[string]string
	// ExistingID and DuplicateAction describe a duplicate: the job it copies
	// (empty for a repeat of an earlier line) and the action taken (refuse,
	// allow, pause, fail or backup; empty for a repeated line).
	ExistingID      string
	ExistingName    string
	DuplicateAction string
}

// UnsupportedLinkReason is the reason of a link that is a magnet link or a
// torrent file.
const UnsupportedLinkReason = "not supported yet"

// unsupportedLink reports whether raw is a link of a kind that is not
// supported yet: a magnet link or a .torrent file.
func unsupportedLink(raw string) bool {
	if strings.HasPrefix(strings.ToLower(raw), "magnet:") {
		return true
	}
	u, err := url.Parse(raw)
	return err == nil && strings.HasSuffix(strings.ToLower(u.Path), ".torrent")
}

// fetched is a link whose NZB is downloaded and valid.
type fetched struct {
	n   job.NewJob
	err string // why the link is invalid; n is empty then
}

// SubmitLinks adds every submission (each has URL set) as its own job and
// answers per submission, in order. It returns an error only when the service
// is stopping or ctx is done; a link that cannot be added is a result.
func (s *Service) SubmitLinks(ctx context.Context, subs []Submission) ([]LinkResult, error) {
	if s.stopped.Load() {
		return nil, ErrShuttingDown
	}
	out := make([]LinkResult, len(subs))
	var todo []int
	first := map[string]int{}
	for i, sub := range subs {
		raw := strings.TrimSpace(sub.URL)
		if raw == "" {
			out[i] = LinkResult{Status: LinkInvalid, Reason: "the line is empty"}
			continue
		}
		if unsupportedLink(raw) {
			sub := subs[i]
			if s.o.Torrents {
				sub.Kind = SubmitTorrent // the link list is the user's own route (GONZBD-228)
			}
			plan := []Submission{sub}
			if err := s.planRoutes(ctx, plan)[0]; err != nil {
				var in *InputError
				if errors.As(err, &in) && in.Code == CodeDebridRefused {
					out[i] = LinkResult{Status: LinkInvalid, Reason: RedactText(err.Error())}
				} else {
					out[i] = LinkResult{Status: LinkUnsupported, Reason: UnsupportedLinkReason}
				}
				continue
			}
			sub = plan[0]
			var n job.NewJob
			var err error
			switch {
			case sub.Debrid != "": // a torrent or magnet link the category sends to a debrid account (GONZBD-227)
				n, err = s.prepareDebrid(ctx, sub, sub.Debrid)
			case s.o.Torrents:
				n, err = s.prepareTorrent(ctx, sub)
			default:
				out[i] = LinkResult{Status: LinkUnsupported, Reason: UnsupportedLinkReason}
				continue
			}
			if err != nil {
				out[i] = LinkResult{Status: LinkInvalid, Reason: RedactText(err.Error())}
				continue
			}
			r, err := s.storeLink(ctx, n, subs[i].AllowDuplicate)
			if err != nil {
				return nil, err
			}
			s.announceRoute(ctx, r.Job, sub.route)
			out[i] = r
			continue
		}
		p, err := url.Parse(raw)
		if err != nil {
			out[i] = LinkResult{Status: LinkInvalid, Reason: "the URL cannot be parsed"}
			continue
		}
		if err := checkScheme(p); err != nil {
			out[i] = LinkResult{Status: LinkInvalid, Reason: err.Error()}
			continue
		}
		if _, ok := first[raw]; ok {
			out[i] = LinkResult{Status: LinkDuplicate, Reason: "the same link as an earlier line"}
			continue
		}
		first[raw] = i
		todo = append(todo, i)
	}
	group := cap(s.sem)
	for len(todo) > 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		n := min(group, len(todo))
		batch := todo[:n]
		todo = todo[n:]
		res := make([]fetched, n)
		var wg sync.WaitGroup
		for k, i := range batch {
			wg.Add(1)
			go func() {
				defer wg.Done()
				res[k] = s.fetchLink(ctx, subs[i])
			}()
		}
		wg.Wait()
		for k, i := range batch {
			if res[k].err != "" {
				out[i] = LinkResult{Status: LinkInvalid, Reason: res[k].err}
				continue
			}
			r, err := s.storeLink(ctx, res[k].n, subs[i].AllowDuplicate)
			if err != nil {
				return nil, err
			}
			out[i] = r
		}
	}
	return out, nil
}

// fetchLink downloads and validates one link, holding a fetch slot.
func (s *Service) fetchLink(ctx context.Context, sub Submission) fetched {
	raw := strings.TrimSpace(sub.URL)
	clean := func(msg string) string {
		return RedactText(strings.ReplaceAll(msg, raw, RedactURL(raw)))
	}
	select {
	case s.sem <- struct{}{}:
		defer func() { <-s.sem }()
	case <-ctx.Done():
		return fetched{err: "stopped before the link was fetched"}
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fetched{err: "the URL cannot be parsed"}
	}
	fctx, cancel := context.WithTimeout(WithTrustedHosts(ctx, sub.TrustHosts...), s.o.FetchTimeout)
	defer cancel()
	body, filename, err := s.download(fctx, u, false)
	if err != nil {
		return fetched{err: clean(err.Error())}
	}
	sub.NZB, sub.Filename = body, filename
	if strings.TrimSpace(sub.Name) == "" && NameFromFilename(filename) == "untitled" {
		sub.Name = urlName(u)
	}
	n, err := s.prepare(ctx, sub)
	if err != nil {
		return fetched{err: clean(err.Error())}
	}
	n.Source = RedactURL(raw)
	return fetched{n: n}
}

// storeLink applies the duplicate action of the job's category and records
// the job, in one step under the service lock.
func (s *Service) storeLink(ctx context.Context, n job.NewJob, allowDup bool) (LinkResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped.Load() {
		return LinkResult{}, ErrShuttingDown
	}
	res := LinkResult{Status: LinkAdded}
	if !allowDup {
		dup, err := s.decideDuplicate(ctx, n.Category, n.NZBHash, n.Name, n.Bytes, "")
		var d *ErrDuplicate
		if errors.As(err, &d) {
			return LinkResult{Status: LinkDuplicate, Reason: "Duplicate of " + d.ExistingName, ExistingID: d.ExistingID, ExistingName: d.ExistingName, DuplicateAction: "refuse"}, nil
		}
		if err != nil {
			return LinkResult{}, err
		}
		if dup != nil {
			n.Dup = dup
			res.Status, res.Reason = LinkDuplicate, dup.Text()
			res.ExistingID, res.ExistingName, res.DuplicateAction = dup.OriginalID, dup.OriginalName, dup.Action
		}
	}
	stored, err := s.store(ctx, []job.NewJob{n})
	var off *job.ProtocolDisabledError
	if errors.As(err, &off) {
		// The protocol of this line is switched off (GONZBD-308); the other lines of the list go on.
		return LinkResult{Status: LinkInvalid, Reason: off.Error(), Code: string(job.ReasonProtocolDisabled),
			Params: map[string]string{"protocol": string(off.Protocol)}}, nil
	}
	if err != nil {
		return LinkResult{}, err
	}
	res.Job = stored[0]
	if s.o.OnStored != nil {
		s.o.OnStored(stored[0])
	}
	return res, nil
}
