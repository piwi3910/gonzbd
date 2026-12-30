package main

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/stages"
	"github.com/piwi3910/gonzo/internal/unwanted"
)

const listRight = "secret-pass" // the password of the encrypted fixtures

// policyEnv is the real pipeline with a fixed policy.
func policyEnv(t *testing.T, pol stages.Policy) *ppEnv {
	t.Helper()
	return newPPEnv(t, func(o *stages.Options) {
		o.Policy = func(context.Context, job.Job) stages.Policy { return pol }
	})
}

func (e *ppEnv) failureCode(id string) string {
	e.t.Helper()
	var c string
	if err := e.st.Read().QueryRow(`SELECT failure_code FROM jobs WHERE id = ?`, id).Scan(&c); err != nil {
		e.t.Fatal(err)
	}
	return c
}

func noLeak(t *testing.T, e *ppEnv, j job.Job, got job.Job, secrets ...string) {
	t.Helper()
	for what, text := range map[string]string{"explanation": got.Explanation, "stage log": e.stageLog(j.ID, "extract"), "process log": e.logs.String()} {
		for _, s := range secrets {
			if strings.Contains(text, s) {
				t.Fatalf("the password %q leaked into the %s: %q", s, what, text)
			}
		}
	}
}

// TestPasswordListTried (story 174, criterion 2): a job with no password has the list
// tried in order after the job's own sources; the password that opens the
// archive is recorded on the job, an archive that needs none never touches the
// list, and no password reaches a log or the explanation.
// Fails if the list is not consulted, is tried out of order or past the entry
// that works, the opening password is not recorded, or a candidate is logged.
func TestPasswordListTried(t *testing.T) {
	t.Parallel() // its own store and supervisor: nothing shared with another test
	want := sums(t)
	for _, archive := range []string{"rar5-enc-data.rar", "rar5-enc-headers.rar", "rar4-enc-data.rar", "rar4-enc-headers.rar",
		"zip-encrypted.zip", "zip-zipcrypto-stored.zip", "zip-aes-128.zip", "zip-aes-256.zip"} {
		t.Run(archive, func(t *testing.T) {
			e := policyEnv(t, stages.Policy{Passwords: []string{"wrong one", "wrong two", listRight, "never reached"}, PasswordAttempts: 10, EncryptedAction: settings.EncryptedFail})
			j := e.addJob("List.Job", "", nil, fixtureFiles(t, archive))
			got := e.process(j)
			if got.State != job.Completed {
				t.Fatalf("state %s: %s", got.State, got.Explanation)
			}
			have := tree(t, e.output())
			for n, h := range want {
				if have[n] != h {
					t.Fatalf("%s differs or is missing (output %v)", n, names(have))
				}
			}
			if got.Password != listRight {
				t.Fatalf("the job's password is %q, want the one from the list", got.Password)
			}
			log := e.stageLog(j.ID, "extract")
			if !strings.Contains(log, "password 3 from the password list opened") || strings.Contains(log, "trying password 4") {
				t.Fatalf("the list was not tried in order up to the third entry:\n%s", log)
			}
			noLeak(t, e, j, got, "wrong one", "wrong two", listRight, "never reached")
		})
	}

	t.Run("the job's own password comes first", func(t *testing.T) {
		e := policyEnv(t, stages.Policy{Passwords: []string{"wrong one"}, PasswordAttempts: 10})
		j := e.addJob("Own.Pw", listRight, nil, fixtureFiles(t, "rar5-enc-data.rar"))
		if got := e.process(j); got.State != job.Completed || strings.Contains(e.stageLog(j.ID, "extract"), "from the password list") {
			t.Fatalf("state %s: %s\n%s", got.State, got.Explanation, e.stageLog(j.ID, "extract"))
		}
	})
	t.Run("a wrong password from the job's sources falls back to the list", func(t *testing.T) {
		e := policyEnv(t, stages.Policy{Passwords: []string{listRight}, PasswordAttempts: 10})
		j := e.addJob("Wrong.Name{{not it}}", "", nil, fixtureFiles(t, "rar5-enc-data.rar"))
		got := e.process(j)
		if got.State != job.Completed || got.Password != listRight {
			t.Fatalf("state %s password %q: %s", got.State, got.Password, got.Explanation)
		}
		noLeak(t, e, j, got, "not it")
	})
	t.Run("an archive without encryption never uses the list", func(t *testing.T) {
		e := policyEnv(t, stages.Policy{Passwords: []string{listRight}, PasswordAttempts: 10})
		j := e.addJob("Plain", "", nil, fixtureFiles(t, "rar5-single.rar"))
		if got := e.process(j); got.State != job.Completed || got.Password != "" || strings.Contains(e.stageLog(j.ID, "extract"), "password list") {
			t.Fatalf("state %s password %q", got.State, got.Password)
		}
	})
}

