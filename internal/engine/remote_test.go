package engine

import (
	"bytes"
	"context"
	"fmt"
	"math/rand"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/backup/remote"
	"github.com/piwi3910/gonzbd/internal/backup/remote/remotetest"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/remotedl"
)

// fakeRemote is one in-process server of a protocol, with the way to put files on it.
type fakeRemote struct {
	src  remotedl.Source
	put  func(rel string, data []byte)
	link func(rel string) bool // a symbolic link to a folder outside the root on the server's disk; false when the protocol has none
	// offsets says from which byte each read of the file began, where the server can tell.
	offsets func() []int64
	has     func(rel string) bool
}

func remoteData(n int, seed int64) []byte {
	b := make([]byte, n)
	rand.New(rand.NewSource(seed)).Read(b) //nolint:gosec // test data
	return b
}

// newFakeRemote starts a server for proto (ftp, sftp, webdav or s3) and returns a source for it.
func newFakeRemote(t *testing.T, proto string) *fakeRemote {
	t.Helper()
	base := t.TempDir()
	root := filepath.Join(base, "root")
	disk := func(rel string, data []byte) {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	f := &fakeRemote{src: remotedl.Source{Name: proto + " box", MaxParallel: 3}}
	f.link = func(rel string) bool {
		full := filepath.Join(root, filepath.FromSlash(rel))
		_ = os.MkdirAll(filepath.Dir(full), 0o750)
		return os.Symlink(filepath.Join(base, "outside"), full) == nil
	}
	f.has = func(rel string) bool {
		_, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
		return err == nil
	}
	switch proto {
	case "ftp":
		s := remotetest.StartFTP(t, base, false, false)
		f.src.Kind, f.src.Config = remote.KindFTP, remote.Config{Host: "127.0.0.1", Port: s.Port(), Username: "gonzbd", Path: "/root"}
		f.src.Secrets = remote.Secrets{Password: "ftp-pass"}
		f.put, f.offsets = disk, s.RetrOffsets
	case "sftp":
		s := remotetest.StartSFTP(t, "pw", nil)
		host, port, _ := net.SplitHostPort(s.Addr)
		var p int
		_, _ = fmt.Sscan(port, &p)
		f.src.Kind, f.src.Config = remote.KindSFTP, remote.Config{Host: host, Port: p, Username: "gonzbd", Path: root, HostKey: s.Fingerprint}
		f.src.Secrets = remote.Secrets{Password: "pw"}
		f.put = disk
	case "webdav":
		s := remotetest.StartDAV(t, base, false)
		f.src.Kind, f.src.Config = remote.KindWebDAV, remote.Config{URL: s.URL + "/dav/root", Username: "gonzbd"}
		f.src.Secrets = remote.Secrets{Password: "dav-pass"}
		f.put = disk
		f.link = func(string) bool { return false } // WebDAV has no links: a server that resolves one serves its target
		f.offsets = func() []int64 { return rangeStarts(s.Ranges()) }
	case "s3":
		s := remotetest.StartS3(t, "bk", "AKIATEST")
		f.src.Kind, f.src.Config = remote.KindS3, remote.Config{Endpoint: s.URL, Bucket: "bk", PathStyle: true, AccessKey: "AKIATEST", Path: "in"}
		f.src.Secrets = remote.Secrets{SecretKey: "k"}
		f.put = func(rel string, data []byte) { s.Put("in/"+rel, data) }
		f.link = func(string) bool { return false }
		f.offsets = func() []int64 { return rangeStarts(s.Ranges()) }
		f.has = func(rel string) bool { return s.Has("in/" + rel) }
	default:
		t.Fatal("unknown protocol " + proto)
	}
	return f
}

func rangeStarts(rs []string) []int64 {
	var out []int64
	for _, r := range rs {
		var n int64
		if _, err := fmt.Sscanf(r, "bytes=%d-", &n); err != nil {
			n = 0
		}
		out = append(out, n)
	}
	return out
}

func (v *env) remoteDownloader(mod func(*remotedl.Options)) (*remotedl.Downloader, *remotedl.Sources) {
	srcs := remotedl.NewSources(v.st)
	o := remotedl.Options{Store: v.st, Jobs: v.repo, Sources: srcs, Backoff: time.Millisecond}
	if mod != nil {
		mod(&o)
	}
	return remotedl.New(o), srcs
}

func (v *env) submitRemote(name, sourceID, path string, del bool) job.Job {
	v.t.Helper()
	js, err := v.repo.SubmitBatch(context.Background(), []job.NewJob{{Name: name, Kind: job.KindRemote, Remote: &job.RemoteSource{SourceID: sourceID, Path: path, DeleteRemote: del}}})
	if err != nil {
		v.t.Fatal(err)
	}
	return js[0]
}

func readTree(t *testing.T, root string) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		b, err := os.ReadFile(p) //nolint:gosec // test path
		if err != nil {
			t.Fatal(err)
		}
		out[filepath.ToSlash(rel)] = b
		return nil
	})
	return out
}

