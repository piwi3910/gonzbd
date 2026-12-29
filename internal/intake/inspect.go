package intake

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/piwi3910/gonzo/internal/backup/remote"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/torrentmeta"
)

// Inspecting an item without adding it (GONZBD-314). InspectItem answers what one pasted or dropped
// item is: its kind, its name, its size when that is known, the file list of a torrent and the jobs
// it duplicates. It stores nothing and starts nothing. What it contacts, exactly:
//
//   - an uploaded file or pasted text: nothing;
//   - a magnet link: nothing (its metadata is the caller's to ask for, through the torrent client);
//   - a pasted ftp, ftps, sftp, webdav, webdavs or s3 address: nothing, it is matched to a saved
//     source in the database;
//   - an http or https link: one GET to that address, through the outbound proxy and under the
//     address policy, redirect, time and size rules of a URL submission (download). The body is read
//     only when the response is an NZB, a Metalink or a .torrent file (up to the limit of an NZB or a
//     torrent file); for any other file only the headers are read and the connection is closed, so a
//     large web file is not downloaded. A redirect to a magnet link is answered as that magnet link.
//
// A debrid service is never asked here. The routes an item could take (cached at a debrid service,
// own BitTorrent client, ...) are listed by PlanRoutes (inspect_routes.go), which asks the service
// one bounded cache question per account.

// CodeFetchFailed is the machine code of a link that could not be fetched to be inspected.
const CodeFetchFailed = "fetch_failed"

// FetchFailedError says an http(s) link could not be fetched. The text never repeats the address.
type FetchFailedError struct{ Detail string }

func (e *FetchFailedError) Error() string { return e.Detail }

// ErrorCode is the stable code of the failure (see codeOf).
func (*FetchFailedError) ErrorCode() string { return CodeFetchFailed }

// Inspected is what InspectItem learned about one item.
type Inspected struct {
	// Kind is what the item is: nzb, torrent, http (a web file or a Metalink) or remote. Set even
	// when InspectItem returns an error, from what the item looks like.
	Kind job.Kind
	// Preview holds the name, the size (see BytesKnown), the key, the duplicate matches, the smart
	// match, the category guess and, for an archive of NZBs, its entries.
	Preview
	// BytesKnown says Preview.Bytes is the size of the download: false for a magnet link whose
	// metadata was not read, a remote path and a web file whose server gave no length.
	BytesKnown bool
	// InfoHash is the info hash of a torrent or magnet link, lower case.
	InfoHash string
	// Files is the file list of a torrent whose metainfo was read.
	Files []torrentmeta.File
	// Magnet is the magnet link when the item is one (also one a link redirected to) and its file
	// list is not known; the caller may ask the torrent client for the metadata.
	Magnet string
	// Trackers are the hosts of the trackers of a torrent or magnet link (never the addresses, which
	// can carry a passkey); the routing rules match on them (GONZBD-315).
	Trackers []string
}

// InspectItem inspects one item as POST /api/v1/jobs would take it (Kind auto), refusing it with the
// error the submission would refuse it with (an *InputError with its Code and Params). cands are the
// jobs to look for duplicates among (see Inspect); trust are the hosts of saved indexers whose
// private address may be fetched (see WithTrustedHosts).
func (s *Service) InspectItem(ctx context.Context, sub Submission, cands []job.Candidate, trust []string) (Inspected, error) {
	sub.URL = strings.TrimSpace(sub.URL)
	sub.Kind = KindAuto
	out := Inspected{Kind: DetectKind(sub)}
	if sub.URL != "" && len(sub.NZB) == 0 && out.Kind == job.KindTorrent {
		sub.Kind = SubmitTorrent // as POST /jobs sends a magnet link or .torrent address
	}
	if sub.URL == "" && len(sub.NZB) == 0 {
		return out, ErrNothingToSubmit
	}
	subs, err := s.ResolveRemote(ctx, []Submission{sub})
	if err != nil {
		return out, err
	}
	sub = subs[0]
	switch {
	case sub.Remote != nil:
		out.Kind = job.KindRemote
		return s.inspectRemote(ctx, sub, cands, out)
	case len(sub.NZB) > 0:
		return s.inspectBody(ctx, sub, cands, out)
	}
	if err := checkKinds([]Submission{sub}, s.o.Torrents); err != nil {
		return out, err
	}
	if torrentmeta.LooksLikeMagnet(sub.URL) {
		return s.inspectMagnet(ctx, sub, cands, out)
	}
	u, err := url.Parse(sub.URL)
	if err != nil {
		return out, &InputError{Title: "not a web address", Detail: "the address cannot be parsed"}
	}
	if err := checkScheme(u); err != nil {
		return out, &InputError{Title: "not a web address", Detail: err.Error()}
	}
	return s.probeLink(WithTrustedHosts(ctx, trust...), sub, u, cands, out)
}

