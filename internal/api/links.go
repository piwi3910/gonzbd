package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzo/internal/intake"
)

// maxLinkList bounds the links of one list (GONZBD-254). Blank lines and
// comment lines do not count.
const maxLinkList = 100

// maxLinkBody bounds the request body of a link list: 100 links of up to 8 KiB
// each, with room for the options.
const maxLinkBody = 1 << 20

type linkListRequest struct {
	// Links is the list, one link per entry.
	Links []string `json:"links"`
	// Text is the list as text, one link per line; blank lines and lines that
	// start with "#" are skipped. It is added after Links.
	Text           string  `json:"text"`
	Category       string  `json:"category"`
	Priority       *int    `json:"priority"`
	PostProcess    *int    `json:"post_process"`
	Password       string  `json:"password"`
	StartPaused    *bool   `json:"start_paused"`
	AllowDuplicate bool    `json:"allow_duplicate"`
	OutputDir      *string `json:"output_dir"`
}

// linkItem is the outcome for one line of the list.
type linkItem struct {
	// Line is the 1-based number of the entry of links, or of the line of text
	// (links first, then text).
	Line int `json:"line"`
	// URL is the link with secrets in its query string redacted.
	URL string `json:"url"`
	// Status is added, duplicate, invalid or unsupported.
	Status string `json:"status"`
	// ID and Name are the job that was recorded; absent when none was.
	ID       string `json:"id,omitempty"`
	Name     string `json:"name,omitempty"`
	Category string `json:"category,omitempty"`
	// Reason says why a link is invalid or unsupported, or what a duplicate
	// copies.
	Reason string `json:"reason,omitempty"`
	// ReasonCode and Params say the refusal as a code and its facts for the client to word, when the
	// link is refused because its protocol is switched off (protocol_disabled, param protocol).
	ReasonCode string            `json:"reason_code,omitempty"`
	Params     map[string]string `json:"params,omitempty"`
	// ExistingID is the job a duplicate copies.
	ExistingID string `json:"existing_id,omitempty"`
	// ExistingName is the name of that job.
	ExistingName string `json:"existing_name,omitempty"`
	// DuplicateAction is the action that was taken for a duplicate: refuse (no
	// job was added), allow, pause, fail or backup (a job was added and held).
	DuplicateAction string `json:"duplicate_action,omitempty"`
}

type linkListResponse struct {
	Items       []linkItem `json:"items"`
	Added       int        `json:"added"`
	Duplicates  int        `json:"duplicates"`
	Invalid     int        `json:"invalid"`
	Unsupported int        `json:"unsupported"`
	// IDs lists every job that was recorded, in list order.
	IDs []string `json:"ids"`
	// Max is the most links one list takes.
	Max int `json:"max"`
}

// splitLinks lists the links of text: one per line, blank lines and lines
// starting with "#" left out. line is the line number in text.
func splitLinks(text string) (links []string, lines []int) {
	text = strings.TrimPrefix(text, "\ufeff") // a .txt saved with a byte order mark
	for i, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		links, lines = append(links, l), append(lines, i+1)
	}
	return links, lines
}