var protocols = []string{"ftp", "sftp", "webdav", "s3"}

// TestRemoteFolderJob fails if a job of kind remote does not pull one file, or a whole folder with its
// subfolders, over each protocol and publish it like any other job; follows a symbolic link out of
// the folder; opens more connections to one source than its parallel limit (or never transfers in
// parallel); or publishes a file whose size on disk is not the size the server listed.
func TestRemoteFolderJob(t *testing.T) {
	for _, proto := range protocols {
		t.Run(proto, func(t *testing.T) {
			v := newEnv(t)
			f := newFakeRemote(t, proto)
			files := map[string][]byte{
				"Show/ep1.mkv":        remoteData(300_000, 1),
				"Show/ep2.mkv":        remoteData(250_000, 2),
				"Show/Subs/ep1.srt":   []byte("subtitle one"),
				"Show/Subs/ep2.srt":   []byte("subtitle two"),
				"Show/Extras/a/b.nfo": []byte("deep"),
				"Show/empty.txt":      {},
				"Single.bin":          remoteData(120_000, 3),
			}
			for rel, data := range files {
				f.put(rel, data)
			}
			f.put("../outside/secret.txt", []byte("not in the folder"))
			linked := f.link("Show/link")
			dl, srcs := v.remoteDownloader(nil)
			src := f.src
			if err := srcs.Save(context.Background(), &src); err != nil {
				t.Fatal(err)
			}
			folder := v.submitRemote("The Show", src.ID, "Show", false)
			single := v.submitRemote("Just One", src.ID, "Single.bin", false)
			v.start(v.engine(func(o *Options) { o.Remote = dl; o.MaxJobs = func() int { return 2 } }))
			for _, j := range []job.Job{folder, single} {
				if done := v.waitState(j.ID, wait, job.Completed, job.Failed); done.State != job.Completed {
					t.Fatalf("%s: state %s: %s", j.Name, done.State, done.Explanation)
				}
			}
			got := readTree(t, filepath.Join(v.comp, "The Show"))
			want := map[string][]byte{}
			for rel, data := range files {
				if after, ok := strings.CutPrefix(rel, "Show/"); ok {
					want[after] = data
				}
			}
			if len(got) != len(want) {
				names := func(m map[string][]byte) []string {
					var n []string
					for k := range m {
						n = append(n, k)
					}
					slices.Sort(n)
					return n
				}
				t.Fatalf("published %v, want %v (linked=%v)", names(got), names(want), linked)
			}
			for rel, data := range want {
				if !bytes.Equal(got[rel], data) {
					t.Errorf("%s differs (%d bytes, want %d)", rel, len(got[rel]), len(data))
				}
			}
			if b, err := os.ReadFile(filepath.Join(v.comp, "Just One", "Single.bin")); err != nil || !bytes.Equal(b, files["Single.bin"]) { //nolint:gosec // test path
				t.Errorf("the single file: %v", err)
			}
			if peak := dl.Peak(src.ID); peak < 2 || peak > 3 {
				t.Errorf("at most %d connections were open to the source at once, want between 2 (parallel) and its limit of 3", peak)
			}
			if dl.Bytes() != int64(sizeOf(files)) {
				t.Errorf("the protocol counted %d bytes, want %d", dl.Bytes(), sizeOf(files))
			}
			// Nothing is deleted on the server unless the job says so.
			for rel := range files {
				if !f.has(rel) {
					t.Errorf("%s was deleted on the server although the job does not ask for it", rel)
				}
			}
		})
	}

	t.Run("size is checked before publishing", func(t *testing.T) {
		v := newEnv(t)
		f := newFakeRemote(t, "ftp")
		f.put("Pack/a.bin", remoteData(100_000, 5))
		f.put("Pack/b.bin", remoteData(80_000, 6))
		var cut sync.Once
		dl, srcs := v.remoteDownloader(func(o *remotedl.Options) {
			// A file on disk that is not the size of the listed remote file, found after it was fetched.
			o.BeforeVerify = func(dir string) {
				cut.Do(func() { _ = os.Truncate(filepath.Join(dir, "a.bin"), 99_000) })
			}
		})
		src := f.src
		_ = srcs.Save(context.Background(), &src)
		j := v.submitRemote("Pack", src.ID, "Pack", false)
		var handed int
		v.start(v.engine(func(o *Options) {
			o.Remote = dl
			o.OnDownloaded = func(context.Context, string) { handed++ }
		}))
		done := v.waitState(j.ID, wait, job.Completed, job.Failed)
		if done.State != job.Failed || !strings.Contains(done.Explanation, "a.bin") {
			t.Fatalf("state %s (%s), want failed naming the file with the wrong size", done.State, done.Explanation)
		}
		if handed != 0 {
			t.Error("a download with a wrong size was handed on")
		}
		if entries, _ := os.ReadDir(v.comp); len(entries) != 0 {
			t.Errorf("something was published: %v", entries)
		}
	})

	t.Run("a missing path fails clearly", func(t *testing.T) {
		v := newEnv(t)
		f := newFakeRemote(t, "sftp")
		f.put("x.txt", []byte("x"))
		dl, srcs := v.remoteDownloader(nil)
		src := f.src
		_ = srcs.Save(context.Background(), &src)
		j := v.submitRemote("Gone", src.ID, "nothing/here", false)
		v.start(v.engine(func(o *Options) { o.Remote = dl }))
		done := v.waitState(j.ID, wait, job.Completed, job.Failed)
		if done.State != job.Failed || !strings.Contains(done.Explanation, "nothing/here") {
			t.Fatalf("state %s (%s), want failed naming the path", done.State, done.Explanation)
		}
	})
}

