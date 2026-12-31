// Package forecast says, before a job downloads, whether it is likely to
// complete (GONZBD-203), and keeps the forecast with the job so its accuracy
// can be measured against what happened.
//
// A forecast combines four things: the health check's sample (articles asked
// of every server with STAT), the PAR2 recovery blocks the NZB offers against
// the share of articles that look missing, the age of the NZB, and the success
// rates measured per server for that age (GONZBD-204). It is one of likely,
// doubtful or unlikely, with reasons. A reason is a code with parameters, never
// a sentence, so the interface can translate it.
//
// A forecast is a prediction from a small sample. It never keeps a job from
// being added or started.
package forecast

import (
	"math"
	"sort"
	"time"
)

// Classes of a forecast.
const (
	Likely   = "likely"
	Doubtful = "doubtful"
	Unlikely = "unlikely"
	// Unknown is the class of a job nothing could be measured for: no server
	// could be sampled and no server has measured rates for its age.
	Unknown = "unknown"
)

// Severities of a reason.
const (
	SevInfo = "info"
	SevWarn = "warn"
	SevBad  = "bad"
)

// Reason codes. The params of each are named here.
const (
	// ReasonSampleMissing: "{missing} of {sampled} sampled articles missing on all servers".
	ReasonSampleMissing = "sample_missing"
	// ReasonSampleComplete: every one of {sampled} sampled articles is on a server.
	ReasonSampleComplete = "sample_complete"
	// ReasonSampleUnavailable: no server could be asked.
	ReasonSampleUnavailable = "sample_unavailable"
	// ReasonNotSampled: the health check on intake is off, so no article was
	// asked about and the missing share is not estimated; the forecast rests on
	// the NZB's age, its PAR2 blocks and the measured rates.
	ReasonNotSampled = "not_sampled"
	// ReasonPar2Short: "par2 covers {coverage_pct} % but {missing_pct} % missing".
	ReasonPar2Short = "par2_short"
	// ReasonPar2Covers: "par2 covers {coverage_pct} %, {missing_pct} % look missing".
	ReasonPar2Covers = "par2_covers"
	// ReasonPar2None: the NZB has no PAR2 recovery blocks.
	ReasonPar2None = "par2_none"
	// ReasonPar2Unknown: the NZB has PAR2 recovery volumes whose names do not
	// say how many blocks they hold; the coverage is not known, not zero.
	ReasonPar2Unknown = "par2_unknown"
	// ReasonAgeRate: "posted {age_days} days ago; your servers have {rate_pct} % success at that age".
	ReasonAgeRate = "age_rate"
	// ReasonAgeOld: posted {age_days} days ago, with no measured rates for that age yet.
	ReasonAgeOld = "age_old"
	// ReasonNoEvidence: nothing could be measured.
	ReasonNoEvidence = "no_evidence"
)

// Reason is one thing the forecast rests on.
type Reason struct {
	Code     string         `json:"code"`
	Severity string         `json:"severity"`
	Params   map[string]any `json:"params,omitempty"`
}

// ServerRate is a server's measured success rate for the NZB's age band.
type ServerRate struct {
	ServerID string
	// Rate is 0..1; OK is true when it rests on enough evidence to be used.
	Rate float64
	OK   bool
}

// Input is what a forecast is made from.
type Input struct {
	// Sampled is how many articles the health check asked about.
	Sampled int
	// Complete is the share of the sample at least one server has, 0..1; nil
	// when no server could be asked.
	Complete *float64
	// DataArticles is how many data (non-PAR2) articles the NZB has.
	DataArticles int
	// Par2Blocks is the recovery blocks the NZB offers.
	Par2Blocks int
	// Par2Unknown says the NZB has recovery volumes but their block counts are
	// not known (their names carry none); Par2Blocks is then 0 and means
	// "not counted". The forecast assumes a typical share instead of none.
	Par2Unknown bool
	// NotSampled says no article was asked about on purpose (as opposed to no
	// server answering), and the reasons say so.
	NotSampled bool
	// Posted is the date of the NZB's articles (the median across its files);
	// the zero time when it gives none.
	Posted time.Time
	// Rates are the measured rates of the eligible servers for Posted's band.
	Rates []ServerRate
	// Availability, when set, is the measured chance an article is on at least
	// one eligible server, counted per article (stats.Providers.Availability).
	// It is preferred to Rates, which has to assume the servers are
	// independent.
	Availability *float64
	Now          time.Time
}

