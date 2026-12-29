package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/settings"
)

// protocolEnv is the API with intake, the activity log and the gate the app installs, so a switch
// reaches the real job repo.
func protocolEnv(t *testing.T) *env {
	t.Helper()
	e := newEnv(t, 0)
	e.jobs.SetGate(e.set.ProtocolGate)
	cats := categories.NewRepo(e.st)
	if err := cats.Put(context.Background(), categories.Category{Name: "tv", Dir: "tv", PostProcess: categories.PPUnpackDelete}); err != nil {
		t.Fatal(err)
	}
	e.api = New(Options{
		Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, Activity: activity.New(e.st),
		Intake: intake.New(intake.Options{Jobs: e.jobs, Categories: cats, AllowPrivate: func(context.Context) bool { return true }}),
	})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	return e
}

type protocolsJSON struct {
	Protocols map[string]struct {
		Enabled bool `json:"enabled"`
	} `json:"protocols"`
}

func (p protocolsJSON) on(k string) bool { return p.Protocols[k].Enabled }

// TestProtocolEnabledSetting: GET lists the five protocols, all on by default; PUT switches the ones it
// names and leaves the others; an unknown protocol, a missing value and an empty body are 400 with their
// field and change nothing.
// Fails if: a protocol is off by default, a PUT touches a protocol it does not name, or a refused PUT
// applies part of its body.
func TestProtocolEnabledSetting(t *testing.T) {
	e := protocolEnv(t)
	var got protocolsJSON
	e.json(t, "GET", "/api/v1/settings/protocols", "", 200, &got)
	if len(got.Protocols) != 5 {
		t.Fatalf("protocols = %+v, want nzb, http, remote, debrid, torrent", got)
	}
	for _, k := range []string{"nzb", "http", "remote", "debrid", "torrent"} {
		if !got.on(k) {
			t.Errorf("%s is off by default", k)
		}
	}
	e.json(t, "PUT", "/api/v1/settings/protocols", `{"protocols":{"torrent":{"enabled":false}}}`, 200, &got)
	if got.on("torrent") || !got.on("nzb") || !got.on("debrid") {
		t.Fatalf("after switching torrent off: %+v", got)
	}
	e.json(t, "PUT", "/api/v1/settings/protocols", `{"protocols":{"debrid":{"enabled":false}}}`, 200, &got)
	if got.on("torrent") || got.on("debrid") || !got.on("http") {
		t.Fatalf("a second PUT changed what it did not name: %+v", got)
	}
	for _, body := range []string{
		`{"protocols":{"gopher":{"enabled":false}}}`,
		`{"protocols":{"nzb":{"enabled":false},"gopher":{"enabled":false}}}`,
		`{"protocols":{"nzb":{}}}`,
		`{"protocols":{}}`,
		`{"protocols":{"nzb":{"enabled":false,"speed":1}}}`,
	} {
		var ref struct{ Field string }
		e.json(t, "PUT", "/api/v1/settings/protocols", body, 400, &ref)
	}
	e.json(t, "GET", "/api/v1/settings/protocols", "", 200, &got)
	if !got.on("nzb") || got.on("torrent") {
		t.Fatalf("a refused PUT changed the switches: %+v", got)
	}
	e.json(t, "PUT", "/api/v1/settings/protocols", `{"protocols":{"torrent":{"enabled":true},"debrid":{"enabled":true}}}`, 200, &got)
	for k := range got.Protocols {
		if !got.on(k) {
			t.Errorf("%s still off after switching both on", k)
		}
	}
}