func sizeOf(files map[string][]byte) int {
	n := 0
	for _, d := range files {
		n += len(d)
	}
	return n
}

// TestRemoteResume fails if a remote job stopped in the middle of a file does not continue it after a
// restart from the bytes that were checkpointed (FTP REST, SFTP offset reads, WebDAV and S3 ranges),
// transfers them again, or ends up with a file that differs from the remote one.
func TestRemoteResume(t *testing.T) {
	for _, proto := range protocols {
		t.Run(proto, func(t *testing.T) {
			v := newEnv(t)
			f := newFakeRemote(t, proto)
			data := remoteData(2_000_000, 9)
			f.put("Big/one.bin", data)
			dl1, srcs := v.remoteDownloader(nil)
			src := f.src
			_ = srcs.Save(context.Background(), &src)
			j := v.submitRemote("Resumed", src.ID, "Big", false)
			stop := v.start(v.engine(func(o *Options) {
				o.Remote = dl1
				o.Limits = func() SpeedLimits { return SpeedLimits{Direct: 700_000} }
			}))
			var doneAtStop int64
			deadline := time.Now().Add(wait)
			for doneAtStop == 0 {
				_ = v.st.Read().QueryRow(`SELECT COALESCE(SUM(done), 0) FROM job_remote_files WHERE job_id = ?`, j.ID).Scan(&doneAtStop)
				if time.Now().After(deadline) {
					t.Fatal("no checkpoint was written")
				}
				time.Sleep(20 * time.Millisecond)
			}
			stop()
			if st := v.state(j.ID).State; st != job.Queued {
				t.Fatalf("after the shutdown the job is %s, want queued", st)
			}
			var checkpointed int64
			_ = v.st.Read().QueryRow(`SELECT COALESCE(SUM(done), 0) FROM job_remote_files WHERE job_id = ?`, j.ID).Scan(&checkpointed)
			if checkpointed <= 0 || checkpointed >= int64(len(data)) {
				t.Fatalf("checkpointed %d of %d bytes", checkpointed, len(data))
			}
			v.reopen()
			dl2, _ := v.remoteDownloader(nil)
			v.start(v.engine(func(o *Options) { o.Remote = dl2 }))
			done := v.waitState(j.ID, wait, job.Completed, job.Failed)
			if done.State != job.Completed {
				t.Fatalf("state %s: %s", done.State, done.Explanation)
			}
			got, err := os.ReadFile(filepath.Join(v.comp, "Resumed", "one.bin")) //nolint:gosec // test path
			if err != nil || !bytes.Equal(got, data) {
				t.Fatalf("the resumed file differs (%v)", err)
			}
			if rest := int64(len(data)) - checkpointed; dl2.Bytes() > rest {
				t.Errorf("after the restart %d bytes were transferred, but only %d were missing: the checkpointed part was fetched again", dl2.Bytes(), rest)
			}
			if f.offsets != nil {
				if offs := f.offsets(); len(offs) == 0 || offs[len(offs)-1] < checkpointed {
					t.Errorf("the last read began at %v, want the checkpoint of %d bytes or later", offs, checkpointed)
				}
			}
		})
	}

	t.Run("a file that changed on the server starts over", func(t *testing.T) {
		v := newEnv(t)
		f := newFakeRemote(t, "ftp")
		old := remoteData(1_500_000, 11)
		f.put("Moving/f.bin", old)
		dl1, srcs := v.remoteDownloader(nil)
		src := f.src
		_ = srcs.Save(context.Background(), &src)
		j := v.submitRemote("Changed", src.ID, "Moving", false)
		stop := v.start(v.engine(func(o *Options) {
			o.Remote = dl1
			o.Limits = func() SpeedLimits { return SpeedLimits{Direct: 700_000} }
		}))
		deadline := time.Now().Add(wait)
		for {
			var n int64
			_ = v.st.Read().QueryRow(`SELECT COALESCE(SUM(done), 0) FROM job_remote_files WHERE job_id = ?`, j.ID).Scan(&n)
			if n > 0 {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("no checkpoint was written")
			}
			time.Sleep(20 * time.Millisecond)
		}
		stop()
		fresh := remoteData(1_200_000, 12)
		f.put("Moving/f.bin", fresh)
		v.reopen()
		dl2, _ := v.remoteDownloader(nil)
		v.start(v.engine(func(o *Options) { o.Remote = dl2 }))
		done := v.waitState(j.ID, wait, job.Completed, job.Failed)
		if done.State != job.Completed {
			t.Fatalf("state %s: %s", done.State, done.Explanation)
		}
		got, _ := os.ReadFile(filepath.Join(v.comp, "Changed", "f.bin")) //nolint:gosec // test path
		if !bytes.Equal(got, fresh) {
			t.Fatalf("the published file is not the one now on the server (%d bytes, want %d)", len(got), len(fresh))
		}
	})
}
