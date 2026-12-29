package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/torrentdl"
	"github.com/piwi3910/gonzo/internal/unwanted"
)

// Inspecting pasted or dropped items (GONZBD-314). POST /api/v1/jobs/inspect answers, per item, what
// it is (kind), its name, its size when known, the file list of a torrent and the jobs it duplicates,
// so the Add screen can show it before anything is added. It stores nothing: no job, no history row,
// no file in the download folders. What it contacts is listed in internal/intake/inspect.go: an http(s)
// link is fetched once (under the guards of a URL submission) and a magnet link is looked up in the
// swarm only when the request asks for it (fetch_metadata), which is what /torrents/preview does.
// No debrid service is asked.

// maxInspectItems bounds the items of one inspection; more is refused with too_many_items.
const maxInspectItems = 200

const (
	// inspectDeadline is how long one inspection may take; items not reached by then are answered
	// pending.
	inspectDeadline = 30 * time.Second
	// inspectMetadataWait is how long one magnet link waits for its metadata (fetch_metadata).
	inspectMetadataWait = 20 * time.Second
	// inspectWorkers bounds the items inspected at once; the link fetches are bounded further by the
	// fetch slots of intake, the magnet lookups by inspectLookups.
	inspectWorkers = 8
	inspectLookups = 3
	// inspectCacheWait is how long the cache questions of an inspection may take in all.
	inspectCacheWait = 5 * time.Second
)

// Statuses of an inspected item.
const (
	// inspectOK: the item was inspected; the fields known are set.
	inspectOK = "ok"
	// inspectPending: the inspection did not reach the item in time; nothing is known of it.
	inspectPending = "pending"
	// inspectMetadataPending: a magnet link whose metadata was asked for but did not arrive in time;
	// the fields known without it (name, info hash, duplicates) are set.
	inspectMetadataPending = "metadata_pending"
	// inspectRefused: POST /api/v1/jobs would refuse the item; reason says why.
	inspectRefused = "refused"
	// inspectError: the item could not be inspected (a link that cannot be fetched).
	inspectError = "error"
)

// Metadata states of a magnet link.
const (
	metadataNotRequested = "not_requested"
	metadataFetched      = "fetched"
	metadataPendingState = "pending"
	metadataUnavailable  = "unavailable"
)

// inspectReasonDTO says why an item is refused, pending or failed: a stable code the client turns
// into text, with its parameters. Detail is the server's diagnostic text (the same as the error of
// POST /jobs gives); it is not for display next to a known code.
type inspectReasonDTO struct {
	Code   string            `json:"code"`
	Params map[string]string `json:"params,omitempty"`
	Detail string            `json:"detail,omitempty"`
}

type inspectEntryDTO struct {
	Name    string     `json:"name"`
	Size    int64      `json:"size"`
	Matches []dupMatch `json:"matches"`
	Error   string     `json:"error,omitempty"`
}

type inspectItemDTO struct {
	Index int `json:"index"`
	// Source is "file" (an upload), "link" or "text" (a line of the pasted text, or the pasted text as
	// a whole when it is an NZB).
	Source   string `json:"source"`
	Filename string `json:"filename,omitempty"`
	// URL is the link with secrets redacted.
	URL string `json:"url,omitempty"`
	// Line is the 1-based line of a link of the pasted text.
	Line   int    `json:"line,omitempty"`
	Status string `json:"status"`
	// Kind is nzb, torrent, http (a web file or a Metalink) or remote; absent for a pending item.
	Kind string `json:"kind,omitempty"`
	Name string `json:"name,omitempty"`
	// Size is in bytes; absent when it is not known.
	Size     *int64 `json:"size,omitempty"`
	InfoHash string `json:"info_hash,omitempty"`
	// Metadata is, for a magnet link, not_requested, fetched, pending or unavailable (no torrent
	// downloader).
	Metadata string `json:"metadata,omitempty"`
	// Files is the file list of a torrent, as /torrents/preview gives it.
	Files []previewFileDTO `json:"files,omitempty"`
	Rules *previewRulesDTO `json:"rules,omitempty"`
	// Matches, Smart and DuplicateOf are the duplicate answer of /jobs/check-duplicates.
	Matches       []dupMatch `json:"matches"`
	Smart         *dupSmart  `json:"smart,omitempty"`
	DuplicateOf   *int       `json:"duplicate_of,omitempty"`
	CategoryGuess string     `json:"category_guess,omitempty"`
	// Entries are the NZBs of an uploaded archive.
	Entries []inspectEntryDTO `json:"entries,omitempty"`
	Reason  *inspectReasonDTO `json:"reason,omitempty"`
	// Routes are the routes the item could take, in the order they are tried (GONZBD-315): the one a
	// submission would take is selected. Absent for an item that is pending, refused or failed.
	Routes []inspectRouteDTO `json:"routes,omitempty"`
}

