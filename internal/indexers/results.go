package indexers

import (
	"errors"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/piwi3910/gonzo/internal/torrentmeta"
)

// Release is one search hit of one indexer, as the RSS item says it.
type Release struct {
	GUID  string
	Title string
	// Link is where the NZB is fetched; it usually carries the API key and
	// never leaves the process.
	Link       string
	Details    string // the indexer's page for the release, if any
	Published  time.Time
	Size       int64
	Grabs      int
	Files      int
	Categories []int
	CatNames   []string // the <category> texts
	Season     string
	Episode    string
	IMDB       string
	TVDB       string

	// Protocol is ProtocolUsenet or ProtocolTorrent. A torrent has a swarm (Seeders and Peers, nil when the
	// indexer does not say), an InfoHash (lower case hex) and a Magnet link when the indexer gives one; its
	// Link is then the address of the .torrent file, which may be empty when only the magnet link is given.
	Protocol string
	Seeders  *int
	Peers    *int
	InfoHash string
	Magnet   string
}

type attrXML struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value,attr"`
}

type itemXML struct {
	Title     string   `xml:"title"`
	GUID      string   `xml:"guid"`
	Link      string   `xml:"link"`
	Comments  string   `xml:"comments"`
	PubDate   string   `xml:"pubDate"`
	Category  []string `xml:"category"`
	Enclosure struct {
		URL    string `xml:"url,attr"`
		Length string `xml:"length,attr"`
		Type   string `xml:"type,attr"`
	} `xml:"enclosure"`
	Attrs []attrXML `xml:"attr"`
}

type rssXML struct {
	Channel struct {
		Items  []itemXML `xml:"item"`
		Limits struct {
			Current string `xml:"apicurrent,attr"`
			Max     string `xml:"apimax,attr"`
		} `xml:"apilimits"`
		Response struct {
			Offset string `xml:"offset,attr"`
			Total  string `xml:"total,attr"`
		} `xml:"response"`
	} `xml:"channel"`
}

// Page is a parsed search answer.
type Page struct {
	Releases []Release
	// APICurrent and APIMax are the indexer's own count of requests, when it
	// sends <newznab:apilimits>; APIMax 0 when it does not.
	APICurrent, APIMax int
	Total              int
}

var pubLayouts = []string{
	time.RFC1123Z, time.RFC1123, "Mon, 2 Jan 2006 15:04:05 -0700", "Mon, 2 Jan 2006 15:04:05 MST",
	time.RFC822Z, time.RFC822, time.RFC3339,
}

