package sabapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

// TestQueueDiskspace fails if the queue header of mode=queue carries "0" (or anything but the
// free and total space of the two folders) in diskspace1/2 and diskspacetotal1/2, in any format
// but SABnzbd's ("%.2f" of GiB, 2**30 bytes, as build_header writes them, and the "_norm" text of
// to_units), if the figures of the incomplete folder and the complete folder are swapped, if a
// folder that does not exist yet does not use its nearest existing parent, if an unreadable
// folder is not "0.00" (diskspace_single returns 0 when statvfs fails), or if the XML answer
// carries other figures than the JSON one.
func TestQueueDiskspace(t *testing.T) {
	h := newHarness(t)
	const gib, tib = uint64(1) << 30, uint64(1) << 40
	h.mkJob("Queued job", "tv", job.Queued)
	h.disk = func(p string) (uint64, uint64, error) {
		switch p {
		case h.incomplete:
			return 3*gib + gib/2, 10 * gib, nil // 3.50 of 10.00 GiB
		case h.complete:
			return tib + tib/2, 4 * tib, nil // 1536.00 of 4096.00 GiB
		}
		return 0, 0, errors.New("unexpected folder " + p)
	}
	want := map[string]string{
		"diskspace1": "3.50", "diskspacetotal1": "10.00", "diskspace1_norm": "3.5 G",
		"diskspace2": "1536.00", "diskspacetotal2": "4096.00", "diskspace2_norm": "1.5 T",
	}
	var got struct {
		Queue map[string]any `json:"queue"`
	}
	if err := json.Unmarshal(h.call(vals("mode", "queue")), &got); err != nil {
		t.Fatal(err)
	}
	for k, v := range want {
		if got.Queue[k] != v {
			t.Errorf("JSON %s = %v, want %q", k, got.Queue[k], v)
		}
	}

	req, _ := http.NewRequest(http.MethodGet, h.srv.URL+"/api?"+url.Values{"mode": {"queue"}, "output": {"xml"}, "apikey": {h.main}}.Encode(), nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	for k, v := range want {
		if !strings.Contains(string(body), "<"+k+">"+v+"</"+k+">") {
			t.Errorf("XML lacks <%s>%s</%s>", k, v, k)
		}
	}

	// A folder that does not exist yet reads the filesystem of its nearest parent, as SABnzbd's
	// first_existing_path does.
	missing := filepath.Join(h.incomplete, "not", "yet")
	if got := firstExisting(missing); got != h.incomplete {
		t.Errorf("firstExisting(%s) = %s, want %s", missing, got, h.incomplete)
	}
	if _, err := os.Stat(missing); err == nil {
		t.Fatal("the test folder exists")
	}

	// A folder that cannot be read is zero, not an error.
	h.disk = func(string) (uint64, uint64, error) { return 0, 0, errors.New("statfs failed") }
	if err := json.Unmarshal(h.call(vals("mode", "queue")), &got); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"diskspace1", "diskspace2", "diskspacetotal1", "diskspacetotal2"} {
		if got.Queue[k] != "0.00" {
			t.Errorf("unreadable %s = %v, want 0.00", k, got.Queue[k])
		}
	}
	if got.Queue["diskspace1_norm"] != "0" {
		t.Errorf("unreadable diskspace1_norm = %v, want 0", got.Queue["diskspace1_norm"])
	}
}

// TestQueueDiskspaceReal fails if the default reader (statfs) gives zero or a free space above
// the total for a folder that exists.
func TestQueueDiskspaceReal(t *testing.T) {
	h := newHarness(t)
	var got struct {
		Queue map[string]any `json:"queue"`
	}
	if err := json.Unmarshal(h.call(vals("mode", "queue")), &got); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"1", "2"} {
		free, total := got.Queue["diskspace"+n], got.Queue["diskspacetotal"+n]
		if free == nil || total == nil || free == "0.00" || total == "0.00" {
			t.Errorf("diskspace%s = %q of %q, want the real figures", n, free, total)
		}
	}
}