// inspectRouteDTO is one route of an item.
type inspectRouteDTO struct {
	// Route is usenet, torbox_usenet, debrid_cached, torrent, debrid_uncached, refuse, debrid, http or
	// remote.
	Route     string `json:"route"`
	Available bool   `json:"available"`
	// Selected marks the route a submission would take.
	Selected bool             `json:"selected"`
	Reason   inspectReasonDTO `json:"reason"`
	// Cached is cached, not_cached or unknown for a route that depends on the cache check at a debrid
	// service (a slow or failed check is unknown); absent for the others.
	Cached string `json:"cached,omitempty"`
}

type inspectResponse struct {
	Items []inspectItemDTO `json:"items"`
	// MaxItems is the most items one call takes.
	MaxItems int `json:"max_items"`
	// Complete is false when some items are still pending (the deadline passed).
	Complete bool `json:"complete"`
}

// inspectInput is one item of the request.
type inspectInput struct {
	source, filename, url string
	line                  int
	sub                   intake.Submission
}

type inspectJSON struct {
	Links         []string `json:"links"`
	Text          string   `json:"text"`
	FetchMetadata bool     `json:"fetch_metadata"`
	// Category is the category the items would be added under; the routes follow its settings. Empty
	// takes the guess of each item.
	Category string `json:"category"`
}

// looksLikeNZBText reports whether pasted text is an NZB document and not a list of links.
func looksLikeNZBText(s string) bool {
	t := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(s, "\xef\xbb\xbf")))
	return strings.HasPrefix(t, "<?xml") || strings.HasPrefix(t, "<nzb") || strings.HasPrefix(t, "<!doctype nzb")
}

// addText adds the items of pasted text: an NZB document is one item, anything else is one link per
// line.
func addText(in []inspectInput, text string) []inspectInput {
	if strings.TrimSpace(text) == "" {
		return in
	}
	if looksLikeNZBText(text) {
		return append(in, inspectInput{source: "text", sub: intake.Submission{NZB: []byte(text)}})
	}
	links, lines := splitLinks(text)
	for i, l := range links {
		in = append(in, inspectInput{source: "text", url: l, line: lines[i], sub: intake.Submission{URL: l}})
	}
	return in
}

func addLinks(in []inspectInput, links []string) []inspectInput {
	for _, l := range links {
		if l = strings.TrimSpace(l); l != "" {
			in = append(in, inspectInput{source: "link", url: l, sub: intake.Submission{URL: l}})
		}
	}
	return in
}

