package indexers

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/intake"
)

// ProwlarrSearchID is the id the Search page gives Prowlarr in the list of
// indexers that answered: the search is one request to Prowlarr, which asks its
// own indexers.
const ProwlarrSearchID = "prowlarr"

// prowlarrRelease is the part of Prowlarr's ReleaseResource a search reads:
// guid, indexerId, indexer, title, size, grabs, files, publishDate, downloadUrl,
// infoUrl, commentUrl, imdbId, tvdbId, protocol and categories.
type prowlarrRelease struct {
	GUID        string        `json:"guid"`
	Size        int64         `json:"size"`
	Files       *int          `json:"files"`
	Grabs       *int          `json:"grabs"`
	IndexerID   int           `json:"indexerId"`
	Indexer     string        `json:"indexer"`
	Title       string        `json:"title"`
	IMDB        int           `json:"imdbId"`
	TVDB        int           `json:"tvdbId"`
	PublishDate string        `json:"publishDate"`
	CommentURL  string        `json:"commentUrl"`
	DownloadURL string        `json:"downloadUrl"`
	InfoURL     string        `json:"infoUrl"`
	Protocol    string        `json:"protocol"`
	Categories  []prowlarrCat `json:"categories"`
	// The swarm of a torrent release: seeders and leechers, and its info hash and magnet link.
	Seeders   *int   `json:"seeders"`
	Leechers  *int   `json:"leechers"`
	InfoHash  string `json:"infoHash"`
	MagnetURL string `json:"magnetUrl"`
}

// prowlarrType is the Newznab function Prowlarr's SearchResource.Type takes
// (its ReleaseSearchService switches on "tvsearch", "movie", "music", "book"
// and treats anything else as a basic search).
func prowlarrType(t string) string {
	switch t {
	case TypeTV:
		return "tvsearch"
	case TypeMovie:
		return "movie"
	}
	return "search"
}

// prowlarrQuery builds the query text of a search. Prowlarr's SearchResource
// has a Query and a Type and nothing else for the season, the episode or an id:
// its NewznabRequest.QueryToParams reads those from tokens in the query, such as
// {season:1}{episode:2}{tvdbid:123} for a tvsearch and {imdbid:tt123} for a movie.
func prowlarrQuery(q Query) string {
	text := q.Q
	add := func(k, v string) {
		if v != "" {
			text += "{" + k + ":" + v + "}"
		}
	}
	switch q.Type {
	case TypeTV:
		if q.Season > 0 {
			add("season", strconv.Itoa(q.Season))
		}
		if q.Episode > 0 {
			add("episode", strconv.Itoa(q.Episode))
		}
		add("tvdbid", q.TVDB)
		if q.IMDB != "" {
			add("imdbid", "tt"+q.IMDB)
		}
	case TypeMovie:
		if q.IMDB != "" {
			add("imdbid", "tt"+q.IMDB)
		}
	}
	return text
}

// ProwlarrSearchParams is the query string of GET /api/v1/search: query, type,
// indexerIds, categories, limit and offset, as Prowlarr's SearchResource names them.
func ProwlarrSearchParams(q Query) url.Values {
	v := url.Values{}
	v.Set("query", prowlarrQuery(q))
	v.Set("type", prowlarrType(q.Type))
	for _, id := range q.IndexerIDs {
		if n, err := strconv.Atoi(strings.TrimPrefix(id, ProwlarrSearchID+":")); err == nil && n > 0 {
			v.Add("indexerIds", strconv.Itoa(n))
		}
	}
	for _, c := range q.Categories {
		v.Add("categories", strconv.Itoa(c))
	}
	v.Set("limit", strconv.Itoa(q.Limit))
	if q.Offset > 0 {
		v.Set("offset", strconv.Itoa(q.Offset))
	}
	return v
}

func collectCats(in []prowlarrCat) (ids []int, names []string) {
	for _, c := range flattenCats(in, nil) {
		if c.Name == "" {
			continue // a custom category of Prowlarr's has an id and no name
		}
		ids = append(ids, c.ID)
		names = append(names, c.Name)
	}
	return ids, names
}

