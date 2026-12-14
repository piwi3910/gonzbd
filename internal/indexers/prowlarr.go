package indexers

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
)

// parseProwlarr reads GET /api/v1/indexer of Prowlarr (IndexerResource: id,
// name, enable, protocol, implementation) and keeps the usenet indexers.
func parseProwlarr(body []byte) ([]ProwlarrIndexer, error) {
	var raw []struct {
		ID             int    `json:"id"`
		Name           string `json:"name"`
		Enable         bool   `json:"enable"`
		Protocol       string `json:"protocol"`
		Implementation string `json:"implementation"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, errors.New("the address did not answer like Prowlarr; check the address and that it is Prowlarr's own")
	}
	out := []ProwlarrIndexer{}
	for _, r := range raw {
		if !strings.EqualFold(r.Protocol, "usenet") || r.ID <= 0 {
			continue
		}
		out = append(out, ProwlarrIndexer{ID: r.ID, Name: clip(r.Name, 100), Enabled: r.Enable, Implementation: clip(r.Implementation, 60)})
	}
	return out, nil
}

// ImportResult is what ImportProwlarr did.
type ImportResult struct {
	Imported []Indexer
	// Skipped counts the indexers that were already imported.
	Skipped int
}

// ImportProwlarr adds the chosen usenet indexers of a Prowlarr (all of them
// when ids is empty) as indexers that point at Prowlarr's per-indexer Newznab
// proxy, {prowlarr}/{id}/api, with Prowlarr's API key. An indexer that points
// at the same address already is skipped. They are enabled when Prowlarr has
// them enabled.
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
		ix := Indexer{Name: p.Name, URL: ProwlarrProxyURL(base, p.ID), APIKey: strings.TrimSpace(apiKey), Enabled: p.Enabled, Source: "prowlarr"}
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
