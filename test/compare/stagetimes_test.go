package compare

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/test/compare/results"
)

// reporter is implemented by drivers that can read the stage durations their
// client records in its own history, summed over the given job ids. The figures
// are secondary to the harness-measured split: each client starts and stops its
// stage clocks at its own points, and SABnzbd and NZBGet count whole seconds.
type reporter interface {
	report(ctx context.Context, ids []string) (results.ClientTimes, error)
}

// timeSum adds up stage durations over jobs. A stage the client did not
// report for any job stays nil; one reported for some jobs is the sum of those.
type timeSum struct{ download, post, verify, repair, unpack *float64 }

func add(dst **float64, v float64) {
	if *dst == nil {
		*dst = new(float64)
	}
	**dst += v
}

func (s timeSum) times(source string) results.ClientTimes {
	return results.ClientTimes{Source: source, DownloadSeconds: s.download, PostprocessSeconds: s.post,
		VerifySeconds: s.verify, RepairSeconds: s.repair, UnpackSeconds: s.unpack}
}

// ---- SABnzbd ----

// sabSlot is the part of a SABnzbd history slot the report reads.
type sabSlot struct {
	ID           string `json:"nzo_id"`
	DownloadTime int64  `json:"download_time"`
	PostprocTime int64  `json:"postproc_time"`
	StageLog     []struct {
		Name    string   `json:"name"`
		Actions []string `json:"actions"`
	} `json:"stage_log"`
}

// sabDurationRE finds one "N unit" pair of SABnzbd's time strings ("1 hour 2
// minutes 3 seconds", also "1 day").
var sabDurationRE = regexp.MustCompile(`(\d+)\s*(day|hour|hr|minute|min|second|sec)s?\b`)

// sabSeconds reads the durations in a SABnzbd stage action ("Repaired in 1
// minute 5 seconds", "Verified in 4 seconds"): the pairs after the word "in".
func sabSeconds(text string) (float64, bool) {
	_, after, ok := strings.Cut(text, " in ")
	if !ok {
		return 0, false
	}
	var total float64
	found := false
	for _, m := range sabDurationRE.FindAllStringSubmatch(after, -1) {
		n, _ := strconv.ParseFloat(m[1], 64)
		switch m[2] {
		case "day":
			n *= 86400
		case "hour", "hr":
			n *= 3600
		case "minute", "min":
			n *= 60
		}
		total += n
		found = true
		// "at 100 MB/s" and what follows is not a duration
	}
	return total, found
}

func (s *sabAPI) report(ctx context.Context, ids []string) (results.ClientTimes, error) {
	var h struct {
		History struct {
			Slots []sabSlot `json:"slots"`
		} `json:"history"`
	}
	if err := s.get(ctx, url.Values{"mode": {"history"}, "limit": {"100000"}}, &h); err != nil {
		return results.ClientTimes{}, err
	}
	var sum timeSum
	found := 0
	for _, sl := range h.History.Slots {
		if !contains(ids, sl.ID) {
			continue
		}
		found++
		add(&sum.download, float64(sl.DownloadTime))
		add(&sum.post, float64(sl.PostprocTime))
		sum.stages(sl)
	}
	if found != len(ids) {
		return results.ClientTimes{}, fmt.Errorf("history has %d of %d jobs", found, len(ids))
	}
	return sum.times("history download_time and postproc_time, stage_log texts for repair and unpack (whole seconds)"), nil
}