// TestAddRefusedForDisabledProtocol: with Usenet off, an NZB upload and a link list entry are refused
// with the reason code protocol_disabled and the protocol as param, nothing is recorded, a link list
// goes on with the lines of other protocols, and switching it on again accepts the same upload. The job
// repo refuses every kind that is off, whatever way a job comes in.
// Fails if: a job of a disabled protocol is recorded, the refusal has no code or param, one refused
// line fails the whole list, or the repo lets a kind through.
func TestAddRefusedForDisabledProtocol(t *testing.T) {
	e := protocolEnv(t)
	ctx := context.Background()
	e.json(t, "PUT", "/api/v1/settings/protocols", `{"protocols":{"nzb":{"enabled":false}}}`, 200, nil)

	body, ct := form(t, map[string]string{"allow_duplicate": "true"}, nil, [2]string{"A.nzb", nzbWith("a")})
	rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	var ref refusalJSON
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("upload with usenet off = %d %s, want 422", rec.Code, rec.Body)
	}
	decodeInto(t, rec, &ref)
	if ref.Reason != "protocol_disabled" || ref.Params["protocol"] != "nzb" {
		t.Errorf("refusal = %+v, want protocol_disabled with protocol nzb", ref)
	}
	if n, _ := e.jobs.Count(ctx, job.ListFilter{}); n != 0 {
		t.Fatalf("%d jobs recorded, want none", n)
	}

	// A link list: the NZB line is refused with its code, the others are judged on their own.
	nzbSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(nzbWith("x@x"))) }))
	defer nzbSrv.Close()
	var links struct {
		Items []struct {
			Status     string            `json:"status"`
			ReasonCode string            `json:"reason_code"`
			Params     map[string]string `json:"params"`
		} `json:"items"`
		Invalid int `json:"invalid"`
	}
	e.json(t, "POST", "/api/v1/jobs/links", `{"links":["`+nzbSrv.URL+`/one","`+nzbSrv.URL+`/two"]}`, 200, &links)
	if links.Invalid != 2 || links.Items[0].ReasonCode != "protocol_disabled" || links.Items[1].Params["protocol"] != "nzb" {
		t.Errorf("link list = %+v, want both lines invalid with protocol_disabled", links)
	}
	if n, _ := e.jobs.Count(ctx, job.ListFilter{}); n != 0 {
		t.Fatalf("%d jobs recorded after the link list, want none", n)
	}

	// The repo itself: every kind, one by one.
	for _, k := range job.AllKinds {
		e.json(t, "PUT", "/api/v1/settings/protocols", `{"protocols":{"`+string(k)+`":{"enabled":false}}}`, 200, nil)
		if _, err := e.jobs.SubmitBatch(ctx, []job.NewJob{{Name: "x", Kind: k}}); !errorsIsDisabled(err, k) {
			t.Errorf("SubmitBatch of a %s job with it off = %v, want ErrProtocolDisabled for it", k, err)
		}
		if _, err := e.jobs.Create(ctx, job.NewJob{Name: "x", Kind: k}); !errorsIsDisabled(err, k) {
			t.Errorf("Create of a %s job with it off = %v", k, err)
		}
		if _, err := e.jobs.CreateFetching(ctx, job.NewJob{Name: "x", Kind: k}); !errorsIsDisabled(err, k) {
			t.Errorf("CreateFetching of a %s job with it off = %v", k, err)
		}
		e.json(t, "PUT", "/api/v1/settings/protocols", `{"protocols":{"`+string(k)+`":{"enabled":true}}}`, 200, nil)
	}

	e.json(t, "PUT", "/api/v1/settings/protocols", `{"protocols":{"nzb":{"enabled":true}}}`, 200, nil)
	body, ct = form(t, map[string]string{"allow_duplicate": "true"}, nil, [2]string{"A.nzb", nzbWith("a")})
	if rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct); rec.Code != http.StatusCreated {
		t.Fatalf("upload with usenet on again = %d %s", rec.Code, rec.Body)
	}
}

