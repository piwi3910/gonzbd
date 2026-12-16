package results

import (
	"fmt"
	"html"
	"math"
	"sort"
	"strconv"
	"strings"
)

// This file draws the charts of docs/benchmarks/README.md as static SVG. It
// uses the standard library only and writes no random or time-dependent
// value, so the same runs always give the same bytes. Every chart is drawn
// from the raw per-run JSON the tables are built from; nothing is measured
// or estimated here.

// Chart is one generated figure of the report.
type Chart struct {
	ID      string // key used by Render to place the chart
	File    string // file name under docs/benchmarks/charts/
	Alt     string // alternative text of the image in the README
	Caption string // one sentence under the image
	SVG     string
}

// Chart IDs.
const (
	ChartWall      = "wall"
	ChartResources = "resources"
	ChartQueue     = "queue-restarts"
	ChartSlow      = "slow-storage"
)

// chartWidth is the width of every chart in SVG user units. GitHub shows a
// README image at up to about 830 px, so one unit is about one pixel.
const chartWidth = 830

// palette: categorical slots 1 to 3 of the reference palette (blue, orange,
// aqua), validated for all pairs in both modes with validate_palette.js; one
// fixed colour per client in every chart. Orange and aqua are below 3:1 on
// the light surface, so each mark also has its own shape (circle, square,
// diamond), and values and names are written out as text.
var (
	lightInk = [3]string{"#257de0", "#f47230", "#00b894"}
	darkInk  = [3]string{"#338ced", "#e76624", "#00a888"}
	chartCSS = buildCSS()
)

func buildCSS() string {
	var b strings.Builder
	b.WriteString("text{font-family:system-ui,-apple-system,'Segoe UI',Roboto,Helvetica,Arial,sans-serif}")
	b.WriteString(".bg{fill:#fff}.t1{fill:#191919}.t2{fill:#666}.grid{stroke:#e7e7e7}.axis{stroke:#c2c2c2}.base{stroke:#666}")
	for i, c := range lightInk {
		fmt.Fprintf(&b, ".f%d{fill:%s}.s%d{stroke:%s}", i, c, i, c)
	}
	b.WriteString("@media (prefers-color-scheme:dark){")
	b.WriteString(".bg{fill:#191919}.t1{fill:#efefef}.t2{fill:#9c9c9c}.grid{stroke:#303030}.axis{stroke:#474747}.base{stroke:#9c9c9c}")
	for i, c := range darkInk {
		fmt.Fprintf(&b, ".f%d{fill:%s}.s%d{stroke:%s}", i, c, i, c)
	}
	b.WriteString("}")
	return b.String()
}

// ---- svg writer ----

type canvas struct {
	b    strings.Builder
	w, h float64
}

// num formats a coordinate with at most two decimals and no trailing zeros.
func num(x float64) string {
	x = math.Round(x*100) / 100
	if x == 0 {
		return "0"
	}
	return strconv.FormatFloat(x, 'f', -1, 64)
}

func esc(s string) string { return html.EscapeString(s) }

func (c *canvas) raw(format string, a ...any) { fmt.Fprintf(&c.b, format, a...) }

func (c *canvas) line(x1, y1, x2, y2 float64, class string) {
	c.raw(`<line x1="%s" y1="%s" x2="%s" y2="%s" class="%s"/>`+"\n", num(x1), num(y1), num(x2), num(y2), class)
}

// text writes one label; class is "t1" or "t2", anchor "start", "middle" or "end".
func (c *canvas) text(x, y float64, size int, weight, class, anchor, s string) {
	w := ""
	if weight != "" {
		w = ` font-weight="` + weight + `"`
	}
	c.raw(`<text x="%s" y="%s" font-size="%d"%s text-anchor="%s" class="%s">%s</text>`+"\n", num(x), num(y), size, w, anchor, class, esc(s))
}

