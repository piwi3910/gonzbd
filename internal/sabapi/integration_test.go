package sabapi

import (
	"context"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/settings"
)

func TestReportFailuresSetting(t *testing.T) {
	// Fails if a failed job stops showing as Failed while Report failures is on
	// (the default), still shows with it off, or the totals and the page cache
	// ignore the switch.
	h := newHarness(t)
	ctx := context.Background()
	failed := h.mkJob("broken", "tv", job.Failed)
	done := h.mkJob("fine", "tv", job.Completed)

	list := func(extra ...string) historyResp {
		return decode[historyResp](t, h.call(vals(append([]string{"mode", "history"}, extra...)...)))
	}
	ids := func(r historyResp) map[string]string {
		m := map[string]string{}
		for _, s := range r.History.Slots {
			m[s.NzoID] = s.Status
		}
		return m
	}

	on := list()
	if got := ids(on); got[nzoID(failed.ID)] != "Failed" || got[nzoID(done.ID)] != "Completed" || on.History.NoOfSlots != 2 {
		t.Fatalf("default (report failures on): %v, %d slots", got, on.History.NoOfSlots)
	}
	if got := ids(list("failed_only", "1")); len(got) != 1 || got[nzoID(failed.ID)] != "Failed" {
		t.Errorf("failed_only with the switch on = %v", got)
	}

	if err := h.set.SetReportFailures(ctx, false); err != nil {
		t.Fatal(err)
	}
	off := list()
	if got := ids(off); len(got) != 1 || got[nzoID(done.ID)] != "Completed" || off.History.NoOfSlots != 1 {
		t.Errorf("report failures off: %v, %d slots; the failed job must be left out", got, off.History.NoOfSlots)
	}
	if got := ids(list("failed_only", "1")); len(got) != 0 {
		t.Errorf("failed_only with the switch off = %v, want none", got)
	}

	if err := h.set.SetReportFailures(ctx, true); err != nil {
		t.Fatal(err)
	}
	if got := ids(list()); got[nzoID(failed.ID)] != "Failed" {
		t.Errorf("turned back on: %v", got)
	}
}

func TestPathMappingRewrites(t *testing.T) {
	// Fails if a mapping stops rewriting the storage and path fields of history,
	// get_config or fullstatus, the longest prefix stops winning, a sibling folder
	// with the same leading text is rewritten, or unmapped paths change.
	h := newHarness(t)
	ctx := context.Background()
	done := h.mkJob("Show.S01E01", "tv", job.Completed)
	out := h.complete + "/tv/Show.S01E01"
	mustMkdir(t, out)
	h.setOutput(done.ID, out)
	other := h.mkJob("Movie.2024", "movies", job.Completed)
	outside := "/srv/elsewhere/Movie.2024"
	h.setOutput(other.ID, outside)

	storage := func() map[string]string {
		m := map[string]string{}
		for _, s := range decode[historyResp](t, h.call(vals("mode", "history"))).History.Slots {
			m[s.Name] = s.Storage
		}
		return m
	}
	if got := storage(); got["Show.S01E01"] != out || got["Movie.2024"] != outside {
		t.Fatalf("without mappings: %v", got)
	}

	ms, err := settings.ValidatePathMappings([]settings.PathMapping{
		{From: h.complete, To: "/data/usenet"},
		{From: h.complete + "/tv", To: "/tv"},
		{From: "/srv/else", To: "/wrong"}, // a prefix of /srv/elsewhere, not of a folder in it
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.set.SetPathMappings(ctx, ms); err != nil {
		t.Fatal(err)
	}

	got := storage()
	if got["Show.S01E01"] != "/tv/Show.S01E01" {
		t.Errorf("longest prefix: storage = %q, want /tv/Show.S01E01", got["Show.S01E01"])
	}
	if got["Movie.2024"] != outside {
		t.Errorf("a sibling folder with the same leading text was rewritten: %q", got["Movie.2024"])
	}
	for _, s := range decode[map[string]struct {
		Slots []struct {
			Storage string `json:"storage"`
			Path    string `json:"path"`
		} `json:"slots"`
	}](t, h.call(vals("mode", "history"))) {
		for _, sl := range s.Slots {
			if sl.Storage != sl.Path {
				t.Errorf("storage %q and path %q differ", sl.Storage, sl.Path)
			}
		}
	}

	cfg := decode[struct {
		Config struct {
			Misc struct {
				CompleteDir string `json:"complete_dir"`
				DownloadDir string `json:"download_dir"`
			} `json:"misc"`
		} `json:"config"`
	}](t, h.call(vals("mode", "get_config")))
	if cfg.Config.Misc.CompleteDir != "/data/usenet" || cfg.Config.Misc.DownloadDir != h.incomplete {
		t.Errorf("get_config misc = %+v, want complete_dir /data/usenet and the unmapped download_dir", cfg.Config.Misc)
	}
	fs := decode[struct {
		Status struct {
			CompleteDir string `json:"completedir"`
		} `json:"status"`
	}](t, h.call(vals("mode", "fullstatus")))
	if fs.Status.CompleteDir != "/data/usenet" {
		t.Errorf("fullstatus completedir = %q", fs.Status.CompleteDir)
	}

	// A Windows client: the rest of the path takes backslashes.
	if err := h.set.SetPathMappings(ctx, []settings.PathMapping{{From: h.complete, To: `D:\Usenet`}}); err != nil {
		t.Fatal(err)
	}
	if got := storage()["Show.S01E01"]; got != `D:\Usenet\tv\Show.S01E01` {
		t.Errorf("windows client: storage = %q", got)
	}

	// Removing the mappings restores what gonzbd sees (the page cache must not hold the old paths).
	if err := h.set.SetPathMappings(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if got := storage()["Show.S01E01"]; got != out {
		t.Errorf("mappings removed: storage = %q, want %q", got, out)
	}
}
