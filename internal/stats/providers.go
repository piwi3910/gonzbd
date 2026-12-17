package stats

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/store"
)

// Age bands of a posted article (GONZBD-204). An article's band is the time
// between the date the NZB gives for it and now: under a day, a week, a month,
// a year, three years, and older. The upper bounds are exclusive.
const Bands = 6

// BandKeys are the stable names of the bands in the API, youngest first.
var BandKeys = [Bands]string{"lt_1d", "lt_7d", "lt_30d", "lt_1y", "lt_3y", "older"}

// bandEdges are the upper bounds of the first five bands, in days.
var bandEdges = [Bands - 1]int64{1, 7, 30, 365, 1095}

// BandOf returns the band of an article posted at the unix time posted, or -1
// when the NZB gives no date. A date in the future counts as the youngest band.
func BandOf(posted int64, now time.Time) int {
	if posted <= 0 {
		return -1
	}
	days := (now.Unix() - posted) / 86400
	for i, e := range bandEdges {
		if days < e {
			return i
		}
	}
	return Bands - 1
}

// Ranking and decay constants.
const (
	// DefaultMinSamples is how many decayed first-lookups a server needs in a
	// band before the ranking compares it; below that the configured order
	// stands.
	DefaultMinSamples = 100
	// DefaultHalfLifeDays is the half-life of the evidence: a day's counts
	// weigh half as much 14 days later.
	DefaultHalfLifeDays = 14
	// evidenceDays is how many days back the measured rates look; older days
	// weigh under a twentieth and are left out.
	evidenceDays = 60
	// DefaultProviderFlush is how often the counters are written.
	DefaultProviderFlush = time.Minute
)

// Drop suggestion thresholds (see Contribution). A server is only flagged when
// there is evidence it was really tried as a backup, and then when what only it
// supplied is a tiny part of everything delivered.
const (
	// DropMinFillLookups is how many times the server must have been asked for
	// an article another server could not supply, in the period.
	DropMinFillLookups = 200
	// DropMinArticles is how many articles all servers delivered together.
	DropMinArticles = 10000
	// DropShareBelow is the share of all delivered articles under which the
	// articles only this server supplied count as little: 0.1 %.
	DropShareBelow = 0.001
)

// ProviderServer is a configured server as Providers needs it for names.
type ProviderServer struct {
	ID, Name string
	Fallback bool
	// Enabled is false for a server that is configured but switched off.
	Enabled bool
}

// ProvidersOptions configure Providers.
type ProvidersOptions struct {
	Store *store.Store
	// Servers lists the configured servers; nil leaves names to the IDs.
	Servers func() []ProviderServer
	Now     func() time.Time
	// FlushInterval is how often Run writes the counters (default one minute).
	FlushInterval time.Duration
	// MinSamples and HalfLifeDays override DefaultMinSamples and
	// DefaultHalfLifeDays (tests).
	MinSamples   float64
	HalfLifeDays float64
	Logger       *slog.Logger
}

// Providers measures, per server and article age band, what the servers
// answered, and ranks servers by it. It implements dl.ArticleSink and
// dl.Ranker.
//
// Article only increments atomic counters. Flush drains them into
// server_age_daily rows at a bounded interval, never per article, and rebuilds
// the immutable snapshot the ranking reads. The rows are per day, so evidence
// fades: a day's counts weigh 0.5^(age/half-life) in a rate.
type Providers struct {
	o       ProvidersOptions
	enabled atomic.Bool

	cells sync.Map // server ID -> *cell

	fmu   sync.Mutex // serialises Flush, Load and Reset
	carry map[rowKey]row
	hist  map[string]map[rowKey]*row // the evidence window, by day
	snap  atomic.Pointer[rateSnapshot]
	prune string // day of the last prune
}

type counts struct{ found, missing, errors, fillFound, fillMissing, fillErrors atomic.Int64 }

type cell [Bands]counts

type rowKey struct {
	server string
	band   int
}

type row struct{ found, missing, errors, fillFound, fillMissing, fillErrors int64 }

func (r *row) add(o row) {
	r.found += o.found
	r.missing += o.missing
	r.errors += o.errors
	r.fillFound += o.fillFound
	r.fillMissing += o.fillMissing
	r.fillErrors += o.fillErrors
}

func (r row) zero() bool { return r == row{} }

