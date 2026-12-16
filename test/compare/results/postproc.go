package results

import (
	"fmt"
	"sort"
	"strings"
)

// phaseStat is the statistic of get over the successful runs that carry the
// harness-measured split. Runs written before schema 5 are left out, not
// counted as zero.
func (g group) phaseStat(get func(Run) float64) Stat {
	var v []float64
	for _, r := range g.ok {
		if r.HasPhases() {
			v = append(v, get(r))
		}
	}
	return StatOf(v)
}

// clientStat is the statistic of one client-reported stage over the
// successful runs that report it.
func (g group) clientStat(get func(*ClientTimes) *float64) Stat {
	var v []float64
	for _, r := range g.ok {
		if r.Metrics.Client == nil {
			continue
		}
		if p := get(r.Metrics.Client); p != nil {
			v = append(v, *p)
		}
	}
	return StatOf(v)
}

// dashCell is cell, with an em dash where no run had the figure.
func (s Stat) dashCell(format string) string {
	if s.N == 0 {
		return noDurable
	}
	return s.cell(format)
}

// postprocSection renders the Post-processing section: for the scenarios whose
// point is a post-processing step, the harness-measured split of every client's
// wall time at the last received byte, the cpu time after it and, as a
// secondary column group, what the clients report about their own stages.
func postprocSection(runs []Run, gs map[string]*group, scs []Scenario) string {
	var focus []Scenario
	for _, sc := range scs {
		if sc.PostProcessing {
			focus = append(focus, sc)
		}
	}
	if len(focus) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("## Post-processing\n\n")
	b.WriteString("Wall time is the time to the client reporting the job completed, which for a release with PAR2 files or archives is mostly not downloading. This section splits it at the last received byte, the same way for every client: **download** is the time from the first submit until the client container's network counter last showed download traffic (a tail meter reads it every 50 ms; an interval counts when it received 16 KiB or more, which the API polling of the harness never does), **post-processing** is the wall time minus that (verify, repair, unpack, publish and the polling interval of up to 100 ms), and **CPU after download** is the cgroup cpu time (user plus system, helper processes included) used in that part. ")
	b.WriteString("Medians over the successful runs, minimum and maximum in brackets; " + noDurable + " means the result predates schema 5 or the figure was not recorded.\n\n")
	b.WriteString("Where a client fetches recovery blocks only after it has found damage (the repair scenarios), that fetch is download time by this definition and the repair work that follows it is post-processing; unpacking during the download (direct unpack of RAR sets) is download time too, which is why the RAR scenarios show little post-processing. The split is of the whole run: in the concurrent scenario it does not separate the jobs.\n\n")

	table := func(title, caption string, get func(Run) float64) {
		b.WriteString("### " + title + "\n\n" + caption + " The last column compares gonzbd with the fastest of the other two clients.\n\n")
		b.WriteString("| Scenario | gonzbd | sabnzbd | nzbget | gonzbd vs best other |\n| --- | ---: | ---: | ---: | --- |\n")
		for _, sc := range focus {
			fmt.Fprintf(&b, "| [%s](#%s) |", sc.Title, sc.ID)
			med := map[string]Stat{}
			for _, c := range Clients {
				g := gs[sc.ID+"/"+c]
				if g == nil {
					b.WriteString(" no result |")
					continue
				}
				med[c] = g.phaseStat(get)
				switch {
				case med[c].N > 0:
					fmt.Fprintf(&b, " %.2f |", med[c].Median)
				case len(g.ok) == 0:
					b.WriteString(" no valid run |")
				default:
					b.WriteString(" " + noDurable + " |")
				}
			}
			if len(med) < len(Clients) || med["gonzbd"].N == 0 {
				b.WriteString(" " + noDurable + " |\n")
				continue
			}
			b.WriteString(" " + versus(med) + " |\n")
		}
		b.WriteString("\n")
	}
	table("Post-processing time", "Median post-processing seconds.", func(r Run) float64 { return r.Metrics.PostprocessSeconds })
	table("CPU after download", "Median cpu seconds used after the last received byte.", func(r Run) float64 { return r.Metrics.CPUAfterDownloadSeconds })
	table("Download time", "Median seconds from the first submit to the last received byte.", func(r Run) float64 { return r.Metrics.DownloadSeconds })

	b.WriteString("### By scenario\n\nHarness-measured figures first; the last four columns are what the client reports in its own history (secondary: SABnzbd and NZBGet count whole seconds, each client starts and stops its stage clocks at its own points, SABnzbd's quick check against the CRCs gathered while downloading reports no verify time, NZBGet's verify is its par time minus its repair time, gonzbd's come from the start and end of its stage log). " + noDurable + " is a stage the client does not report.\n\n")
	for _, sc := range focus {
		fmt.Fprintf(&b, "**%s** (`%s`)", sc.Title, sc.ID)
		var names []string
		for c := range sc.Unsupported {
			names = append(names, c)
		}
		sort.Strings(names)
		for _, c := range names {
			fmt.Fprintf(&b, " Not supported by %s: %s.", c, sc.Unsupported[c])
		}
		b.WriteString("\n\n| Client | Runs ok | Wall s | Download s | Post-processing s | CPU after download s | Client: download s | Client: verify s | Client: repair s | Client: unpack s |\n| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
		for _, c := range Clients {
			g := gs[sc.ID+"/"+c]
			if g == nil {
				fmt.Fprintf(&b, "| %s | no result |  |  |  |  |  |  |  |  |\n", c)
				continue
			}
			fmt.Fprintf(&b, "| %s | %d/%d | %s | %s | %s | %s | %s | %s | %s | %s |\n", c, len(g.ok), len(g.runs),
				g.stat(func(r Run) float64 { return r.Metrics.WallSeconds }).dashCell("%.2f"),
				g.phaseStat(func(r Run) float64 { return r.Metrics.DownloadSeconds }).dashCell("%.2f"),
				g.phaseStat(func(r Run) float64 { return r.Metrics.PostprocessSeconds }).dashCell("%.2f"),
				g.phaseStat(func(r Run) float64 { return r.Metrics.CPUAfterDownloadSeconds }).dashCell("%.2f"),
				g.clientStat(func(t *ClientTimes) *float64 { return t.DownloadSeconds }).dashCell("%.1f"),
				g.clientStat(func(t *ClientTimes) *float64 { return t.VerifySeconds }).dashCell("%.1f"),
				g.clientStat(func(t *ClientTimes) *float64 { return t.RepairSeconds }).dashCell("%.1f"),
				g.clientStat(func(t *ClientTimes) *float64 { return t.UnpackSeconds }).dashCell("%.1f"))
		}
		b.WriteString("\n")
	}
	return b.String()
}
