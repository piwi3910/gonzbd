package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/jobview"
	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/retention"
	"github.com/piwi3910/gonzbd/internal/servers"
)

// TestPreSubmitHealth: GONZBD-158. POST /jobs/check-health samples the NZBs
// of an upload before any job exists: a few articles per file, answered per
// file with the share the servers have, the verdict and the PAR2 cover.
// Fails if a job or any stored state appears, a healthy NZB is not 100%, a
// damaged one is not judged by its PAR2 blocks, a server that cannot be asked
// counts as missing everything, a broken NZB fails the whole request, more
// than the small sample is asked, or no probing server answers anything but unknown.
func TestPreSubmitHealth(t *testing.T) {
	d := newDetailEnv(t)
	ctx := context.Background()
	setServers := func(ps ...dl.Fetcher) {
		d.srv.elig, d.srv.snaps = nil, nil
		for i, p := range ps {
			id := fmt.Sprintf("s%d", i)
			d.srv.elig = append(d.srv.elig, dl.Server{ID: id, Name: "Srv" + id, Fetcher: p})
			d.srv.snaps = append(d.srv.snaps, servers.Snapshot{ID: id, Name: "Srv" + id})
		}
	}
	counted := &countingProber{}
	counted.set(func(string) bool { return true })
	asked := func() int64 { return counted.asked.Load() }
	// 200 data articles with 100 recovery blocks; the sample takes every 17th.
	full := nzbOf(nzbSpec{"a.r00", 200}, nzbSpec{"a.vol0+100.par2", 5})
	noRecovery := nzbOf(nzbSpec{"b.r00", 200})
	check := func(want int, files ...[2]string) healthResponse {
		t.Helper()
		body, ct := form(t, nil, nil, files...)
		rec := d.do(http.MethodPost, "/api/v1/jobs/check-health", body, ct)
		if rec.Code != want {
			t.Fatalf("status %d: %s", rec.Code, rec.Body)
		}
		var resp healthResponse
		if want == http.StatusOK {
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatal(err)
			}
		}
		return resp
	}

	setServers(counted, &fakeProber{has: func(string) bool { return false }})
	resp := check(http.StatusOK, [2]string{"Good.nzb", full}, [2]string{"Other.nzb", noRecovery})
	if len(resp.Items) != 2 {
		t.Fatalf("%+v", resp)
	}
	g := resp.Items[0]
	if !g.Checked || g.Health == nil || *g.Health != 100 || g.Verdict != jobview.VerdictHealthy || g.Filename != "Good.nzb" ||
		g.Sampled != jobview.PreSubmitSample || g.Par2Blocks != 100 || len(g.Servers) != 2 {
		t.Fatalf("healthy item: %+v", g)
	}
	if asked() != 2*jobview.PreSubmitSample {
		t.Fatalf("one server asked about %d articles, want %d (a few per NZB)", asked(), 2*jobview.PreSubmitSample)
	}
	if js, _ := d.jobs.List(ctx, job.ListFilter{}); len(js) != 0 {
		t.Fatalf("the check stored %d jobs", len(js))
	}

	// The first articles (about a sixth of the sample) are gone everywhere: with recovery blocks it is repairable, without it is not.
	gone := func(id string) bool {
		var f, n int
		_, _ = fmt.Sscanf(id, "%d-%d@t", &f, &n)
		return n > 20
	}
	setServers(&fakeProber{has: gone}, &fakeProber{has: gone})
	resp = check(http.StatusOK, [2]string{"Good.nzb", full}, [2]string{"Other.nzb", noRecovery})
	a, b := resp.Items[0], resp.Items[1]
	if a.Verdict != jobview.VerdictRepairable || a.Health == nil || *a.Health >= 100 || *a.Health < 30 {
		t.Fatalf("repairable item: %+v", a)
	}
	if b.Verdict != jobview.VerdictLikelyFail || b.Par2Coverage >= 1 {
		t.Fatalf("likely to fail item: %+v", b)
	}

	// A server that cannot be asked is reported, not counted as empty; one that answers decides.
	setServers(&fakeProber{has: func(string) bool { return true }}, &fakeProber{err: nntp.ErrNoSpareConnection})
	it := check(http.StatusOK, [2]string{"Good.nzb", full}).Items[0]
	if it.Verdict != jobview.VerdictHealthy || it.Servers[0].Error == "" && it.Servers[1].Error == "" {
		t.Fatalf("%+v", it)
	}
	// Nobody answers: unknown, no number.
	setServers(&fakeProber{err: nntp.ErrNoSpareConnection})
	it = check(http.StatusOK, [2]string{"Good.nzb", full}).Items[0]
	if it.Verdict != jobview.VerdictUnknown || it.Health != nil || it.Checked {
		t.Fatalf("%+v", it)
	}

	// A file that is no NZB gets its own error; the others are still checked.
	setServers(&fakeProber{has: func(string) bool { return true }})
	resp = check(http.StatusOK, [2]string{"bad.nzb", "not xml at all"}, [2]string{"Good.nzb", full})
	if resp.Items[0].Error == "" || resp.Items[0].Checked || !resp.Items[1].Checked {
		t.Fatalf("%+v", resp.Items)
	}
	check(http.StatusBadRequest)
}