// TestPasswordListExhausted (story 174, criterion 3): trying stops after the configured
// number of attempts per archive, and a job no password opens fails with code
// encrypted_no_password, in words that name neither a password nor the list.
// Fails if more than the configured number is tried, an entry past the limit
// opens the archive, the failure code is another one, the job is retried, or
// a password reaches a log.
func TestPasswordListExhausted(t *testing.T) {
	t.Parallel() // its own store and supervisor: nothing shared with another test
	t.Run("the attempt limit", func(t *testing.T) {
		// The right password is third; only two attempts are allowed.
		e := policyEnv(t, stages.Policy{Passwords: []string{"wrong one", "wrong two", listRight}, PasswordAttempts: 2, EncryptedAction: settings.EncryptedFail})
		j := e.addJob("Limit", "", nil, fixtureFiles(t, "rar5-enc-data.rar"))
		got := e.process(j)
		if got.State != job.Failed || e.failureCode(j.ID) != "encrypted_no_password" {
			t.Fatalf("state %s code %q: %s", got.State, e.failureCode(j.ID), got.Explanation)
		}
		log := e.stageLog(j.ID, "extract")
		if strings.Contains(log, "trying password 3") || !strings.Contains(log, "trying password 2") || !strings.Contains(got.Explanation, "after 2 from the password list") {
			t.Fatalf("the limit of 2 was not kept:\n%s\n%s", got.Explanation, log)
		}
		if got.Password != "" {
			t.Fatalf("a password was recorded: %q", got.Password)
		}
		if n := e.attempts(j.ID, "extract"); n != 1 {
			t.Fatalf("extract attempts %d, want 1: nothing a retry changes", n)
		}
		noLeak(t, e, j, got, "wrong one", "wrong two", listRight)
		if _, err := os.Stat(filepath.Join(e.jobDir(j.ID), "rar5-enc-data.rar")); err != nil {
			t.Fatalf("source archive not kept: %v", err)
		}
	})
	t.Run("a list nothing in opens", func(t *testing.T) {
		e := policyEnv(t, stages.Policy{Passwords: []string{"nope-1", "nope-2"}, PasswordAttempts: 10, EncryptedAction: settings.EncryptedFail})
		j := e.addJob("None", "", nil, fixtureFiles(t, "rar4-enc-data.rar"))
		got := e.process(j)
		if got.State != job.Failed || e.failureCode(j.ID) != "encrypted_no_password" {
			t.Fatalf("state %s code %q: %s", got.State, e.failureCode(j.ID), got.Explanation)
		}
	})
	t.Run("no password and no list", func(t *testing.T) {
		e := policyEnv(t, stages.Policy{EncryptedAction: settings.EncryptedFail})
		j := e.addJob("Nothing", "", nil, fixtureFiles(t, "rar5-enc-data.rar"))
		got := e.process(j)
		if got.State != job.Failed || e.failureCode(j.ID) != "encrypted_no_password" || !strings.Contains(got.Explanation, "needs a password") {
			t.Fatalf("state %s code %q: %s", got.State, e.failureCode(j.ID), got.Explanation)
		}
	})
}

