package intake

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/owner"
)

// fakeRemotes is the saved remote sources of a test: one source, "Seedbox", for ftp://seed.test.
type fakeRemotes struct{}

type codeErr struct{ code, msg string }

func (e *codeErr) Error() string     { return e.msg }
func (e *codeErr) ErrorCode() string { return e.code }

func (fakeRemotes) Match(_ context.Context, raw string) (string, string, error) {
	switch {
	case strings.Contains(raw, "hunter2"):
		return "", "", &codeErr{"remote_credentials_in_url", "the address carries a password: put the credentials in a remote source"}
	case strings.HasPrefix(raw, "ftp://seed.test/files/"):
		return "rs_seed", strings.TrimPrefix(raw, "ftp://seed.test/files/"), nil
	}
	return "", "", &codeErr{"remote_source_unknown", "no saved remote source is for that server"}
}

func (fakeRemotes) Describe(_ context.Context, id string) (string, error) {
	if id == "rs_seed" {
		return "Seedbox", nil
	}
	return "", &codeErr{"remote_source_unknown", "no such remote source"}
}

// TestRemoteKindOfURL fails if a pasted remote address does not become a job of kind remote that holds
// the saved source and the path and nothing of the address; if an address with a password, for a server
// without a saved source, or with no downloader configured is accepted (or stored); if a saved source and
// a path do not make a job; or if a path that leaves the source, or the same download twice, is accepted.
func TestRemoteKindOfURL(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t, func(o *Options) { o.Remote = fakeRemotes{} })

	t.Run("a pasted address maps to its source", func(t *testing.T) {
		ids, err := e.svc.Submit(ctx, Submission{URL: "ftp://seed.test/files/Show/ep1.mkv", Kind: KindAuto})
		if err != nil {
			t.Fatal(err)
		}
		j, err := e.jobs.Get(ctx, ids[0])
		if err != nil || j.Kind != job.KindRemote || j.Name != "ep1.mkv" {
			t.Fatalf("job %+v, %v", j, err)
		}
		rs, err := e.jobs.RemoteSource(ctx, j.ID)
		if err != nil || rs.SourceID != "rs_seed" || rs.Path != "Show/ep1.mkv" || rs.DeleteRemote {
			t.Fatalf("remote source %+v, %v", rs, err)
		}
		if strings.Contains(j.Source, "ftp://") {
			t.Errorf("the job's source %q repeats the address", j.Source)
		}
		if _, err := e.svc.Submit(ctx, Submission{URL: "ftp://seed.test/files/Show/ep1.mkv", Kind: KindAuto}); err == nil {
			t.Error("the same remote file was added twice")
		}
	})

	t.Run("a saved source and a path", func(t *testing.T) {
		ids, err := e.svc.Submit(ctx, Submission{Remote: &RemoteRef{SourceID: "rs_seed", Path: "Movies/A Film"}, Kind: SubmitRemote, Category: "movies"})
		if err != nil {
			t.Fatal(err)
		}
		j, _ := e.jobs.Get(ctx, ids[0])
		if j.Kind != job.KindRemote || j.Name != "A Film" || j.Category != "movies" {
			t.Fatalf("job %+v", j)
		}
		if _, err := e.svc.Submit(ctx, Submission{Remote: &RemoteRef{SourceID: "rs_seed", Path: "Movies/A Film"}, Kind: SubmitRemote}); err == nil {
			t.Error("the same path was added twice")
		}
		ids, err = e.svc.Submit(ctx, Submission{Remote: &RemoteRef{SourceID: "rs_seed"}, Kind: SubmitRemote, Name: "Everything"})
		if err != nil {
			t.Fatalf("the whole source: %v", err)
		}
		if j, _ := e.jobs.Get(ctx, ids[0]); j.Name != "Everything" {
			t.Errorf("name %q", j.Name)
		}
	})

	t.Run("refusals", func(t *testing.T) {
		for name, c := range map[string]struct {
			sub  Submission
			code string
		}{
			"password in the address": {Submission{URL: "ftp://me:hunter2@seed.test/files/a", Kind: KindAuto}, "remote_credentials_in_url"}, //nolint:gosec // a fake password in a test address
			"unknown server":          {Submission{URL: "sftp://nobody.test/a", Kind: KindAuto}, "remote_source_unknown"},
			"unknown source":          {Submission{Remote: &RemoteRef{SourceID: "rs_gone", Path: "a"}, Kind: SubmitRemote}, "remote_source_unknown"},
			"path leaves the source":  {Submission{Remote: &RemoteRef{SourceID: "rs_seed", Path: "../etc"}, Kind: SubmitRemote}, ""},
			"absolute path":           {Submission{Remote: &RemoteRef{SourceID: "rs_seed", Path: "/etc/passwd"}, Kind: SubmitRemote}, ""},
			"remote without a source": {Submission{Kind: SubmitRemote}, ""},
			"without a kind":          {Submission{URL: "ftp://seed.test/files/a"}, CodeKindNotSupported},
		} {
			_, err := e.svc.Submit(ctx, sub(c.sub))
			var in *InputError
			if !errors.As(err, &in) {
				t.Errorf("%s: %v, want a refusal", name, err)
				continue
			}
			if c.code != "" && in.Code != c.code {
				t.Errorf("%s: code %q, want %q", name, in.Code, c.code)
			}
			if strings.Contains(in.Error(), "hunter2") {
				t.Errorf("%s: the refusal repeats the password: %v", name, in)
			}
		}
	})

	t.Run("a user of the user role may not pull from an admin's sources", func(t *testing.T) {
		uctx := owner.With(ctx, owner.Actor{ID: 7, Scoped: true})
		for _, s := range []Submission{
			{URL: "ftp://seed.test/files/x", Kind: KindAuto},
			{Remote: &RemoteRef{SourceID: "rs_seed", Path: "x"}, Kind: SubmitRemote},
		} {
			_, err := e.svc.Submit(uctx, s)
			var in *InputError
			if !errors.As(err, &in) || !in.Forbidden {
				t.Errorf("%+v: %v, want a forbidden refusal", s, err)
			}
		}
	})

	t.Run("without a configured downloader a remote address is still not supported", func(t *testing.T) {
		bare := newEnv(t, nil)
		_, err := bare.svc.Submit(ctx, Submission{URL: "ftp://seed.test/files/a", Kind: KindAuto})
		var in *InputError
		if !errors.As(err, &in) || in.Code != CodeKindNotSupported {
			t.Errorf("got %v", err)
		}
	})
}

func sub(s Submission) Submission { return s }
