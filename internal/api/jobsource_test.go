package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/backup/remote"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/httpdl"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/remotedl"
)

// Secrets that must never reach the detail of a job: in an address, a Metalink mirror, the text of an error,
// what a debrid job sent to the service, and the credentials of an account and a remote source.
const (
	secretToken   = "SECRETTOKEN123"
	secretSig     = "SIGNATUREVALUE456"
	secretUser    = "hunter2pass"
	secretMirror  = "MIRRORTOKEN789"
	secretPasskey = "PASSKEY0123"
	secretAccount = "ACCOUNT-API-TOKEN" //nolint:gosec // a test value
	secretFTP     = "FTP-PASSWORD-1"
)

// fakeHTTP answers what the web downloader would know of a running job.
type fakeHTTP struct{ det httpdl.Detail }

func (f fakeHTTP) Detail(context.Context, string, job.HTTPSource) httpdl.Detail { return f.det }

type sourceEnv struct {
	*env
	httpID, metalinkID, remoteID, debridID string
	fake                                   *fakeHTTP
}

// sourceFixtures makes one job of each kind with secrets in every place a source could leak them.
func sourceFixtures(t *testing.T) *sourceEnv {
	t.Helper()
	e := newEnv(t, 0)
	ctx := context.Background()
	acc := debrid.NewAccounts(e.st)
	a, err := acc.Create(ctx, debrid.Account{Name: "Main account", Service: debrid.RealDebrid, Token: secretAccount})
	if err != nil {
		t.Fatal(err)
	}
	srcs := remotedl.NewSources(e.st)
	rs := remotedl.Source{Name: "Seedbox", Kind: "ftp", Config: remote.Config{Host: "seedbox.example.net", Username: "gonzo"}, Secrets: remote.Secrets{Password: secretFTP}, MaxParallel: 2}
	if err := srcs.Save(ctx, &rs); err != nil {
		t.Fatal(err)
	}
	ml := httpdl.MetalinkFile{Name: "disk.iso", Size: 100, Mirrors: []httpdl.Mirror{
		{URL: "https://m1.example.org/disk.iso?token=" + secretMirror, Priority: 1},
		{URL: "https://m2.example.org/disk.iso", Priority: 2},
	}}
	mlSrc, err := ml.Source()
	if err != nil {
		t.Fatal(err)
	}
	sum := strings.Repeat("ab", 32)
	js, err := e.jobs.SubmitBatch(ctx, []job.NewJob{
		{Name: "disk.iso", Kind: job.KindHTTP, HTTP: &job.HTTPSource{
			URL:      "https://gonzo:" + secretUser + "@files.example.com/a/disk.iso?token=" + secretToken + "&X-Amz-Signature=" + secretSig + "&part=1",
			Checksum: "sha256:" + sum,
		}},
		{Name: "disk-mirrors.iso", Kind: job.KindHTTP, HTTP: &mlSrc},
		{Name: "incoming-a", Kind: job.KindRemote, Remote: &job.RemoteSource{SourceID: rs.ID, Path: "incoming/a.mkv", DeleteRemote: true}},
		{Name: "Some.Show.S01E01", Kind: job.KindDebrid, Debrid: &job.DebridSource{
			AccountID: a.ID, Input: job.DebridMagnet,
			Magnet: "magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567&tr=http%3A%2F%2Ft.test%2Fa%3Fpasskey%3D" + secretPasskey,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	files := []job.DebridFile{
		{Name: "Some.Show.S01E01.mkv", Size: 700, Ref: "https://dl.example.org/f/1?token=" + secretToken},
		{Name: "Some.Show.S01E01.nfo", Size: 3, Ref: "https://dl.example.org/f/2?token=" + secretToken},
	}
	if err := e.jobs.SetDebridFiles(ctx, js[3].ID, files); err != nil {
		t.Fatal(err)
	}
	if err := e.jobs.SetDebridProgress(ctx, js[3].ID, "downloading", 42.5); err != nil {
		t.Fatal(err)
	}
	if err := e.jobs.SetDebridFileIdx(ctx, js[3].ID, 1); err != nil {
		t.Fatal(err)
	}
	se := &sourceEnv{env: e, httpID: js[0].ID, metalinkID: js[1].ID, remoteID: js[2].ID, debridID: js[3].ID, fake: &fakeHTTP{}}
	se.api = New(Options{
		Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, HTTP: se.fake, RemoteSources: srcs,
		Debrid: debrid.NewManager(debrid.Options{Accounts: acc}),
	})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	return se
}

type sourceDetail struct {
	Detail struct {
		Torrent *torrentDTO     `json:"torrent"`
		HTTP    *httpDTO        `json:"http"`
		Remote  *remoteJobDTO   `json:"remote"`
		Debrid  *debridDTO      `json:"debrid"`
		Raw     json.RawMessage `json:"-"`
	} `json:"detail"`
}

func (s *sourceEnv) detail(t *testing.T, id string) (sourceDetail, string) {
	t.Helper()
	var d sourceDetail
	rec := s.do(http.MethodGet, "/api/v1/jobs/"+id, nil, "")
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &d) != nil {
		t.Fatalf("GET job %s = %d %s", id, rec.Code, rec.Body)
	}
	return d, rec.Body.String()
}

// TestJobSourceDetails: the detail of a web, remote and debrid job has the fields of its kind and none of the
// others'.
func TestJobSourceDetails(t *testing.T) {
	s := sourceFixtures(t)
	ctx := context.Background()
	f := true

	t.Run("a web file", func(t *testing.T) {
		s.fake.det = httpdl.Detail{Filename: "disk.iso", Size: 4096, Resume: &f, ServedBy: []string{"files.example.com"}, Retries: 3, Live: &httpdl.LiveInfo{Connections: 3, Retries: 2}}
		d, _ := s.detail(t, s.httpID)
		h := d.Detail.HTTP
		if h == nil || d.Detail.Remote != nil || d.Detail.Debrid != nil || d.Detail.Torrent != nil {
			t.Fatalf("blocks %+v", d.Detail)
		}
		if h.Host != "files.example.com" || !strings.HasPrefix(h.URL, "https://REDACTED@files.example.com/a/disk.iso") || !strings.Contains(h.URL, "part=1") {
			t.Errorf("address %q host %q", h.URL, h.Host)
		}
		if h.Filename != "disk.iso" || h.Size != 4096 || h.Resume == nil || !*h.Resume || len(h.Mirrors) != 0 {
			t.Errorf("http %+v", h)
		}
		if len(h.ServedBy) != 1 || h.ServedBy[0] != "files.example.com" || h.Retries != 3 {
			t.Errorf("served by %v, retries %d", h.ServedBy, h.Retries)
		}
		if h.Live == nil || h.Live.Connections != 3 || h.Live.Retries != 2 {
			t.Errorf("live %+v", h.Live)
		}
		if h.Checksum == nil || h.Checksum.Algorithm != "sha256" || h.Checksum.Value != strings.Repeat("ab", 32) || h.Checksum.State != "pending" {
			t.Errorf("checksum %+v", h.Checksum)
		}
	})

	t.Run("the state of the checksum follows the job", func(t *testing.T) {
		state := func() string { d, _ := s.detail(t, s.httpID); return d.Detail.HTTP.Checksum.State }
		s.fake.det = httpdl.Detail{Live: &httpdl.LiveInfo{Verifying: true}}
		if got := state(); got != "verifying" {
			t.Errorf("while the file is checked: %q", got)
		}
		s.fake.det = httpdl.Detail{}
		if err := s.jobs.FailReason(ctx, s.httpID, job.Reason{Code: job.ReasonChecksumMismatch}, "the checksum does not match"); err != nil {
			t.Fatal(err)
		}
		if got := state(); got != "mismatch" {
			t.Errorf("after a mismatch: %q", got)
		}
		for _, to := range []job.State{job.Queued, job.Downloading, job.Finalizing, job.Completed} {
			if err := s.jobs.Transition(ctx, s.httpID, to, ""); err != nil {
				t.Fatalf("-> %s: %v", to, err)
			}
		}
		if got := state(); got != "verified" {
			t.Errorf("once completed: %q", got)
		}
	})

	t.Run("a Metalink file lists its mirrors", func(t *testing.T) {
		s.fake.det = httpdl.Detail{Mirrors: []httpdl.MirrorInfo{
			{Host: "m1.example.org", URL: "https://m1.example.org/disk.iso?token=REDACTED", Priority: 1, Dropped: true, Reason: "served a file that does not match its hashes"},
			{Host: "m2.example.org", URL: "https://m2.example.org/disk.iso", Priority: 2, InUse: true},
		}}
		d, _ := s.detail(t, s.metalinkID)
		m := d.Detail.HTTP.Mirrors
		if len(m) != 2 || m[0].State != "dropped" || m[0].Reason == "" || m[1].State != "active" || m[1].Priority != 2 {
			t.Errorf("mirrors %+v", m)
		}
		if d.Detail.HTTP.Checksum != nil {
			t.Errorf("a checksum that was never given: %+v", d.Detail.HTTP.Checksum)
		}
	})

	t.Run("a remote file", func(t *testing.T) {
		d, _ := s.detail(t, s.remoteID)
		r := d.Detail.Remote
		if r == nil || d.Detail.HTTP != nil || d.Detail.Debrid != nil {
			t.Fatalf("blocks %+v", d.Detail)
		}
		if r.Source != "Seedbox" || r.Kind != "ftp" || r.Host != "seedbox.example.net" || r.Path != "incoming/a.mkv" || !r.DeleteRemote {
			t.Errorf("remote %+v", r)
		}
	})

	t.Run("a debrid job", func(t *testing.T) {
		d, _ := s.detail(t, s.debridID)
		b := d.Detail.Debrid
		if b == nil || d.Detail.HTTP != nil || d.Detail.Remote != nil {
			t.Fatalf("blocks %+v", d.Detail)
		}
		if b.Service != "realdebrid" || b.ServiceLabel != "Real-Debrid" || b.Account != "Main account" || b.Input != "magnet" || b.Status != "downloading" || b.Percent != 42.5 {
			t.Errorf("debrid %+v", b)
		}
		if len(b.Files) != 2 || !b.Files[0].Done || b.Files[1].Done || b.Files[0].Name != "Some.Show.S01E01.mkv" || b.FilesDone != 1 {
			t.Errorf("files %+v", b.Files)
		}
	})

	t.Run("a Usenet job has none of them", func(t *testing.T) {
		js, err := s.jobs.SubmitBatch(ctx, []job.NewJob{{Name: "plain", NZB: []byte(sampleNZB), Bytes: 3}})
		if err != nil {
			t.Fatal(err)
		}
		d, _ := s.detail(t, js[0].ID)
		if d.Detail.HTTP != nil || d.Detail.Remote != nil || d.Detail.Debrid != nil {
			t.Errorf("blocks %+v", d.Detail)
		}
	})
	_ = time.Second
}

// TestJobSourceRedaction: whatever a source carries, no credential, token, passkey or signed parameter is in the
// detail of the job, in any of the kinds, in the address, the mirrors, the errors or the links.
func TestJobSourceRedaction(t *testing.T) {
	s := sourceFixtures(t)
	s.fake.det = httpdl.Detail{Mirrors: []httpdl.MirrorInfo{
		// What the downloader gives is already redacted; the API shows it as it is, and the persisted
		// state of a mirror that is not running goes through the same redaction in the downloader.
		{Host: "m1.example.org", URL: "https://m1.example.org/disk.iso?token=REDACTED", Priority: 1, Dropped: true, Reason: "GET failed: token=REDACTED"},
	}}
	secrets := []string{secretToken, secretSig, secretUser, secretMirror, secretPasskey, secretAccount, secretFTP}
	for name, id := range map[string]string{"web": s.httpID, "metalink": s.metalinkID, "remote": s.remoteID, "debrid": s.debridID} {
		_, body := s.detail(t, id)
		for _, sec := range secrets {
			if strings.Contains(body, sec) {
				t.Errorf("%s: the detail of the job shows %q: %s", name, sec, body)
			}
		}
	}
	d, _ := s.detail(t, s.httpID)
	if u := d.Detail.HTTP.URL; strings.Contains(u, "gonzo:") || !strings.Contains(u, "X-Amz-Signature=REDACTED") || !strings.Contains(u, "token=REDACTED") {
		t.Errorf("the address of a web job: %q", u)
	}
	// The downloader's own view of a Metalink that does not run is redacted too.
	dl := httpdl.New(httpdl.Options{Store: s.st, Jobs: s.jobs})
	src, err := s.jobs.HTTPSource(context.Background(), s.metalinkID)
	if err != nil {
		t.Fatal(err)
	}
	det := dl.Detail(context.Background(), s.metalinkID, src)
	if len(det.Mirrors) != 2 || strings.Contains(det.Mirrors[0].URL, secretMirror) || !strings.Contains(det.Mirrors[0].URL, "token=REDACTED") {
		t.Errorf("mirrors of the downloader: %+v", det.Mirrors)
	}
}
