package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/nntptest"
	"github.com/piwi3910/gonzo/internal/worker"
)

// heldFile is the file these tests keep back. Its name sorts after the others
// on purpose, so its article is the last one the job asks for.
//
// A connection answers the requests pipelined on it in order. Gonzo pipelines
// a second request onto a connection that is already open before it dials
// another one, so on a slow runner (workers start apart) the article behind a
// held one waits with it for as long as the hold lasts. The finished files then
// never appear: the failure of TestHardLinkDuringDownload on ubuntu-24.04-arm.
// With the held article last, nothing is queued behind it.
const heldFile = "zz.held.mkv"

// heldIsLast reports whether file name is the last of rel in download order,
// which is the order of the NZB.
func heldIsLast(rel nntptest.Release, name string) bool {
	return len(rel.Files) > 0 && rel.Files[len(rel.Files)-1].Name == name
}

// holdRelease serves rel but keeps back the articles of the named file until
// release is called: the job stays in the download phase with the other files
// complete. The held file's articles are answered as missing instead when
// missing is true.
type holdRelease struct {
	news    *nntptest.Server
	release func()
}

func newHoldRelease(t *testing.T, rel nntptest.Release, held string, missing bool) holdRelease {
	t.Helper()
	if !heldIsLast(rel, held) {
		t.Fatalf("%s is not the last file of the release: an article pipelined behind a held one would be held with it", held)
	}
	hold := map[string]bool{}
	for _, id := range rel.IDs[held] {
		hold[id] = true
	}
	open := make(chan struct{})
	var once sync.Once
	arts := map[string][]byte{}
	for id, b := range rel.Articles {
		if !hold[id] {
			arts[id] = b
		}
	}
	news := nntptest.NewServer(t, nntptest.Options{Articles: arts, Username: "u", Password: "p",
		ArticleFunc: func(id string) ([]byte, bool) {
			if !hold[id] {
				return nil, false
			}
			if missing {
				return nil, false
			}
			<-open
			return rel.Articles[id], true
		}})
	rel2 := func() { once.Do(func() { close(open) }) }
	t.Cleanup(rel2)
	return holdRelease{news: news, release: rel2}
}

func hardLinkServe(t *testing.T, hr holdRelease) (*running, *client) {
	t.Helper()
	workerOptionsHook = func(o *worker.Options) {
		o.Exe, o.Env = os.Args[0], []string{"GONZO_TEST_AS_GONZO=1"}
	}
	t.Cleanup(func() { workerOptionsHook = nil })
	r, c := serveOn(t, hr.news)
	if code := c.json("PUT", "/api/v1/settings/postprocess", map[string]any{"hardlink": true}, nil); code != http.StatusOK {
		t.Fatalf("switching hard links on = %d", code)
	}
	return r, c
}

func hardLinkRelease() nntptest.Release {
	return nntptest.ReleaseFromFiles("Hard.Link.Rel", map[string][]byte{
		"movie.mkv":    randBytes(1, 90000),
		"movie.nfo":    []byte("a release note\n"),
		"movie.sub.en": randBytes(2, 3000),
		heldFile:       randBytes(3, 120000),
	})
}

// outputEntries lists the folders in the complete directory.
func completeEntries(r *running) []string {
	ents, _ := os.ReadDir(filepath.Join(r.dir, "complete"))
	var out []string
	for _, e := range ents {
		out = append(out, e.Name())
	}
	return out
}