// TestEncryptedArchiveAction: GONZBD-176.2. What happens to an archive no
// password opens is the action of the job's category, else the global one:
// fail records encrypted_no_password, pause holds the job with the reason and
// resuming after a password was added extracts it, continue publishes the
// archive as it is.
// Fails if an action is not honoured, a category does not override the global
// default, the held job cannot be resumed to success, or continue drops the
// archive from the output.
func TestEncryptedArchiveAction(t *testing.T) {
	t.Parallel() // its own store and supervisor: nothing shared with another test
	t.Run("pause then resume with the password", func(t *testing.T) {
		e := policyEnv(t, stages.Policy{EncryptedAction: settings.EncryptedPause})
		j := e.addJob("Held", "", nil, fixtureFiles(t, "rar5-enc-data.rar"))
		got := e.process(j)
		if got.State != job.Paused || !strings.Contains(got.Explanation, "needs a password") || !strings.Contains(got.Explanation, "resume") {
			t.Fatalf("state %s: %s", got.State, got.Explanation)
		}
		if hold, _ := e.jobs.HoldOf(context.Background(), j.ID); hold != job.HoldEncrypted {
			t.Fatalf("hold = %q", hold)
		}
		if _, err := os.Stat(filepath.Join(e.jobDir(j.ID), "rar5-enc-data.rar")); err != nil {
			t.Fatalf("source archive not kept: %v", err)
		}
		// The user adds the password and resumes; the engine hands the job back.
		ctx := context.Background()
		pw := listRight
		if err := e.jobs.Update(ctx, j.ID, job.Update{Password: &pw}); err != nil {
			t.Fatal(err)
		}
		for _, to := range []job.State{job.Queued, job.Downloading} {
			if err := e.jobs.Transition(ctx, j.ID, to, ""); err != nil {
				t.Fatal(err)
			}
		}
		if got = e.process(j); got.State != job.Completed {
			t.Fatalf("after resume: state %s: %s", got.State, got.Explanation)
		}
	})
	t.Run("continue publishes the archive as it is", func(t *testing.T) {
		e := policyEnv(t, stages.Policy{EncryptedAction: "continue"})
		j := e.addJob("Kept", "", nil, fixtureFiles(t, "rar5-enc-data.rar"))
		got := e.process(j)
		if got.State != job.Completed {
			t.Fatalf("state %s: %s", got.State, got.Explanation)
		}
		have := tree(t, e.output())
		if len(have) != 1 || have["rar5-enc-data.rar"] == "" {
			t.Fatalf("output = %v, want the archive as it is", names(have))
		}
	})
	t.Run("continue with plain files next to the archive", func(t *testing.T) {
		e := policyEnv(t, stages.Policy{EncryptedAction: "continue"})
		files := fixtureFiles(t, "rar5-enc-data.rar")
		files["movie.nfo"] = []byte("info")
		j := e.addJob("Mixed", "", nil, files)
		if got := e.process(j); got.State != job.Completed {
			t.Fatalf("state %s: %s", got.State, got.Explanation)
		}
		if have := tree(t, e.output()); len(have) != 2 || have["movie.nfo"] == "" || have["rar5-enc-data.rar"] == "" {
			t.Fatalf("output = %v", names(have))
		}
	})
	t.Run("fail", func(t *testing.T) {
		e := policyEnv(t, stages.Policy{EncryptedAction: settings.EncryptedFail})
		j := e.addJob("Failed", "", nil, fixtureFiles(t, "rar5-enc-data.rar"))
		if got := e.process(j); got.State != job.Failed || e.failureCode(j.ID) != "encrypted_no_password" {
			t.Fatalf("state %s code %q", got.State, e.failureCode(j.ID))
		}
	})
	t.Run("a category overrides the global default", func(t *testing.T) {
		e := newPPEnv(t, nil)
		repo := categories.NewRepo(e.st)
		ctx := context.Background()
		if err := repo.Put(ctx, categories.Category{Name: "tv", PostProcess: categories.PPUnpackDelete, EncryptedAction: "continue"}); err != nil {
			t.Fatal(err)
		}
		if err := repo.Put(ctx, categories.Category{Name: "movies", PostProcess: categories.PPUnpackDelete}); err != nil {
			t.Fatal(err)
		}
		sets := settings.New(e.st)
		if err := sets.Set(ctx, settings.KeyEncryptedAction, "pause"); err != nil {
			t.Fatal(err)
		}
		pol := stagePolicy(repo, sets, slog.New(slog.NewTextHandler(e.logs, nil)))
		for cat, want := range map[string]string{"tv": "continue", "TV": "continue", "movies": "pause", "": "pause", "unknown": "pause"} {
			if got := pol(ctx, job.Job{Category: cat}).EncryptedAction; got != want {
				t.Errorf("category %q: action %q, want %q", cat, got, want)
			}
		}
		if err := sets.Set(ctx, settings.KeyEncryptedAction, "garbage"); err != nil {
			t.Fatal(err)
		}
		if got := pol(ctx, job.Job{Category: "movies"}).EncryptedAction; got != "fail" {
			t.Errorf("an unreadable global action gave %q, want fail", got)
		}
	})
}

