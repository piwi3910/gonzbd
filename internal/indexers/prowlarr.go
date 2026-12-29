package indexers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/tlsverify"
)

// ProwlarrCategory is a category an indexer of Prowlarr lists in its capabilities.
type ProwlarrCategory struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// prowlarrRaw is the part of Prowlarr's IndexerResource Gonzo reads: id, name,
// enable, protocol, implementation and capabilities.categories (the tree of
// IndexerCategory with subCategories), see GET /api/v1/indexer.
type prowlarrRaw struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	Enable         bool   `json:"enable"`
	Protocol       string `json:"protocol"`
	Implementation string `json:"implementation"`
	Capabilities   struct {
		Categories []prowlarrCat `json:"categories"`
	} `json:"capabilities"`
}

type prowlarrCat struct {
	ID            int           `json:"id"`
	Name          string        `json:"name"`
	SubCategories []prowlarrCat `json:"subCategories"`
}

// flattenCats returns the categories of the tree, parents before their children.
func flattenCats(in []prowlarrCat, into []ProwlarrCategory) []ProwlarrCategory {
	for _, c := range in {
		if c.ID > 0 && len(into) < 2000 {
			into = append(into, ProwlarrCategory{ID: c.ID, Name: clip(c.Name, 100)})
		}
		into = flattenCats(c.SubCategories, into)
	}
	return into
}

// errNotProwlarr is what an answer that is not Prowlarr's indexer list says.
var errNotProwlarr = errors.New("the address did not answer like Prowlarr; check the address and that it is Prowlarr's own")

// parseProwlarrAll reads GET /api/v1/indexer of Prowlarr and returns every
// indexer with its protocol; the callers keep the usenet ones.
func parseProwlarrAll(body []byte) ([]prowlarrIndexer, error) {
	var raw []prowlarrRaw
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, errNotProwlarr
	}
	out := make([]prowlarrIndexer, 0, len(raw))
	for _, r := range raw {
		if r.ID <= 0 {
			continue
		}
		out = append(out, prowlarrIndexer{
			ProwlarrIndexer: ProwlarrIndexer{ID: r.ID, Name: clip(r.Name, 100), Enabled: r.Enable, Implementation: clip(r.Implementation, 60),
				Protocol: strings.ToLower(r.Protocol)},
			Protocol:   strings.ToLower(r.Protocol),
			Categories: flattenCats(r.Capabilities.Categories, nil),
		})
	}
	return out, nil
}

type prowlarrIndexer struct {
	ProwlarrIndexer
	Protocol   string
	Categories []ProwlarrCategory
}

// usenet says the indexer is a usenet one.
func (p prowlarrIndexer) usenet() bool { return p.Protocol == ProtocolUsenet }

// torrent says the indexer is a torrent one.
func (p prowlarrIndexer) torrent() bool { return p.Protocol == ProtocolTorrent }

// supported says Gonzo can search the indexer: Prowlarr serves a usenet indexer as Newznab and a torrent
// indexer as Torznab. An indexer of another protocol is left alone.
func (p prowlarrIndexer) supported() bool { return p.usenet() || p.torrent() }

// indexerType is the dialect Prowlarr speaks for the indexer.
func (p prowlarrIndexer) indexerType() string {
	if p.torrent() {
		return TypeTorznab
	}
	return TypeNewznab
}

// prowlarrMessage returns the text of a Prowlarr error body: its API answers
// {"message": "..."} (NzbDroneClientException) or a problem document with a
// "title" or "detail"; anything else is not shown.
func prowlarrMessage(body []byte) string {
	var m struct {
		Message string `json:"message"`
		Error   string `json:"error"`
		Detail  string `json:"detail"`
		Title   string `json:"title"`
	}
	if json.Unmarshal(body, &m) != nil {
		return ""
	}
	for _, s := range []string{m.Message, m.Detail, m.Error, m.Title} {
		if s = strings.TrimSpace(s); s != "" {
			return clip(s, 300)
		}
	}
	return ""
}

// prowlarrErr words a failed request to Prowlarr for people: a refused key
// says so, an error Prowlarr explained carries its message, and the key never
// appears.
func prowlarrErr(err error, key string) error {
	key = strings.TrimSpace(key)
	scrub := func(s string) *ProwlarrError {
		if key != "" {
			s = strings.ReplaceAll(s, key, intake.Redacted)
		}
		return &ProwlarrError{intake.RedactText(s)}
	}
	var se *intake.StatusError
	switch {
	case errors.As(err, &se):
		switch se.Code {
		case http.StatusUnauthorized, http.StatusForbidden:
			return scrub("Prowlarr refused the API key")
		case http.StatusNotFound:
			return scrub("Prowlarr answered 404 Not Found; check the address, including its URL base")
		}
		if m := prowlarrMessage(se.Body); m != "" {
			return scrub("Prowlarr answered " + se.Status + ": " + m)
		}
		return scrub("Prowlarr answered " + se.Status)
	case strings.Contains(err.Error(), "answered 401"):
		return scrub("Prowlarr refused the API key")
	}
	return scrub(err.Error())
}

// ProwlarrError is a failure of a request to Prowlarr, worded for people and
// free of the API key.
type ProwlarrError struct{ Msg string }

func (e *ProwlarrError) Error() string { return e.Msg }