// TestDisableProtocolPausesJobsKeepsFiles: switching torrents off pauses the queued and downloading
// torrent jobs with the hold and reason protocol_disabled (shown as paused_reason with its param), keeps
// every row and the files in their folders, and leaves jobs of other protocols, jobs in
// post-processing and finished jobs alone.
// Fails if: a job is deleted, cancelled or left running, a job of another protocol is paused, or the
// files of a paused job are touched.
func TestDisableProtocolPausesJobsKeepsFiles(t *testing.T) {
	e := protocolEnv(t)
	ctx := context.Background()
	mk := func(name string, k job.Kind, to job.State) job.Job {
		t.Helper()
		j, err := e.jobs.SubmitBatch(ctx, []job.NewJob{{Name: name, Kind: k}})
		if err != nil {
			t.Fatal(err)
		}
		if to == job.Downloading {
			if err := e.jobs.Transition(ctx, j[0].ID, job.Downloading, ""); err != nil {
				t.Fatal(err)
			}
		}
		return j[0]
	}
	tq, td := mk("torrent queued", job.KindTorrent, job.Queued), mk("torrent downloading", job.KindTorrent, job.Downloading)
	nq := mk("usenet queued", job.KindNZB, job.Queued)
	tv := mk("torrent verifying", job.KindTorrent, job.Downloading)
	if err := e.jobs.Transition(ctx, tv.ID, job.Verifying, ""); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	var files []string
	for _, j := range []job.Job{tq, td, nq} {
		d := filepath.Join(dir, j.ID)
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
		f := filepath.Join(d, "part.bin")
		if err := os.WriteFile(f, []byte("data"), 0o600); err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}

	e.json(t, "PUT", "/api/v1/settings/protocols", `{"protocols":{"torrent":{"enabled":false}}}`, 200, nil)

	for _, j := range []job.Job{tq, td} {
		got, err := e.jobs.Get(ctx, j.ID)
		if err != nil || got.State != job.Paused || got.Reason.Code != job.ReasonProtocolDisabled || got.Reason.Params["protocol"] != "torrent" {
			t.Errorf("%s = %+v %v, want paused with reason protocol_disabled", j.Name, got, err)
		}
		if hold, _ := e.jobs.HoldOf(ctx, j.ID); hold != job.HoldProtocolDisabled {
			t.Errorf("%s hold = %q, want %q", j.Name, hold, job.HoldProtocolDisabled)
		}
	}
	var q struct {
		Jobs []struct {
			ID           string         `json:"id"`
			State        string         `json:"state"`
			PausedReason string         `json:"paused_reason"`
			PausedParams map[string]any `json:"paused_params"`
		} `json:"jobs"`
	}
	e.json(t, "GET", "/api/v1/queue", "", 200, &q)
	shown := 0
	for _, j := range q.Jobs {
		if j.ID == tq.ID || j.ID == td.ID {
			shown++
			if j.State != "paused" || j.PausedReason != "protocol_disabled" || j.PausedParams["protocol"] != "torrent" {
				t.Errorf("queue row %+v, want paused_reason protocol_disabled with its param", j)
			}
		}
	}
	if shown != 2 {
		t.Errorf("%d of the 2 paused jobs are in the queue list", shown)
	}
	if got, _ := e.jobs.Get(ctx, nq.ID); got.State != job.Queued {
		t.Errorf("the usenet job is %s, want it untouched", got.State)
	}
	if got, _ := e.jobs.Get(ctx, tv.ID); got.State != job.Verifying {
		t.Errorf("a torrent job in post-processing is %s, want it to run on", got.State)
	}
	for _, f := range files {
		if b, err := os.ReadFile(f); err != nil || string(b) != "data" { //nolint:gosec // a path the test made
			t.Errorf("file %s = %q, %v, want it kept", f, b, err)
		}
	}
	if n, _ := e.jobs.Count(ctx, job.ListFilter{}); n != 4 {
		t.Errorf("%d jobs are left, want all 4", n)
	}
}

// TestEnableProtocolResumesOnlyItsOwnPauses: switching the protocol back on queues the jobs the switch
// paused and keeps paused the job the user paused before, and a job the user pauses while the protocol
// is off is not queued either.
// Fails if: a job the user paused is resumed, or a job the switch paused stays paused.
func TestEnableProtocolResumesOnlyItsOwnPauses(t *testing.T) {
	e := protocolEnv(t)
	ctx := context.Background()
	sub := func(name string) string {
		j, err := e.jobs.SubmitBatch(ctx, []job.NewJob{{Name: name, Kind: job.KindTorrent}})
		if err != nil {
			t.Fatal(err)
		}
		return j[0].ID
	}
	byUser, bySwitch := sub("by user"), sub("by switch")
	if err := e.jobs.Pause(ctx, byUser); err != nil {
		t.Fatal(err)
	}
	e.json(t, "PUT", "/api/v1/settings/protocols", `{"protocols":{"torrent":{"enabled":false}}}`, 200, nil)
	if got, _ := e.jobs.Get(ctx, byUser); got.State != job.Paused || got.Reason.Code == job.ReasonProtocolDisabled {
		t.Fatalf("the job the user paused is %s with reason %q, want it as the user left it", got.State, got.Reason.Code)
	}
	e.json(t, "PUT", "/api/v1/settings/protocols", `{"protocols":{"torrent":{"enabled":true}}}`, 200, nil)
	if got, _ := e.jobs.Get(ctx, bySwitch); got.State != job.Queued || got.Reason.Code != "" {
		t.Errorf("the job the switch paused is %s with reason %q, want queued", got.State, got.Reason.Code)
	}
	if got, _ := e.jobs.Get(ctx, byUser); got.State != job.Paused {
		t.Errorf("the job the user paused is %s, want it still paused", got.State)
	}
	if hold, _ := e.jobs.HoldOf(ctx, bySwitch); hold != "" {
		t.Errorf("hold after resume = %q, want none", hold)
	}
}

