package job

import (
	"context"
	"errors"
	"fmt"
	"syscall"
	"testing"
)

// TestFailureCodeRecorded fails if a code a stage passes is not stored with
// the failed job, is overridden by a guess from the message, survives a retry,
// or is not carried through wrapped errors.
func TestFailureCodeRecorded(t *testing.T) {
	ctx := context.Background()
	r, _ := newRepo(t)
	fail := func(name string, via func(id string) error) string {
		t.Helper()
		j, err := r.Create(ctx, NewJob{Name: name, NZB: []byte("<nzb/>")})
		if err != nil {
			t.Fatal(err)
		}
		for _, to := range []State{Queued, Downloading, Verifying, Extracting} {
			if err := r.Transition(ctx, j.ID, to, ""); err != nil {
				t.Fatal(err)
			}
		}
		if err := via(j.ID); err != nil {
			t.Fatal(err)
		}
		d, err := r.HistoryDetails(ctx, map[string]State{j.ID: Failed})
		if err != nil {
			t.Fatal(err)
		}
		return d[j.ID].Failure.Code
	}
	// The message says "password"; the recorded code wins over the text.
	if got := fail("a", func(id string) error {
		return r.Fail(ctx, id, CodeExtractFailed, "the archive password is wrong")
	}); got != "extract_failed" {
		t.Errorf("recorded code = %q, want extract_failed", got)
	}
	// Without a code, a failed job still gets the one its message gives.
	if got := fail("b", func(id string) error { return r.Transition(ctx, id, Failed, "no space left") }); got != "no_space" {
		t.Errorf("fallback code = %q, want no_space", got)
	}
	// An unknown code is stored as the generic one, never as free text.
	if got := fail("c", func(id string) error { return r.Fail(ctx, id, "made-up", "boom") }); got != "failed" {
		t.Errorf("unknown code = %q, want failed", got)
	}
	// A retry clears the code; it is recorded again on the next failure.
	j, _ := r.Create(ctx, NewJob{Name: "d", NZB: []byte("<nzb/>")})
	if err := r.Transition(ctx, j.ID, Queued, ""); err != nil {
		t.Fatal(err)
	}
	if err := r.Fail(ctx, j.ID, CodeArticlesMissing, "5 of 9 articles missing on all servers"); err != nil {
		t.Fatal(err)
	}
	if err := r.Transition(ctx, j.ID, Queued, ""); err != nil {
		t.Fatal(err)
	}
	var code string
	if err := r.s.Read().QueryRow(`SELECT failure_code FROM jobs WHERE id = ?`, j.ID).Scan(&code); err != nil || code != "" {
		t.Errorf("code after retry = %q, %v", code, err)
	}
	// Codes travel in the error chain, through wrapping.
	wrapped := fmt.Errorf("stage: %w", WithCode(CodePasswordRequired, errors.New("x")))
	if got := CodeOf(wrapped, CodeFailed); got != CodePasswordRequired {
		t.Errorf("CodeOf wrapped = %q", got)
	}
	if got := CodeOf(fmt.Errorf("write: %w", syscall.ENOSPC), CodeFailed); got != CodeNoSpace {
		t.Errorf("CodeOf ENOSPC = %q", got)
	}
	if got := CodeOf(errors.New("x"), CodePublishFailed); got != CodePublishFailed {
		t.Errorf("CodeOf fallback = %q", got)
	}
	// The history filter selects by the recorded code.
	k, _ := r.Create(ctx, NewJob{Name: "e", NZB: []byte("<nzb/>")})
	if err := r.Transition(ctx, k.ID, Queued, ""); err != nil {
		t.Fatal(err)
	}
	if err := r.Fail(ctx, k.ID, CodeFetchFailed, "fetching NZB: 404"); err != nil {
		t.Fatal(err)
	}
	got, total, err := r.ListHistory(ctx, HistoryFilter{Code: CodeFetchFailed})
	if err != nil || total != 1 || got[0].ID != k.ID {
		t.Fatalf("filter by code: %d %v %v", total, got, err)
	}
}
