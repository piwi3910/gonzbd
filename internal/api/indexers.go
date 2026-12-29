package api

import (
	"context"
	"errors"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/indexers"
	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/jobview"
	"github.com/piwi3910/gonzo/internal/owner"
)

// indexerRoutes registers the Newznab indexers and the search over them
// (GONZBD-201, GONZBD-202). /api/v1/search is the command palette's, so the
// release search lives under /api/v1/indexers/search. An indexer's API key is
// a secret: every answer shows it masked and no route returns it.
func (a *API) indexerRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/indexers", a.indexersList)
	h("POST /api/v1/indexers", a.indexersCreate)
	h("POST /api/v1/indexers/test", a.indexersTestAdHoc)
	h("POST /api/v1/indexers/prowlarr/list", a.indexersProwlarrList)
	h("POST /api/v1/indexers/prowlarr/import", a.indexersProwlarrImport)
	h("GET /api/v1/indexers/search", a.indexersSearch)
	h("GET /api/v1/indexers/results/cached", a.indexersResultsCached)
	h("POST /api/v1/indexers/results/{id}/health", a.indexersResultHealth)
	h("POST /api/v1/indexers/results/{id}/add", a.indexersResultAdd)
	h("GET /api/v1/indexers/{id}", a.indexersGet)
	h("PUT /api/v1/indexers/{id}", a.indexersUpdate)
	h("DELETE /api/v1/indexers/{id}", a.indexersDelete)
	h("POST /api/v1/indexers/{id}/test", a.indexersTest)
}

type indexerDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Type is "newznab" (usenet) or "torznab" (torrents).
	Type          string         `json:"type"`
	URL           string         `json:"url"`
	APIKey        string         `json:"api_key"` // masked, or empty when there is none
	Categories    []int          `json:"categories"`
	LimitHour     int            `json:"limit_hour"`
	LimitDay      int            `json:"limit_day"`
	Enabled       bool           `json:"enabled"`
	Source        string         `json:"source"`
	Caps          *indexers.Caps `json:"caps"`
	LastStatus    string         `json:"last_status"` // ok, error or "" before the first request
	LastError     string         `json:"last_error,omitempty"`
	LastRequestAt time.Time      `json:"last_request_at,omitzero"`
	UsedHour      int            `json:"used_hour"`
	UsedDay       int            `json:"used_day"`
	// Managed says a Prowlarr integration's sync owns the indexer's name, address and key (GONZBD-245);
	// ManagedBy is that integration's id. DisabledReason says why the sync switched it off.
	Managed        bool   `json:"managed"`
	ManagedBy      string `json:"managed_by,omitempty"`
	DisabledReason string `json:"disabled_reason,omitempty"`
}

func (a *API) indexerDTO(ctx context.Context, ix indexers.Indexer) indexerDTO {
	d := indexerDTO{ID: ix.ID, Name: ix.Name, Type: typeOrNewznab(ix.Type), URL: intake.RedactURL(ix.URL), Categories: ix.Categories, LimitHour: ix.LimitHour,
		LimitDay: ix.LimitDay, Enabled: ix.Enabled, Source: ix.Source, Caps: ix.Caps, LastStatus: ix.LastStatus,
		LastError: intake.RedactText(ix.LastError), LastRequestAt: ix.LastRequestAt,
		Managed: ix.ManagedBy != "", ManagedBy: ix.ManagedBy, DisabledReason: ix.DisabledReason}
	if d.Categories == nil {
		d.Categories = []int{}
	}
	if ix.APIKey != "" {
		d.APIKey = indexers.MaskedKey
	}
	if h, day, _, _, err := a.indexers.Repo().Hits(ctx, ix.ID, time.Now()); err == nil {
		d.UsedHour, d.UsedDay = h, day
	}
	return d
}

func typeOrNewznab(t string) string {
	if t == "" {
		return indexers.TypeNewznab
	}
	return t
}

type indexerIn struct {
	Name       string  `json:"name"`
	Type       string  `json:"type"` // absent keeps the stored type; a new indexer is a newznab one
	URL        string  `json:"url"`
	APIKey     *string `json:"api_key"` // absent or masked keeps the stored key
	Categories []int   `json:"categories"`
	LimitHour  int     `json:"limit_hour"`
	LimitDay   int     `json:"limit_day"`
	Enabled    *bool   `json:"enabled"`
}