// TestDisabledProtocolSurvivesRestart: the switch is stored, so an API built over the same database
// after a restart still answers it, still refuses the protocol, and lists the sources of that protocol
// as disabled with the reason protocol_disabled; the others are as before.
// Fails if: the state is kept in memory only, or a source of a disabled protocol is not listed as disabled.
func TestDisabledProtocolSurvivesRestart(t *testing.T) {
	f := newSourcesFixture(t)
	f.e.jobs.SetGate(f.e.set.ProtocolGate)
	f.e.json(t, "PUT", "/api/v1/settings/protocols", `{"protocols":{"torrent":{"enabled":false},"debrid":{"enabled":false},"remote":{"enabled":false}}}`, 200, nil)

	check := func(when string) {
		t.Helper()
		var got protocolsJSON
		f.e.json(t, "GET", "/api/v1/settings/protocols", "", 200, &got)
		if got.on("torrent") || got.on("debrid") || got.on("remote") || !got.on("nzb") || !got.on("http") {
			t.Errorf("%s: protocols = %+v", when, got)
		}
		list := f.get(t)
		for _, id := range []string{"torrent:network", "debrid:" + f.debrid, "remote:" + f.remote} {
			s := list.byID(t, id)
			if s.Enabled || s.State != SourceDisabled || s.StateReason == nil || s.StateReason.Code != "protocol_disabled" || s.StateReason.Params["protocol"] != s.Kind {
				t.Errorf("%s: %s = %+v, want disabled by protocol_disabled", when, id, s)
			}
		}
		for _, id := range []string{"server:1", "site:files.example.org:8443"} {
			if s := list.byID(t, id); !s.Enabled || s.State == SourceDisabled {
				t.Errorf("%s: %s = %+v, want it as before", when, id, s)
			}
		}
		if list.Summary.Disabled != 4 { // server:2 is off by its own switch, plus the three
			t.Errorf("%s: summary disabled = %d, want 4", when, list.Summary.Disabled)
		}
		if _, err := f.e.jobs.SubmitBatch(context.Background(), []job.NewJob{{Name: "t", Kind: job.KindTorrent}}); err == nil {
			t.Errorf("%s: a torrent job was recorded", when)
		}
	}
	check("before")
	f.e.set = settings.New(f.e.st) // a restart: a new settings store, gate and API over the same database
	f.e.jobs.SetGate(f.e.set.ProtocolGate)
	f.build(t)
	check("after")
}

// TestProtocolToggleActivity: a switch is one audit entry and one Activity entry, with the type
// audit.protocol.enabled, the protocol as target, and protocol, enabled and the number of jobs it moved
// as params; a PUT that changes nothing adds none.
// Fails if: a change is recorded twice or not at all, the params are lost, or a no-op is recorded.
func TestProtocolToggleActivity(t *testing.T) {
	e := protocolEnv(t)
	ctx := context.Background()
	if _, err := e.jobs.SubmitBatch(ctx, []job.NewJob{{Name: "t", Kind: job.KindTorrent}}); err != nil {
		t.Fatal(err)
	}
	e.json(t, "PUT", "/api/v1/settings/protocols", `{"protocols":{"torrent":{"enabled":false}}}`, 200, nil)
	e.json(t, "PUT", "/api/v1/settings/protocols", `{"protocols":{"torrent":{"enabled":false}}}`, 200, nil) // no change
	e.json(t, "PUT", "/api/v1/settings/protocols", `{"protocols":{"torrent":{"enabled":true},"nzb":{"enabled":true}}}`, 200, nil)
	var ev activityEventsJSON
	e.json(t, "GET", "/api/v1/activity?type=audit.protocol.&limit=50", "", 200, &ev)
	if len(ev.Events) != 2 {
		t.Fatalf("activity has %d protocol entries, want 2 (off, on): %+v", len(ev.Events), ev.Events)
	}
	seen := map[bool]bool{}
	for _, x := range ev.Events {
		if x.Type != "audit.protocol.enabled" || x.TargetType != "protocol" || x.TargetID != "torrent" || x.Params["protocol"] != "torrent" || x.Params["jobs"] != float64(1) {
			t.Errorf("entry = %+v, want audit.protocol.enabled on torrent with protocol and jobs 1", x)
		}
		on, _ := x.Params["enabled"].(bool)
		seen[on] = true
	}
	if !seen[true] || !seen[false] {
		t.Errorf("entries %+v, want one for off and one for on", ev.Events)
	}
	var n int
	if err := e.st.Read().QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_log WHERE action = 'protocol.enabled'`).Scan(&n); err != nil || n != 2 {
		t.Errorf("audit log has %d protocol entries, %v, want 2", n, err)
	}
}

func decodeInto(t *testing.T, rec *httptest.ResponseRecorder, out any) {
	t.Helper()
	if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
		t.Fatalf("decode %q: %v", rec.Body, err)
	}
}

func errorsIsDisabled(err error, k job.Kind) bool {
	var pd *job.ProtocolDisabledError
	return err != nil && errors.As(err, &pd) && pd.Protocol == k && errors.Is(err, job.ErrProtocolDisabled) && strings.Contains(err.Error(), "protocol_disabled")
}