// readInspectRequest reads the items of the request: multipart/form-data with the files in "nzb", the
// links in "url", pasted text in "text" and "fetch_metadata", or JSON {"links", "text",
// "fetch_metadata"}. It answers the refusals itself; ok is false when it did.
func (a *API) readInspectRequest(w http.ResponseWriter, r *http.Request) (in []inspectInput, fetchMeta bool, category string, ok bool) {
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		r.Body = http.MaxBytesReader(w, r.Body, a.maxBody)
		var req inspectJSON
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			var tooBig *http.MaxBytesError
			if errors.As(err, &tooBig) {
				writeErr(w, http.StatusRequestEntityTooLarge, "upload too large", "limit is "+strconv.FormatInt(a.maxBody, 10)+" bytes")
				return nil, false, "", false
			}
			writeErr(w, http.StatusBadRequest, "invalid request", err.Error())
			return nil, false, "", false
		}
		in = addText(addLinks(nil, req.Links), req.Text)
		return in, req.FetchMetadata, strings.TrimSpace(req.Category), true
	}
	if !a.parseMultipart(w, r) {
		return nil, false, "", false
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	headers := r.MultipartForm.File["nzb"]
	if n := len(headers) + len(r.MultipartForm.Value["url"]); n > maxInspectItems {
		tooManyItems(w)
		return nil, false, "", false
	}
	raws, err := readUploads(headers)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "cannot read upload", err.Error())
		return nil, false, "", false
	}
	for i, raw := range raws {
		in = append(in, inspectInput{source: "file", filename: headers[i].Filename, sub: intake.Submission{NZB: raw, Filename: headers[i].Filename}})
	}
	in = addLinks(in, r.MultipartForm.Value["url"])
	for _, t := range r.MultipartForm.Value["text"] {
		in = addText(in, t)
	}
	fetchMeta, field, err := optBool(r, "fetch_metadata")
	if err != nil {
		writeFieldErr(w, "invalid "+field, "use true or false", field)
		return nil, false, "", false
	}
	return in, fetchMeta, strings.TrimSpace(r.FormValue("category")), true
}

func tooManyItems(w http.ResponseWriter) {
	writeJSON(w, http.StatusBadRequest, errorBody{
		Error: "too many items", Detail: "a call inspects at most " + strconv.Itoa(maxInspectItems) + " items; send the rest in another call",
		Reason: "too_many_items", Params: map[string]string{"max": strconv.Itoa(maxInspectItems)},
	})
}

