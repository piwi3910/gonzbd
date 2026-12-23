package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

func addTorrentJob(t *testing.T, e *env, fields map[string]string) string {
	t.Helper()
	body, ct := form(t, fields, nil, [2]string{"Show.torrent", torrentBytes(t)})
	rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	if rec.Code != http.StatusCreated {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var resp addResp
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || len(resp.Items) != 1 {
		t.Fatalf("%v %s", err, rec.Body)
	}
	return resp.Items[0].ID
}

// TestTorrentTrackersAPI: the trackers of a torrent job are listed, added, edited by id, removed and
// re-announced through the API; a bad address is refused with the field named, the passkey of a private
// tracker is in no answer, and a job that is not a torrent, is cancelled or does not run says so.
func TestTorrentTrackersAPI(t *testing.T) {
	const pk = "0123456789abcdef0123456789abcdef"
	e := torrentEnv(t, &fakeTorrent{seq: map[string]bool{}})
	ctx := context.Background()
	id := addTorrentJob(t, e, nil)
	base := "/api/v1/jobs/" + id + "/torrent/trackers"
	var list trackersDTO
	e.json(t, http.MethodGet, base, "", http.StatusOK, &list)
	if len(list.Trackers) != 0 || list.Running {
		t.Fatalf("a torrent without trackers: %+v", list)
	}
	secretURL := "https://private.example/" + pk + "/announce"
	rec := e.do(http.MethodPost, base, strings.NewReader(`{"url":"`+secretURL+`"}`), "application/json")
	if rec.Code != http.StatusCreated || strings.Contains(rec.Body.String(), pk) {
		t.Fatalf("add: %d %s", rec.Code, rec.Body)
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list.Trackers) != 1 || list.Trackers[0].URL != "https://private.example/REDACTED/announce" || list.Trackers[0].Status != "not_contacted" ||
		list.Trackers[0].Peers != nil || list.Trackers[0].Seeds != nil || list.Trackers[0].ID == "" {
		t.Fatalf("listing: %+v", list)
	}
	src, _ := e.jobs.TorrentSource(ctx, id)
	if len(src.Trackers) != 1 || src.Trackers[0][0] != secretURL {
		t.Fatalf("the job keeps %v", src.Trackers)
	}
	tid := list.Trackers[0].ID

	// A second tracker in the first tier, a third in a tier of its own.
	e.json(t, http.MethodPost, base, `{"url":"udp://a.example:6969/announce","tier":0}`, http.StatusCreated, &list)
	e.json(t, http.MethodPost, base, `{"url":"http://b.example/announce"}`, http.StatusCreated, &list)
	if len(list.Trackers) != 3 || list.Trackers[1].Tier != 0 || list.Trackers[2].Tier != 1 {
		t.Fatalf("tiers: %+v", list.Trackers)
	}
	e.json(t, http.MethodPost, base, `{"url":"http://b.example/announce"}`, http.StatusConflict, nil)
	var bad errorBody
	e.json(t, http.MethodPost, base, `{"url":"ftp://b.example/announce"}`, http.StatusBadRequest, &bad)
	if bad.Field != "url" {
		t.Fatalf("a bad address: %+v", bad)
	}
	e.json(t, http.MethodPost, base, `{}`, http.StatusBadRequest, nil)

	rec = e.do(http.MethodPatch, base+"/"+tid, strings.NewReader(`{"url":"https://private2.example/`+pk+`/announce"}`), "application/json")
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), pk) || !strings.Contains(rec.Body.String(), "private2.example") {
		t.Fatalf("edit: %d %s", rec.Code, rec.Body)
	}
	e.json(t, http.MethodPatch, base+"/nope", `{"url":"http://c.example/announce"}`, http.StatusNotFound, nil)
	e.json(t, http.MethodDelete, base+"/"+tid, "", http.StatusNotFound, nil) // the old id is gone with the old address
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	e.json(t, http.MethodDelete, base+"/"+list.Trackers[0].ID, "", http.StatusOK, &list)
	if len(list.Trackers) != 2 {
		t.Fatalf("after the removal: %+v", list)
	}
	// Not running: nothing to ask.
	e.json(t, http.MethodPost, "/api/v1/jobs/"+id+"/torrent/reannounce", "", http.StatusConflict, nil)

	// A job that is not a torrent, and one that is cancelled.
	body, ct := form(t, nil, nil, [2]string{"plain.nzb", nzbWith("z")})
	rec = e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	var resp addResp
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	e.json(t, http.MethodGet, "/api/v1/jobs/"+resp.Items[0].ID+"/torrent/trackers", "", http.StatusConflict, nil)
	if err := e.jobs.Transition(ctx, id, job.Cancelled, "cancelled"); err != nil {
		t.Fatal(err)
	}
	e.json(t, http.MethodPost, base, `{"url":"http://d.example/announce"}`, http.StatusConflict, nil)
	e.json(t, http.MethodGet, base, "", http.StatusOK, nil)
}