// TestHardLinkDuringDownload: GONZBD-188. With the switch on and both folders
// on one filesystem, a file that is complete and verified appears in the
// job's output folder while the rest still downloads, as a hard link to the
// job's own copy (the same inode). The publish keeps those links: the output
// folder is the one that was there, and the linked files are still the same
// inodes afterwards. Fails if nothing is linked before the job finishes, a
// file that is still downloading is linked, the link is a copy, or the final
// publish replaces the linked files.
func TestHardLinkDuringDownload(t *testing.T) {
	rel := hardLinkRelease()
	hr := newHoldRelease(t, rel, heldFile, false)
	r, c := hardLinkServe(t, hr)
	id := submitNZB(c, "Hard.Link.Rel", rel.NZB)

	var out string
	waitFor(t, "the finished files in the output folder", 30*time.Second, func() bool {
		es := completeEntries(r)
		if len(es) != 1 {
			return false
		}
		out = filepath.Join(r.dir, "complete", es[0])
		for _, n := range []string{"movie.mkv", "movie.nfo", "movie.sub.en"} {
			if _, err := os.Lstat(filepath.Join(out, n)); err != nil {
				return false
			}
		}
		return true
	})
	if _, err := os.Lstat(filepath.Join(out, heldFile)); err == nil {
		t.Fatal("a file that is still downloading was linked")
	}
	var d struct {
		Job struct {
			State string `json:"state"`
		} `json:"job"`
	}
	c.do("GET", "/api/v1/jobs/"+id, "", nil, &d)
	if d.Job.State != "downloading" {
		t.Fatalf("state %s while the last file is held back, want downloading", d.Job.State)
	}
	own := map[string]os.FileInfo{}
	for _, n := range []string{"movie.mkv", "movie.nfo", "movie.sub.en"} {
		mine, err := os.Stat(filepath.Join(r.dir, "incomplete", id, n))
		if err != nil {
			t.Fatal(err)
		}
		linked, err := os.Stat(filepath.Join(out, n))
		if err != nil {
			t.Fatal(err)
		}
		if !os.SameFile(mine, linked) {
			t.Fatalf("%s in the output folder is not a hard link to the job's file", n)
		}
		own[n] = linked
	}

	hr.release()
	if state, why := waitTerminal(t, c, id); state != "completed" {
		t.Fatalf("job %s: %s\nlogs:\n%s", state, why, r.logs)
	}
	if es := completeEntries(r); len(es) != 1 || filepath.Join(r.dir, "complete", es[0]) != out {
		t.Fatalf("the output moved: %v, was %s", es, out)
	}
	for n, before := range own {
		after, err := os.Stat(filepath.Join(out, n))
		if err != nil || !os.SameFile(before, after) {
			t.Fatalf("%s was replaced by the publish (%v)", n, err)
		}
	}
	for _, f := range rel.Files {
		got, err := os.ReadFile(filepath.Join(out, f.Name)) //nolint:gosec // test temp dir
		if err != nil || string(got) != string(f.Data) {
			t.Fatalf("%s in the output differs (%v)", f.Name, err)
		}
	}
	if ents, _ := os.ReadDir(out); len(ents) != len(rel.Files) {
		t.Fatalf("output holds %d entries, want %d", len(ents), len(rel.Files))
	}
	if _, err := os.Stat(filepath.Join(r.dir, "incomplete", id)); err == nil {
		t.Fatal("the job's own copy is still there after publication")
	}
}

// TestHardLinkRemovedOnFailure: GONZBD-188. When the job fails after files
// were linked, the links are removed from the output (and the folder gone
// with them, since Gonzo made it) while the job's own copy stays for a retry.
// A file somebody else put in the output folder is never removed. Fails if a
// link survives the failure, the job's file is lost, or the folder of another
// file is removed.
func TestHardLinkRemovedOnFailure(t *testing.T) {
	rel := hardLinkRelease()
	hr := newHoldRelease(t, rel, heldFile, true)
	r, c := hardLinkServe(t, hr)
	id := submitNZB(c, "Hard.Link.Rel", rel.NZB)
	if state, why := waitTerminal(t, c, id); state != "failed" {
		t.Fatalf("job %s (%s), want failed: a file is missing and there is no PAR2 data", state, why)
	}
	waitFor(t, "the links to be removed", 30*time.Second, func() bool { return len(completeEntries(r)) == 0 })
	for _, n := range []string{"movie.mkv", "movie.nfo", "movie.sub.en"} {
		if _, err := os.Stat(filepath.Join(r.dir, "incomplete", id, n)); err != nil {
			t.Fatalf("the job's own %s is gone: %v", n, err)
		}
	}
	// The note is logged after the folder is removed, so it can come a moment after the folder is gone.
	waitFor(t, "the log note about the removal", 30*time.Second, func() bool {
		return strings.Contains(r.logs.String(), "removed the early output links")
	})
}

// TestHeldFileIsLast: the file the hard-link tests hold back must be the last
// one of the release in download order, or the articles pipelined behind it on
// one connection are held back too and the job never shows its finished files
// (the flake of TestHardLinkDuringDownload on a slow runner). Fails if the
// fixture sorts the held file before another one.
func TestHeldFileIsLast(t *testing.T) {
	if !heldIsLast(hardLinkRelease(), heldFile) {
		t.Fatalf("%s does not sort after every other file of hardLinkRelease", heldFile)
	}
	early := nntptest.ReleaseFromFiles("Early", map[string][]byte{"later.mkv": randBytes(3, 1000), "movie.mkv": randBytes(1, 1000)})
	if heldIsLast(early, "later.mkv") {
		t.Fatal("heldIsLast accepts a held file that sorts first")
	}
}
