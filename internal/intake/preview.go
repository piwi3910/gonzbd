package intake

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"unicode"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/lazyre"
	"github.com/piwi3910/gonzo/internal/nzb"
)

// Preview is what the Add download dialog learns about one file or URL before it
// is submitted: the name the job would get, what the NZB holds, the category
// it would be filed under and the jobs it duplicates.
type Preview struct {
	Name          string
	Bytes         int64
	Hash          string // empty for a URL: a preview does not fetch the NZB
	CategoryGuess string
	Matches       []Match
	// Smart is the job that is the same movie or episode under another
	// release name or quality (GONZBD-181); nil when there is none or when an
	// exact match already speaks for it.
	Smart *SmartHit
	// Entries lists the NZBs of an uploaded archive of several NZBs, one
	// preview each (GONZBD-186); Name is then the archive's name and Bytes the
	// sum of its NZBs. Entry holds the reason an entry cannot be accepted.
	Entries []Preview
	// Err is why an entry of Entries is not acceptable.
	Err string
}

// SmartHit is a smart duplicate: Detail names what matched ("Some Show S02E05").
type SmartHit struct {
	Detail string
	Job    job.Candidate
}

// Match is an existing job that a submission duplicates.
type Match struct {
	// By is "hash" (the same NZB content) or "name" (the same normalised name).
	By  string
	Job job.Candidate
}

// Inspect validates sub like a real submission would, without storing
// anything, and looks for duplicates among cands. A submission with only a
// URL is matched by its name; its hash is unknown until the NZB is fetched.
func (s *Service) Inspect(ctx context.Context, sub Submission, cands []job.Candidate) (Preview, error) {
	var p Preview
	var indexer []string
	switch {
	case len(sub.NZB) > 0 && isMetalink(sub):
		return s.inspectMetalink(sub, cands)
	case len(sub.NZB) > 0:
		if exp, err := s.expandArchive(ctx, sub); err != nil {
			return p, err
		} else if len(exp) > 1 || exp[0].ArchiveKey != "" && sub.ArchiveKey == "" {
			p.Name = NameFromFilename(sub.Filename)
			for _, e := range exp {
				ep, err := s.Inspect(ctx, e, cands)
				if err != nil {
					var in *InputError
					if !errors.As(err, &in) {
						return p, err
					}
					ep = Preview{Name: NameFromFilename(e.Filename), Err: in.Error()}
				}
				p.Bytes += ep.Bytes
				p.Entries = append(p.Entries, ep)
			}
			p.CategoryGuess = s.GuessFor(ctx, p.Name, nil)
			return p, nil
		}
		n, err := s.prepare(ctx, Submission{NZB: sub.NZB, Filename: sub.Filename, Name: sub.Name})
		if err != nil {
			return p, err
		}
		if docs, err := nzb.OpenBytes(sub.Filename, sub.NZB); err == nil && len(docs) == 1 {
			indexer = docs[0].Meta["category"]
		}
		p.Name, p.Bytes, p.Hash = n.Name, n.Bytes, n.NZBHash
	case sub.URL != "":
		u, _ := url.Parse(strings.TrimSpace(sub.URL))
		name := strings.TrimSpace(sub.Name)
		if name == "" {
			name = urlName(u)
		}
		p.Name, _ = job.SplitNamePassword(name)
	default:
		return p, ErrNothingToSubmit
	}
	p.Matches = FindMatches(cands, p.Hash, p.Name)
	if len(p.Matches) == 0 {
		if c, detail, ok := SmartMatch(cands, p.Name, ""); ok {
			p.Smart = &SmartHit{Detail: detail, Job: c}
		}
	}
	p.CategoryGuess = s.GuessFor(ctx, p.Name, indexer)
	return p, nil
}

// GuessFor guesses the category of a release from the configured ones; ""
// when there is none: the match names of the categories decide first (see
// MatchCategory), then GuessCategory.
func (s *Service) GuessFor(ctx context.Context, name string, indexer []string) string {
	if s.o.Categories == nil {
		return ""
	}
	list, err := s.o.Categories.List(ctx)
	if err != nil {
		return ""
	}
	// An indexer category that names a category or one of its aliases comes first.
	if c, ok := categories.Resolve(list, indexer...); ok && c.Name != categories.Default {
		return c.Name
	}
	// A category's own match names next, in the categories' order.
	if m := MatchCategory(name, indexer, list); m != "" {
		return m
	}
	names := make([]string, 0, len(list))
	for _, c := range list {
		if c.Name != categories.Default {
			names = append(names, c.Name)
		}
	}
	return GuessCategory(name, indexer, names)
}

