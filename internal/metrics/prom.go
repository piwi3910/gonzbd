package metrics

import (
	"io"
	"math"
	"strconv"
	"strings"
)

// ContentType is the Prometheus text exposition format served by /metrics.
const ContentType = "text/plain; version=0.0.4; charset=utf-8"

// WriteText writes families in the Prometheus text exposition format
// (version 0.0.4). Histograms get cumulative _bucket series plus _sum and
// _count, as the format requires.
func WriteText(w io.Writer, fams []Family) error {
	var bw strings.Builder
	for _, f := range fams {
		if len(f.Samples) == 0 {
			continue
		}
		bw.WriteString("# HELP " + f.Name + " " + escapeHelp(f.Help) + "\n")
		bw.WriteString("# TYPE " + f.Name + " " + string(f.Kind) + "\n")
		for _, s := range f.Samples {
			if f.Kind != KindHistogram || s.Hist == nil {
				writeSample(&bw, f.Name, s.Labels, s.Value)
				continue
			}
			var cum uint64
			for i, c := range s.Hist.Counts {
				cum += c
				le := "+Inf"
				if i < len(s.Hist.Bounds) {
					le = formatFloat(s.Hist.Bounds[i])
				}
				writeSample(&bw, f.Name+"_bucket", append(append([]Label(nil), s.Labels...), Label{"le", le}), float64(cum))
			}
			writeSample(&bw, f.Name+"_sum", s.Labels, s.Hist.Sum)
			writeSample(&bw, f.Name+"_count", s.Labels, float64(s.Hist.Count))
		}
	}
	_, err := io.WriteString(w, bw.String())
	return err
}

func writeSample(w *strings.Builder, name string, ls []Label, v float64) {
	w.WriteString(name)
	if len(ls) > 0 {
		w.WriteByte('{')
		for i, l := range ls {
			if i > 0 {
				w.WriteByte(',')
			}
			w.WriteString(l.Name + `="` + escapeLabel(l.Value) + `"`)
		}
		w.WriteByte('}')
	}
	w.WriteByte(' ')
	w.WriteString(formatFloat(v))
	w.WriteByte('\n')
}

func formatFloat(v float64) string {
	switch {
	case math.IsInf(v, 1):
		return "+Inf"
	case math.IsInf(v, -1):
		return "-Inf"
	case math.IsNaN(v):
		return "NaN"
	}
	return strconv.FormatFloat(v, 'g', -1, 64)
}

var (
	helpEscaper  = strings.NewReplacer(`\`, `\\`, "\n", `\n`)
	labelEscaper = strings.NewReplacer(`\`, `\\`, "\n", `\n`, `"`, `\"`)
)

func escapeHelp(s string) string  { return helpEscaper.Replace(s) }
func escapeLabel(s string) string { return labelEscaper.Replace(s) }
