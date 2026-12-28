package api

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/piwi3910/gonzo/internal/job"
)

// parseKinds reads ?kind=a&kind=b (repeatable, and a comma list too) into source kinds, for the
// queue and the history (GONZBD-275). Nothing asked for is no filter. It writes the 400 itself and
// returns false on a name that is not a kind.
func parseKinds(w http.ResponseWriter, q url.Values) ([]job.Kind, bool) {
	var out []job.Kind
	for _, v := range q["kind"] {
		for _, s := range strings.Split(v, ",") {
			s = strings.TrimSpace(s)
			if s == "" {
				continue
			}
			k, ok := job.ParseKind(s)
			if !ok {
				names := make([]string, len(job.AllKinds))
				for i, k := range job.AllKinds {
					names[i] = string(k)
				}
				writeErr(w, http.StatusBadRequest, "invalid kind", s+" is not a source kind; use one of "+strings.Join(names, ", "))
				return nil, false
			}
			if !slices.Contains(out, k) {
				out = append(out, k)
			}
		}
	}
	return out, true
}

// protocolChoices are the protocols the filter of the queue and the history offers: those that
// have a job the request may see, Usenet, which is always there, and those that are set up (a
// debrid account, a saved remote source). Torrents and web files need no setup, so they are listed
// once a job of the kind exists. The order is that of job.AllKinds.
func (a *API) protocolChoices(ctx context.Context) []job.Kind {
	have, err := a.jobs.Kinds(ctx)
	if err != nil {
		have = nil
	}
	want := map[job.Kind]bool{job.KindNZB: true}
	for _, k := range have {
		want[k] = true
	}
	if a.debrid != nil {
		if accs, err := a.debrid.Accounts().List(ctx); err == nil && len(accs) > 0 {
			want[job.KindDebrid] = true
		}
	}
	if a.remoteSources != nil {
		if ss, err := a.remoteSources.List(ctx); err == nil && len(ss) > 0 {
			want[job.KindRemote] = true
		}
	}
	out := []job.Kind{}
	for _, k := range job.AllKinds {
		if want[k] {
			out = append(out, k)
		}
	}
	return out
}