func parseDate(s string) time.Time {
	s = strings.TrimSpace(s)
	for _, l := range pubLayouts {
		if t, err := time.Parse(l, s); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}

// httpOnly returns raw when it is an absolute http(s) address, otherwise "".
func httpOnly(raw string) string {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	return raw
}

// ParseResults reads a t=search, t=tvsearch or t=movie answer. An item
// without a title or without an NZB address is skipped.
func ParseResults(body []byte) (Page, error) {
	root, err := rootOf(body)
	if err != nil {
		return Page{}, err
	}
	if err := errorOf(body, root); err != nil {
		return Page{}, err
	}
	if root != "rss" {
		return Page{}, errors.New("the indexer did not answer with search results")
	}
	var x rssXML
	if err := decoder(body).Decode(&x); err != nil {
		return Page{}, errors.New("the search results cannot be read")
	}
	p := Page{APICurrent: atoi(x.Channel.Limits.Current), APIMax: atoi(x.Channel.Limits.Max), Total: atoi(x.Channel.Response.Total)}
	for _, it := range x.Channel.Items {
		r := Release{GUID: strings.TrimSpace(it.GUID), Title: strings.TrimSpace(it.Title), Published: parseDate(it.PubDate), Protocol: ProtocolUsenet}
		r.Link = httpOnly(it.Enclosure.URL)
		if r.Link == "" {
			r.Link = httpOnly(it.Link)
		}
		// A torrent's enclosure or link may be its magnet link (Torznab's enclosure is a .torrent address or a magnet link).
		for _, c := range []string{it.Enclosure.URL, it.Link} {
			if m := magnetOnly(c); m != "" && r.Magnet == "" {
				r.Magnet = m
			}
		}
		torrent := strings.Contains(strings.ToLower(it.Enclosure.Type), "bittorrent") || r.Magnet != ""
		r.Details = httpOnly(it.Comments)
		if r.Details == "" {
			r.Details = httpOnly(it.GUID)
		}
		if n, err := strconv.ParseInt(strings.TrimSpace(it.Enclosure.Length), 10, 64); err == nil && n > 0 {
			r.Size = n
		}
		for _, c := range it.Category {
			if c = clip(c, 100); c != "" {
				r.CatNames = append(r.CatNames, c)
			}
		}
		for _, a := range it.Attrs {
			v := strings.TrimSpace(a.Value)
			switch strings.ToLower(a.Name) {
			case "category":
				if n := atoi(v); n > 0 {
					r.Categories = append(r.Categories, n)
				}
			case "size":
				if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
					r.Size = n
				}
			case "grabs":
				r.Grabs = atoi(v)
			case "seeders", "peers":
				// The torznab:attr names of the Torznab specification (1.3 draft): seeders and peers (seeders and
				// leechers together) as integers. An attribute that is not a number says nothing.
				if n, err := strconv.Atoi(v); err == nil && n >= 0 {
					torrent = true
					if strings.EqualFold(a.Name, "seeders") {
						r.Seeders = &n
					} else {
						r.Peers = &n
					}
				}
			case "infohash":
				torrent = true
				r.InfoHash = cleanHash(v)
			case "magneturl":
				torrent = true
				if m := magnetOnly(v); m != "" {
					r.Magnet = m
				}
			case "files":
				r.Files = atoi(v)
			case "season":
				r.Season = clip(v, 20)
			case "episode":
				r.Episode = clip(v, 20)
			case "imdb":
				r.IMDB = clip(v, 20)
			case "tvdbid":
				r.TVDB = clip(v, 20)
			}
		}
		if torrent {
			r.Protocol = ProtocolTorrent
			if r.InfoHash == "" {
				r.InfoHash = hashOfMagnet(r.Magnet)
			}
		}
		if r.Title == "" || (r.Link == "" && r.Magnet == "") {
			continue
		}
		if r.GUID == "" {
			r.GUID = firstNonEmpty(r.Link, r.Magnet)
		}
		p.Releases = append(p.Releases, r)
	}
	return p, nil
}

// magnetOnly returns raw when it is a magnet link, otherwise "".
func magnetOnly(raw string) string {
	raw = strings.TrimSpace(raw)
	if len(raw) > 8 && strings.EqualFold(raw[:8], "magnet:?") && len(raw) <= 8192 {
		return raw
	}
	return ""
}

// cleanHash returns a 40 digit hex info hash in lower case, or "".
func cleanHash(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if len(s) != 40 {
		return ""
	}
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return ""
		}
	}
	return s
}

