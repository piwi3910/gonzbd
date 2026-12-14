package sabapi

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nzb"
)

// BasicSubmitter is a minimal Submitter: it validates the NZB, resolves the
// category and its default priority and stores the job queued in one
// transaction. It does no duplicate detection and no post-processing level
// handling; the intake component replaces it for those.
type BasicSubmitter struct {
	// Jobs stores the job. *job.Repo implements it.
	Jobs interface {
		SubmitBatch(ctx context.Context, jobs []job.NewJob) ([]job.Job, error)
	}
	// Categories resolves category names and defaults. *categories.Repo implements it.
	Categories interface {
		Get(ctx context.Context, name string) (categories.Category, error)
		List(ctx context.Context) ([]categories.Category, error)
	}
	// Fetch downloads an addurl NZB. Nil uses a plain HTTP(S) GET with a
	// timeout and a size cap.
	Fetch func(ctx context.Context, rawURL string) (data []byte, filename string, err error)
}

// Submit implements Submitter.
func (b *BasicSubmitter) Submit(ctx context.Context, s Submission) ([]string, error) {
	data, filename := s.NZB, s.Filename
	if len(data) == 0 {
		if s.URL == "" {
			return nil, &RejectedError{"no NZB given"}
		}
		fetch := b.Fetch
		if fetch == nil {
			fetch = fetchHTTP
		}
		var err error
		if data, filename, err = fetch(ctx, s.URL); err != nil {
			return nil, &RejectedError{"cannot fetch NZB: " + err.Error()}
		}
	}
	docs, err := nzb.Open(filename, bytes.NewReader(data))
	if err != nil {
		return nil, &RejectedError{"unsupported NZB: " + err.Error()}
	}
	if len(docs) != 1 {
		return nil, &RejectedError{fmt.Sprintf("archive holds %d NZB files; upload them individually", len(docs))}
	}

	name := s.Name
	if name == "" {
		name = baseName(filename)
	}
	name, namePW := job.SplitNamePassword(name)
	pw := s.Password
	if pw == "" {
		pw = namePW
	}

	// Unknown categories fall back to the default, as SABnzbd does.
	catName := s.Category
	if list, lerr := b.Categories.List(ctx); lerr == nil {
		// Names and aliases (GONZBD-187), also the NZB's category meta.
		if c, ok := categories.Resolve(list, append([]string{s.Category}, docs[0].Meta["category"]...)...); ok {
			catName = c.Name
		}
	}
	cat, err := b.Categories.Get(ctx, catName)
	switch {
	case errors.Is(err, categories.ErrNotFound):
		if cat, err = b.Categories.Get(ctx, categories.Default); err != nil {
			return nil, err
		}
	case err != nil:
		return nil, err
	}
	jobCat := cat.Name
	if jobCat == categories.Default {
		jobCat = ""
	}
	prio := cat.Priority
	if s.Priority != nil {
		prio = *s.Priority
	}

	jobs, err := b.Jobs.SubmitBatch(ctx, []job.NewJob{{
		Name: name, Category: jobCat, Password: pw, Priority: prio,
		Bytes: docs[0].TotalBytes(), NZB: data,
	}})
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(jobs))
	for i, j := range jobs {
		ids[i] = j.ID
	}
	return ids, nil
}

// baseName derives a job name from an NZB file name.
func baseName(filename string) string {
	n := filepath.Base(filename)
	for {
		switch strings.ToLower(filepath.Ext(n)) {
		case ".gz", ".bz2", ".zip", ".nzb":
			n = strings.TrimSuffix(n, filepath.Ext(n))
			continue
		}
		break
	}
	if n == "" || n == "." || n == string(filepath.Separator) {
		return "untitled"
	}
	return n
}

// fetchHTTP is the default addurl download.
func fetchHTTP(ctx context.Context, rawURL string) ([]byte, string, error) {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, "", errors.New("only http and https URLs are supported")
	}
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, "", errors.New("invalid URL")
	}
	resp, err := (&http.Client{}).Do(req) //nolint:gosec // the URL is the main-key holder's request, as in SABnzbd
	if err != nil {
		return nil, "", errors.New("request failed")
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("server answered %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxNZBUpload+1))
	if err != nil {
		return nil, "", errors.New("download failed")
	}
	if len(b) > maxNZBUpload {
		return nil, "", errors.New("NZB too large")
	}
	name := path.Base(u.Path)
	if _, p, ok := strings.Cut(resp.Header.Get("Content-Disposition"), "filename="); ok {
		name = strings.Trim(strings.TrimSpace(p), `"`)
	}
	return b, name, nil
}

// rssNow serves mode=rss_now: it starts a fetch of every RSS feed and answers
// at once, as SABnzbd does. Like every mode this API classes as a change, it is
// for the main and full keys.
func (a *API) rssNow(w http.ResponseWriter) {
	if a.o.RSSNow == nil {
		writeErr(w, "not implemented")
		return
	}
	a.o.RSSNow()
	ok(w)
}
