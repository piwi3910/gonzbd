package api

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"testing"
)

func zipUpload(t *testing.T, fields map[string]string, name string, entries map[string]string) (*bytes.Buffer, string) {
	t.Helper()
	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	for n, c := range entries {
		w, err := zw.Create(n)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(c))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	fw, _ := mw.CreateFormFile("nzb", name)
	_, _ = fw.Write(zb.Bytes())
	_ = mw.Close()
	return &buf, mw.FormDataContentType()
}

// TestUploadArchiveOfNZBsDialog covers GONZBD-186.2 for the Add NZB dialog:
// the preview lists one row per NZB of an archive and the upload makes one
// job per NZB, in the request's category, answered with one item per job.
// Fails if the preview has no entries, the submit makes one job for the
// archive or refuses it, or an item lacks its job.
func TestUploadArchiveOfNZBsDialog(t *testing.T) {
	e := addEnv(t)
	entries := map[string]string{"Show.A.S01E01.nzb": nzbWith("arcapi-a@x"), "dir/Show.A.S01E02.nzb": nzbWith("arcapi-b@x"), "notes.txt": "x"}

	body, ct := zipUpload(t, nil, "Season.zip", entries)
	rec := e.do(http.MethodPost, "/api/v1/jobs/check-duplicates", body, ct)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var chk struct {
		Items []struct {
			Name    string
			Error   string
			Entries []struct{ Name, Filename string }
		}
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &chk); err != nil || len(chk.Items) != 1 || len(chk.Items[0].Entries) != 2 || chk.Items[0].Error != "" {
		t.Fatalf("preview %s, %v; want one item with two entries", rec.Body, err)
	}

	body, ct = zipUpload(t, map[string]string{"category": "tv"}, "Season.zip", entries)
	rec = e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	if rec.Code != http.StatusCreated {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var resp addResp
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || len(resp.Items) != 2 || len(resp.Jobs) != 2 {
		t.Fatalf("%s, %v; want two jobs", rec.Body, err)
	}
	for _, it := range resp.Items {
		if it.Category != "tv" || (it.Name != "Show.A.S01E01" && it.Name != "Show.A.S01E02") {
			t.Fatalf("item %+v", it)
		}
	}
}