func (in indexerIn) apply(base indexers.Indexer) indexers.Indexer {
	base.Name, base.Categories, base.LimitHour, base.LimitDay = strings.TrimSpace(in.Name), in.Categories, in.LimitHour, in.LimitDay
	if u := strings.TrimSpace(in.URL); u != "" {
		base.URL = u
	}
	if t := strings.TrimSpace(in.Type); t != "" {
		base.Type = t
	}
	if in.APIKey != nil && *in.APIKey != indexers.MaskedKey {
		base.APIKey = strings.TrimSpace(*in.APIKey)
	}
	if in.Enabled != nil {
		base.Enabled = *in.Enabled
	}
	return base
}

func (a *API) indexersUnavailable(w http.ResponseWriter) bool {
	if a.indexers == nil {
		writeErr(w, http.StatusNotImplemented, "indexers are not available", "")
		return true
	}
	return false
}

func (a *API) indexersFail(w http.ResponseWriter, err error) {
	var fe *indexers.FieldError
	switch {
	case errors.As(err, &fe):
		writeFieldErr(w, "invalid indexer setting", fe.Detail, fe.Field)
	case errors.Is(err, indexers.ErrNotFound):
		writeErr(w, http.StatusNotFound, "not found", "")
	case errors.Is(err, indexers.ErrTooMany):
		writeErr(w, http.StatusConflict, "too many indexers", "A list holds at most 100 indexers.")
	default:
		a.fail(w, err)
	}
}

func (a *API) indexersList(w http.ResponseWriter, r *http.Request) {
	if a.indexersUnavailable(w) {
		return
	}
	list, err := a.indexers.Repo().List(r.Context())
	if err != nil {
		a.indexersFail(w, err)
		return
	}
	out := make([]indexerDTO, len(list))
	for i, ix := range list {
		out[i] = a.indexerDTO(r.Context(), ix)
	}
	mode, name := a.indexers.SearchSource(r.Context())
	writeJSON(w, http.StatusOK, struct {
		Indexers []indexerDTO `json:"indexers"`
		// Search says where the Search page asks: Gonzo's own indexers, or Prowlarr (GONZBD-245).
		Search searchSourceDTO `json:"search"`
	}{out, searchSourceDTO{Mode: mode, Name: name}})
}

type searchSourceDTO struct {
	Mode string `json:"mode"` // "own" or "prowlarr"
	Name string `json:"name,omitempty"`
}

func (a *API) indexersGet(w http.ResponseWriter, r *http.Request) {
	if a.indexersUnavailable(w) {
		return
	}
	ix, err := a.indexers.Repo().Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.indexersFail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a.indexerDTO(r.Context(), ix))
}

func (a *API) indexersCreate(w http.ResponseWriter, r *http.Request) {
	if a.indexersUnavailable(w) {
		return
	}
	var in indexerIn
	if !decodeBody(w, r, &in) {
		return
	}
	if in.APIKey != nil && *in.APIKey == indexers.MaskedKey {
		writeFieldErr(w, "invalid API key", "Enter the real API key.", "api_key")
		return
	}
	ix := in.apply(indexers.Indexer{Enabled: true})
	if ve := ix.Validate(); ve != nil {
		writeFieldErr(w, "invalid indexer", ve.Detail, ve.Field)
		return
	}
	ix, err := a.indexers.Repo().Create(r.Context(), ix, time.Now())
	if err != nil {
		a.indexersFail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, a.indexerDTO(r.Context(), ix))
}

func (a *API) indexersUpdate(w http.ResponseWriter, r *http.Request) {
	if a.indexersUnavailable(w) {
		return
	}
	stored, err := a.indexers.Repo().Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.indexersFail(w, err)
		return
	}
	var in indexerIn
	if !decodeBody(w, r, &in) {
		return
	}
	ix := in.apply(stored)
	if stored.ManagedBy != "" {
		if ve := managedLock(stored, ix); ve != nil {
			writeFieldErr(w, "managed by Prowlarr", ve.Detail, ve.Field)
			return
		}
	}
	if ve := ix.Validate(); ve != nil {
		writeFieldErr(w, "invalid indexer", ve.Detail, ve.Field)
		return
	}
	if err := a.indexers.Repo().Update(r.Context(), ix); err != nil {
		a.indexersFail(w, err)
		return
	}
	got, err := a.indexers.Repo().Get(r.Context(), ix.ID)
	if err != nil {
		a.indexersFail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a.indexerDTO(r.Context(), got))
}

