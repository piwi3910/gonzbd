package job

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
)

func TestReasonTable(t *testing.T) {
	// Fails if a reason loses its text, its SABnzbd wording or its place in a
	// coarse failure code, or a code stops looking like area.name.
	seen := map[ReasonCode]bool{}
	for _, c := range Reasons() {
		if seen[c] {
			t.Errorf("%s listed twice", c)
		}
		seen[c] = true
		d := reasonIndex[c]
		if d == nil || strings.TrimSpace(d.text) == "" || strings.TrimSpace(d.sab) == "" {
			t.Errorf("%s has no text or SABnzbd wording", c)
			continue
		}
		if !d.failure.Valid() {
			t.Errorf("%s belongs to unknown failure code %q", c, d.failure)
		}
		if a, b, ok := strings.Cut(string(c), "."); !ok || a == "" || b == "" || strings.ToLower(string(c)) != string(c) {
			t.Errorf("%s is not of the form area.name", c)
		}
	}
	// Every coarse code has a default reason that belongs to it, whatever the stage.
	for _, fc := range FailureCodes {
		for _, stage := range []string{"fetch", "download", "verify", "repair", "extract", "publish"} {
			r := DefaultReason(stage, fc, "detail")
			if !r.Code.Valid() {
				t.Errorf("DefaultReason(%s, %s) = %q is not a known reason", stage, fc, r.Code)
			}
			if r.Failure() != fc && fc != CodeFailed {
				t.Errorf("DefaultReason(%s, %s) = %s belongs to %s", stage, fc, r.Code, r.Failure())
			}
		}
	}
}

// TestReasonsDocumented fails when a reason code is missing from the
// troubleshooting page, or the page names one the code does not have.
func TestReasonsDocumented(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "docs", "troubleshooting.md"))
	if err != nil {
		t.Fatal(err)
	}
	doc := string(raw)
	for _, c := range Reasons() {
		if !strings.Contains(doc, "| `"+string(c)+"`") {
			t.Errorf("docs/troubleshooting.md has no row for %s", c)
		}
	}
	for _, m := range regexp.MustCompile("(?m)^\\| `([a-z0-9]+\\.[a-z0-9_]+)`").FindAllStringSubmatch(doc, -1) {
		if !ReasonCode(m[1]).Valid() {
			t.Errorf("docs/troubleshooting.md documents %s, which is not a reason code", m[1])
		}
	}
}

func TestReasonText(t *testing.T) {
	r := NewReason(ReasonRepairShort, "bad", 12, "available", 5, "short", 7).WithDetail("see   the\nlog")
	if got, want := r.Text(), "12 blocks are damaged or missing but only 5 recovery blocks exist: see the log"; got != want {
		t.Errorf("Text = %q, want %q", got, want)
	}
	if got, want := r.SabMessage(), "Repair failed, not enough repair blocks (7 short): see the log [repair.insufficient]"; got != want {
		t.Errorf("SabMessage = %q, want %q", got, want)
	}
	// A parameter the stage did not know never shows as {name}.
	if got := NewReason(ReasonArticlesMissing).Text(); strings.ContainsAny(got, "{}") {
		t.Errorf("Text = %q", got)
	}
	if got := NewReason(ReasonUnpackDiskFull).SabMessage(); got != diskFullSab {
		t.Errorf("disk full SabMessage = %q", got)
	}
	long := NewReason(ReasonUnknown).WithDetail(strings.Repeat("x", 500))
	if n := len([]rune(fmt.Sprint(long.Params["detail"]))); n > maxDetail+3 {
		t.Errorf("detail is %d runes", n)
	}
}

func TestReasonOf(t *testing.T) {
	tagged := WithReason(NewReason(ReasonPasswordWrong), errors.New("x"))
	if r, ok := ReasonOf(fmt.Errorf("wrapped: %w", tagged), "extract"); !ok || r.Code != ReasonPasswordWrong {
		t.Errorf("ReasonOf(tagged) = %v, %v", r, ok)
	}
	if got := CodeOf(tagged, ""); got != CodePasswordRequired {
		t.Errorf("CodeOf = %q: a reason carries its coarse code", got)
	}
	if r, ok := ReasonOf(fmt.Errorf("write: %w", syscall.ENOSPC), "extract"); !ok || r.Code != ReasonUnpackDiskFull {
		t.Errorf("ReasonOf(ENOSPC, extract) = %v, %v", r, ok)
	}
	if r, ok := ReasonOf(fmt.Errorf("write: %w", syscall.ENOSPC), "publish"); !ok || r.Code != ReasonPublishDiskFull {
		t.Errorf("ReasonOf(ENOSPC, publish) = %v, %v", r, ok)
	}
	if _, ok := ReasonOf(errors.New("plain"), "extract"); ok {
		t.Error("a plain error has no reason")
	}
}

func TestFailRecordsReason(t *testing.T) {
	// Fails if a failed job loses its reason code and parameters, a job that
	// leaves failed keeps a stale one, or a cancelled job does not say so.
	r, _ := newRepo(t)
	ctx := context.Background()
	mk := func() Job {
		j, err := r.Create(ctx, NewJob{Name: "n", NZB: []byte("<nzb/>")})
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range []State{Queued, Downloading} {
			if err := r.Transition(ctx, j.ID, s, ""); err != nil {
				t.Fatal(err)
			}
		}
		return j
	}

	j := mk()
	if err := r.FailReason(ctx, j.ID, NewReason(ReasonRepairShort, "bad", 12, "available", 5, "short", 7), "12 blocks"); err != nil {
		t.Fatal(err)
	}
	got, err := r.Get(ctx, j.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Reason.Code != ReasonRepairShort || fmt.Sprint(got.Reason.Params["short"]) != "7" {
		t.Errorf("reason = %+v", got.Reason)
	}
	hd, err := r.HistoryDetails(ctx, map[string]State{j.ID: Failed})
	if err != nil {
		t.Fatal(err)
	}
	if f := hd[j.ID].Failure; f == nil || f.Code != string(CodeRepairInsufficient) || f.Precise.Code != ReasonRepairShort {
		t.Errorf("history failure = %+v", f)
	}

	// Retrying clears it.
	if err := r.Transition(ctx, j.ID, Queued, ""); err != nil {
		t.Fatal(err)
	}
	if got, _ = r.Get(ctx, j.ID); !got.Reason.Zero() {
		t.Errorf("a requeued job keeps reason %+v", got.Reason)
	}

	// A failure that names only the coarse code still gets a reason.
	j = mk()
	if err := r.Fail(ctx, j.ID, CodePasswordRequired, "the archive needs a password"); err != nil {
		t.Fatal(err)
	}
	if got, _ = r.Get(ctx, j.ID); got.Reason.Code != ReasonPasswordMissing {
		t.Errorf("default reason = %+v", got.Reason)
	}

	// So does a plain transition to failed.
	j = mk()
	if err := r.Transition(ctx, j.ID, Failed, "something broke"); err != nil {
		t.Fatal(err)
	}
	if got, _ = r.Get(ctx, j.ID); got.Reason.Code != ReasonDownloadFailed {
		t.Errorf("reason of a plain failure = %+v", got.Reason)
	}

	j = mk()
	if err := r.Transition(ctx, j.ID, Cancelled, "by the user"); err != nil {
		t.Fatal(err)
	}
	if got, _ = r.Get(ctx, j.ID); got.Reason.Code != ReasonCancelled {
		t.Errorf("cancelled job reason = %+v", got.Reason)
	}
}