// prowlarrGET asks Prowlarr's API (path starts with /api/v1) with its key in
// the X-Api-Key header, through the outbound proxy and under the address
// policy; the address of Prowlarr itself may be private.
func (s *Service) prowlarrGET(ctx context.Context, base, key, path string, maxBytes int64) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, s.o.Timeout)
	defer cancel()
	resp, err := s.o.Fetcher.FetchFeed(ctx, intake.FeedRequest{
		URL: base + path, MaxBytes: maxBytes, TrustHosts: trustOf(base), TLSClass: tlsverify.Indexers,
		Header: map[string]string{"X-Api-Key": strings.TrimSpace(key), "Accept": "application/json"},
	})
	if err != nil {
		return nil, prowlarrErr(err, key)
	}
	return resp.Body, nil
}

// ProwlarrStatus is what Prowlarr's GET /api/v1/system/status says about itself.
type ProwlarrStatus struct {
	AppName      string `json:"appName"`
	InstanceName string `json:"instanceName"`
	Version      string `json:"version"`
}

// Line is "Prowlarr 1.21.2".
func (p ProwlarrStatus) Line() string {
	name := p.AppName
	if name == "" {
		name = "Prowlarr"
	}
	return strings.TrimSpace(name + " " + p.Version)
}

// checkProwlarr cleans and checks the address and key of a Prowlarr.
func checkProwlarr(rawURL, key string) (string, error) {
	base, err := ProwlarrBase(rawURL)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(key) == "" {
		return "", &FieldError{"api_key", "enter the API key of Prowlarr (Settings, General)"}
	}
	return base, nil
}

// ProbeProwlarr is the connection test of the Prowlarr integration: it reads
// GET /api/v1/system/status and GET /api/v1/indexer, and returns a line about
// what it found. It changes nothing.
func (s *Service) ProbeProwlarr(ctx context.Context, rawURL, key string) (string, error) {
	base, err := checkProwlarr(rawURL, key)
	if err != nil {
		return "", err
	}
	body, err := s.prowlarrGET(ctx, base, key, "/api/v1/system/status", 1<<20)
	if err != nil {
		return "", err
	}
	var st ProwlarrStatus
	if json.Unmarshal(body, &st) != nil || st.Version == "" {
		return "", errNotProwlarr
	}
	list, err := s.prowlarrList(ctx, base, key)
	if err != nil {
		return "", err
	}
	usenet, torrent := 0, 0
	for _, p := range list {
		switch {
		case p.usenet():
			usenet++
		case p.torrent():
			torrent++
		}
	}
	return st.Line() + ", " + plural(usenet, "usenet indexer") + ", " + plural(torrent, "torrent indexer"), nil
}

func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return strconv.Itoa(n) + " " + noun + "s"
}

// prowlarrList reads every indexer of a Prowlarr.
func (s *Service) prowlarrList(ctx context.Context, base, key string) ([]prowlarrIndexer, error) {
	body, err := s.prowlarrGET(ctx, base, key, "/api/v1/indexer", 16<<20)
	if err != nil {
		return nil, err
	}
	return parseProwlarrAll(body)
}

// ImportResult is what ImportProwlarr did.
type ImportResult struct {
	Imported []Indexer
	// Skipped counts the indexers that were already imported.
	Skipped int
}

// ImportProwlarr adds the chosen usenet and torrent indexers of a Prowlarr (all of them
// when ids is empty) as Newznab and Torznab indexers that point at Prowlarr's per-indexer
// proxy, {prowlarr}/{id}/api, with Prowlarr's API key. An indexer that points
// at the same address already is skipped. They are enabled when Prowlarr has
// them enabled. This is the one-off import: the indexers are the user's from
// then on; the Prowlarr integration keeps indexers in step instead.
func (s *Service) ImportProwlarr(ctx context.Context, baseURL, apiKey string, ids []int) (ImportResult, error) {
	base, err := ProwlarrBase(baseURL)
	if err != nil {
		return ImportResult{}, err
	}
	list, err := s.ListProwlarr(ctx, base, apiKey)
	if err != nil {
		return ImportResult{}, err
	}
	want := map[int]bool{}
	for _, id := range ids {
		want[id] = true
	}
	var res ImportResult
	for _, p := range list {
		if len(want) > 0 && !want[p.ID] {
			continue
		}
		if p.Imported {
			res.Skipped++
			continue
		}
		ix := Indexer{Name: p.Name, URL: ProwlarrProxyURL(base, p.ID), APIKey: strings.TrimSpace(apiKey), Enabled: p.Enabled, Source: "prowlarr", Type: typeOfProtocol(p.Protocol)}
		if ix.Name == "" {
			ix.Name = "Prowlarr " + base
		}
		made, err := s.o.Repo.Create(ctx, ix, s.o.Now())
		if err != nil {
			return res, err
		}
		res.Imported = append(res.Imported, made)
	}
	return res, nil
}

func typeOfProtocol(p string) string {
	if p == ProtocolTorrent {
		return TypeTorznab
	}
	return TypeNewznab
}

// ListProwlarr reads the indexers of a Prowlarr through GET /api/v1/indexer
// and returns the usenet and the torrent ones; an indexer of another protocol is left out.
func (s *Service) ListProwlarr(ctx context.Context, baseURL, apiKey string) ([]ProwlarrIndexer, error) {
	base, err := checkProwlarr(baseURL, apiKey)
	if err != nil {
		return nil, err
	}
	all, err := s.prowlarrList(ctx, base, apiKey)
	if err != nil {
		return nil, err
	}
	have, err := s.o.Repo.List(ctx)
	if err != nil {
		return nil, err
	}
	urls := map[string]bool{}
	for _, ix := range have {
		urls[strings.TrimSpace(ix.URL)] = true
	}
	list := []ProwlarrIndexer{}
	for _, p := range all {
		if !p.supported() {
			continue
		}
		p.Imported = urls[ProwlarrProxyURL(base, p.ID)]
		list = append(list, p.ProwlarrIndexer)
	}
	return list, nil
}