// marker draws client i's mark at (x, y) on a 2 px ring in the surface colour:
// circle, square and diamond, so a mark is told apart without its colour.
func (c *canvas) marker(i int, x, y float64) {
	switch i {
	case 0:
		c.raw(`<circle cx="%s" cy="%s" r="7" class="bg"/><circle cx="%s" cy="%s" r="5" class="f0"/>`+"\n", num(x), num(y), num(x), num(y))
	case 1:
		c.raw(`<rect x="%s" y="%s" width="14" height="14" rx="2" class="bg"/><rect x="%s" y="%s" width="10" height="10" rx="1" class="f1"/>`+"\n", num(x-7), num(y-7), num(x-5), num(y-5))
	default:
		c.raw(`<polygon points="%s,%s %s,%s %s,%s %s,%s" class="bg"/><polygon points="%s,%s %s,%s %s,%s %s,%s" class="f2"/>`+"\n",
			num(x), num(y-9), num(x+9), num(y), num(x), num(y+9), num(x-9), num(y),
			num(x), num(y-6.5), num(x+6.5), num(y), num(x), num(y+6.5), num(x-6.5), num(y))
	}
}

// keyLine draws the legend key of a line chart: a 2 px line and the mark.
func (c *canvas) keyLine(i int, x, y float64) {
	c.raw(`<line x1="%s" y1="%s" x2="%s" y2="%s" stroke-width="2" stroke-linecap="round" class="s%d"/>`+"\n", num(x-9), num(y), num(x+9), num(y), i)
	c.marker(i, x, y)
}

// legend writes the three clients in report order, starting at (x, y).
func (c *canvas) legend(x, y float64, lines bool) {
	for i, name := range Clients {
		if lines {
			c.keyLine(i, x+9, y-4)
		} else {
			c.marker(i, x+8, y-4)
		}
		c.text(x+24, y, 12, "", "t1", "start", name)
		x += 24 + 7.2*float64(len(name)) + 22
	}
}

func (c *canvas) header(title, subtitle string) {
	c.text(16, 26, 15, "600", "t1", "start", title)
	c.text(16, 46, 12, "", "t2", "start", subtitle)
}

