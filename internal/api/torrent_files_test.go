package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/settings"
	"github.com/piwi3910/gonzbd/internal/torrentdl"
	"github.com/piwi3910/gonzbd/internal/torrentmeta"
	"github.com/piwi3910/gonzbd/internal/unwanted"
)

// fakeLookup is the torrent downloader of these tests: it answers the metadata of a magnet link from
// memory, or with an error, and counts the lookups. Every field it shares with the handler is read and
// written under mu.
type fakeLookup struct {
	fakeTorrent
	mu    sync.Mutex
	calls []string
	pv    torrentdl.Preview
	err   error
}

func (f *fakeLookup) Metadata(_ context.Context, magnet string) (torrentdl.Preview, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, magnet)
	return f.pv, f.err
}

func (f *fakeLookup) lookups() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

func (f *fakeLookup) set(pv torrentdl.Preview, err error) {
	f.mu.Lock()
	f.pv, f.err = pv, err
	f.mu.Unlock()
}

func releaseTorrent(t *testing.T) []byte {
	t.Helper()
	info := metainfo.Info{Name: "Rel", PieceLength: 16384, Pieces: make([]byte, 20*8), Files: []metainfo.FileInfo{
		{Length: 100, Path: []string{"Rel.mkv"}}, {Length: 40, Path: []string{"setup.exe"}}, {Length: 60, Path: []string{"sub", "Rel.srt"}},
	}}
	ib, err := bencode.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}
	b, err := bencode.Marshal(metainfo.MetaInfo{InfoBytes: ib})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func lookupEnv(t *testing.T, f *fakeLookup) *env {
	t.Helper()
	e := newEnv(t, 0)
	f.TorrentControl = torrentdl.New(torrentdl.Options{Jobs: e.jobs, StateDir: t.TempDir()})
	cats := categories.NewRepo(e.st)
	e.api = New(Options{
		Jobs: e.jobs, Control: e.ctl, Settings: e.set, Torrent: f,
		Intake: intake.New(intake.Options{
			Jobs: e.jobs, Categories: cats, Torrents: true,
			UnwantedRules: func(ctx context.Context) unwanted.Rules { r, _ := e.set.Unwanted(ctx); return r },
		}),
	})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	return e
}

// jsonBody posts a multipart body and decodes the JSON answer.
func (e *env) jsonBody(t *testing.T, target string, body io.Reader, ct string, want int, out any) {
	t.Helper()
	rec := e.do(http.MethodPost, target, body, ct)
	if rec.Code != want {
		t.Fatalf("POST %s = %d, want %d: %s", target, rec.Code, want, rec.Body)
	}
	if out != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			t.Fatalf("decode %q: %v", rec.Body, err)
		}
	}
}

func blockExecutables(t *testing.T, e *env) {
	t.Helper()
	ctx := context.Background()
	if err := e.set.Set(ctx, settings.KeyUnwantedMode, "block"); err != nil {
		t.Fatal(err)
	}
	if err := e.set.Set(ctx, settings.KeyUnwantedExts, `["exe","lnk"]`); err != nil {
		t.Fatal(err)
	}
}

type previewResp struct {
	Source   string `json:"source"`
	InfoHash string `json:"info_hash"`
	Name     string `json:"name"`
	Total    int64  `json:"total"`
	Files    []struct {
		Index    int    `json:"index"`
		Path     string `json:"path"`
		Size     int64  `json:"size"`
		Unwanted bool   `json:"unwanted"`
	} `json:"files"`
	Rules *struct {
		Mode       string   `json:"mode"`
		Extensions []string `json:"extensions"`
	} `json:"rules"`
}

