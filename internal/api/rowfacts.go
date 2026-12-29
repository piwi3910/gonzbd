package api

import (
	"context"
	"math"

	"github.com/piwi3910/gonzo/internal/job"
)

// Row facts (GONZBD-310): the secondary line of a queue or history row as data. The server sends a
// code and its params per fact and writes no sentence; the web app renders each code from its
// catalogue, in the language in force, and ignores a code it does not know.

// Fact codes. Their params are listed in rowFactCodes, in api/openapi.yaml (RowFact) and in docs/api.md.
const (
	factServers     = "servers"
	factArticlesOK  = "articles_ok_percent"
	factSeeds       = "seeds"
	factPeers       = "peers"
	factService     = "service"
	factCached      = "cached"
	factMirrors     = "mirrors"
	factHost        = "host"
	paramCount      = "count"
	paramPercent    = "percent"
	paramServiceID  = "service"
	paramCachedFlag = "cached"
	paramHostName   = "host"
)

// rowFactCodes is every fact code with the names of its params, the protocol it belongs to and the order
// they come in. The OpenAPI document and the API reference list the same codes (TestOpenAPIFactCodesListed).
var rowFactCodes = []struct {
	Code     string
	Protocol job.Kind
	Params   []string
}{
	{factServers, job.KindNZB, []string{paramCount}},
	{factArticlesOK, job.KindNZB, []string{paramPercent}},
	{factSeeds, job.KindTorrent, []string{paramCount}},
	{factPeers, job.KindTorrent, []string{paramCount}},
	{factService, job.KindDebrid, []string{paramServiceID}},
	{factCached, job.KindDebrid, []string{paramCachedFlag}},
	{factMirrors, job.KindHTTP, []string{paramCount}},
	{factHost, job.KindRemote, []string{paramHostName}},
}

// factDTO is one fact of a row: a code and its params, numbers and identifiers, never text.
type factDTO struct {
	Code   string         `json:"code"`
	Params map[string]any `json:"params"`
}

func fact(code string, kv ...any) factDTO {
	p := make(map[string]any, len(kv)/2)
	for i := 0; i+1 < len(kv); i += 2 {
		p[kv[i].(string)] = kv[i+1]
	}
	return factDTO{Code: code, Params: p}
}

// percentOK is the share of resolved articles that were written, rounded to a tenth of a percent.
func percentOK(ok, missing int) (float64, bool) {
	if ok+missing <= 0 {
		return 0, false
	}
	return math.Round(float64(ok)/float64(ok+missing)*1000) / 10, true
}

// webFacts are the facts of a job whose kind keeps its detail beside the job: from what the list read in
// one query per kind.
func webFacts(kind job.Kind, s job.RowSource) []factDTO {
	switch kind {
	case job.KindHTTP:
		if s.Mirrors > 0 {
			return []factDTO{fact(factMirrors, paramCount, s.Mirrors)}
		}
	case job.KindRemote:
		if s.Host != "" {
			return []factDTO{fact(factHost, paramHostName, s.Host)}
		}
	case job.KindDebrid:
		var out []factDTO
		if s.Service != "" {
			out = append(out, fact(factService, paramServiceID, s.Service))
		}
		// The three words the API uses for a cache check; none when no check was made.
		switch s.Cache {
		case "cached", "not_cached", "unknown":
			out = append(out, fact(factCached, paramCachedFlag, s.Cache))
		}
		return out
	}
	return nil
}

// queueFacts are the facts of a queue row: Usenet from the progress the row already holds, a torrent from
// the client's numbers it holds, the other kinds from their source record (src, which may be zero).
func queueFacts(d queueJobDTO, src job.RowSource) []factDTO {
	out := []factDTO{}
	switch d.SourceKind {
	case job.KindNZB:
		if n := len(d.ServerBytes); n > 0 {
			out = append(out, fact(factServers, paramCount, n))
		}
		if p, ok := percentOK(d.Health.OK, d.Health.Missing); ok {
			out = append(out, fact(factArticlesOK, paramPercent, p))
		}
	case job.KindTorrent:
		if d.Upload != nil && d.Swarm {
			out = append(out, fact(factSeeds, paramCount, d.Seeds), fact(factPeers, paramCount, d.Peers))
		}
	default:
		out = append(out, webFacts(d.SourceKind, src)...)
	}
	return out
}

// historyFacts are the facts of a history row: what the finished job kept. A Usenet job has the number of
// servers that delivered; the article health of a finished job is not kept, so it has none.
func historyFacts(j job.Job, d job.HistoryDetail, src job.RowSource) []factDTO {
	out := []factDTO{}
	switch j.Kind {
	case job.KindNZB, "":
		if d.Servers > 0 {
			out = append(out, fact(factServers, paramCount, d.Servers))
		}
	case job.KindTorrent:
	default:
		out = append(out, webFacts(j.Kind, src)...)
	}
	return out
}

// rowSources reads the record of the web, remote and debrid jobs of a page of rows in one query per
// kind; a failed read leaves those rows without facts, since the line is decoration.
func (a *API) rowSources(ctx context.Context, kinds map[string]job.Kind) map[string]job.RowSource {
	if len(kinds) == 0 {
		return nil
	}
	src, err := a.jobs.RowSources(ctx, kinds)
	if err != nil {
		a.log.Warn("api: row facts", "err", err)
		return nil
	}
	return src
}

// fillQueueFacts sets the facts of the rows of a queue page.
func (a *API) fillQueueFacts(ctx context.Context, rows []queueJobDTO) {
	kinds := map[string]job.Kind{}
	for _, d := range rows {
		if d.SourceKind != job.KindNZB && d.SourceKind != job.KindTorrent {
			kinds[d.ID] = d.SourceKind
		}
	}
	src := a.rowSources(ctx, kinds)
	for i := range rows {
		rows[i].Facts = queueFacts(rows[i], src[rows[i].ID])
	}
}

// fillHistoryFacts sets the facts of the rows of a history page; det holds the details read for them.
func (a *API) fillHistoryFacts(ctx context.Context, js []job.Job, rows []historyJobDTO, det map[string]job.HistoryDetail) {
	kinds := map[string]job.Kind{}
	for _, j := range js {
		if j.Kind != job.KindNZB && j.Kind != job.KindTorrent && j.Kind != "" {
			kinds[j.ID] = j.Kind
		}
	}
	src := a.rowSources(ctx, kinds)
	for i, j := range js {
		rows[i].Facts = historyFacts(j, det[j.ID], src[j.ID])
	}
}
