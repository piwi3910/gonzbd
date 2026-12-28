package api

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/piwi3910/gonzo/internal/intake"
)

// TestDuplicateAnswerNamesTheKind covers GONZBD-284: the refusal of a submission and the answer of
// the duplicate check both say how the copy was recognised, so a torrent is never "a duplicate NZB".
// Fails if the 409 of a magnet link still says "duplicate NZB", has no "by", or if the check lists
// the match without "by":"info_hash" (or "url" for a web link).
func TestDuplicateAnswerNamesTheKind(t *testing.T) {
	e := newEnv(t, 0)
	e.api = New(Options{
		Jobs: e.jobs, Control: e.ctl, Settings: e.set,
		Intake: intake.New(intake.Options{Jobs: e.jobs, Torrents: true}),
	})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)

	const magnet = "magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567&dn=Some.Release"
	b, ct := form(t, nil, []string{magnet})
	if rec := e.do(http.MethodPost, "/api/v1/jobs", b, ct); rec.Code != http.StatusCreated {
		t.Fatalf("first: %d %s", rec.Code, rec.Body)
	}

	b, ct = form(t, nil, []string{magnet})
	rec := e.do(http.MethodPost, "/api/v1/jobs", b, ct)
	var refusal struct {
		Error      string `json:"error"`
		By         string `json:"by"`
		Reason     string `json:"reason"`
		ExistingID string `json:"existing_id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &refusal)
	if rec.Code != http.StatusConflict || refusal.Error != "duplicate torrent" || refusal.By != "info_hash" || refusal.Reason != "duplicate" || refusal.ExistingID == "" {
		t.Fatalf("second: %d %s", rec.Code, rec.Body)
	}

	b, ct = form(t, nil, []string{magnet, "magnet:?xt=urn:btih:" + "ff0123456789abcdef0123456789abcdef012345"})
	rec = e.do(http.MethodPost, "/api/v1/jobs/check-duplicates", b, ct)
	var check struct {
		Items []struct {
			Hash        string `json:"hash"`
			DuplicateOf *int   `json:"duplicate_of"`
			Matches     []struct {
				By  string `json:"by"`
				Job struct {
					ID string `json:"id"`
				} `json:"job"`
			} `json:"matches"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &check); err != nil || rec.Code != http.StatusOK || len(check.Items) != 2 {
		t.Fatalf("check: %d %s", rec.Code, rec.Body)
	}
	if m := check.Items[0].Matches; len(m) != 1 || m[0].By != "info_hash" || m[0].Job.ID != refusal.ExistingID {
		t.Errorf("the added torrent: %+v", check.Items[0])
	}
	if len(check.Items[1].Matches) != 0 || check.Items[0].Hash != "" {
		t.Errorf("another torrent matched, or a torrent shows an NZB hash: %+v", check.Items)
	}
}