// TestUnwantedPreselect: the file list that the add dialog shows says which files the unwanted-extension
// rules would leave out, with the rules that did it, so the dialog can unselect them and say why; the
// person's choice, sent with the submission, is kept as it is.
func TestUnwantedPreselect(t *testing.T) {
	f := &fakeLookup{fakeTorrent: fakeTorrent{seq: map[string]bool{}}}
	e := lookupEnv(t, f)
	blockExecutables(t, e)

	body, ct := form(t, nil, nil, [2]string{"Rel.torrent", string(releaseTorrent(t))})
	var got previewResp
	rec := e.do(http.MethodPost, "/api/v1/torrents/preview", body, ct)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Source != "file" || got.Name != "Rel" || got.Total != 200 || len(got.Files) != 3 {
		t.Fatalf("preview %+v", got)
	}
	for _, fl := range got.Files {
		if want := fl.Path == "setup.exe"; fl.Unwanted != want {
			t.Errorf("%s: unwanted = %v", fl.Path, fl.Unwanted)
		}
	}
	if got.Rules == nil || got.Rules.Mode != "block" || len(got.Rules.Extensions) != 2 {
		t.Fatalf("the rules that applied are not named: %+v", got.Rules)
	}
	if f.lookups() != 0 {
		t.Fatal("a .torrent file needs no lookup in the swarm")
	}

	// Without rules nothing is unwanted and no rule is named.
	if err := e.set.Set(context.Background(), settings.KeyUnwantedMode, "off"); err != nil {
		t.Fatal(err)
	}
	body, ct = form(t, nil, nil, [2]string{"Rel.torrent", string(releaseTorrent(t))})
	got = previewResp{}
	e.jsonBody(t, "/api/v1/torrents/preview", body, ct, http.StatusOK, &got)
	if got.Rules != nil || got.Files[1].Unwanted {
		t.Fatalf("rules are off: %+v", got)
	}

	// A choice that includes an unwanted file is the person's: it is kept.
	blockExecutables(t, e)
	body, ct = form(t, map[string]string{"files": "[0,1]"}, nil, [2]string{"Rel.torrent", string(releaseTorrent(t))})
	rec = e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	if rec.Code != http.StatusCreated {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var resp addResp
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	src, _ := e.jobs.TorrentSource(context.Background(), resp.Items[0].ID)
	if len(src.Selected) != 2 || src.Selected[1] != 1 {
		t.Fatalf("the chosen files were changed: %v", src.Selected)
	}
}

// TestAPIAddSkipsDialog: a torrent added through the API (what Sonarr, Radarr, a feed and a Torznab grab
// do too) never waits for a choice of files: no lookup in the swarm is made, the job exists at once, and
// it takes every file the unwanted-extension rules do not refuse.
func TestAPIAddSkipsDialog(t *testing.T) {
	f := &fakeLookup{fakeTorrent: fakeTorrent{seq: map[string]bool{}}}
	e := lookupEnv(t, f)
	blockExecutables(t, e)
	ctx := context.Background()

	body, ct := form(t, nil, nil, [2]string{"Rel.torrent", string(releaseTorrent(t))})
	rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	if rec.Code != http.StatusCreated {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var resp addResp
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	j, _ := e.jobs.Get(ctx, resp.Items[0].ID)
	src, _ := e.jobs.TorrentSource(ctx, resp.Items[0].ID)
	if j.Kind != job.KindTorrent || j.Bytes != 160 || len(src.Selected) != 2 || src.Selected[0] != 0 || src.Selected[1] != 2 {
		t.Fatalf("job %+v selected %v", j, src.Selected)
	}

	// A magnet link is a job at once too: its files are known only when the swarm answers, and the
	// downloader leaves out the unwanted ones then.
	body, ct = form(t, nil, []string{"magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567&dn=Blind"})
	rec = e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	if rec.Code != http.StatusCreated {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if n := f.lookups(); n != 0 {
		t.Fatalf("%d lookups before the job: an API add must not wait for a file list", n)
	}
}

// TestTorrentPreviewMagnet: the file list of a magnet link comes from the downloader, a path that is
// down is answered as such, no metadata in time as a timeout, and what the downloader refuses is not
// passed on.
func TestTorrentPreviewMagnet(t *testing.T) {
	f := &fakeLookup{fakeTorrent: fakeTorrent{seq: map[string]bool{}}}
	e := lookupEnv(t, f)
	mi, _ := metainfo.Load(strings.NewReader(string(releaseTorrent(t))))
	_, sum, err := torrentmeta.ParseTorrent(releaseTorrent(t), torrentmeta.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	magnet := "magnet:?xt=urn:btih:" + mi.HashInfoBytes().HexString() + "&dn=Rel"
	f.set(torrentdl.Preview{Summary: sum, Torrent: releaseTorrent(t)}, nil)

	post := func(url string, want int, out any) {
		t.Helper()
		body, ct := form(t, nil, []string{url})
		e.jsonBody(t, "/api/v1/torrents/preview", body, ct, want, out)
	}
	var got previewResp
	post(magnet, http.StatusOK, &got)
	if got.Source != "magnet" || len(got.Files) != 3 || f.lookups() != 1 {
		t.Fatalf("%+v, %d lookups", got, f.lookups())
	}
	f.set(torrentdl.Preview{}, &torrentdl.HeldError{Reason: "the VPN interface is gone"})
	var errBody errorBody
	post(magnet, http.StatusServiceUnavailable, &errBody)
	if !strings.Contains(errBody.Detail, "VPN") {
		t.Fatalf("the reason is not shown: %+v", errBody)
	}
	f.set(torrentdl.Preview{}, torrentdl.ErrNoMetadata)
	post(magnet, http.StatusGatewayTimeout, nil)
	f.set(torrentdl.Preview{}, errors.New("the torrent cannot be used: unsafe name in torrent"))
	post(magnet, http.StatusUnprocessableEntity, nil)
	post("magnet:?dn=nothing", http.StatusBadRequest, nil)
	post("ftp://x.test/a.torrent", http.StatusBadRequest, nil)
	body, ct := form(t, nil, nil, [2]string{"x.torrent", "not a torrent"})
	e.jsonBody(t, "/api/v1/torrents/preview", body, ct, http.StatusBadRequest, nil)
}