func (s *Service) inspectRemote(ctx context.Context, sub Submission, cands []job.Candidate, out Inspected) (Inspected, error) {
	if err := checkKinds([]Submission{sub}, s.o.Torrents); err != nil {
		return out, err
	}
	rel, err := remote.CleanRel(sub.Remote.Path)
	if err != nil {
		return out, &InputError{Title: "invalid remote path", Detail: err.Error()}
	}
	name := path.Base(rel)
	if rel == "" || name == "." || name == "/" {
		name = "remote"
	}
	out.Name, _ = job.SplitNamePassword(name)
	key := job.RemoteHash(sub.Remote.SourceID, rel)
	out.Key = key
	s.match(ctx, &out.Preview, cands, nil, key)
	return out, nil
}

func (s *Service) inspectMagnet(ctx context.Context, sub Submission, cands []job.Candidate, out Inspected) (Inspected, error) {
	m, err := torrentmeta.ParseMagnet(sub.URL)
	if err != nil {
		return out, &InputError{Title: "invalid magnet link", Detail: err.Error()}
	}
	p, err := s.Inspect(ctx, sub, cands)
	if err != nil {
		return out, err
	}
	out.Preview, out.InfoHash, out.Magnet = p, strings.ToLower(m.InfoHash), sub.URL
	for _, t := range m.Trackers {
		out.Trackers = append(out.Trackers, debrid.HostOf(t))
	}
	return out, nil
}

// inspectBody inspects a file that is held in memory: an upload, pasted text or a fetched body.
func (s *Service) inspectBody(ctx context.Context, sub Submission, cands []job.Candidate, out Inspected) (Inspected, error) {
	sub.URL = ""
	if sub.Kind == "" {
		sub.Kind = KindAuto
	}
	out.Kind = DetectKind(sub)
	if err := checkKinds([]Submission{sub}, s.o.Torrents); err != nil {
		return out, err
	}
	switch out.Kind {
	case job.KindTorrent:
		p, err := s.inspectTorrent(ctx, sub, cands)
		if err != nil {
			return out, err
		}
		mi, sum, err := torrentmeta.ParseTorrent(sub.NZB, s.o.TorrentLimits)
		if err != nil {
			return out, &InputError{Title: "invalid torrent file", Detail: err.Error()}
		}
		for _, tier := range mi.UpvertedAnnounceList() {
			for _, t := range tier {
				out.Trackers = append(out.Trackers, debrid.HostOf(t))
			}
		}
		out.Preview, out.InfoHash, out.Files, out.BytesKnown = p, strings.ToLower(sum.InfoHash), sum.Files, true
	default:
		p, err := s.Inspect(ctx, sub, cands)
		if err != nil {
			return out, err
		}
		out.Preview, out.BytesKnown = p, true
	}
	return out, nil
}