// BandRate is what is measured for one server and band.
type BandRate struct {
	// Rate is found / (found + missing) over the weighted first lookups; a
	// transient error is not an absence. Valid only when OK.
	Rate float64
	// Samples is the weighted number of first lookups behind Rate.
	Samples float64
	// OK is true when Samples reach the minimum for ranking.
	OK bool
	// Found and Missing are the weighted first lookups behind Rate, and
	// FillFound the weighted articles this server supplied after another
	// server had failed them (see Availability).
	Found, Missing, FillFound float64
}

type rateSnapshot struct {
	rates map[string]*[Bands]BandRate
}

// NewProviders returns Providers. Call Load to read the evidence of earlier
// runs, and Run to flush at intervals.
func NewProviders(o ProvidersOptions) *Providers {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	if o.FlushInterval <= 0 {
		o.FlushInterval = DefaultProviderFlush
	}
	if o.MinSamples <= 0 {
		o.MinSamples = DefaultMinSamples
	}
	if o.HalfLifeDays <= 0 {
		o.HalfLifeDays = DefaultHalfLifeDays
	}
	p := &Providers{o: o, carry: map[rowKey]row{}, hist: map[string]map[rowKey]*row{}}
	p.snap.Store(&rateSnapshot{rates: map[string]*[Bands]BandRate{}})
	return p
}

// SetEnabled switches automatic ranking. Measuring goes on either way.
func (p *Providers) SetEnabled(on bool) { p.enabled.Store(on) }

// Enabled reports whether automatic ranking is on (dl.Ranker).
func (p *Providers) Enabled() bool { return p.enabled.Load() }

// MinSamples is the evidence a server needs in a band before it is compared.
func (p *Providers) MinSamples() float64 { return p.o.MinSamples }

func (p *Providers) cell(id string) *cell {
	if c, ok := p.cells.Load(id); ok {
		return c.(*cell)
	}
	c, _ := p.cells.LoadOrStore(id, new(cell))
	return c.(*cell)
}

// Article counts one article outcome (dl.ArticleSink). It does no I/O and
// allocates nothing once the server has been seen.
func (p *Providers) Article(serverID string, posted int64, o dl.Outcome, fill bool) {
	b := BandOf(posted, p.o.Now())
	if b < 0 {
		return
	}
	c := &p.cell(serverID)[b]
	switch {
	case o == dl.OK && fill:
		c.fillFound.Add(1)
	case o == dl.OK:
		c.found.Add(1)
	case o == dl.Missing && fill:
		c.fillMissing.Add(1)
	case o == dl.Missing:
		c.missing.Add(1)
	case fill:
		c.fillErrors.Add(1)
	default:
		c.errors.Add(1)
	}
}

// Score is the measured success rate of a server for articles posted at the
// given time (dl.Ranker); ok is false without enough evidence for the band.
func (p *Providers) Score(serverID string, posted int64) (float64, bool) {
	b := BandOf(posted, p.o.Now())
	if b < 0 {
		return 0, false
	}
	r, ok := p.Rate(serverID, b)
	if !ok {
		return 0, false
	}
	return r.Rate, true
}

// Rate returns the measured rate of a server in a band. ok is false when
// nothing was measured at all; check BandRate.OK for enough evidence.
func (p *Providers) Rate(serverID string, band int) (BandRate, bool) {
	if band < 0 || band >= Bands {
		return BandRate{}, false
	}
	rs := p.snap.Load().rates[serverID]
	if rs == nil || rs[band].Samples == 0 {
		return BandRate{}, false
	}
	return rs[band], rs[band].OK
}

// Availability is the measured chance that an article posted in band is on at
// least one of the servers ids, counted per article and not per server: of the
// articles whose first lookup got an answer, the share a server supplied
// either at once or after another server had failed it. Servers that each
// have only part of the articles, and between them have all, give 1. ok is
// false when the first lookups of ids in the band are under the minimum for
// ranking (then samples says how many there are).
func (p *Providers) Availability(band int, ids []string) (rate, samples float64, ok bool) {
	if band < 0 || band >= Bands {
		return 0, 0, false
	}
	rs := p.snap.Load().rates
	var found, missing, fill float64
	for _, id := range ids {
		if r := rs[id]; r != nil {
			found += r[band].Found
			missing += r[band].Missing
			fill += r[band].FillFound
		}
	}
	samples = found + missing
	if samples <= 0 || samples < p.o.MinSamples {
		return 0, samples, false
	}
	return min((found+fill)/samples, 1), samples, true
}

// Rates returns every measured band of every server, for the forecast.
func (p *Providers) Rates() map[string][Bands]BandRate {
	s := p.snap.Load()
	out := make(map[string][Bands]BandRate, len(s.rates))
	for id, rs := range s.rates {
		out[id] = *rs
	}
	return out
}