func (c *canvas) finish(title, desc string) string {
	var out strings.Builder
	fmt.Fprintf(&out, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%s" viewBox="0 0 %d %s" role="img" aria-labelledby="t d">`+"\n", chartWidth, num(c.h), chartWidth, num(c.h))
	fmt.Fprintf(&out, "<title id=\"t\">%s</title>\n<desc id=\"d\">%s</desc>\n", esc(title), esc(desc))
	fmt.Fprintf(&out, "<style>%s</style>\n", chartCSS)
	fmt.Fprintf(&out, `<rect width="%d" height="%s" class="bg"/>`+"\n", chartWidth, num(c.h))
	out.WriteString(c.b.String())
	out.WriteString("</svg>\n")
	return out.String()
}

// ---- scales ----

// scale maps a value of [lo, hi] linearly, or logarithmically when log is
// set, onto the pixel range [p0, p1].
type scale struct {
	lo, hi, p0, p1 float64
	log            bool
}

func (s scale) at(v float64) float64 {
	if s.log {
		return s.p0 + (math.Log(v)-math.Log(s.lo))/(math.Log(s.hi)-math.Log(s.lo))*(s.p1-s.p0)
	}
	return s.p0 + (v-s.lo)/(s.hi-s.lo)*(s.p1-s.p0)
}

// tickSeq is the 1-3-10 sequence the log axes use.
var tickSeq = []float64{1, 3, 10, 30, 100, 300, 1000, 3000, 10000}

// logTicks returns the ticks of tickSeq covering [min, max] with at least one
// tick strictly below min and one strictly above max, so no mark sits on the
// edge of its panel. A smaller minimum than 1 steps down by decades.
func logTicks(min, max float64) []float64 {
	seq := tickSeq
	for min <= seq[0] {
		down := make([]float64, 0, len(seq)+2)
		down = append(down, seq[0]/10, seq[0]*3/10)
		seq = append(down, seq...)
	}
	lo := 0
	for i, t := range seq {
		if t < min {
			lo = i
		}
	}
	hi := len(seq) - 1
	for i := len(seq) - 1; i >= 0; i-- {
		if seq[i] > max {
			hi = i
		}
	}
	return seq[lo : hi+1]
}

// niceCeil rounds v up to a multiple of step (at least one step).
func niceCeil(v, step float64) float64 {
	n := math.Ceil(v/step - 1e-9)
	if n < 1 {
		n = 1
	}
	return n * step
}

func tickLabel(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// ---- data selection ----

// medianRun is the representative run of one scenario and client: among the
// successful runs sorted by wall time (then run number), the middle one; with
// an even count the faster of the two middle ones. It is never a choice of
// the best or the worst run.
func medianRun(g *group) (Run, bool) {
	if g == nil || len(g.ok) == 0 {
		return Run{}, false
	}
	rs := append([]Run(nil), g.ok...)
	sort.SliceStable(rs, func(i, j int) bool {
		if rs[i].Metrics.WallSeconds != rs[j].Metrics.WallSeconds {
			return rs[i].Metrics.WallSeconds < rs[j].Metrics.WallSeconds
		}
		return rs[i].Run < rs[j].Run
	})
	return rs[(len(rs)-1)/2], true
}

func runList(gs map[string]*group, scenario string) (runs [3]Run, have [3]bool, names string) {
	var parts []string
	for i, c := range Clients {
		r, ok := medianRun(gs[scenario+"/"+c])
		runs[i], have[i] = r, ok
		if ok {
			parts = append(parts, fmt.Sprintf("%s run %d (%.1f s)", c, r.Run, r.Metrics.WallSeconds))
		}
	}
	return runs, have, strings.Join(parts, ", ")
}

// ---- dot plots ----

// dotVal is one client's median with the minimum and maximum over its runs.
type dotVal struct {
	ok          bool
	med, lo, hi float64
	label       string // written beside the mark when not empty
}

type dotRow struct {
	name, sub string
	vals      [3]dotVal
}

type dotPanel struct {
	title, sub string
	rows       []dotRow // one per row of the figure, same order in every panel
	ticks      []float64
	tickFmt    func(float64) string
	baseline   float64 // a heavier rule at this value (0 = none)
	baseLabel  string
}

// dotFigure draws panels side by side over shared rows, one lane per client in
// every row. The x axis of each panel is logarithmic.
func dotFigure(title, subtitle string, panels []dotPanel, labelW float64) *canvas {
	const (
		rowH   = 34.0
		laneDY = 10.0
		gap    = 26.0
		right  = 16.0
	)
	c := &canvas{w: chartWidth}
	top := 118.0
	if panels[0].title == "" {
		top = 90 // no panel headings: no room for them
	}
	n := len(panels[0].rows)
	c.h = top + float64(n)*rowH + 40
	c.header(title, subtitle)
	c.legend(16, 72, false)

	pw := (chartWidth - labelW - right - gap*float64(len(panels)-1)) / float64(len(panels))
	for pi, p := range panels {
		x0 := labelW + float64(pi)*(pw+gap)
		x1 := x0 + pw
		sc := scale{lo: p.ticks[0], hi: p.ticks[len(p.ticks)-1], p0: x0, p1: x1, log: true}
		c.text(x0, 96, 12, "600", "t1", "start", p.title)
		if p.sub != "" {
			c.text(x0, 111, 11, "", "t2", "start", p.sub)
		}
		bottom := top + float64(n)*rowH
		for _, t := range p.ticks {
			x := sc.at(t)
			c.line(x, top, x, bottom, "grid")
			c.text(x, bottom+16, 11, "", "t2", "middle", p.tickFmt(t))
		}
		for r := 0; r <= n; r++ {
			y := top + float64(r)*rowH
			c.line(x0, y, x1, y, "grid")
		}
		if p.baseline > 0 {
			x := sc.at(p.baseline)
			c.line(x, top, x, bottom, "base")
		}
		for ri, row := range p.rows {
			cy := top + (float64(ri)+0.5)*rowH
			for ci := range Clients {
				v := row.vals[ci]
				if !v.ok {
					continue
				}
				y := cy + (float64(ci)-1)*laneDY
				if v.hi > v.lo {
					c.raw(`<line x1="%s" y1="%s" x2="%s" y2="%s" stroke-width="2" stroke-linecap="round" class="s%d"/>`+"\n", num(sc.at(v.lo)), num(y), num(sc.at(v.hi)), num(y), ci)
				}
			}
			for ci := range Clients {
				v := row.vals[ci]
				if !v.ok {
					continue
				}
				x, y := sc.at(v.med), cy+(float64(ci)-1)*laneDY
				c.marker(ci, x, y)
				if v.label != "" {
					if x+14+7*float64(len(v.label)) > x1+right {
						c.text(x-12, y+4, 11, "", "t1", "end", v.label)
					} else {
						c.text(x+12, y+4, 11, "", "t1", "start", v.label)
					}
				}
			}
		}
		if p.baseLabel != "" {
			c.text(sc.at(p.baseline), bottom+30, 11, "", "t2", "middle", p.baseLabel)
		}
	}
	for ri, row := range panels[0].rows {
		cy := top + (float64(ri)+0.5)*rowH
		if row.sub != "" {
			c.text(labelW-10, cy-1, 12, "", "t1", "end", row.name)
			c.text(labelW-10, cy+12, 10, "", "t2", "end", row.sub)
		} else {
			c.text(labelW-10, cy+4, 12, "", "t1", "end", row.name)
		}
	}
	return c
}

// ---- wall time relative to the fastest client ----

func wallChart(gs map[string]*group) (Chart, bool) {
	var rows []dotRow
	maxRatio := 1.0
	type srow struct {
		ref  float64
		stat [3]Stat
		sc   Scenario
	}
	var data []srow
	for _, sc := range Scenarios {
		var st [3]Stat
		ref := math.Inf(1)
		for i, c := range Clients {
			if g := gs[sc.ID+"/"+c]; g != nil {
				st[i] = g.stat(func(r Run) float64 { return r.Metrics.WallSeconds })
				if st[i].N > 0 && st[i].Median < ref {
					ref = st[i].Median
				}
			}
		}
		if math.IsInf(ref, 1) {
			continue
		}
		for _, s := range st {
			if s.N > 0 && s.Max/ref > maxRatio {
				maxRatio = s.Max / ref
			}
		}
		data = append(data, srow{ref, st, sc})
	}
	if len(data) == 0 {
		return Chart{}, false
	}
	for _, d := range data {
		row := dotRow{name: d.sc.ID, sub: fmt.Sprintf("fastest %.1f s", d.ref)}
		for i, s := range d.stat {
			if s.N == 0 {
				continue
			}
			v := dotVal{ok: true, med: s.Median / d.ref, lo: s.Min / d.ref, hi: s.Max / d.ref}
			if v.med >= 3 {
				v.label = fmt.Sprintf("%.1f×", v.med)
			}
			row.vals[i] = v
		}
		rows = append(rows, row)
	}
	ticks := []float64{0.8}
	for t := 1.0; ; t *= 2 {
		ticks = append(ticks, t)
		if t >= maxRatio*1.05 {
			break
		}
	}
	p := dotPanel{rows: rows, ticks: ticks, baseline: 1, baseLabel: "1× = the fastest client's median in that scenario",
		tickFmt: func(v float64) string {
			if v < 1 {
				return ""
			}
			return strconv.FormatFloat(v, 'f', -1, 64) + "×"
		}}
	c := dotFigure("Wall time relative to the fastest client in each scenario",
		"Median wall time divided by the fastest client's median in the same scenario; the line is the range over the runs. Log scale.",
		[]dotPanel{p}, 176)
	desc := "Dot plot, one row per scenario and one lane per client. Each dot is a client's median wall time divided by the lowest median of the three clients in that scenario, on a logarithmic axis from 1 times to " +
		num(ticks[len(ticks)-1]) + " times; a line shows the minimum to maximum over the runs."
	return Chart{
		ID: ChartWall, File: "wall-time-relative.svg",
		Alt:     "Dot plot of median wall time per scenario for gonzbd, SABnzbd and NZBGet, relative to the fastest of the three in each scenario, on a log scale",
		Caption: "Read it as how far each client's median is from the fastest median of that scenario (1×, the heavier line), with the minimum to maximum of its three runs as a bar; drawn from the median and range of all successful runs of every scenario in the table above.",
		SVG:     c.finish("Wall time relative to the fastest client in each scenario", desc),
	}, true
}

// ---- resources and API latency ----

func resourceChart(gs map[string]*group) (Chart, bool) {
	type metric struct {
		title, sub string
		get        func(Run) float64
		labelled   int // how many of the largest medians are written out
	}
	metrics := []metric{
		{"CPU seconds", "user + system, all processes", func(r Run) float64 { return r.Metrics.CPUSeconds }, 2},
		{"Peak memory, MiB", "anonymous memory, no page cache", func(r Run) float64 { return r.Metrics.PeakMemMiB }, 3},
		{"API p95, ms", "harness polling requests", func(r Run) float64 { return r.Metrics.APIP95Ms }, 4},
	}
	panels := make([]dotPanel, len(metrics))
	any := false
	for mi, m := range metrics {
		p := dotPanel{title: m.title, sub: m.sub, tickFmt: tickLabel}
		lo, hi := math.Inf(1), 0.0
		type cell struct {
			s  Stat
			ok bool
		}
		var cells [][3]cell
		for _, sc := range Scenarios {
			if sc.Since > 0 && !hasGroup(gs, sc.ID) {
				continue // a scenario newer than the results
			}
			var row [3]cell
			for i, c := range Clients {
				if g := gs[sc.ID+"/"+c]; g != nil {
					s := g.stat(m.get)
					if s.N > 0 && s.Min > 0 {
						row[i] = cell{s, true}
						lo, hi = math.Min(lo, s.Min), math.Max(hi, s.Max)
						any = true
					}
				}
			}
			cells = append(cells, row)
			p.rows = append(p.rows, dotRow{name: sc.ID})
		}
		if !any {
			return Chart{}, false
		}
		p.ticks = logTicks(lo, hi)
		// label the three largest medians of the panel
		var meds []float64
		for _, row := range cells {
			for _, cl := range row {
				if cl.ok {
					meds = append(meds, cl.s.Median)
				}
			}
		}
		sort.Sort(sort.Reverse(sort.Float64Slice(meds)))
		cut := meds[min(m.labelled-1, len(meds)-1)]
		for ri, row := range cells {
			for i, cl := range row {
				if !cl.ok {
					continue
				}
				v := dotVal{ok: true, med: cl.s.Median, lo: cl.s.Min, hi: cl.s.Max}
				if cl.s.Median >= cut {
					v.label = strconv.FormatFloat(math.Round(cl.s.Median*10)/10, 'f', -1, 64)
				}
				p.rows[ri].vals[i] = v
			}
		}
		panels[mi] = p
	}
	c := dotFigure("Resource use and API response time by scenario",
		"Median over the runs of each client, with the range as a line. Log scale; the three panels share their rows.",
		panels, 120)
	return Chart{
		ID: ChartResources, File: "resources.svg",
		Alt:     "Three dot plots over the same scenarios and clients: CPU seconds, peak anonymous memory in MiB and API 95th percentile response time in milliseconds, each on a log scale",
		Caption: "Read it per panel, row by row: where a client sits relative to the others for CPU seconds, peak memory and API p95, with the largest medians of each panel written out; drawn from the median and range of all successful runs of every scenario.",
		SVG: c.finish("Resource use and API response time by scenario",
			"Three dot plots with one row per scenario and one lane per client: CPU seconds, peak anonymous memory and API 95th percentile response time, each on a logarithmic axis."),
	}, true
}

// ---- line charts ----

// linePanel is one plot area of a line chart.
type linePanel struct {
	x0, x1, y0, y1     float64 // pixel box
	xlo, xhi, ylo, yhi float64
	xticks, yticks     []float64
	xfmt, yfmt         func(float64) string
	xtitle             string
	showY              bool
	clip               string
	series             []lineSeries
}

type lineSeries struct {
	client int
	pts    [][2]float64 // data coordinates
	step   bool         // hold the value until the next point (completion counts)
	label  *lineLabel
	end    bool // mark the last point
}

// lineLabel places a direct label relative to a data point.
type lineLabel struct {
	text   string
	at     int // index of the point the label is attached to
	dx, dy float64
	anchor string
}

func (p linePanel) draw(c *canvas) {
	sx := scale{lo: p.xlo, hi: p.xhi, p0: p.x0, p1: p.x1}
	sy := scale{lo: p.ylo, hi: p.yhi, p0: p.y1, p1: p.y0}
	for _, t := range p.yticks {
		y := sy.at(t)
		c.line(p.x0, y, p.x1, y, "grid")
		if p.showY {
			c.text(p.x0-8, y+4, 11, "", "t2", "end", p.yfmt(t))
		}
	}
	for _, t := range p.xticks {
		x := sx.at(t)
		c.text(x, p.y1+16, 11, "", "t2", "middle", p.xfmt(t))
	}
	c.line(p.x0, p.y1, p.x1, p.y1, "axis")
	c.text((p.x0+p.x1)/2, p.y1+34, 11, "", "t2", "middle", p.xtitle)
	if p.clip != "" {
		c.raw(`<clipPath id="%s"><rect x="%s" y="%s" width="%s" height="%s"/></clipPath>`+"\n", p.clip, num(p.x0-1), num(p.y0-2), num(p.x1-p.x0+2), num(p.y1-p.y0+4))
	}
	for _, s := range p.series {
		var d strings.Builder
		for i, pt := range s.pts {
			x, y := sx.at(pt[0]), sy.at(pt[1])
			switch {
			case i == 0:
				fmt.Fprintf(&d, "M%s %s", num(x), num(y))
			case s.step:
				fmt.Fprintf(&d, " H%s V%s", num(x), num(y))
			default:
				fmt.Fprintf(&d, " L%s %s", num(x), num(y))
			}
		}
		clip := ""
		if p.clip != "" {
			clip = ` clip-path="url(#` + p.clip + `)"`
		}
		c.raw(`<path d="%s" fill="none" stroke-width="2" stroke-linejoin="round" stroke-linecap="round" class="s%d"%s/>`+"\n", d.String(), s.client, clip)
	}
	for _, s := range p.series {
		last := s.pts[len(s.pts)-1]
		if s.end && last[0] <= p.xhi && last[1] <= p.yhi {
			c.marker(s.client, sx.at(last[0]), sy.at(last[1]))
		}
		if l := s.label; l != nil {
			pt := s.pts[l.at]
			c.text(sx.at(pt[0])+l.dx, sy.at(pt[1])+l.dy, 12, "600", "t1", l.anchor, l.text)
		}
	}
}

func (c *canvas) panelFrame(p linePanel, title string) {
	if title != "" {
		c.text(p.x0, p.y0-12, 12, "600", "t1", "start", title)
	}
}

// ---- queue with restarts ----

// jobCurve is the completion count of the jobs of one run: the point (t, k)
// when the k-th job was reported completed (jobs reported at the same moment
// make a vertical step).
func jobCurve(r Run) [][2]float64 {
	ts := make([]float64, 0, len(r.Metrics.Jobs))
	for _, j := range r.Metrics.Jobs {
		if !j.Failed {
			ts = append(ts, j.Seconds)
		}
	}
	sort.Float64s(ts)
	pts := [][2]float64{{0, 0}}
	for k, t := range ts {
		// the count holds at k until time t, then becomes k+1 (the step)
		pts = append(pts, [2]float64{t, float64(k)}, [2]float64{t, float64(k + 1)})
	}
	return pts
}

func queueChart(gs map[string]*group) (Chart, bool) {
	runs, have, which := runList(gs, "queue-restarts")
	var curves [3][][2]float64
	maxT, total := 0.0, 0.0
	for i := range Clients {
		if !have[i] || len(runs[i].Metrics.Jobs) < 2 {
			return Chart{}, false
		}
		curves[i] = jobCurve(runs[i])
		end := curves[i][len(curves[i])-1]
		maxT, total = math.Max(maxT, end[0]), math.Max(total, end[1])
	}
	restartEvery := total / 5

	c := &canvas{w: chartWidth, h: 410}
	c.header("Large queue with restarts: jobs completed over time",
		fmt.Sprintf("%d jobs at once; the container restarts after every %.0f completed jobs (grid lines). Flat stretches: no job completed, restarts included.", int(total), restartEvery))
	c.legend(16, 72, true)

	yticks := []float64{}
	for k := 0.0; k <= total+0.5; k += restartEvery {
		yticks = append(yticks, k)
	}
	intFmt := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

	fullHi := niceCeil(maxT*1.02, 20)
	// the zoom shows the first seconds at which the two fast clients finish
	zoomEnd := 0.0
	for i := 0; i < 2; i++ {
		zoomEnd = math.Max(zoomEnd, curves[i][len(curves[i])-1][0])
	}
	zoomHi := niceCeil(zoomEnd*1.2, 5)
	mk := func(i int, label *lineLabel) lineSeries {
		return lineSeries{client: i, pts: curves[i], step: true, label: label, end: true}
	}
	last := func(i int) int { return len(curves[i]) - 1 }
	full := linePanel{
		x0: 52, x1: 400, y0: 120, y1: 330, xlo: 0, xhi: fullHi, ylo: 0, yhi: total + 8,
		yticks: yticks, xfmt: intFmt, yfmt: intFmt, showY: true, clip: "q-full",
		xticks: ticksEvery(0, fullHi, 20), xtitle: "seconds from the first submit",
		series: []lineSeries{
			mk(0, nil), mk(1, nil),
			mk(2, &lineLabel{text: fmt.Sprintf("nzbget, %.0f s", curves[2][last(2)][0]), at: last(2), dx: -12, dy: 4, anchor: "end"}),
		},
	}
	zoom := linePanel{
		x0: 470, x1: 814, y0: 120, y1: 330, xlo: 0, xhi: zoomHi, ylo: 0, yhi: total + 8,
		yticks: yticks, xfmt: intFmt, yfmt: intFmt, showY: true, clip: "q-zoom",
		xticks: ticksEvery(0, zoomHi, 5), xtitle: "seconds from the first submit (zoom on the first " + intFmt(zoomHi) + " s)",
		series: []lineSeries{
			mk(0, &lineLabel{text: fmt.Sprintf("gonzbd, %.1f s", curves[0][last(0)][0]), at: last(0), dx: 12, dy: 4, anchor: "start"}),
			mk(1, &lineLabel{text: fmt.Sprintf("sabnzbd, %.1f s", curves[1][last(1)][0]), at: last(1), dx: -12, dy: 4, anchor: "end"}),
			mk(2, nil),
		},
	}
	c.panelFrame(full, "All runs on one time axis")
	c.panelFrame(zoom, "First seconds")
	full.draw(c)
	zoom.draw(c)
	c.text(16, c.h-12, 11, "", "t2", "start", "Jobs completed (of "+intFmt(total)+"), one representative run per client: "+which+".")

	return Chart{
		ID: ChartQueue, File: "queue-restarts.svg",
		Alt:     "Step chart of completed jobs over time in the queue-restarts scenario for gonzbd, SABnzbd and NZBGet, on the full time axis and zoomed on the first seconds",
		Caption: "Read the flat stretches as time in which no job was reported completed (the restarts are among them) and the slope between them as the pace of the queue; drawn from one representative run per client (the run with the median wall time: " + which + ").",
		SVG: c.finish("Large queue with restarts: jobs completed over time",
			"Step chart of the number of jobs reported completed over time for one run per client; the container restarts after every 12 completed jobs, visible among the flat stretches."),
	}, true
}

func ticksEvery(lo, hi, step float64) []float64 {
	var t []float64
	for v := lo; v <= hi+1e-9; v += step {
		t = append(t, v)
	}
	return t
}

// ---- slow storage ----

func slowChart(gs map[string]*group) (Chart, bool) {
	runs, have, which := runList(gs, "slow-storage")
	maxT, maxB := 0.0, 0.0
	var curves [3][][2]float64
	for i := range Clients {
		if !have[i] || len(runs[i].Samples) < 3 {
			return Chart{}, false
		}
		for _, s := range runs[i].Samples {
			gib := float64(s.RxBytes) / (1 << 30)
			curves[i] = append(curves[i], [2]float64{s.T, gib})
			maxT, maxB = math.Max(maxT, s.T), math.Max(maxB, gib)
		}
	}
	xhi := niceCeil(maxT, 5)
	yhi := niceCeil(maxB, 0.25)

	c := &canvas{w: chartWidth, h: 410}
	c.header("Slow storage: data received over time",
		"Bytes the client container had received at each sample (about one per second); writes to the download volume were limited to 50 MB/s.")
	c.legend(16, 72, true)
	fmtY := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	var yticks []float64
	for v := 0.0; v <= yhi+1e-9; v += 0.25 {
		yticks = append(yticks, v)
	}
	p := linePanel{
		x0: 56, x1: 806, y0: 118, y1: 340, xlo: 0, xhi: xhi, ylo: 0, yhi: yhi,
		yticks: yticks, xticks: ticksEvery(0, xhi, 5), xfmt: fmtY, yfmt: fmtY, showY: true,
		xtitle: "seconds from the first submit",
	}
	lab := func(i int, text string, frac float64, dx, dy float64, anchor string) *lineLabel {
		idx := int(frac * float64(len(curves[i])-1))
		return &lineLabel{text: text, at: idx, dx: dx, dy: dy, anchor: anchor}
	}
	for i := range Clients {
		p.series = append(p.series, lineSeries{client: i, pts: curves[i], end: true})
	}
	p.series[0].label = lab(0, "gonzbd", 1, 0, -16, "middle")
	p.series[1].label = lab(1, "sabnzbd", 1, 0, -16, "middle")
	p.series[2].label = lab(2, "nzbget", 1, -6, 26, "start")
	c.text(p.x0, p.y0-12, 12, "600", "t1", "start", "GiB received (cumulative)")
	p.draw(c)
	c.text(16, c.h-12, 11, "", "t2", "start", "One representative run per client: "+which+". The marker is the last sample.")

	return Chart{
		ID: ChartSlow, File: "slow-storage-received.svg",
		Alt:     "Line chart of the cumulative data received over time in the slow-storage scenario for gonzbd, SABnzbd and NZBGet",
		Caption: "Read it as when each client's container received its data while writes to the volume were capped at 50 MB/s (received is not written); drawn from one representative run per client (the run with the median wall time: " + which + ").",
		SVG: c.finish("Slow storage: data received over time",
			"Line chart of the cumulative bytes received by the client container over time, one run per client, in the scenario where writes to the download volume are limited to 50 MB per second."),
	}, true
}

// Charts builds every chart of the report from the raw runs. A chart whose
// data are not all present is left out.
func Charts(runs []Run) []Chart {
	gs := groups(runs)
	var out []Chart
	for _, build := range []func(map[string]*group) (Chart, bool){wallChart, resourceChart, queueChart, slowChart} {
		if ch, ok := build(gs); ok {
			out = append(out, ch)
		}
	}
	return out
}

// chartMarkdown is the README block of a chart: the image, then its caption.
func chartMarkdown(charts []Chart, id, dir string) string {
	for _, ch := range charts {
		if ch.ID == id {
			return fmt.Sprintf("![%s](%s/%s)\n\n*%s*\n\n", ch.Alt, dir, ch.File, ch.Caption)
		}
	}
	return ""
}

// hasGroup reports whether any client has runs of the scenario.
func hasGroup(gs map[string]*group, scenario string) bool {
	for _, c := range Clients {
		if gs[scenario+"/"+c] != nil {
			return true
		}
	}
	return false
}
