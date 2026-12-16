package sabapi

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/job"
)

// intakeSubmitter is the adapter the binary uses between the SABnzbd API and
// intake (cmd/gonzbd sabSubmitter): refusals the client should read are
// passed on as RejectedError.
type intakeSubmitter struct{ s *intake.Service }

func (x intakeSubmitter) Submit(ctx context.Context, sub Submission) ([]string, error) {
	ids, err := x.s.Submit(ctx, intake.Submission{
		NZB: sub.NZB, Filename: sub.Filename, URL: sub.URL, Name: sub.Name, Category: sub.Category,
		Password: sub.Password, Priority: sub.Priority, PostProcess: sub.PostProcess, AllowDuplicate: sub.AllowDuplicate, Client: sub.Client,
	})
	var dup *intake.ErrDuplicate
	if errors.As(err, &dup) || errors.Is(err, intake.ErrInvalid) || errors.Is(err, intake.ErrShuttingDown) {
		return nil, &RejectedError{Msg: err.Error()}
	}
	return ids, err
}

// TestSabAddURLHonoursDuplicateAction: GONZBD-181 criterion 2 on the SABnzbd
// path. The addurl a client sends goes through intake, so the duplicate action
// of the category applies to the fetched NZB, and the default (refuse) and
// allow_duplicate behave as before.
// Fails if: addurl ignores the category's backup action (the copy is queued
// or refused), a refused copy is added silently, allow_duplicate=1 does not
// add it, or the error a client sees does not say duplicate.
func TestSabAddURLHonoursDuplicateAction(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// /tv serves another NZB, so it is not a copy of the one under /get.
		if r.URL.Path == "/tv" {
			_, _ = w.Write([]byte(strings.ReplaceAll(testNZB, "part1@news.example", "part1-tv@news.example")))
			return
		}
		_, _ = w.Write([]byte(testNZB))
	}))
	defer srv.Close()
	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())
	svc := intake.New(intake.Options{
		Jobs: h.jobs, Categories: h.cats, CompleteDir: h.complete,
		TLSConfig:    &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12},
		AllowPrivate: func(context.Context) bool { return true },
	})
	if err := h.cats.Put(ctx, categories.Category{Name: "backupcat", Dir: "backupcat", PostProcess: 3, DuplicateAction: "backup"}); err != nil {
		t.Fatal(err)
	}
	keys := apikeys.NewRepo(h.st)
	api := New(Options{
		Keys: keys, Categories: h.cats, Jobs: h.jobs, Control: h.ctl, Settings: h.set,
		History: StoreHistory{St: h.st}, Progress: h.prog, Submitter: intakeSubmitter{svc},
		CompleteDir: h.complete, IncompleteDir: h.incomplete,
	})
	mux := http.NewServeMux()
	api.Routes(muxAdapter{mux})
	front := httptest.NewServer(mux)
	defer front.Close()

	add := func(path string, q url.Values) addResp {
		t.Helper()
		q.Set("apikey", h.main)
		q.Set("mode", "addurl")
		q.Set("output", "json")
		q.Set("name", srv.URL+path+"?apikey=SECRETSECRET")
		resp, err := http.Get(front.URL + "/api?" + q.Encode())
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		var out addResp
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	waitJob := func(id string, want job.State) job.Job {
		t.Helper()
		for end := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
			j, err := h.jobs.Get(ctx, jobID(id))
			if err == nil && j.State == want {
				return j
			}
			if time.Now().After(end) {
				t.Fatalf("job %s: %v %v, want %s", id, j.State, err, want)
			}
		}
	}

	// The original, then a copy under the backup action: added, but paused as a backup.
	first := add("/get", vals("nzbname", "Web.Show.S05E05.720p-A", "cat", "backupcat"))
	if !first.Status || len(first.IDs) != 1 {
		t.Fatalf("original: %+v", first)
	}
	copyResp := add("/get", vals("nzbname", "Web.Show.S05E05.1080p-B", "cat", "backupcat"))
	if !copyResp.Status || len(copyResp.IDs) != 1 {
		t.Fatalf("a copy under the backup action must be accepted: %+v", copyResp)
	}
	j := waitJob(copyResp.IDs[0], job.Paused)
	if hold, _ := h.jobs.HoldOf(ctx, j.ID); hold != job.HoldBackup {
		t.Fatalf("hold = %q, want backup", hold)
	}
	if d, ok, _ := h.jobs.DuplicateOf(ctx, j.ID); !ok || d.Action != "backup" || !d.Backup {
		t.Fatalf("duplicate record = %+v %v", d, ok)
	}
	if strings.Contains(j.Explanation, "SECRETSECRET") {
		t.Fatalf("the explanation leaks a secret: %q", j.Explanation)
	}

	// The default action refuses a copy: the fetch is asynchronous, so the job
	// is accepted and then fails with the reason, as it does for the fetch of
	// any unusable NZB.
	plain := add("/tv", vals("nzbname", "Web.Show.S06E06.720p-A", "cat", "tv"))
	if !plain.Status {
		t.Fatalf("first copy in tv: %+v", plain)
	}
	waitJob(plain.IDs[0], job.Queued)
	refused := add("/tv", vals("nzbname", "Web.Show.S06E06.720p-A", "cat", "tv"))
	if !refused.Status || len(refused.IDs) != 1 {
		t.Fatalf("a copy under refuse = %+v, want the job accepted", refused)
	}
	if rj := waitJob(refused.IDs[0], job.Failed); !strings.Contains(strings.ToLower(rj.Explanation), "duplicate") {
		t.Fatalf("refused copy explanation = %q, want it to name the duplicate", rj.Explanation)
	}
	// allow_duplicate=1 adds it.
	if ok := add("/tv", vals("nzbname", "Web.Show.S06E06.720p-A", "cat", "tv", "allow_duplicate", "1")); !ok.Status || len(ok.IDs) != 1 {
		t.Fatalf("allow_duplicate: %+v", ok)
	}
}