// FindMatches returns the candidates that are the same download as hash and
// name: those with the same NZB hash or the same normalised name (see
// NormalizeName). A candidate matches once, by hash when both apply.
func FindMatches(cands []job.Candidate, hash, name string) []Match {
	norm := NormalizeName(name)
	var out []Match
	for _, c := range cands {
		switch {
		case hash != "" && c.Hash == hash:
			out = append(out, Match{By: "hash", Job: c})
		case norm != "" && NormalizeName(c.Name) == norm:
			out = append(out, Match{By: "name", Job: c})
		}
	}
	return out
}

// NormalizeName reduces a job name to what identifies the release: without a
// {{password}} suffix or NZB file extension, lower case, with dots,
// underscores, dashes and plus signs read as spaces and runs of spaces
// collapsed. "Spring.Blender_Studio-4K.nzb" and "spring blender studio 4k"
// normalise to the same text.
func NormalizeName(name string) string {
	n, _ := job.SplitNamePassword(strings.TrimSpace(name))
	n = NameFromFilename(n)
	if n == "untitled" {
		return ""
	}
	n = strings.Map(func(r rune) rune {
		switch r {
		case '.', '_', '-', '+':
			return ' '
		}
		return unicode.ToLower(r)
	}, n)
	return strings.Join(strings.Fields(n), " ")
}

var (
	reEpisode = lazyre.New(`(?i)\bs\d{1,2}[ ._-]?e\d{1,3}\b|\b\d{1,2}x\d{2}\b|\bseason[ ._-]?\d+\b`)
	reMovie   = lazyre.New(`(?i)\b(2160p|1080p|720p|4k|uhd|blu-?ray|bdrip|web-?dl|webrip|hdrip|dvdrip|remux|x26[45]|hevc)\b`)
	reAudio   = lazyre.New(`(?i)\b(flac|mp3|aac|ogg|opus|discography|podcast|audiobook|ost)\b`)
	reSoft    = lazyre.New(`(?i)\b(x64|x86|portable|setup|installer|keygen|iso)\b`)
)

// categoryAliases lists, per heuristic, the category names that satisfy it.
// A heuristic only answers with a category that exists.
var categoryAliases = map[string][]string{
	"tv":       {"tv", "series", "shows", "television"},
	"movies":   {"movies", "movie", "films", "film"},
	"audio":    {"audio", "music", "podcasts"},
	"software": {"software", "apps"},
}

// GuessCategory proposes one of cats (the configured category names) for a
// release. It never invents a category: the answer is "" when nothing
// fits. The rules, in order:
//
//  1. A category name that the indexer's category (the NZB's "category"
//     meta tag, e.g. "TV > HD") or the release name contains as whole
//     words; the longest such name wins, the indexer's category before the name.
//  2. Name heuristics, answering a category of the matching kind when one
//     exists (see categoryAliases): season or episode markers mean tv, audio
//     format or podcast words mean audio, a resolution or source (1080p,
//     BluRay, WEB-DL) means movies, installer words mean software.
func GuessCategory(name string, indexer []string, cats []string) string {
	if len(cats) == 0 {
		return ""
	}
	for _, hay := range append(append([]string{}, indexer...), name) {
		if c := containsWord(hay, cats); c != "" {
			return c
		}
	}
	kind := ""
	switch {
	case reEpisode.MatchString(name):
		kind = "tv"
	case reAudio.MatchString(name):
		kind = "audio"
	case reMovie.MatchString(name):
		kind = "movies"
	case reSoft.MatchString(name):
		kind = "software"
	}
	for _, alias := range categoryAliases[kind] {
		for _, c := range cats {
			if strings.EqualFold(c, alias) {
				return c
			}
		}
	}
	return ""
}

// containsWord returns the longest of cats that occurs in hay as whole words.
func containsWord(hay string, cats []string) string {
	norm := " " + NormalizeName(strings.NewReplacer(">", " ", "/", " ", ":", " ").Replace(hay)) + " "
	best := ""
	for _, c := range cats {
		cn := NormalizeName(c)
		if cn == "" || len(c) <= len(best) {
			continue
		}
		if strings.Contains(norm, " "+cn+" ") {
			best = c
		}
	}
	return best
}