func (a *API) indexersDelete(w http.ResponseWriter, r *http.Request) {
	if a.indexersUnavailable(w) {
		return
	}
	if stored, err := a.indexers.Repo().Get(r.Context(), r.PathValue("id")); err == nil && stored.ManagedBy != "" {
		writeErr(w, http.StatusConflict, "managed by Prowlarr", "This indexer follows Prowlarr and would come back at the next sync. Switch it off here, remove it in Prowlarr, or delete the Prowlarr integration to make it your own.")
		return
	}
	if err := a.indexers.Repo().Delete(r.Context(), r.PathValue("id")); err != nil {
		a.indexersFail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// indexerTestOut is the answer of a test: the caps, or why they could not be read.
type indexerTestOut struct {
	OK    bool           `json:"ok"`
	Error string         `json:"error,omitempty"`
	Caps  *indexers.Caps `json:"caps,omitempty"`
	// Indexer is the saved indexer after the test, absent for a test of unsaved settings.
	Indexer *indexerDTO `json:"indexer,omitempty"`
}

func (a *API) runIndexerTest(w http.ResponseWriter, r *http.Request, ix indexers.Indexer) {
	caps, err := a.indexers.Test(r.Context(), ix)
	out := indexerTestOut{OK: err == nil}
	if err != nil {
		out.Error = intake.RedactText(err.Error())
	} else {
		out.Caps = &caps
	}
	if ix.ID != "" {
		if got, gerr := a.indexers.Repo().Get(r.Context(), ix.ID); gerr == nil {
			d := a.indexerDTO(r.Context(), got)
			out.Indexer = &d
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// indexersTest reads t=caps of a saved indexer and keeps the answer.
func (a *API) indexersTest(w http.ResponseWriter, r *http.Request) {
	if a.indexersUnavailable(w) {
		return
	}
	ix, err := a.indexers.Repo().Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.indexersFail(w, err)
		return
	}
	a.runIndexerTest(w, r, ix)
}

// indexersTestAdHoc reads t=caps with the settings of a form that is not saved
// yet; with an id, an empty address or a masked key stands for the stored one.
func (a *API) indexersTestAdHoc(w http.ResponseWriter, r *http.Request) {
	if a.indexersUnavailable(w) {
		return
	}
	var in struct {
		indexerIn
		ID string `json:"id"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	var base indexers.Indexer
	if in.ID != "" {
		stored, err := a.indexers.Repo().Get(r.Context(), in.ID)
		if err != nil {
			a.indexersFail(w, err)
			return
		}
		base = stored
	}
	ix := in.apply(base)
	ix.ID = "" // an unsaved test counts against no limit and stores nothing
	if err := indexers.CheckURL(ix.URL); err != nil {
		writeFieldErr(w, "invalid indexer", err.Error(), "url")
		return
	}
	a.runIndexerTest(w, r, ix)
}

// ---- Prowlarr ----

type prowlarrIn struct {
	URL    string `json:"url"`
	APIKey string `json:"api_key"`
	IDs    []int  `json:"ids"`
}

func (a *API) indexersProwlarrList(w http.ResponseWriter, r *http.Request) {
	if a.indexersUnavailable(w) {
		return
	}
	var in prowlarrIn
	if !decodeBody(w, r, &in) {
		return
	}
	list, err := a.indexers.ListProwlarr(r.Context(), in.URL, in.APIKey)
	if err != nil {
		a.prowlarrFail(w, err, in.APIKey)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Indexers []indexers.ProwlarrIndexer `json:"indexers"`
	}{list})
}

func (a *API) prowlarrFail(w http.ResponseWriter, err error, key string) {
	var fe *indexers.FieldError
	if errors.As(err, &fe) {
		writeFieldErr(w, "invalid Prowlarr setting", fe.Detail, fe.Field)
		return
	}
	msg := intake.RedactText(err.Error())
	if key != "" {
		msg = strings.ReplaceAll(msg, key, intake.Redacted)
	}
	writeErr(w, http.StatusBadGateway, "Prowlarr could not be read", msg)
}

func (a *API) indexersProwlarrImport(w http.ResponseWriter, r *http.Request) {
	if a.indexersUnavailable(w) {
		return
	}
	var in prowlarrIn
	if !decodeBody(w, r, &in) {
		return
	}
	res, err := a.indexers.ImportProwlarr(r.Context(), in.URL, in.APIKey, in.IDs)
	if err != nil && len(res.Imported) == 0 {
		var fe *indexers.FieldError
		if errors.As(err, &fe) || errors.Is(err, indexers.ErrTooMany) {
			a.indexersFail(w, err)
			return
		}
		a.prowlarrFail(w, err, in.APIKey)
		return
	}
	out := make([]indexerDTO, len(res.Imported))
	for i, ix := range res.Imported {
		out[i] = a.indexerDTO(r.Context(), ix)
	}
	body := struct {
		Imported []indexerDTO `json:"imported"`
		Skipped  int          `json:"skipped"`
		Error    string       `json:"error,omitempty"`
	}{out, res.Skipped, ""}
	if err != nil {
		body.Error = "Not every indexer was imported: " + err.Error()
	}
	writeJSON(w, http.StatusOK, body)
}

// ---- search ----

func queryInt64(r *http.Request, name string) (int64, error) {
	v := strings.TrimSpace(r.URL.Query().Get(name))
	if v == "" {
		return 0, nil
	}
	return strconv.ParseInt(v, 10, 64)
}

func splitList(v string) []string {
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// indexersSearch serves GET /api/v1/indexers/search. Query parameters: q,
// type (search, tv or movie), season, episode, imdbid, tvdbid, cat (indexer
// category ids, comma separated), indexer (ids), max_age (days), min_size and
// max_size (bytes), sort (age, size, popularity, grabs, seeders, title), order (asc or desc) and limit.
func (a *API) indexersSearch(w http.ResponseWriter, r *http.Request) {
	if a.indexersUnavailable(w) {
		return
	}
	qv := r.URL.Query()
	q := indexers.Query{Type: qv.Get("type"), Q: qv.Get("q"), IMDB: qv.Get("imdbid"), TVDB: qv.Get("tvdbid"),
		Sort: qv.Get("sort"), Ascending: qv.Get("order") == "asc", IndexerIDs: splitList(qv.Get("indexer")),
		Account: strings.TrimSpace(qv.Get("account")), Category: strings.TrimSpace(qv.Get("category"))}
	if q.Account != "" && a.accountScoped(r) {
		writeErr(w, http.StatusForbidden, "debrid account not allowed", "An admin decides which debrid account fetches downloads: torrents follow the category's setting.")
		return
	}
	for _, f := range []struct {
		name string
		dst  *int64
	}{{"max_age", &q.MaxAge}, {"min_size", &q.MinSize}, {"max_size", &q.MaxSize}} {
		n, err := queryInt64(r, f.name)
		if err != nil {
			writeFieldErr(w, "invalid "+f.name, f.name+" is a whole number", f.name)
			return
		}
		*f.dst = n
	}
	for _, f := range []struct {
		name string
		dst  *int
	}{{"season", &q.Season}, {"episode", &q.Episode}, {"limit", &q.Limit}, {"offset", &q.Offset}} {
		n, err := queryInt64(r, f.name)
		if err != nil || n < 0 || n > 1<<20 {
			writeFieldErr(w, "invalid "+f.name, f.name+" is a whole number", f.name)
			return
		}
		*f.dst = int(n)
	}
	for _, c := range splitList(qv.Get("cat")) {
		n, err := strconv.Atoi(c)
		if err != nil || n <= 0 {
			writeFieldErr(w, "invalid cat", "cat is a comma separated list of category numbers", "cat")
			return
		}
		q.Categories = append(q.Categories, n)
	}
	if ve := q.Validate(); ve != nil {
		writeFieldErr(w, "invalid search", ve.Detail, ve.Field)
		return
	}
	out, err := a.indexers.Search(r.Context(), q)
	if err != nil {
		a.indexersFail(w, err)
		return
	}
	for i := range out.Indexers {
		out.Indexers[i].Error = intake.RedactText(out.Indexers[i].Error)
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

// accountScoped says the caller is a user with a scope of its own, who may not choose a debrid account.
func (a *API) accountScoped(r *http.Request) bool {
	_, scoped := owner.Scope(r.Context())
	return scoped
}

// indexersResultsCached serves GET /api/v1/indexers/results/cached (GONZBD-317): which of the torrents
// behind the result ids (comma separated, at most 500) the debrid account's service has cached. The
// search never waits for this; the list calls it for the ids it shows and fills in the answers.
func (a *API) indexersResultsCached(w http.ResponseWriter, r *http.Request) {
	if a.indexersUnavailable(w) {
		return
	}
	qv := r.URL.Query()
	account := strings.TrimSpace(qv.Get("account"))
	if account != "" && a.accountScoped(r) {
		writeErr(w, http.StatusForbidden, "debrid account not allowed", "An admin decides which debrid account fetches downloads: torrents follow the category's setting.")
		return
	}
	ids := splitList(qv.Get("ids"))
	if len(ids) == 0 {
		writeFieldErr(w, "invalid ids", "ids is a comma separated list of result ids", "ids")
		return
	}
	out, err := a.indexers.CheckCached(r.Context(), account, strings.TrimSpace(qv.Get("category")), ids)
	if err != nil {
		a.indexersFail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

// resultRef finds the release a result id stands for.
func (a *API) resultRef(w http.ResponseWriter, r *http.Request) (indexers.Ref, bool) {
	if a.indexersUnavailable(w) {
		return indexers.Ref{}, false
	}
	ref, ok := a.indexers.Ref(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusGone, errorBody{Error: "result expired", Detail: "Search again: results are kept for 45 minutes.", Reason: "expired"})
		return indexers.Ref{}, false
	}
	return ref, true
}

// indexersResultHealth serves POST /api/v1/indexers/results/{id}/health: the
// release's NZB is fetched and sampled like POST /jobs/check-health does, before
// anything is added.
func (a *API) indexersResultHealth(w http.ResponseWriter, r *http.Request) {
	ref, ok := a.resultRef(w, r)
	if !ok {
		return
	}
	if ref.Protocol == indexers.ProtocolTorrent {
		writeErr(w, http.StatusBadRequest, "not a usenet result", "A health check samples the articles of an NZB; a torrent has none.")
		return
	}
	if a.detail == nil {
		writeErr(w, http.StatusNotImplemented, "health checks are not available", "")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), preCheckTotal)
	defer cancel()
	select {
	case a.preSlots <- struct{}{}:
		defer func() { <-a.preSlots }()
	case <-ctx.Done():
		writeErr(w, http.StatusServiceUnavailable, "health checks are busy", "try again in a moment")
		return
	}
	it := healthItem{Index: 0, Filename: ref.Title}
	raw, name, ferr := a.intake.FetchNZB(intake.WithTrustedHosts(ctx, ref.TrustHosts...), ref.Link)
	if ferr != nil {
		msg := "Could not fetch the NZB: " + intake.RedactText(strings.ReplaceAll(ferr.Error(), ref.Link, intake.RedactURL(ref.Link)))
		it.Healthcheck = jobview.Healthcheck{Servers: []jobview.ServerProbe{}, Verdict: jobview.VerdictUnknown, Detail: msg}
		it.Error = msg
		writeJSON(w, http.StatusOK, it)
		return
	}
	if b := path.Base(name); b != "." && b != "/" && it.Filename == "" {
		it.Filename = b
	}
	hc, err := a.detail.HealthcheckNZB(ctx, name, raw)
	it.Healthcheck = hc
	switch {
	case errors.Is(err, jobview.ErrNoProbe):
		writeErr(w, http.StatusNotImplemented, "health checks are not available", "")
		return
	case err != nil:
		it.Servers, it.Verdict, it.Error = []jobview.ServerProbe{}, jobview.VerdictUnknown, err.Error()
	default:
		it.Checked = hc.Verdict != jobview.VerdictUnknown
		if hc.PredictedCompleteness != nil {
			p := *hc.PredictedCompleteness * 100
			it.Health = &p
		}
		// Searches show what was found, without ever waiting for a check of their own.
		a.indexers.NoteHealth(ref, hc.Verdict, it.Health)
	}
	writeJSON(w, http.StatusOK, it)
}

type resultAddIn struct {
	Category       string `json:"category"`
	Priority       *int   `json:"priority"`
	Paused         *bool  `json:"paused"` // absent: the instance default (GONZBD-313)
	AllowDuplicate bool   `json:"allow_duplicate"`
	Name           string `json:"name"`
}

type resultAddOut struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Paused   bool   `json:"paused"`
}

// indexersResultAdd serves POST /api/v1/indexers/results/{id}/add: the release
// is added through the same URL submission as POST /jobs, so the category
// aliases, the duplicate action of the category and every limit of a URL fetch
// apply. Without a category, the indexer's own categories and the release name
// choose one like they do for any NZB.
func (a *API) indexersResultAdd(w http.ResponseWriter, r *http.Request) {
	ref, ok := a.resultRef(w, r)
	if !ok {
		return
	}
	var in resultAddIn
	if !decodeBody(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = ref.Title
	}
	cat := strings.TrimSpace(in.Category)
	switch {
	case !validName(name):
		writeFieldErr(w, "invalid name", "a name is at most "+strconv.Itoa(maxNameLen)+" characters and has no control characters", "name")
		return
	case !validCategory(cat):
		writeFieldErr(w, "invalid category", "a category name is at most 100 characters and has no slashes or control characters", "category")
		return
	case in.Priority != nil && (*in.Priority < -1 || *in.Priority > 2):
		writeFieldErr(w, "invalid priority", "priority must be an integer from -1 (low) to 2 (force)", "priority")
		return
	}
	if cat == "" {
		cat = a.intake.GuessFor(r.Context(), name, ref.Categories)
	}
	paused := a.startPausedDefault(r.Context())
	if in.Paused != nil {
		paused = *in.Paused
	}
	sub := intake.Submission{URL: ref.Link, Name: name, Category: cat, Priority: in.Priority, StartPaused: paused,
		AllowDuplicate: in.AllowDuplicate, ViaAPI: viaAPIKey(r), TrustHosts: ref.TrustHosts, Indexer: ref.Indexer, Size: ref.Size}
	if ref.Protocol == indexers.ProtocolTorrent {
		// The user picked this release on the Search page, which is asking for it: a torrent goes through the
		// same intake as a magnet link pasted into the web interface, so a debrid category, the file checks, the
		// duplicate check and the kill switch of the torrent downloader all apply. The magnet link is used when
		// the indexer gave one; otherwise the .torrent address is fetched (it may redirect to a magnet link).
		target := ref.Magnet
		if target == "" {
			target = ref.Link
		}
		tl, rerr := a.intake.ResolveTorrentLink(r.Context(), target, ref.TrustHosts)
		if rerr != nil {
			var ie *intake.InputError
			if errors.As(rerr, &ie) {
				writeErr(w, http.StatusBadGateway, ie.Title, intake.RedactText(ie.Detail))
				return
			}
			a.fail(w, rerr)
			return
		}
		sub = intake.TorrentSubmission(sub, tl)
	}
	jobs, err := a.intake.SubmitBatch(r.Context(), []intake.Submission{sub})
	if err != nil {
		var dup *intake.ErrDuplicate
		var ie *intake.InputError
		switch {
		case errors.Is(err, intake.ErrShuttingDown):
			w.Header().Set("Retry-After", "30")
			writeErr(w, http.StatusServiceUnavailable, "shutting down", "Gonzo is stopping and accepts no new jobs")
		case errors.As(err, &dup):
			writeJSON(w, http.StatusConflict, errorBody{Error: dup.Title(), Detail: dup.Error(), ExistingID: dup.ExistingID, By: dup.By, Reason: "duplicate"})
		case errors.As(err, &ie):
			writeErr(w, http.StatusBadRequest, ie.Title, intake.RedactText(ie.Detail))
		default:
			a.fail(w, err)
		}
		return
	}
	if len(jobs) == 0 {
		a.fail(w, errors.New("nothing was added"))
		return
	}
	j := jobs[0]
	if a.bus != nil {
		a.bus.Publish("jobs", j.ID, a.jobEvent(j))
	}
	writeJSON(w, http.StatusCreated, resultAddOut{ID: j.ID, Name: j.Name, Category: j.Category, Paused: paused})
}