// Forecast is the answer.
type Forecast struct {
	Class   string   `json:"class"`
	Reasons []Reason `json:"reasons"`
	// Sampled is the number of articles the check asked about.
	Sampled int `json:"sampled"`
	// MissingShare is the share of the sample no server has, 0..1; null
	// without a sample.
	MissingShare *float64 `json:"missing_share"`
	// Par2Coverage is the recovery blocks over the data articles, 0..1+.
	Par2Coverage float64 `json:"par2_coverage"`
	// Par2Unknown says the PAR2 coverage is not known (the volume names give
	// no block counts), so Par2Coverage is not a measure and the forecast
	// assumed assumedCoverage.
	Par2Unknown bool `json:"par2_unknown,omitempty"`
	// AgeDays is how long ago the NZB was posted; null without a date.
	AgeDays *int `json:"age_days"`
	// AgeRate is the success rate the servers measured at that age, combined
	// over the servers with evidence; null without any.
	AgeRate   *float64  `json:"age_rate"`
	CreatedAt time.Time `json:"created_at"`
}

// Thresholds of the classification, documented in docs/forecast-and-ranking.md.
const (
	// coverSafe: PAR2 blocks at least this many times the articles expected
	// missing make a job likely to complete.
	coverSafe = 2.0
	// cleanSampleMinRate: a clean sample is doubted when the servers measured
	// less than this success for the NZB's age.
	cleanSampleMinRate = 0.8
	// assumedCoverage is the PAR2 share taken for a job whose recovery volumes
	// do not say how many blocks they hold: 5 %, the usual default of PAR2
	// tools. Such a job is not penalised for what could not be read.
	assumedCoverage = 0.05
	// z is the normal quantile of the 95 % interval used on the sample.
	z = 1.96
)

// wilsonLower is the lower end of the Wilson score interval for k of n.
func wilsonLower(k, n int) float64 {
	if n <= 0 {
		return 0
	}
	p, nn := float64(k)/float64(n), float64(n)
	d := 1 + z*z/nn
	c := p + z*z/(2*nn)
	m := z * math.Sqrt(p*(1-p)/nn+z*z/(4*nn*nn))
	return max((c-m)/d, 0)
}

// CombineRates gives the chance an article is on at least one of the servers,
// assuming each has it independently, over the servers with usable evidence.
// ok is false when none has.
func CombineRates(rs []ServerRate) (rate float64, ok bool) {
	miss := 1.0
	for _, r := range rs {
		if r.OK {
			miss *= 1 - r.Rate
			ok = true
		}
	}
	return 1 - miss, ok
}

// partialEvidence says some server has no usable evidence for the age band.
func partialEvidence(rs []ServerRate) bool {
	for _, r := range rs {
		if !r.OK {
			return true
		}
	}
	return false
}

// Compute makes the forecast.
func Compute(in Input) Forecast {
	now := in.Now
	if now.IsZero() {
		now = time.Now()
	}
	f := Forecast{Reasons: []Reason{}, Sampled: in.Sampled, CreatedAt: now.UTC()}
	data := float64(in.DataArticles)
	q := 0.0 // PAR2 blocks as a share of the data articles
	if data > 0 {
		q = float64(in.Par2Blocks) / data
	}
	f.Par2Coverage = q
	if in.Par2Unknown && in.Par2Blocks == 0 {
		f.Par2Unknown = true
		q = assumedCoverage
	}

	var ageDays int
	if !in.Posted.IsZero() {
		ageDays = max(int(now.Sub(in.Posted).Hours()/24), 0)
		f.AgeDays = &ageDays
	}
	rate, haveRate := CombineRates(in.Rates)
	if in.Availability != nil {
		rate, haveRate = *in.Availability, true
	} else if haveRate && partialEvidence(in.Rates) && rate < cleanSampleMinRate {
		// Servers without enough evidence were left out, so the rate is only
		// a lower bound of what the servers hold. A low bound says nothing.
		haveRate = false
	}
	if haveRate && f.AgeDays != nil {
		f.AgeRate = &rate
	}

	sampled := in.Complete != nil && in.Sampled > 0
	if !sampled {
		f.Sampled = 0 // no server answered: nothing was sampled
	}
	missingCount := 0
	if sampled {
		missingCount = in.Sampled - int(math.Round(*in.Complete*float64(in.Sampled)))
		m := float64(missingCount) / float64(in.Sampled)
		f.MissingShare = &m
	}

	switch {
	case sampled:
		f.Class = classifySampled(in, f, missingCount, q, rate, haveRate && f.AgeDays != nil)
	case haveRate && f.AgeDays != nil:
		f.Class = classifyByAge(rate, q)
	default:
		f.Class = Unknown
	}
	f.Reasons = reasons(in, f, missingCount, q)
	return f
}