// addLinkList serves POST /api/v1/jobs/links: a list of links, one job each.
// Every link goes through the URL fetch of a submission (limits, address
// policy, proxy, NZB validation) and the duplicate action of its category;
// the answer says per line what happened. A bad line does not stop the others.
func (a *API) addLinkList(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxLinkBody)
	var req linkListRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeErr(w, http.StatusRequestEntityTooLarge, "list too large", "a link list is at most "+strconv.Itoa(maxLinkBody)+" bytes")
			return
		}
		writeErr(w, http.StatusBadRequest, "invalid request", err.Error())
		return
	}
	links, lines := make([]string, 0, len(req.Links)), make([]int, 0, len(req.Links))
	for i, l := range req.Links {
		if l = strings.TrimSpace(l); l != "" {
			links, lines = append(links, l), append(lines, i+1)
		}
	}
	tl, tn := splitLinks(req.Text)
	links, lines = append(links, tl...), append(lines, tn...)
	if len(links) == 0 {
		writeFieldErr(w, "no links", `send the links in "links" (an array) or "text" (one per line)`, "links")
		return
	}
	if len(links) > maxLinkList {
		writeFieldErr(w, "too many links", "a list takes at most "+strconv.Itoa(maxLinkList)+" links; send the rest in another request", "links")
		return
	}
	if req.Priority != nil && (*req.Priority < -1 || *req.Priority > 2) {
		writeFieldErr(w, "invalid priority", "priority must be an integer from -1 (low) to 2 (force)", "priority")
		return
	}
	if req.PostProcess != nil && (*req.PostProcess < 0 || *req.PostProcess > 3) {
		writeFieldErr(w, "invalid post_process", "post_process must be an integer from 0 to 3", "post_process")
		return
	}
	if c := strings.TrimSpace(req.Category); !validCategory(c) {
		writeFieldErr(w, "invalid category", "a category name is at most 100 characters and has no slashes or control characters", "category")
		return
	}
	startPaused := a.startPausedDefault(r.Context())
	if req.StartPaused != nil {
		startPaused = *req.StartPaused
	}
	base := intake.Submission{
		Category: req.Category, Password: req.Password, Priority: req.Priority, PostProcess: req.PostProcess,
		AllowDuplicate: req.AllowDuplicate, StartPaused: startPaused, ViaAPI: viaAPIKey(r),
	}
	if req.OutputDir != nil && *req.OutputDir != "" {
		dir, err := a.intake.CategoryDir(*req.OutputDir)
		if err != nil {
			fieldErr(w, "output_dir", "invalid output_dir", err.Error())
			return
		}
		base.OutputDir = &dir
	}
	if a.indexers != nil {
		// A link of a saved indexer or Prowlarr (GONZBD-245) is fetched like a search result: that host, and
		// only it, may be on a private address.
		base.TrustHosts = a.indexers.TrustedHosts(r.Context())
	}
	subs := make([]intake.Submission, len(links))
	for i, l := range links {
		subs[i] = base
		subs[i].URL = l
	}
	res, err := a.intake.SubmitLinks(r.Context(), subs)
	if err != nil {
		if errors.Is(err, intake.ErrShuttingDown) {
			w.Header().Set("Retry-After", "30")
			writeErr(w, http.StatusServiceUnavailable, "shutting down", "Gonzo is stopping and accepts no new jobs")
			return
		}
		a.fail(w, err)
		return
	}
	resp := linkListResponse{Items: make([]linkItem, len(res)), IDs: []string{}, Max: maxLinkList}
	for i, rr := range res {
		it := linkItem{
			Line: lines[i], URL: redactLink(links[i]), Status: rr.Status, Reason: rr.Reason, ReasonCode: rr.Code, Params: rr.Params,
			ExistingID: rr.ExistingID, ExistingName: rr.ExistingName, DuplicateAction: rr.DuplicateAction,
		}
		if rr.Job.ID != "" {
			it.ID, it.Name, it.Category = rr.Job.ID, rr.Job.Name, rr.Job.Category
			resp.IDs = append(resp.IDs, rr.Job.ID)
			if a.bus != nil {
				a.bus.Publish("jobs", rr.Job.ID, a.jobEvent(rr.Job))
			}
		}
		switch rr.Status {
		case intake.LinkAdded:
			resp.Added++
		case intake.LinkDuplicate:
			resp.Duplicates++
		case intake.LinkUnsupported:
			resp.Unsupported++
		default:
			resp.Invalid++
		}
		resp.Items[i] = it
	}
	writeJSON(w, http.StatusOK, resp)
}

// redactLink is the link as shown in an answer: secrets of the query string
// replaced, a link that is no URL cut to a bounded length.
func redactLink(raw string) string {
	s := intake.RedactURL(raw)
	if len(s) > 300 {
		s = strings.ToValidUTF8(s[:300], "") + "..."
	}
	return s
}
