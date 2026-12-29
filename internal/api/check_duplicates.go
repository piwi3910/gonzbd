package api

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/job"
)

type dupMatchJob struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Category string    `json:"category"`
	State    job.State `json:"state"`
	Bytes    int64     `json:"bytes"`
	// Where is "queue" for a job still being worked on and "history" for a
	// finished one.
	Where string `json:"where"`
	// FinishedAt is when a completed job finished; absent for a queued one.
	FinishedAt *time.Time `json:"finished_at,omitempty"`
}

type dupMatch struct {
	// By is how the job was matched: "hash" (the same NZB content), "info_hash" (the same
	// torrent), "url" (the same web or remote address, once normalised) or "name" (the same
	// normalised name).
	By  string      `json:"by"`
	Job dupMatchJob `json:"job"`
}

// dupSmart is a smart duplicate match: what matched and the original.
type dupSmart struct {
	// Reason is always "smart".
	Reason string `json:"reason"`
	// Detail is what matched, for display ("Some Show S02E05").
	Detail string      `json:"detail"`
	Job    dupMatchJob `json:"job"`
}

type dupItem struct {
	Index    int    `json:"index"`
	Filename string `json:"filename,omitempty"`
	URL      string `json:"url,omitempty"`
	// Name is the job name the item would get.
	Name  string `json:"name"`
	Bytes int64  `json:"bytes"`
	// Hash is the NZB content hash; empty for a URL, whose NZB is not fetched, and for a torrent
	// or a web or remote link, which are matched by info hash or address instead (see matches).
	Hash          string     `json:"hash"`
	CategoryGuess string     `json:"category_guess"`
	Matches       []dupMatch `json:"matches"`
	// Smart is the job that is the same movie or episode under another
	// release name or quality (GONZBD-181); absent when there is none, and
	// when an exact match is listed in matches. Whether and how it is acted
	// on depends on the duplicate action: see duplicate_actions.
	Smart *dupSmart `json:"smart,omitempty"`
	// DuplicateOf is the index of an earlier item of this request with the
	// same NZB content; absent otherwise.
	DuplicateOf *int `json:"duplicate_of,omitempty"`
	// Error is why the NZB is not acceptable; the other fields are then empty.
	Error string `json:"error,omitempty"`
	// Entries is set when the file is an archive of several NZBs: one item
	// per NZB, each with its own matches (its index is its place in the list).
	// Name is the archive's name and Bytes the sum of its NZBs; the job names
	// and duplicate checks are per entry.
	Entries []dupItem `json:"entries,omitempty"`
}

type dupResponse struct {
	Items []dupItem `json:"items"`
	// DuplicateActions is what happens to a job that duplicates another one,
	// per category name; the key "" is the global default, which applies to a
	// job whose category has no action of its own. "refuse" only refuses
	// exact copies, so a smart match is added; the other actions
	// ("allow", "pause", "fail", "backup") apply to smart matches too.
	DuplicateActions map[string]string `json:"duplicate_actions"`
}

// checkDuplicates serves POST /api/v1/jobs/check-duplicates: the same
// "nzb" and "url" fields as the submit, answered per item with the matching
// jobs and a category guess. Nothing is stored. A file that is not an
// acceptable NZB gets an error on its own item instead of failing the call.
func (a *API) checkDuplicates(w http.ResponseWriter, r *http.Request) {
	if !a.parseMultipart(w, r) {
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	headers := r.MultipartForm.File["nzb"]
	urls := r.MultipartForm.Value["url"]
	if len(headers)+len(urls) == 0 {
		writeErr(w, http.StatusBadRequest, "nothing to check", `send files in the "nzb" form field, or URLs in "url"`)
		return
	}
	if len(headers)+len(urls) > maxSubmitItems {
		writeErr(w, http.StatusBadRequest, "too many NZBs", "a request takes at most "+strconv.Itoa(maxSubmitItems)+" files and URLs")
		return
	}
	raws, err := readUploads(headers)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "cannot read upload", err.Error())
		return
	}
	cands, err := a.jobs.DuplicateCandidates(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	resp := dupResponse{Items: make([]dupItem, 0, len(raws)+len(urls))}
	firstByHash := map[string]int{}
	resp.DuplicateActions = a.intake.DuplicateActions(r.Context())
	toJob := dupJobOf
	var fill func(p intake.Preview, it *dupItem)
	fill = func(p intake.Preview, it *dupItem) {
		it.Name, it.Bytes, it.Hash, it.CategoryGuess = p.Name, p.Bytes, p.Hash, p.CategoryGuess
		it.Matches = []dupMatch{}
		for _, m := range p.Matches {
			it.Matches = append(it.Matches, dupMatch{By: m.By, Job: toJob(m.Job)})
		}
		if p.Smart != nil {
			it.Smart = &dupSmart{Reason: job.DupBySmart, Detail: p.Smart.Detail, Job: toJob(p.Smart.Job)}
		}
		it.Error = p.Err
		for i, e := range p.Entries {
			ei := dupItem{Index: i, Filename: e.Name}
			fill(e, &ei)
			if ei.Hash != "" {
				if first, ok := firstByHash[ei.Hash]; ok {
					ei.DuplicateOf = &first
				} else {
					firstByHash[ei.Hash] = it.Index
				}
			}
			it.Entries = append(it.Entries, ei)
		}
	}
	add := func(sub intake.Submission, it dupItem) {
		it.Index = len(resp.Items)
		p, err := a.intake.Inspect(r.Context(), sub, cands)
		it.Matches = []dupMatch{}
		if err != nil {
			var in *intake.InputError
			if errors.As(err, &in) {
				it.Error = in.Error()
			} else {
				it.Error = "cannot be checked"
				a.log.Warn("api: duplicate check", "err", err)
			}
			resp.Items = append(resp.Items, it)
			return
		}
		fill(p, &it)
		if p.Key != "" {
			if first, ok := firstByHash[p.Key]; ok {
				it.DuplicateOf = &first
			} else {
				firstByHash[p.Key] = it.Index
			}
		}
		resp.Items = append(resp.Items, it)
	}
	for i, raw := range raws {
		add(intake.Submission{NZB: raw, Filename: headers[i].Filename}, dupItem{Filename: headers[i].Filename})
	}
	for _, u := range urls {
		add(intake.Submission{URL: u}, dupItem{URL: intake.RedactURL(u)})
	}
	writeJSON(w, http.StatusOK, resp)
}

// dupJobOf is the job a duplicate match names, as the checks answer it.
func dupJobOf(c job.Candidate) dupMatchJob {
	dm := dupMatchJob{ID: c.ID, Name: c.Name, Category: c.Category, State: c.State, Bytes: c.Bytes, Where: "queue"}
	if c.State == job.Completed {
		dm.Where = "history"
		t := c.UpdatedAt
		dm.FinishedAt = &t
	}
	return dm
}
