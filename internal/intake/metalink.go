package intake

import (
	"context"
	"strings"

	"github.com/piwi3910/gonzbd/internal/httpdl"
	"github.com/piwi3910/gonzbd/internal/job"
)

// expandMetalinks replaces every submission that is a Metalink file (an upload, or the address of
// one: see isMetalink) with one web file submission per <file> of it (GONZBD-225). Each of them is
// its own job, with its own folder, so the publish step and post-processing see one file per job as
// they do for every other web file. A Metalink that cannot be downloaded faithfully (no http or
// https mirror, hashes gonzbd cannot verify, a name that leaves its folder, over the limits) rejects
// the whole request with the reason; nothing is stored then.
func (s *Service) expandMetalinks(ctx context.Context, subs []Submission) ([]Submission, error) {
	var out []Submission
	for i, sub := range subs {
		if !isMetalink(sub) {
			if out != nil {
				out = append(out, sub)
			}
			continue
		}
		if out == nil {
			out = append(out, subs[:i]...)
		}
		body, label := sub.NZB, sub.Filename
		if len(body) == 0 {
			raw := strings.TrimSpace(sub.URL)
			var err error
			if body, _, err = s.FetchNZB(ctx, raw); err != nil {
				return nil, &InputError{Title: "cannot fetch the Metalink", Detail: err.Error()}
			}
			label = RedactURL(raw)
		}
		if label == "" {
			label = "the Metalink"
		}
		files, err := httpdl.ParseMetalink(body)
		if err != nil {
			return nil, &InputError{Title: "unsupported Metalink: " + label, Detail: err.Error()}
		}
		for _, f := range files {
			f := f
			n := sub
			n.NZB, n.Filename, n.Checksum = nil, "", ""
			n.URL, n.Kind, n.Metalink = f.Mirrors[0].URL, SubmitHTTP, &f
			if len(files) > 1 || strings.TrimSpace(sub.Name) == "" {
				n.Name = f.Name // one name cannot name several jobs
			}
			out = append(out, n)
		}
	}
	if out == nil {
		return subs, nil
	}
	return out, nil
}

// inspectMetalink previews an uploaded Metalink: its files, as the jobs they would become. One file
// is previewed as itself; several as the entries of the upload, the way an archive of NZBs is.
func (s *Service) inspectMetalink(sub Submission, cands []job.Candidate) (Preview, error) {
	files, err := httpdl.ParseMetalink(sub.NZB)
	if err != nil {
		return Preview{}, &InputError{Title: "unsupported Metalink: " + sub.Filename, Detail: err.Error()}
	}
	one := func(f httpdl.MetalinkFile) Preview {
		p := Preview{Name: f.Name, Bytes: f.Size, Hash: job.HTTPHash(f.Mirrors[0].URL)}
		p.Matches = FindMatches(cands, p.Hash, p.Name)
		return p
	}
	if len(files) == 1 {
		return one(files[0]), nil
	}
	p := Preview{Name: NameFromFilename(sub.Filename)}
	for _, f := range files {
		ep := one(f)
		p.Bytes += ep.Bytes
		p.Entries = append(p.Entries, ep)
	}
	return p, nil
}