// stages adds the verify, repair and unpack durations of a slot's stage log.
func (s *timeSum) stages(sl sabSlot) {
	for _, st := range sl.StageLog {
		for _, a := range st.Actions {
			d, ok := sabSeconds(a)
			if !ok {
				continue
			}
			switch strings.ToLower(st.Name) {
			case "repair":
				if strings.Contains(strings.ToLower(a), "verif") {
					add(&s.verify, d)
				} else {
					add(&s.repair, d)
				}
			case "unpack":
				add(&s.unpack, d)
			}
		}
	}
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// ---- NZBGet ----

func (n *nzbgetDriver) report(ctx context.Context, ids []string) (results.ClientTimes, error) {
	var hist []struct {
		NZBID           int   `json:"NZBID"`
		DownloadTimeSec int64 `json:"DownloadTimeSec"`
		PostTotalSec    int64 `json:"PostTotalTimeSec"`
		ParTimeSec      int64 `json:"ParTimeSec"`
		RepairTimeSec   int64 `json:"RepairTimeSec"`
		UnpackTimeSec   int64 `json:"UnpackTimeSec"`
	}
	if err := n.rpc(ctx, "history", []any{false}, &hist); err != nil {
		return results.ClientTimes{}, err
	}
	var sum timeSum
	found := 0
	for _, h := range hist {
		if !contains(ids, strconv.Itoa(h.NZBID)) {
			continue
		}
		found++
		add(&sum.download, float64(h.DownloadTimeSec))
		add(&sum.post, float64(h.PostTotalSec))
		// ParTimeSec is the whole par check including repair.
		add(&sum.verify, float64(max(h.ParTimeSec-h.RepairTimeSec, 0)))
		add(&sum.repair, float64(h.RepairTimeSec))
		add(&sum.unpack, float64(h.UnpackTimeSec))
	}
	if found != len(ids) {
		return results.ClientTimes{}, fmt.Errorf("history has %d of %d jobs", found, len(ids))
	}
	return sum.times("history DownloadTimeSec, PostTotalTimeSec, ParTimeSec minus RepairTimeSec, RepairTimeSec, UnpackTimeSec (whole seconds)"), nil
}

// ---- gonzbd ----

// report reads gonzbd's history (download and post-processing seconds, whole
// seconds) and the stage log of each job (start and finish of every verify,
// repair and extract attempt, to the nanosecond).
func (g *gonzbdDriver) report(ctx context.Context, ids []string) (results.ClientTimes, error) {
	var hist struct {
		Jobs []struct {
			ID                 string `json:"id"`
			DownloadSeconds    int64  `json:"download_seconds"`
			PostprocessSeconds int64  `json:"postprocess_seconds"`
		} `json:"jobs"`
	}
	if err := g.ui.json(ctx, http.MethodGet, "/api/v1/history?limit=500", nil, &hist); err != nil {
		return results.ClientTimes{}, err
	}
	// The SABnzbd API's ids are job ids with a "SABnzbd_" prefix.
	ids = append([]string(nil), ids...)
	for i, id := range ids {
		ids[i] = strings.TrimPrefix(id, "SABnzbd_")
	}
	var sum timeSum
	found := 0
	for _, j := range hist.Jobs {
		if !contains(ids, j.ID) {
			continue
		}
		found++
		add(&sum.download, float64(j.DownloadSeconds))
		add(&sum.post, float64(j.PostprocessSeconds))
	}
	if found != len(ids) {
		return results.ClientTimes{}, fmt.Errorf("history has %d of %d jobs", found, len(ids))
	}
	for _, id := range ids {
		var logs struct {
			Stages []struct {
				Stage      string     `json:"stage"`
				StartedAt  time.Time  `json:"started_at"`
				FinishedAt *time.Time `json:"finished_at"`
				Log        string     `json:"log"`
			} `json:"stages"`
		}
		if err := g.ui.json(ctx, http.MethodGet, "/api/v1/jobs/"+id+"/logs?tail=60", nil, &logs); err != nil {
			return results.ClientTimes{}, err
		}
		for _, st := range logs.Stages {
			if st.FinishedAt == nil {
				continue
			}
			d := st.FinishedAt.Sub(st.StartedAt).Seconds()
			if os.Getenv("GONZBD_COMPARE_STAGES") == "1" {
				fmt.Fprintf(os.Stderr, "STAGE %s %s start=%s dur=%.3f log=%q\n", id, st.Stage, st.StartedAt.Format("15:04:05.000"), d, st.Log)
			}
			switch st.Stage {
			case "verify":
				add(&sum.verify, d)
			case "repair":
				add(&sum.repair, d)
			case "extract":
				add(&sum.unpack, d)
			}
		}
	}
	return sum.times("history download_seconds and postprocess_seconds (whole seconds), stage log start and finish of verify, repair and extract"), nil
}
