package sabapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/piwi3910/gonzo/internal/job"
)

// Submission is one NZB handed over by addfile, addurl or addid.
type Submission struct {
	NZB      []byte // the uploaded NZB (addfile); empty for a URL
	Filename string // upload file name (addfile)
	URL      string // NZB location (addurl)

	Name     string // display name override (nzbname); "" derives it
	Category string // as sent; "" and "*" mean the default category
	Password string // archive password; "" lets "Name{{pw}}" apply

	// Priority is the job priority, nil when the client sent none or -100
	// (use the category's default).
	Priority *int
	// PostProcess is SABnzbd's pp level (0..3), nil for the category default.
	PostProcess *int

	AllowDuplicate bool

	// Client names the tool that sent the request (from its User-Agent, ""
	// when unknown), so the history can show who is waiting for the result.
	// The submitter records it with the job.
	Client string
}

// Submitter durably records new jobs and returns their job ids. It returns
// only after the jobs are stored: the API acknowledges nothing earlier.
type Submitter interface {
	Submit(ctx context.Context, s Submission) (ids []string, err error)
}

// maxNZBUpload bounds the NZB bytes of one addfile upload.
const maxNZBUpload = 64 << 20

// add serves addfile, addlocalfile, addurl and addid.
func (a *API) add(w http.ResponseWriter, r *http.Request, mode string) {
	s := Submission{
		Client:   ClientName(r.UserAgent()),
		Name:     r.FormValue("nzbname"),
		Category: r.FormValue("cat"),
		Password: r.FormValue("password"),
		// Gonzo refuses duplicates on every submission path (GONZBD-74.2);
		// failed jobs are not duplicates, so a client re-grabbing after a
		// failure is unaffected. allow_duplicate=1 is a Gonzo extension.
		AllowDuplicate: r.FormValue("allow_duplicate") == "1" || r.FormValue("allow_duplicate") == "true",
	}
	if s.Category == "" {
		s.Category = r.FormValue("category")
	}
	pause := false
	if v := r.FormValue("priority"); v != "" {
		p := atoi(v, prioDefault)
		switch p {
		case prioDefault:
		case prioPaused:
			// "Paused" adds the job paused, at low priority.
			pause = true
			low := -1
			s.Priority = &low
		default:
			s.Priority = &p
		}
	}
	if v := r.FormValue("pp"); v != "" {
		if n := atoi(v, -1); n >= 0 && n <= 3 {
			s.PostProcess = &n
		}
	}

	switch mode {
	case "addfile":
		var err error
		if s.NZB, s.Filename, err = uploaded(r); err != nil {
			writeErr(w, err.Error())
			return
		}
	case "addlocalfile":
		var err error
		if s.NZB, s.Filename, err = a.readLocalNZB(r.Context(), r.FormValue("name")); err != nil {
			writeErr(w, err.Error())
			return
		}
	default: // addurl, addid: "name" carries the URL
		s.URL = strings.TrimSpace(r.FormValue("name"))
		if s.URL == "" {
			writeErr(w, "no URL given")
			return
		}
	}

	ids, err := a.o.Submitter.Submit(r.Context(), s)
	if err != nil {
		var re *RejectedError
		if errors.As(err, &re) {
			writeErr(w, re.Error())
			return
		}
		var off *job.ProtocolDisabledError
		if errors.As(err, &off) { // GONZBD-308: the usual failure, with the reason in the log
			a.log.Info("sabapi: add refused", "reason", string(job.ReasonProtocolDisabled), "protocol", string(off.Protocol))
			writeErr(w, "could not add NZB: "+err.Error())
			return
		}
		a.log.Error("sabapi: submit", "err", err)
		writeErr(w, "could not add NZB: "+err.Error())
		return
	}
	if keyID := principalOf(r.Context()).KeyID; keyID != "" {
		if err := a.o.Keys.RecordJobs(r.Context(), keyID, ids); err != nil {
			a.log.Warn("sabapi: recording the key of added jobs", "err", err)
		}
	}
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = nzoID(id)
		if pause {
			if err := a.o.Jobs.Pause(r.Context(), id); err != nil && !errors.Is(err, job.ErrInvalidTransition) {
				a.log.Warn("sabapi: pause after add", "job", id, "err", err)
			}
		}
	}
	writeJSON(w, reply{"status": true, "nzo_ids": out})
}

// uploaded returns the NZB of an addfile request: the multipart file in the
// field "name" (what Sonarr and Radarr send) or "nzbfile".
func uploaded(r *http.Request) ([]byte, string, error) {
	if r.MultipartForm == nil {
		return nil, "", errors.New("no file uploaded")
	}
	for _, field := range []string{"name", "nzbfile", "file"} {
		fhs := r.MultipartForm.File[field]
		if len(fhs) == 0 {
			continue
		}
		f, err := fhs[0].Open()
		if err != nil {
			return nil, "", errors.New("cannot read upload")
		}
		b, err := io.ReadAll(io.LimitReader(f, maxNZBUpload+1))
		_ = f.Close()
		if err != nil {
			return nil, "", errors.New("cannot read upload")
		}
		if len(b) > maxNZBUpload {
			return nil, "", errors.New("NZB too large")
		}
		return b, fhs[0].Filename, nil
	}
	return nil, "", errors.New("no file uploaded")
}

// RejectedError is a submission the Submitter refused for a reason the
// client should see verbatim (unsupported NZB, duplicate, bad URL).
type RejectedError struct{ Msg string }

func (e *RejectedError) Error() string { return e.Msg }

// ClientName names the client behind a User-Agent: the product token
// ("Sonarr/4.0.9.2244" is "Sonarr"), or "" when there is none worth showing.
func ClientName(ua string) string {
	tok, _, _ := strings.Cut(strings.TrimSpace(ua), " ")
	tok, _, _ = strings.Cut(tok, "/")
	tok = tok[:min(len(tok), 40)]
	for _, c := range tok {
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && c != '.' && c != '_' && c != '-' {
			return ""
		}
	}
	return tok
}

// ClientInfo names the client behind a User-Agent and its version:
// "Sonarr/4.0.9.2244 (ubuntu 22.04)" is ("Sonarr", "4.0.9.2244"). Both are
// "" when the User-Agent holds nothing worth showing; the version is cut at
// 40 characters and limited to the characters of a version number.
func ClientInfo(ua string) (name, version string) {
	name = ClientName(ua)
	if name == "" {
		return "", ""
	}
	tok, _, _ := strings.Cut(strings.TrimSpace(ua), " ")
	_, v, found := strings.Cut(tok, "/")
	if !found {
		return name, ""
	}
	v = v[:min(len(v), 40)]
	for _, c := range v {
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && c != '.' && c != '_' && c != '-' && c != '+' {
			return name, ""
		}
	}
	return name, v
}