// inspectItems serves POST /api/v1/jobs/inspect.
func (a *API) inspectItems(w http.ResponseWriter, r *http.Request) {
	in, fetchMeta, category, ok := a.readInspectRequest(w, r)
	if !ok {
		return
	}
	if len(in) == 0 {
		writeErr(w, http.StatusBadRequest, "nothing to inspect", `send files in the "nzb" form field, links in "url", or pasted text in "text"`)
		return
	}
	if len(in) > maxInspectItems {
		tooManyItems(w)
		return
	}
	cands, err := a.jobs.DuplicateCandidates(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	var trust []string
	if a.indexers != nil {
		trust = a.indexers.TrustedHosts(r.Context())
	}
	var rules unwanted.Rules
	if a.settings != nil {
		if rules, err = a.settings.Unwanted(r.Context()); err != nil {
			a.fail(w, err)
			return
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), a.inspectWait())
	defer cancel()
	run := &inspectRun{a: a, cands: cands, trust: trust, rules: rules, fetchMeta: fetchMeta, category: category, lookups: make(chan struct{}, inspectLookups)}
	items := make([]inspectItemDTO, len(in))
	for i, it := range in {
		items[i] = inspectItemDTO{Index: i, Source: it.source, Filename: it.filename, Line: it.line, Status: inspectPending, Matches: []dupMatch{}}
		if it.url != "" {
			items[i].URL = redactLink(it.url)
		}
	}
	idx := make(chan int)
	var wg sync.WaitGroup
	for range min(inspectWorkers, len(in)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range idx {
				run.inspect(ctx, in[i], &items[i])
			}
		}()
	}
feed:
	for i := range in {
		select {
		case idx <- i:
		case <-ctx.Done():
			break feed
		}
	}
	close(idx)
	wg.Wait()
	run.fillRoutes(r.Context(), items)
	resp := inspectResponse{Items: items, MaxItems: maxInspectItems, Complete: true}
	firstByKey := map[string]int{}
	for i := range items {
		if items[i].Status == inspectPending {
			resp.Complete = false
		}
		if k := run.keys[i]; k != "" {
			if first, ok := firstByKey[k]; ok {
				items[i].DuplicateOf = &first
			} else {
				firstByKey[k] = i
			}
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

// inspectWait is the deadline of one inspection.
func (a *API) inspectWait() time.Duration {
	if a.inspectDeadline > 0 {
		return a.inspectDeadline
	}
	return inspectDeadline
}

// inspectRun is the state one call shares between its items.
type inspectRun struct {
	a         *API
	cands     []job.Candidate
	trust     []string
	rules     unwanted.Rules
	fetchMeta bool
	category  string
	lookups   chan struct{}             // magnet lookups running, bounded
	plans     map[int]*intake.RoutePlan // the routes of each item that has them, filled once the cache is asked
	mu        sync.Mutex
	keys      map[int]string // the key of each item that has one, for duplicate_of
}

// inspect fills it with the outcome for one item. It leaves it pending when ctx ends first.
func (run *inspectRun) inspect(ctx context.Context, in inspectInput, it *inspectItemDTO) {
	res, err := run.a.intake.InspectItem(ctx, in.sub, run.cands, run.trust)
	if err != nil && ctx.Err() != nil {
		return // the time is up: the item stays pending
	}
	if res.Kind != "" {
		it.Kind = string(res.Kind)
	}
	if err != nil {
		it.Status, it.Reason = run.a.inspectFailure(err)
		return
	}
	it.Status, it.Name = inspectOK, res.Name
	if res.BytesKnown {
		size := res.Bytes
		it.Size = &size
	}
	it.InfoHash = res.InfoHash
	it.CategoryGuess = res.CategoryGuess
	it.Matches = []dupMatch{}
	for _, m := range res.Matches {
		it.Matches = append(it.Matches, dupMatch{By: m.By, Job: dupJobOf(m.Job)})
	}
	if res.Smart != nil {
		it.Smart = &dupSmart{Reason: job.DupBySmart, Detail: res.Smart.Detail, Job: dupJobOf(res.Smart.Job)}
	}
	for _, e := range res.Entries {
		ee := inspectEntryDTO{Name: e.Name, Size: e.Bytes, Matches: []dupMatch{}, Error: e.Err}
		for _, m := range e.Matches {
			ee.Matches = append(ee.Matches, dupMatch{By: m.By, Job: dupJobOf(m.Job)})
		}
		it.Entries = append(it.Entries, ee)
	}
	for _, f := range res.Files {
		it.Files = append(it.Files, previewFileDTO{Index: f.Index, Path: f.Path, Size: f.Size})
	}
	if res.Magnet != "" {
		it.Metadata = metadataNotRequested
		if run.fetchMeta {
			run.lookup(ctx, res.Magnet, it)
		}
	}
	run.markUnwanted(it)
	run.planRoutes(ctx, in, res, it)
	if res.Key != "" {
		run.mu.Lock()
		if run.keys == nil {
			run.keys = map[int]string{}
		}
		run.keys[it.Index] = res.Key
		run.mu.Unlock()
	}
}

// planRoutes plans the routes of an inspected item; what needs the cache is answered by fillRoutes.
// A magnet link whose metadata arrived is planned with its size, which a routing rule may match.
func (run *inspectRun) planRoutes(ctx context.Context, in inspectInput, res intake.Inspected, it *inspectItemDTO) {
	if it.Status != inspectOK && it.Status != inspectMetadataPending {
		return
	}
	q := intake.RouteQuery{Kind: res.Kind, Category: firstNonEmpty(run.category, res.CategoryGuess), Name: it.Name,
		InfoHash: res.InfoHash, Magnet: res.Magnet != "" || strings.HasPrefix(strings.ToLower(in.url), "magnet:"),
		Size: -1, Trackers: res.Trackers}
	if it.Size != nil {
		q.Size = *it.Size
	}
	if res.Kind == job.KindHTTP {
		q.Link = in.url
	}
	plan := run.a.intake.PlanRoutes(ctx, q)
	run.mu.Lock()
	if run.plans == nil {
		run.plans = map[int]*intake.RoutePlan{}
	}
	run.plans[it.Index] = plan
	run.mu.Unlock()
}

// fillRoutes asks the debrid services about the torrents of the call (one bounded request per
// account, so a slow service leaves its answers unknown and never holds the response) and writes the
// routes of every planned item.
func (run *inspectRun) fillRoutes(ctx context.Context, items []inspectItemDTO) {
	plans := make([]*intake.RoutePlan, 0, len(run.plans))
	for _, p := range run.plans {
		plans = append(plans, p)
	}
	run.a.intake.AskCaches(ctx, plans, run.a.inspectCacheTime())
	for i, p := range run.plans {
		for _, o := range p.Options() {
			items[i].Routes = append(items[i].Routes, inspectRouteDTO{Route: o.Route, Available: o.Available, Selected: o.Selected,
				Reason: inspectReasonDTO{Code: o.Reason.Code, Params: o.Reason.Params}, Cached: o.Cache})
		}
	}
}

func (a *API) inspectCacheTime() time.Duration {
	if a.inspectCache > 0 {
		return a.inspectCache
	}
	return inspectCacheWait
}

// markUnwanted flags the files the unwanted-extension rules would leave out, like /torrents/preview.
func (run *inspectRun) markUnwanted(it *inspectItemDTO) {
	if !run.rules.Active() || len(it.Files) == 0 {
		return
	}
	it.Rules = &previewRulesDTO{Mode: run.rules.Mode, Extensions: run.rules.Extensions}
	for i := range it.Files {
		it.Files[i].Unwanted = run.rules.UnwantedListed(it.Files[i].Path)
	}
}

// lookup asks the torrent client for the metadata of a magnet link, for at most inspectMetadataWait
// and with at most inspectLookups lookups at once. When it does not arrive the item is
// metadata_pending, with what is known without it.
func (run *inspectRun) lookup(ctx context.Context, magnet string, it *inspectItemDTO) {
	pending := func(code, detail string) {
		it.Status, it.Metadata = inspectMetadataPending, metadataPendingState
		it.Reason = &inspectReasonDTO{Code: code, Detail: detail}
	}
	lk, _ := run.a.torrent.(TorrentLookup)
	if lk == nil {
		it.Metadata = metadataUnavailable
		return
	}
	select {
	case run.lookups <- struct{}{}:
		defer func() { <-run.lookups }()
	case <-ctx.Done():
		pending("no_metadata", "")
		return
	}
	mctx, cancel := context.WithTimeout(ctx, run.a.inspectMetaWait())
	defer cancel()
	pv, err := lk.Metadata(mctx, magnet)
	var held *torrentdl.HeldError
	switch {
	case err == nil:
		it.Metadata = metadataFetched
		it.Name = firstNonEmpty(pv.Summary.Name, it.Name)
		size := pv.Summary.Total
		it.Size = &size
		it.Files = previewFiles(pv.Summary.Files)
	case mctx.Err() != nil || errors.Is(err, torrentdl.ErrNoMetadata):
		pending("no_metadata", "")
	case errors.As(err, &held):
		pending("torrent_network_down", held.Reason)
	case errors.Is(err, torrentdl.ErrBusy):
		pending("too_many_lookups", "")
	default:
		it.Status, it.Metadata = inspectRefused, ""
		it.Reason = &inspectReasonDTO{Code: "invalid", Detail: intake.RedactText(err.Error())}
	}
}

func (a *API) inspectMetaWait() time.Duration {
	if a.inspectMetadata > 0 {
		return a.inspectMetadata
	}
	return inspectMetadataWait
}

// inspectFailure turns the error of an inspection into a status and a reason. An InputError keeps
// its code and parameters, which are the ones POST /api/v1/jobs answers.
func (a *API) inspectFailure(err error) (string, *inspectReasonDTO) {
	var in *intake.InputError
	var ff *intake.FetchFailedError
	switch {
	case errors.As(err, &in):
		code := in.Code
		switch {
		case code != "":
		case in.Forbidden:
			code = "forbidden"
		default:
			code = "invalid"
		}
		return inspectRefused, &inspectReasonDTO{Code: code, Params: in.Params, Detail: intake.RedactText(in.Error())}
	case errors.As(err, &ff):
		return inspectError, &inspectReasonDTO{Code: intake.CodeFetchFailed, Detail: ff.Detail}
	case errors.Is(err, intake.ErrNothingToSubmit):
		return inspectRefused, &inspectReasonDTO{Code: "invalid", Detail: err.Error()}
	}
	a.log.Warn("api: inspect", "err", err)
	return inspectError, &inspectReasonDTO{Code: "inspect_failed"}
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