func (p *Providers) today() string { return p.o.Now().Format(DayFmt) }

// Load reads the evidence window from the database; call it once at start.
func (p *Providers) Load(ctx context.Context) error {
	p.fmu.Lock()
	defer p.fmu.Unlock()
	from := p.o.Now().AddDate(0, 0, -evidenceDays).Format(DayFmt)
	rows, err := p.o.Store.Read().QueryContext(ctx,
		`SELECT day, server_id, band, found, missing, errors, fill_found, fill_missing, fill_errors FROM server_age_daily WHERE day >= ?`, from)
	if err != nil {
		return fmt.Errorf("stats: load providers: %w", err)
	}
	defer func() { _ = rows.Close() }()
	hist := map[string]map[rowKey]*row{}
	for rows.Next() {
		var day string
		var k rowKey
		var r row
		if err := rows.Scan(&day, &k.server, &k.band, &r.found, &r.missing, &r.errors, &r.fillFound, &r.fillMissing, &r.fillErrors); err != nil {
			return fmt.Errorf("stats: load providers: %w", err)
		}
		if hist[day] == nil {
			hist[day] = map[rowKey]*row{}
		}
		hist[day][k] = &r
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("stats: load providers: %w", err)
	}
	p.hist = hist
	p.rebuild()
	return nil
}

// Run flushes every FlushInterval until ctx is done, then once more.
func (p *Providers) Run(ctx context.Context) error {
	t := time.NewTicker(p.o.FlushInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			if err := p.Flush(fctx); err != nil {
				p.o.Logger.Warn("stats: final provider flush failed", "err", err)
			}
			return nil
		case <-t.C:
			if err := p.Flush(ctx); err != nil && ctx.Err() == nil {
				p.o.Logger.Warn("stats: provider flush failed", "err", err)
			}
		}
	}
}

// drain moves the counters into deltas.
func (p *Providers) drain(into map[rowKey]row) {
	p.cells.Range(func(k, v any) bool {
		c := v.(*cell)
		for b := range c {
			r := row{
				found: c[b].found.Swap(0), missing: c[b].missing.Swap(0), errors: c[b].errors.Swap(0),
				fillFound: c[b].fillFound.Swap(0), fillMissing: c[b].fillMissing.Swap(0), fillErrors: c[b].fillErrors.Swap(0),
			}
			if r.zero() {
				continue
			}
			key := rowKey{k.(string), b}
			cur := into[key]
			cur.add(r)
			into[key] = cur
		}
		return true
	})
}

// Flush writes what was counted since the last flush, drops what fell out of
// the evidence window and refreshes the rates the ranking reads. On a write
// failure the counts are kept for the next flush.
func (p *Providers) Flush(ctx context.Context) error {
	p.fmu.Lock()
	defer p.fmu.Unlock()
	day := p.today()
	deltas := p.carry
	p.carry = map[rowKey]row{}
	p.drain(deltas)
	if len(deltas) > 0 {
		err := p.o.Store.Tx(ctx, func(tx *sql.Tx) error {
			for k, r := range deltas {
				if _, err := tx.ExecContext(ctx, `INSERT INTO server_age_daily(day, server_id, band, found, missing, errors, fill_found, fill_missing, fill_errors)
					VALUES (?,?,?,?,?,?,?,?,?)
					ON CONFLICT(day, server_id, band) DO UPDATE SET
						found = found + excluded.found, missing = missing + excluded.missing, errors = errors + excluded.errors,
						fill_found = fill_found + excluded.fill_found, fill_missing = fill_missing + excluded.fill_missing,
						fill_errors = fill_errors + excluded.fill_errors`,
					day, k.server, k.band, r.found, r.missing, r.errors, r.fillFound, r.fillMissing, r.fillErrors); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			p.carry = deltas
			return fmt.Errorf("stats: flush providers: %w", err)
		}
		if p.hist[day] == nil {
			p.hist[day] = map[rowKey]*row{}
		}
		for k, r := range deltas {
			cur := p.hist[day][k]
			if cur == nil {
				cur = &row{}
				p.hist[day][k] = cur
			}
			cur.add(r)
		}
	}
	p.rebuild()
	if p.prune != day {
		cutoff := p.o.Now().AddDate(0, -RetentionMonths, 0).Format(DayFmt)
		if err := p.o.Store.Tx(ctx, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `DELETE FROM server_age_daily WHERE day < ?`, cutoff)
			return err
		}); err != nil {
			return fmt.Errorf("stats: prune providers: %w", err)
		}
		p.prune = day
	}
	return nil
}