// TestUnwantedExtensionsExtracted: GONZBD-176.1. After extraction every
// extracted file is checked again: a pause holds the job with the reason and
// resuming accepts the file, a fail records unwanted_extension, an allow list
// refuses what it does not name, and a job with no rules is untouched.
// Fails if the extracted files are not checked, the action is ignored, a
// resumed job is held again, or the reason does not name the file.
func TestUnwantedExtensionsExtracted(t *testing.T) {
	t.Parallel() // its own store and supervisor: nothing shared with another test
	block := func(action string) stages.Policy {
		return stages.Policy{Unwanted: unwanted.Rules{Mode: unwanted.ModeBlock, Extensions: []string{"sh"}, Action: action}}
	}
	t.Run("pause, then resume accepts it", func(t *testing.T) {
		e := policyEnv(t, block(unwanted.ActionPause))
		j := e.addJob("Unwanted.Pause", "", nil, fixtureFiles(t, "rar5-single.rar"))
		got := e.process(j)
		if got.State != job.Paused || !strings.Contains(got.Explanation, "run.sh") || !strings.Contains(got.Explanation, "block list") {
			t.Fatalf("state %s: %s", got.State, got.Explanation)
		}
		ctx := context.Background()
		if err := e.jobs.Resume(ctx, j.ID); err != nil {
			t.Fatal(err)
		}
		if err := e.jobs.Transition(ctx, j.ID, job.Downloading, ""); err != nil {
			t.Fatal(err)
		}
		if got = e.process(j); got.State != job.Completed {
			t.Fatalf("after resume: state %s: %s", got.State, got.Explanation)
		}
		if have := tree(t, e.output()); have["run.sh"] == "" {
			t.Fatalf("the accepted file is not in the output: %v", names(have))
		}
	})
	t.Run("fail", func(t *testing.T) {
		e := policyEnv(t, block(unwanted.ActionFail))
		j := e.addJob("Unwanted.Fail", "", nil, fixtureFiles(t, "rar5-single.rar"))
		got := e.process(j)
		if got.State != job.Failed || e.failureCode(j.ID) != "unwanted_extension" || !strings.Contains(got.Explanation, "run.sh") {
			t.Fatalf("state %s code %q: %s", got.State, e.failureCode(j.ID), got.Explanation)
		}
		if entries, _ := os.ReadDir(e.comp); len(entries) != 0 {
			t.Fatalf("a failed job published output: %v", entries)
		}
	})
	t.Run("allow list", func(t *testing.T) {
		e := policyEnv(t, stages.Policy{Unwanted: unwanted.Rules{Mode: unwanted.ModeAllow, Extensions: []string{"bin", "txt"}, Action: unwanted.ActionFail}})
		j := e.addJob("Unwanted.Allow", "", nil, fixtureFiles(t, "rar5-single.rar"))
		got := e.process(j)
		if got.State != job.Failed || !strings.Contains(got.Explanation, "allow list") {
			t.Fatalf("state %s: %s", got.State, got.Explanation)
		}
	})
	t.Run("a wildcard", func(t *testing.T) {
		p := stages.Policy{Unwanted: unwanted.Rules{Mode: unwanted.ModeBlock, Extensions: []string{"s?"}, Action: unwanted.ActionFail}}
		e := policyEnv(t, p)
		j := e.addJob("Unwanted.Wild", "", nil, fixtureFiles(t, "rar5-single.rar"))
		if got := e.process(j); got.State != job.Failed {
			t.Fatalf("state %s: %s", got.State, got.Explanation)
		}
	})
	t.Run("no rules", func(t *testing.T) {
		e := policyEnv(t, stages.Policy{})
		j := e.addJob("Unwanted.None", "", nil, fixtureFiles(t, "rar5-single.rar"))
		if got := e.process(j); got.State != job.Completed {
			t.Fatalf("state %s: %s", got.State, got.Explanation)
		}
	})
}