// TestTorrentSettingsAPI: a torrent job's upload limit, maximum of peers and file priorities change
// through PATCH /jobs/{id}/torrent, are what the detail shows, and a value that is not one, a file that is
// not there or a choice that leaves nothing to download is refused and changes nothing.
func TestTorrentSettingsAPI(t *testing.T) {
	e := torrentEnv(t, &fakeTorrent{seq: map[string]bool{}})
	ctx := context.Background()
	id := addTorrentJob(t, e, nil)
	// The file list is recorded once the downloader knows the torrent; here the intake did.
	patch := func(body string, want int) torrentDTO {
		t.Helper()
		var out torrentDTO
		e.json(t, http.MethodPatch, "/api/v1/jobs/"+id+"/torrent", body, want, &out)
		return out
	}
	tor := patch(`{"upload_limit":262144,"max_peers":12}`, http.StatusOK)
	if tor.UploadLimit != 262144 || tor.MaxPeers != 12 {
		t.Fatalf("limits: %+v", tor)
	}
	for _, body := range []string{`{"upload_limit":-1}`, `{"upload_limit":"fast"}`, `{"max_peers":100000}`, `{"max_peers":1.5}`, `{"file_priorities":{"x":"high"}}`, `{"file_priorities":{"0":"urgent"}}`, `{"file_priorities":{"0":"skip","1":"skip"}}`, `{"file_priorities":{"9":"high"}}`, `{"nope":1}`} {
		patch(body, http.StatusBadRequest)
	}
	if src, _ := e.jobs.TorrentSource(ctx, id); src.UpLimit != 262144 || src.MaxPeers != 12 || src.Selected != nil {
		t.Fatalf("a refused request changed %+v", src)
	}
	tor = patch(`{"upload_limit":null,"max_peers":0}`, http.StatusOK)
	if tor.UploadLimit != 0 || tor.MaxPeers != 0 {
		t.Fatalf("limits removed: %+v", tor)
	}
	tor = patch(`{"file_priorities":{"0":"high","1":"skip"}}`, http.StatusOK)
	if len(tor.Files) != 2 || tor.Files[0].Priority != "high" || !tor.Files[0].Selected || tor.Files[1].Priority != "skip" || tor.Files[1].Selected {
		t.Fatalf("priorities: %+v", tor.Files)
	}
	tor = patch(`{"file_priorities":{"1":"low"}}`, http.StatusOK)
	if tor.Files[1].Priority != "low" || !tor.Files[1].Selected || tor.Files[0].Priority != "high" {
		t.Fatalf("a skipped file comes back: %+v", tor.Files)
	}
	// A finished job's files and order are fixed; its limits are not (it may still seed).
	if err := e.jobs.Transition(ctx, id, job.Cancelled, "cancelled"); err != nil {
		t.Fatal(err)
	}
	patch(`{"file_priorities":{"0":"normal"}}`, http.StatusConflict)
}