// rebuild recomputes the rates from the evidence window (fmu held).
func (p *Providers) rebuild() {
	now := p.o.Now()
	today, _ := time.ParseInLocation(DayFmt, now.Format(DayFmt), time.UTC)
	type acc struct{ found, missing, fillFound float64 }
	sums := map[string]*[Bands]acc{}
	for day, rows := range p.hist {
		d, err := time.ParseInLocation(DayFmt, day, time.UTC)
		if err != nil {
			continue
		}
		age := today.Sub(d).Hours() / 24
		if age > evidenceDays {
			delete(p.hist, day)
			continue
		}
		w := math.Pow(0.5, max(age, 0)/p.o.HalfLifeDays)
		for k, r := range rows {
			a := sums[k.server]
			if a == nil {
				a = new([Bands]acc)
				sums[k.server] = a
			}
			a[k.band].found += w * float64(r.found)
			a[k.band].missing += w * float64(r.missing)
			a[k.band].fillFound += w * float64(r.fillFound)
		}
	}
	out := &rateSnapshot{rates: make(map[string]*[Bands]BandRate, len(sums))}
	for id, a := range sums {
		rs := new([Bands]BandRate)
		for b, x := range a {
			n := x.found + x.missing
			if n <= 0 {
				// No first lookups, but the articles it supplied as a backup
				// still count for Availability; Samples stays 0, so it is
				// no measured rate.
				rs[b] = BandRate{FillFound: x.fillFound}
				continue
			}
			rs[b] = BandRate{Rate: x.found / n, Samples: n, OK: n >= p.o.MinSamples, Found: x.found, Missing: x.missing, FillFound: x.fillFound}
		}
		out.rates[id] = rs
	}
	p.snap.Store(out)
}