func classifySampled(in Input, f Forecast, missingCount int, q, rate float64, haveRate bool) string {
	if missingCount == 0 {
		if haveRate && rate < cleanSampleMinRate {
			return Doubtful // a dozen articles cannot show a loss the servers have measured
		}
		return Likely
	}
	p := float64(missingCount) / float64(in.Sampled)
	missing := p * float64(in.DataArticles)
	cov := math.Inf(1)
	if missing > 0 {
		cov = q * float64(in.DataArticles) / missing
	}
	switch {
	case cov >= coverSafe:
		return Likely
	case cov >= 1:
		return Doubtful
	case wilsonLower(missingCount, in.Sampled) > q:
		return Unlikely // even the low end of the missing share exceeds what PAR2 can rebuild
	default:
		return Doubtful
	}
}

// classifyByAge judges from the measured rates alone, when no sample exists:
// the expected missing share is what the servers fail to deliver at that age.
func classifyByAge(rate, q float64) string {
	e := 1 - rate
	switch {
	case e <= 0.01 || e <= q/2:
		return Likely
	case e > max(2*q, 0.25):
		return Unlikely
	default:
		return Doubtful
	}
}

func pct(x float64) float64 { return math.Round(x*1000) / 10 }

func reasons(in Input, f Forecast, missingCount int, q float64) []Reason {
	var rs []Reason
	add := func(code, sev string, params map[string]any) {
		rs = append(rs, Reason{Code: code, Severity: sev, Params: params})
	}
	if f.MissingShare != nil {
		if missingCount > 0 {
			sev := SevWarn
			if f.Class == Unlikely {
				sev = SevBad
			}
			add(ReasonSampleMissing, sev, map[string]any{"missing": missingCount, "sampled": in.Sampled})
		} else {
			add(ReasonSampleComplete, SevInfo, map[string]any{"sampled": in.Sampled})
		}
		missShare := float64(missingCount) / float64(in.Sampled)
		switch {
		case f.Par2Unknown:
			add(ReasonPar2Unknown, SevInfo, nil)
		case in.Par2Blocks == 0 && missingCount > 0:
			add(ReasonPar2None, SevBad, nil)
		case in.Par2Blocks == 0:
			add(ReasonPar2None, SevWarn, nil)
		case missingCount > 0 && q < missShare:
			add(ReasonPar2Short, SevBad, map[string]any{"coverage_pct": pct(q), "missing_pct": pct(missShare)})
		case missingCount > 0:
			add(ReasonPar2Covers, SevInfo, map[string]any{"coverage_pct": pct(q), "missing_pct": pct(missShare)})
		}
	} else {
		if in.NotSampled {
			add(ReasonNotSampled, SevInfo, nil)
		} else {
			add(ReasonSampleUnavailable, SevWarn, nil)
		}
		switch {
		case f.Par2Unknown:
			add(ReasonPar2Unknown, SevInfo, nil)
		case in.Par2Blocks == 0:
			add(ReasonPar2None, SevWarn, nil)
		}
	}
	switch {
	case f.AgeDays != nil && f.AgeRate != nil:
		sev := SevInfo
		switch {
		case *f.AgeRate < cleanSampleMinRate:
			sev = SevBad
		case *f.AgeRate < 0.95:
			sev = SevWarn
		}
		add(ReasonAgeRate, sev, map[string]any{"age_days": *f.AgeDays, "rate_pct": pct(*f.AgeRate)})
	case f.AgeDays != nil && *f.AgeDays >= 365:
		add(ReasonAgeOld, SevWarn, map[string]any{"age_days": *f.AgeDays})
	}
	if f.Class == Unknown {
		add(ReasonNoEvidence, SevInfo, nil)
	}
	sort.SliceStable(rs, func(i, j int) bool { return sevRank(rs[i].Severity) > sevRank(rs[j].Severity) })
	return rs
}

func sevRank(s string) int {
	switch s {
	case SevBad:
		return 2
	case SevWarn:
		return 1
	}
	return 0
}