// TestSubmitOutputDir: GONZBD-158. POST /jobs takes output_dir, request-wide
// or per file, with the validation PATCH /jobs/{id} applies.
// Fails if the folder is not stored on the job, a per-file value does not
// beat the request-wide one, a path that leaves the complete folder is
// accepted, or one bad value lets the others in.
func TestSubmitOutputDir(t *testing.T) {
	e := addEnv(t)
	ctx := context.Background()
	body, ct := form(t, map[string]string{
		"category":   "movies",
		"output_dir": "custom/everyone",
		"items":      `[{"output_dir":"custom/first"},{}]`,
	}, nil, [2]string{"One.nzb", nzbWith("o1")}, [2]string{"Two.nzb", nzbWith("o2")})
	rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	if rec.Code != http.StatusCreated {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var resp addResp
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || len(resp.Items) != 2 {
		t.Fatalf("%v %s", err, rec.Body)
	}
	for i, want := range []string{"custom/first", "custom/everyone"} {
		j, err := e.jobs.Get(ctx, resp.Items[i].ID)
		if err != nil {
			t.Fatal(err)
		}
		if j.OutputDir != filepath.FromSlash(want) || j.Category != "movies" {
			t.Fatalf("job %d: output_dir %q category %q, want %q under movies", i, j.OutputDir, j.Category, want)
		}
	}

	// The same refusals as PATCH: outside the complete folder, request-wide or per file; nothing is stored.
	before, _ := e.jobs.Count(ctx, job.ListFilter{})
	for name, tc := range map[string]struct {
		fields map[string]string
	}{
		"dotdot":   {map[string]string{"output_dir": "../escape"}},
		"absolute": {map[string]string{"output_dir": "/etc"}},
		"per file": {map[string]string{"items": `[{"output_dir":"a/../../b"}]`}},
	} {
		body, ct = form(t, tc.fields, nil, [2]string{"Three.nzb", nzbWith("o3")})
		rec = e.do(http.MethodPost, "/api/v1/jobs", body, ct)
		var eb struct{ Field string }
		_ = json.Unmarshal(rec.Body.Bytes(), &eb)
		if rec.Code != http.StatusBadRequest || eb.Field != "output_dir" {
			t.Fatalf("%s: %d %s", name, rec.Code, rec.Body)
		}
		// PATCH answers the same for the same value.
		if v := tc.fields["output_dir"]; v != "" {
			j, _ := e.jobs.Get(ctx, resp.Items[0].ID)
			e.json(t, "PATCH", "/api/v1/jobs/"+j.ID, fmt.Sprintf(`{"output_dir":%q}`, v), 400, nil)
		}
	}
	if after, _ := e.jobs.Count(ctx, job.ListFilter{}); after != before {
		t.Fatalf("a refused request stored %d jobs", after-before)
	}
	// An empty value is "not given": the category's folder applies.
	body, ct = form(t, map[string]string{"category": "tv", "output_dir": ""}, nil, [2]string{"Four.nzb", nzbWith("o4")})
	rec = e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || rec.Code != http.StatusCreated {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if j, _ := e.jobs.Get(ctx, resp.Items[0].ID); j.OutputDir != "tv" {
		t.Fatalf("category folder: %q", j.OutputDir)
	}
}

// TestPerJobDirectUnpackAPI: GONZBD-158. A job's direct unpack and notify
// flags are set with PATCH /jobs/{id} and shown in its detail: true or false
// override, null follows the category and the default again, and the notify
// flag stays editable after the job finished.
// Fails if an override is not stored, null does not clear it, the detail's
// effective value ignores the override, direct_unpack is accepted for a
// finished job, a non-boolean is accepted, or notify cannot change on a
// completed job or changes the job's finish time.
func TestPerJobDirectUnpackAPI(t *testing.T) {
	d := newDetailEnv(t)
	ctx := context.Background()
	j := d.create(t, "Flags", nzbOf(nzbSpec{"a.r00", 3}))
	detail := func() jobDetailDTO {
		t.Helper()
		var out struct{ Detail jobDetailDTO }
		d.json(t, "GET", "/api/v1/jobs/"+j.ID, "", 200, &out)
		return out.Detail
	}
	got := detail()
	if got.DirectUnpackOverride != nil || !got.NotifyOnCompletion || got.DirectUnpack != d.api.directUnpackDefault {
		t.Fatalf("defaults: %+v", got)
	}
	d.json(t, "PATCH", "/api/v1/jobs/"+j.ID, `{"direct_unpack":false}`, 200, nil)
	if got = detail(); got.DirectUnpackOverride == nil || *got.DirectUnpackOverride || got.DirectUnpack {
		t.Fatalf("off: %+v", got)
	}
	if cur, _ := d.jobs.Get(ctx, j.ID); cur.DirectUnpack == nil || *cur.DirectUnpack {
		t.Fatalf("stored: %+v", cur.DirectUnpack)
	}
	d.json(t, "PATCH", "/api/v1/jobs/"+j.ID, `{"direct_unpack":true}`, 200, nil)
	if got = detail(); got.DirectUnpackOverride == nil || !*got.DirectUnpackOverride || !got.DirectUnpack {
		t.Fatalf("on: %+v", got)
	}
	d.json(t, "PATCH", "/api/v1/jobs/"+j.ID, `{"direct_unpack":null}`, 200, nil)
	if got = detail(); got.DirectUnpackOverride != nil {
		t.Fatalf("cleared: %+v", got)
	}
	d.json(t, "PATCH", "/api/v1/jobs/"+j.ID, `{"direct_unpack":"yes"}`, 400, nil)

	d.to(t, j.ID, job.Downloading, job.Verifying, job.Extracting, job.Finalizing, job.Completed)
	done, _ := d.jobs.Get(ctx, j.ID)
	d.json(t, "PATCH", "/api/v1/jobs/"+j.ID, `{"direct_unpack":true}`, 409, nil)
	d.json(t, "PATCH", "/api/v1/jobs/"+j.ID, `{"notify_on_completion":false}`, 200, nil)
	if got = detail(); got.NotifyOnCompletion {
		t.Fatalf("notify off: %+v", got)
	}
	after, _ := d.jobs.Get(ctx, j.ID)
	if !after.UpdatedAt.Equal(done.UpdatedAt) {
		t.Fatalf("the finish time moved from %s to %s", done.UpdatedAt, after.UpdatedAt)
	}
	d.json(t, "PATCH", "/api/v1/jobs/"+j.ID, `{"notify_on_completion":true}`, 200, nil)
	if got = detail(); !got.NotifyOnCompletion {
		t.Fatalf("notify on: %+v", got)
	}
	d.json(t, "PATCH", "/api/v1/jobs/"+j.ID, `{"name":"renamed"}`, 409, nil)
}

// TestKeepFailedUntilHandled: GONZBD-158. With "keep failed jobs until
// handled" on, retention never prunes a failed job, whatever its age or the
// row cap, while other jobs go as before; retrying (leaving the failed state)
// or removing ends the protection. Failed rows carry the downloaded bytes and
// the files kept in the incomplete folder.
// Fails if a failed job is pruned with the setting on, other jobs are kept
// too, the setting does not round-trip or an absent value on PUT switches it
// off, a retried job stays protected, the downloaded share is not from the
// recorded segments, or the kept files are not listed.
func TestKeepFailedUntilHandled(t *testing.T) {
	d := newDetailEnv(t)
	ctx := context.Background()
	inc := t.TempDir()
	d.api.storageDirs = []StorageDir{{Role: "incomplete", Path: inc}}
	mk := func(name string, end job.State) job.Job {
		t.Helper()
		j := d.create(t, name, nzbOf(nzbSpec{"a.r00", 10}))
		d.to(t, j.ID, job.Downloading)
		switch end {
		case job.Failed:
			d.to(t, j.ID, job.Failed)
		case job.Completed:
			d.to(t, j.ID, job.Verifying, job.Finalizing, job.Completed)
		}
		return j
	}
	failed := mk("failed", job.Failed)
	done := mk("done", job.Completed)
	// Everything is older than the cutoff (a year), and the cap is one row.
	d.exec(t, `UPDATE jobs SET updated_at = '2020-01-01T00:00:00Z'`)
	d.json(t, "PUT", "/api/v1/history/retention", `{"history_retention_days":30,"history_retention_count":1}`, 200, nil)
	var r retentionDTO
	d.json(t, "GET", "/api/v1/history/retention", "", 200, &r)
	if r.KeepFailed == nil || *r.KeepFailed {
		t.Fatalf("default: %+v", r)
	}
	d.json(t, "PUT", "/api/v1/history/retention", `{"history_retention_days":30,"history_retention_count":1,"history_keep_failed":true}`, 200, nil)
	// A PUT without the switch leaves it on.
	d.json(t, "PUT", "/api/v1/history/retention", `{"history_retention_days":30,"history_retention_count":1}`, 200, &r)
	if r.KeepFailed == nil || !*r.KeepFailed {
		t.Fatalf("absent value changed the switch: %+v", r)
	}
	p := &retention.Pruner{Jobs: d.jobs, Settings: d.set}
	n, err := p.PruneOnce(ctx)
	if err != nil || n != 1 {
		t.Fatalf("pruned %d, %v; want only the completed job", n, err)
	}
	if _, err := d.jobs.Get(ctx, done.ID); err == nil {
		t.Fatal("the completed job survived")
	}
	if _, err := d.jobs.Get(ctx, failed.ID); err != nil {
		t.Fatalf("the failed job was pruned: %v", err)
	}

	// Downloaded of total and the kept files.
	d.checkpoint(t, failed.ID, 0, "a.r00", 10, rangeInts(0, 7)...) // 7 of 10 segments of a 10000 byte file
	if err := os.MkdirAll(filepath.Join(inc, failed.ID), 0o750); err != nil {
		t.Fatal(err)
	}
	for name, size := range map[string]int{"a.r00": 700, "b.r01": 300} {
		if err := os.WriteFile(filepath.Join(inc, failed.ID, name), make([]byte, size), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	d.exec(t, `UPDATE jobs SET bytes = 10000 WHERE id = '`+failed.ID+`'`)
	var page historyListResponse
	d.json(t, "GET", "/api/v1/history?outcome=failed", "", 200, &page)
	if len(page.Jobs) != 1 {
		t.Fatalf("%+v", page)
	}
	row := page.Jobs[0]
	if row.DownloadedBytes != 7000 || row.Bytes != 10000 {
		t.Fatalf("downloaded %d of %d, want 7000 of 10000", row.DownloadedBytes, row.Bytes)
	}
	if row.Kept == nil || row.Kept.Files != 2 || row.Kept.Bytes != 1000 || row.Kept.Dir != filepath.Join(inc, failed.ID) {
		t.Fatalf("kept: %+v", row.Kept)
	}

	// Retried: it is no longer failed, so the limits apply again once it fails again... and a
	// job that is not failed is not protected.
	d.to(t, failed.ID, job.Queued, job.Downloading, job.Verifying, job.Finalizing, job.Completed)
	d.exec(t, `UPDATE jobs SET updated_at = '2020-01-01T00:00:00Z'`)
	if n, err = p.PruneOnce(ctx); err != nil || n != 1 {
		t.Fatalf("a handled job is still protected: pruned %d, %v", n, err)
	}

	// Off: failed jobs go like the rest.
	again := mk("failed again", job.Failed)
	d.exec(t, `UPDATE jobs SET updated_at = '2020-01-01T00:00:00Z'`)
	d.json(t, "PUT", "/api/v1/history/retention", `{"history_retention_days":30,"history_retention_count":0,"history_keep_failed":false}`, 200, nil)
	if n, err = p.PruneOnce(ctx); err != nil || n != 1 {
		t.Fatalf("pruned %d, %v", n, err)
	}
	if _, err := d.jobs.Get(ctx, again.ID); err == nil {
		t.Fatal("a failed job survived with the switch off")
	}
}

// TestHistoryDownloadedBytes: GONZBD-163. Every history row carries how much
// of the job arrived: a completed job what its servers delivered (never more
// than its size), a job with no recorded delivery 0.
// Fails if a completed row reports 0 despite recorded deliveries, the sum over
// servers is not used, the figure exceeds the job's size, or a job without
// deliveries gets a made-up figure.
func TestHistoryDownloadedBytes(t *testing.T) {
	d := newDetailEnv(t)
	mk := func(name string) job.Job {
		t.Helper()
		j := d.create(t, name, nzbOf(nzbSpec{"a.r00", 10}))
		d.to(t, j.ID, job.Downloading, job.Verifying, job.Finalizing, job.Completed)
		return j
	}
	two, over, none := mk("two"), mk("over"), mk("none")
	d.exec(t, `UPDATE jobs SET bytes = 10000 WHERE id IN ('`+two.ID+`','`+over.ID+`','`+none.ID+`')`)
	ins := func(id, srv string, n int) {
		d.exec(t, fmt.Sprintf(`INSERT INTO job_servers(job_id, server_id, bytes, updated_at) VALUES ('%s','%s',%d,'2026-01-01T00:00:00Z')`, id, srv, n))
	}
	ins(two.ID, "s1", 6000)
	ins(two.ID, "s2", 3000)
	ins(over.ID, "s1", 10400) // wire bytes carry the yEnc overhead
	var page historyListResponse
	d.json(t, "GET", "/api/v1/history", "", 200, &page)
	got := map[string]int64{}
	for _, j := range page.Jobs {
		got[j.Name] = j.DownloadedBytes
		if j.Bytes != 10000 {
			t.Fatalf("%s: bytes %d", j.Name, j.Bytes)
		}
	}
	if got["two"] != 9000 || got["over"] != 10000 || got["none"] != 0 {
		t.Fatalf("downloaded bytes %v, want two 9000, over 10000, none 0", got)
	}
}