// probeLink makes the one GET of an http(s) link and inspects what it answers.
func (s *Service) probeLink(ctx context.Context, sub Submission, u *url.URL, cands []job.Candidate, out Inspected) (Inspected, error) {
	raw := sub.URL
	clean := func(err error) *FetchFailedError {
		return &FetchFailedError{Detail: RedactText(strings.ReplaceAll(unwrapURLError(err).Error(), raw, RedactURL(raw)))}
	}
	select {
	case s.sem <- struct{}{}:
		defer func() { <-s.sem }()
	case <-ctx.Done():
		return out, ctx.Err()
	}
	parent := ctx
	ctx, cancel := context.WithTimeout(ctx, s.o.FetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	if err != nil {
		return out, clean(err)
	}
	req.Header.Set("User-Agent", "gonzo")
	req.Header.Set("Accept", "application/x-nzb, application/xml, */*")
	trustFrom(ctx).enter(u)
	resp, err := s.client.Do(req)
	if err != nil {
		var mr *magnetRedirect
		if errors.As(err, &mr) {
			msub := Submission{URL: mr.magnet, Kind: SubmitTorrent}
			out.Kind = job.KindTorrent
			if err := checkKinds([]Submission{msub}, s.o.Torrents); err != nil {
				return out, err
			}
			return s.inspectMagnet(ctx, msub, cands, out)
		}
		if parent.Err() != nil {
			return out, parent.Err() // the caller's time is up: not a failure of the link
		}
		return out, clean(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return out, &FetchFailedError{Detail: "the server answered " + resp.Status}
	}
	filename := ""
	if _, params, perr := mime.ParseMediaType(resp.Header.Get("Content-Disposition")); perr == nil {
		filename = params["filename"]
	}
	named := filename != ""
	if filename == "" {
		filename = resp.Request.URL.Path
	}
	br := bufio.NewReaderSize(resp.Body, 8192)
	head, _ := br.Peek(8192)
	ct := resp.Header.Get("Content-Type")
	switch {
	case strings.Contains(strings.ToLower(ct), "bittorrent") || strings.HasSuffix(strings.ToLower(filename), ".torrent") || looksLikeTorrent(head):
		out.Kind = job.KindTorrent
		body, err := readLimited(br, resp.ContentLength, maxTorrentBytes, "the torrent file is larger than 8 MiB")
		if err != nil {
			return out, err
		}
		return s.inspectBody(ctx, Submission{NZB: body, Filename: filename, Kind: KindAuto}, cands, out)
	case isNZBResponse(ct, filename, head[:min(len(head), 512)]):
		out.Kind = job.KindNZB
		body, err := readLimited(br, resp.ContentLength, s.o.MaxNZBBytes, fmt.Sprintf("the NZB is larger than the %d byte limit", s.o.MaxNZBBytes))
		if err != nil {
			return out, err
		}
		in := Submission{NZB: body, Filename: filename, Kind: KindAuto}
		if NameFromFilename(filename) == "untitled" {
			in.Name = urlName(u)
		}
		res, err := s.inspectBody(ctx, in, cands, out)
		if err == nil && out.Kind == job.KindNZB {
			// The address is the other key the same NZB link is known by.
			res.Matches = mergeMatches(res.Matches, FindMatches(cands, "", "", job.HTTPHash(raw)))
		}
		return res, err
	}
	// A web file: its headers say what it is; the body is not read.
	out.Kind = job.KindHTTP
	if err := checkKinds([]Submission{{URL: raw, Kind: KindAuto}}, s.o.Torrents); err != nil {
		return out, err
	}
	name := ""
	if named {
		name = path.Base(strings.ReplaceAll(filename, "\\", "/"))
	} else if b := path.Base(u.Path); b != "." && b != "/" {
		name = b
	}
	if name == "" {
		name = u.Hostname()
	}
	out.Name, _ = job.SplitNamePassword(name)
	if resp.ContentLength >= 0 && !resp.Uncompressed {
		out.Bytes, out.BytesKnown = resp.ContentLength, true
	}
	key := job.HTTPHash(raw)
	out.Key = key
	s.match(ctx, &out.Preview, cands, nil, key)
	return out, nil
}

// mergeMatches adds the matches of more that are not in have, by job.
func mergeMatches(have, more []Match) []Match {
	for _, m := range more {
		dup := false
		for _, h := range have {
			if h.Job.ID == m.Job.ID {
				dup = true
				break
			}
		}
		if !dup {
			have = append(have, m)
		}
	}
	return have
}

// readLimited reads a body of at most limit bytes; a longer one (by its declared length or by what
// arrives) is refused with msg.
func readLimited(r io.Reader, declared, limit int64, msg string) ([]byte, error) {
	if declared > limit {
		return nil, &InputError{Title: "too large", Detail: msg}
	}
	body, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, &FetchFailedError{Detail: RedactText(unwrapURLError(err).Error())}
	}
	if int64(len(body)) > limit {
		return nil, &InputError{Title: "too large", Detail: msg}
	}
	return body, nil
}