// parseProwlarrSearch reads the answer of GET /api/v1/search: a JSON list of
// releases, usenet and torrent. A release of another protocol, and one without a
// download address (or a magnet link, for a torrent), is skipped.
func parseProwlarrSearch(body []byte) (rels []Found, err error) {
	var raw []prowlarrRelease
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, errNotProwlarr
	}
	for _, r := range raw {
		protocol := strings.ToLower(r.Protocol)
		if protocol == "" {
			protocol = ProtocolUsenet
		}
		if protocol != ProtocolUsenet && protocol != ProtocolTorrent {
			continue
		}
		link := httpOnly(r.DownloadURL)
		magnet := ""
		if protocol == ProtocolTorrent {
			magnet = magnetOnly(r.MagnetURL)
		}
		title := strings.TrimSpace(r.Title)
		if (link == "" && magnet == "") || title == "" {
			continue
		}
		rel := Release{GUID: strings.TrimSpace(r.GUID), Title: clip(title, 500), Link: link, Size: max(r.Size, 0), Protocol: protocol,
			Details: httpOnly(r.InfoURL), Published: parseDate(r.PublishDate)}
		if protocol == ProtocolTorrent {
			rel.Magnet, rel.InfoHash = magnet, cleanHash(r.InfoHash)
			if rel.InfoHash == "" {
				rel.InfoHash = hashOfMagnet(magnet)
			}
			if r.Seeders != nil {
				rel.Seeders = new(max(*r.Seeders, 0))
			}
			if r.Seeders != nil || r.Leechers != nil { // peers are seeders and leechers together, as Torznab counts them
				n := 0
				if r.Seeders != nil {
					n += max(*r.Seeders, 0)
				}
				if r.Leechers != nil {
					n += max(*r.Leechers, 0)
				}
				rel.Peers = &n
			}
		}
		if rel.Published.IsZero() {
			if t, err := time.Parse(time.RFC3339, strings.TrimSpace(r.PublishDate)); err == nil {
				rel.Published = t.UTC()
			}
		}
		if rel.Details == "" {
			rel.Details = httpOnly(r.CommentURL)
		}
		if r.Grabs != nil {
			rel.Grabs = max(*r.Grabs, 0)
		}
		if r.Files != nil {
			rel.Files = max(*r.Files, 0)
		}
		if r.IMDB > 0 {
			rel.IMDB = strconv.Itoa(r.IMDB)
		}
		if r.TVDB > 0 {
			rel.TVDB = strconv.Itoa(r.TVDB)
		}
		rel.Categories, rel.CatNames = collectCats(r.Categories)
		if rel.GUID == "" {
			rel.GUID = firstNonEmpty(link, magnet)
		}
		name := clip(strings.TrimSpace(r.Indexer), 100)
		if name == "" {
			name = "Prowlarr"
		}
		rels = append(rels, Found{Release: rel, From: IndexerRef{ID: ProwlarrSearchID + ":" + strconv.Itoa(r.IndexerID), Name: name}})
	}
	return rels, nil
}

// searchProwlarr sends the search to Prowlarr as one request, GET /api/v1/search,
// and shows what it returns with the indexer each result came from. Gonzo's own
// indexers are not asked, and the request limits are Prowlarr's.
func (s *Service) searchProwlarr(ctx context.Context, cfg ProwlarrConfig, q Query) (Outcome, error) {
	out := Outcome{Results: []Result{}, Indexers: []IndexerStatus{}}
	st := IndexerStatus{ID: ProwlarrSearchID, Name: cfg.Name, Status: StatusOK}
	if st.Name == "" {
		st.Name = "Prowlarr"
	}
	start := s.o.Now()
	finish := func(err error) (Outcome, error) {
		st.ElapsedMS = s.o.Now().Sub(start).Milliseconds()
		if err != nil {
			st.Status, st.Error = StatusError, clip(err.Error(), 300)
			st.Code, st.Params = codeOf(err)
		}
		out.Indexers = append(out.Indexers, st)
		return out, nil
	}
	base, err := checkProwlarr(cfg.URL, cfg.APIKey)
	if err != nil {
		var fe *FieldError
		if errors.As(err, &fe) {
			err = errors.New(fe.Detail)
		}
		return finish(err)
	}
	body, err := s.prowlarrGET(ctx, base, cfg.APIKey, "/api/v1/search?"+ProwlarrSearchParams(q).Encode(), s.o.MaxBody*2)
	s.noteProwlarr(base, "search", err)
	if err != nil {
		return finish(err)
	}
	found, err := parseProwlarrSearch(body)
	if err != nil {
		return finish(err)
	}
	st.Count = len(found)

	cutoff := time.Time{}
	if q.MaxAge > 0 {
		cutoff = s.o.Now().Add(-time.Duration(q.MaxAge) * 24 * time.Hour)
	}
	kept := found[:0]
	for _, f := range found {
		switch {
		case q.MinSize > 0 && f.Size < q.MinSize, q.MaxSize > 0 && f.Size > q.MaxSize:
			continue
		case !cutoff.IsZero() && !f.Published.IsZero() && f.Published.Before(cutoff):
			continue
		}
		kept = append(kept, f)
	}
	hits := Merge(kept)
	Sort(hits, q.Sort, q.Ascending)
	out.Total = len(hits)
	if len(hits) > q.Limit {
		hits = hits[:q.Limit]
	}
	trust := trustOf(base)
	out.Results = make([]Result, len(hits))
	for i, h := range hits {
		r := Result{Title: h.Title, Protocol: h.Protocol, Seeders: h.Seeders, Peers: h.Peers, Size: h.Size, Grabs: h.Grabs, Files: h.Files,
			Published: h.Published, Indexers: h.Indexers, Season: h.Season, Episode: h.Episode, IMDB: h.IMDB, TVDB: h.TVDB, Categories: []ResultCategory{}}
		var names []string
		for k, id := range h.Categories {
			n := ""
			if k < len(h.CatNames) {
				n = h.CatNames[k]
			}
			r.Categories = append(r.Categories, ResultCategory{ID: id, Name: n})
			if n != "" && !slices.Contains(names, n) {
				names = append(names, n)
			}
		}
		if h.Details != "" {
			r.Details = intake.RedactURL(h.Details)
		}
		s.fill(&r, h)
		r.ID = s.refs.put(Ref{IndexerID: h.Indexers[0].ID, Indexer: h.Indexers[0].Name, Link: h.Link, TrustHosts: trust, Title: h.Title, Size: h.Size, Categories: names,
			Protocol: h.Protocol, Magnet: h.Magnet, InfoHash: h.InfoHash})
		out.Results[i] = r
	}
	return finish(nil)
}