// Reset forgets what was measured: the table, the evidence and the counters.
func (p *Providers) Reset(ctx context.Context) error {
	p.fmu.Lock()
	defer p.fmu.Unlock()
	err := p.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM server_age_daily`)
		return err
	})
	if err != nil {
		return fmt.Errorf("stats: reset providers: %w", err)
	}
	p.drain(map[rowKey]row{})
	p.carry = map[rowKey]row{}
	p.hist = map[string]map[rowKey]*row{}
	p.rebuild()
	return nil
}

// ---- Statistics: unique contribution and the drop suggestion ----

// ProviderBandStat is one server in one age band over a period.
type ProviderBandStat struct {
	Band string `json:"band"`
	// Found, Missing and Errors count the lookups the server answered when
	// it was the first one asked; SuccessRate is found / (found + missing),
	// null without answers. An error is not counted against it.
	Found       int64    `json:"found"`
	Missing     int64    `json:"missing"`
	Errors      int64    `json:"errors"`
	SuccessRate *float64 `json:"success_rate"`
	// FillLookups is how often the server was asked after another server
	// had failed to supply the article, and Unique how many of those articles
	// it supplied: the ones only it was known to have.
	FillLookups int64 `json:"fill_lookups"`
	Unique      int64 `json:"unique"`
}

// ProviderStat is one server over a period.
type ProviderStat struct {
	ServerID string             `json:"server_id"`
	Name     string             `json:"name"`
	Fallback bool               `json:"fallback"`
	Bands    []ProviderBandStat `json:"bands"`
	Total    ProviderBandStat   `json:"total"`
	// UniqueShare is Unique over every article all servers delivered in the
	// period, 0..1.
	UniqueShare float64 `json:"unique_share"`
	// SuggestDrop is set when the server adds little by the thresholds in
	// ProvidersResult.Thresholds. It is a suggestion drawn from the numbers
	// above, nothing more.
	SuggestDrop bool `json:"suggest_drop"`
	// Configured is false for a server that was removed but has history;
	// Enabled is false for one that is switched off.
	Configured bool `json:"configured"`
	Enabled    bool `json:"enabled"`
}

// DropThresholds are the figures the drop suggestion applies.
type DropThresholds struct {
	MinFillLookups int     `json:"min_fill_lookups"`
	MinArticles    int     `json:"min_articles"`
	ShareBelow     float64 `json:"share_below"`
}

// ProvidersResult is the answer of GET /stats/providers.
type ProvidersResult struct {
	From       string         `json:"from"`
	To         string         `json:"to"`
	Bands      []string       `json:"bands"`
	Servers    []ProviderStat `json:"servers"`
	Articles   int64          `json:"articles"`
	Thresholds DropThresholds `json:"thresholds"`
	// MinSamples is the evidence per band the ranking asks for.
	MinSamples int `json:"min_samples"`
}

// Contribution sums the stored counters over r per server and age band and
// flags the servers that add little.
//
// A server's unique contribution is the number of articles it supplied after
// at least one other server had failed to: the only server known to have them.
// A server that is asked first and has everything shows no unique articles,
// because nobody else was asked, so the suggestion needs evidence that the
// server was tried as a backup: at least DropMinFillLookups such lookups in
// the period, at least DropMinArticles delivered articles in all, at least two
// configured servers, and unique articles under DropShareBelow of everything
// delivered.
func (p *Providers) Contribution(ctx context.Context, r Range) (ProvidersResult, error) {
	if _, _, err := r.check(); err != nil {
		return ProvidersResult{}, err
	}
	rows, err := p.o.Store.Read().QueryContext(ctx, `SELECT server_id, band, SUM(found), SUM(missing), SUM(errors), SUM(fill_found), SUM(fill_missing), SUM(fill_errors)
		FROM server_age_daily WHERE day >= ? AND day <= ? GROUP BY server_id, band`, r.From, r.To)
	if err != nil {
		return ProvidersResult{}, fmt.Errorf("stats: providers: %w", err)
	}
	defer func() { _ = rows.Close() }()
	per := map[string]*[Bands]row{}
	for rows.Next() {
		var id string
		var b int
		var x row
		if err := rows.Scan(&id, &b, &x.found, &x.missing, &x.errors, &x.fillFound, &x.fillMissing, &x.fillErrors); err != nil {
			return ProvidersResult{}, fmt.Errorf("stats: providers: %w", err)
		}
		if b < 0 || b >= Bands {
			continue
		}
		if per[id] == nil {
			per[id] = new([Bands]row)
		}
		per[id][b] = x
	}
	if err := rows.Err(); err != nil {
		return ProvidersResult{}, fmt.Errorf("stats: providers: %w", err)
	}
	names := map[string]ProviderServer{}
	if p.o.Servers != nil {
		for _, s := range p.o.Servers() {
			names[s.ID] = s
			if per[s.ID] == nil {
				per[s.ID] = new([Bands]row)
			}
		}
	}
	res := ProvidersResult{
		From: r.From, To: r.To, Bands: BandKeys[:], Servers: []ProviderStat{}, MinSamples: int(p.o.MinSamples),
		Thresholds: DropThresholds{MinFillLookups: DropMinFillLookups, MinArticles: DropMinArticles, ShareBelow: DropShareBelow},
	}
	for _, bs := range per {
		for _, x := range bs {
			res.Articles += x.found + x.fillFound
		}
	}
	enabled := 0
	for _, sv := range names {
		if sv.Enabled {
			enabled++
		}
	}
	for id, bs := range per {
		sv, ok := names[id]
		st := ProviderStat{ServerID: id, Name: sv.Name, Fallback: sv.Fallback, Configured: ok, Enabled: sv.Enabled, Bands: make([]ProviderBandStat, Bands)}
		if !ok {
			st.Name = id
		}
		var tot row
		for b, x := range bs {
			st.Bands[b] = bandStat(BandKeys[b], x)
			tot.add(x)
		}
		st.Total = bandStat("", tot)
		if res.Articles > 0 {
			st.UniqueShare = float64(tot.fillFound) / float64(res.Articles)
		}
		st.SuggestDrop = ok && sv.Enabled && enabled >= 2 &&
			st.Total.FillLookups >= DropMinFillLookups && res.Articles >= DropMinArticles && st.UniqueShare < DropShareBelow
		res.Servers = append(res.Servers, st)
	}
	sort.Slice(res.Servers, func(i, j int) bool {
		a, b := res.Servers[i], res.Servers[j]
		if a.Fallback != b.Fallback {
			return !a.Fallback
		}
		return a.Name < b.Name
	})
	return res, nil
}

func bandStat(key string, x row) ProviderBandStat {
	s := ProviderBandStat{
		Band: key, Found: x.found, Missing: x.missing, Errors: x.errors,
		FillLookups: x.fillFound + x.fillMissing + x.fillErrors, Unique: x.fillFound,
	}
	if n := x.found + x.missing; n > 0 {
		r := float64(x.found) / float64(n)
		s.SuccessRate = &r
	}
	return s
}