// hashOfMagnet returns the info hash (lower case hex) a magnet link names, "" when it names none.
func hashOfMagnet(m string) string {
	mg, err := torrentmeta.ParseMagnet(m)
	if err != nil {
		return ""
	}
	return mg.InfoHash
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// NormalizeTitle reduces a release title to lower-case letters and digits, so
// "Show.S01E02.1080p" and "show s01e02 1080p" are the same.
func NormalizeTitle(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Hit is a release found by one or more indexers, after merging.
type Hit struct {
	Release
	// Indexers lists who has it: the first is the indexer whose link is used.
	Indexers []IndexerRef
}

// IndexerRef names an indexer in a result.
type IndexerRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Found is a release with the indexer that returned it.
type Found struct {
	Release
	From IndexerRef
}

// Merge combines the results of several indexers and removes duplicates: the
// same GUID, then the same normalised title with the same size. The first of
// a group (in the order of in, which is the order of the indexers) keeps its
// link; the others add themselves to Indexers and the largest grab count wins.
func Merge(in []Found) []Hit {
	var out []Hit
	byGUID := map[string]int{}
	byTitle := map[string]int{}
	byHash := map[string]int{}
	for _, f := range in {
		tkey := ""
		if f.Size > 0 {
			tkey = NormalizeTitle(f.Title) + "|" + strconv.FormatInt(f.Size, 10)
		}
		idx, ok := -1, false
		if f.GUID != "" {
			idx, ok = lookup(byGUID, f.GUID)
		}
		if !ok && f.InfoHash != "" {
			idx, ok = lookup(byHash, f.InfoHash) // the same torrent under another guid or title
		}
		if !ok && tkey != "" {
			idx, ok = lookup(byTitle, tkey)
		}
		if ok {
			h := &out[idx]
			if !hasRef(h.Indexers, f.From.ID) {
				h.Indexers = append(h.Indexers, f.From)
			}
			h.Grabs = max(h.Grabs, f.Grabs)
			if h.Protocol == ProtocolTorrent && f.Protocol == ProtocolTorrent {
				h.Seeders, h.Peers = maxSwarm(h.Seeders, f.Seeders), maxSwarm(h.Peers, f.Peers)
				if h.Magnet == "" && h.Link == "" {
					h.Magnet, h.Link = f.Magnet, f.Link
				}
			}
			if f.InfoHash != "" {
				byHash[f.InfoHash] = idx
			}
			if h.Published.IsZero() {
				h.Published = f.Published
			}
			if f.GUID != "" {
				byGUID[f.GUID] = idx
			}
			continue
		}
		out = append(out, Hit{Release: f.Release, Indexers: []IndexerRef{f.From}})
		if f.InfoHash != "" {
			byHash[f.InfoHash] = len(out) - 1
		}
		if f.GUID != "" {
			byGUID[f.GUID] = len(out) - 1
		}
		if tkey != "" {
			byTitle[tkey] = len(out) - 1
		}
	}
	return out
}

// maxSwarm returns the larger of two swarm figures, nil only when neither is known.
func maxSwarm(a, b *int) *int {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	}
	return new(max(*a, *b))
}

func lookup(m map[string]int, k string) (int, bool) { i, ok := m[k]; return i, ok }

func hasRef(refs []IndexerRef, id string) bool {
	for _, r := range refs {
		if r.ID == id {
			return true
		}
	}
	return false
}

// Sort keys.
const (
	SortAge   = "age"
	SortSize  = "size"
	SortGrabs = "grabs"
	SortTitle = "title"
	// SortSeeders puts the largest swarm first; a result without seeders (every usenet result) comes last.
	SortSeeders = "seeders"
	// SortPopularity puts the most wanted first, NZBs by grabs and torrents by seeders in one list (GONZBD-316);
	// a result that reports neither comes last, whichever the order.
	SortPopularity = "popularity"
)

// Sort orders hits. by is SortAge (newest first), SortSize and SortGrabs
// (largest first) or SortTitle (A to Z); asc reverses it. The order is stable
// and ties fall back to the title, so a search is repeatable.
func Sort(hits []Hit, by string, asc bool) {
	less := func(a, b Hit) int {
		switch by {
		case SortSize:
			return cmp64(b.Size, a.Size)
		case SortGrabs:
			return cmp64(int64(b.Grabs), int64(a.Grabs))
		case SortSeeders:
			return cmp64(seedersOf(b), seedersOf(a))
		case SortPopularity:
			return cmp64(popularityValue(b), popularityValue(a))
		case SortTitle:
			return strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
		}
		return cmp64(b.Published.Unix(), a.Published.Unix())
	}
	sort.SliceStable(hits, func(i, j int) bool {
		// A release with no date or no popularity is last in both orders: it is not the oldest or the least wanted.
		if by == SortAge || by == SortPopularity {
			ki, kj := unknownKey(hits[i], by), unknownKey(hits[j], by)
			if ki != kj {
				return kj
			}
		}
		c := less(hits[i], hits[j])
		if c == 0 {
			return strings.ToLower(hits[i].Title) < strings.ToLower(hits[j].Title)
		}
		if asc {
			return c > 0
		}
		return c < 0
	})
}

// unknownKey says the key a sort by is not known for the hit.
func unknownKey(h Hit, by string) bool {
	if by == SortAge {
		return h.Published.IsZero()
	}
	return popularityOf(h.Release) == nil
}

func popularityValue(h Hit) int64 {
	if p := popularityOf(h.Release); p != nil {
		return int64(p.Value)
	}
	return 0
}

// seedersOf is the key of SortSeeders: a usenet result has no swarm and comes after a torrent whose swarm is unknown.
func seedersOf(h Hit) int64 {
	if h.Seeders == nil {
		if h.Protocol == ProtocolTorrent {
			return 0
		}
		return -1
	}
	return int64(*h.Seeders)
}

func cmp64(a, b int64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
