package main

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/cookiejar"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntptest"
	"github.com/piwi3910/gonzbd/internal/store"
	"github.com/piwi3910/gonzbd/internal/worker"
)

// installSlowWorker is called in a re-executed test binary acting as
// `gonzbd serve`. When GONZBD_TEST_SLOW_WORKER names a file, serve starts one
// long worker task under the supervisor after startup: a shell that ignores
// SIGTERM and has a descendant, so only a SIGKILL of the whole process group
// ends it. The shell writes "<shell pid> <descendant pid>" to the file.
func installSlowWorker() {
	file := os.Getenv("GONZBD_TEST_SLOW_WORKER")
	if file == "" {
		return
	}
	startedHook = func(a *app) {
		a.goRun(a.logger, "slow-worker", func() error {
			script := `trap '' TERM; sleep 1000 & echo "$$ $!" > '` + file + `.tmp' && mv '` + file + `.tmp' '` + file + `'; wait`
			_, err := a.sup.Run(a.ctx, worker.Task{Kind: "extract", Command: []string{"sh", "-c", script}})
			return err
		})
	}
}

// child is `gonzbd serve` running as a real subprocess (the test binary
// re-executed).
type child struct {
	cmd    *exec.Cmd
	addr   string
	dir    string
	logs   *syncBuffer
	exited chan error
}

func startChild(t *testing.T, extraEnv ...string) *child {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	dir := t.TempDir()
	cmd := exec.Command(os.Args[0], "serve") //nolint:gosec // re-exec of the test binary
	cmd.Env = append(os.Environ(),
		"GONZBD_TEST_AS_GONZBD=1",
		"GONZBD_LISTEN="+addr,
		"GONZBD_STATE_DIR="+dir+"/state",
		"GONZBD_TEMP_DIR="+dir+"/tmp",
		"GONZBD_INCOMPLETE_DIR="+dir+"/incomplete",
		"GONZBD_COMPLETE_DIR="+dir+"/complete",
	)
	cmd.Env = append(cmd.Env, extraEnv...)
	logs := &syncBuffer{}
	cmd.Stdout, cmd.Stderr = logs, logs
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	c := &child{cmd: cmd, addr: addr, dir: dir, logs: logs, exited: make(chan error, 1)}
	waited := make(chan struct{})
	go func() { c.exited <- cmd.Wait(); close(waited) }()
	t.Cleanup(func() {
		select {
		case <-waited:
		default:
			_ = cmd.Process.Kill()
			<-waited
		}
	})
	return c
}

// setupClient completes first-run setup and returns a signed-in client.
func setupClient(t *testing.T, addr string) *client {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	c := &client{t: t, base: "http://" + addr, hc: &http.Client{Jar: jar, Timeout: 10 * time.Second}}
	if code := c.json("POST", "/api/v1/auth/setup", map[string]string{"username": "admin", "password": "correct horse"}, nil); code >= 300 {
		t.Fatalf("setup = %d", code)
	}
	c.refreshCSRF()
	return c
}

func (c *client) refreshCSRF() {
	var sess struct {
		CSRFToken string `json:"csrfToken"`
	}
	c.do("GET", "/api/v1/auth/session", "", nil, &sess)
	c.csrf = sess.CSRFToken
}

func addNewsServer(t *testing.T, c *client, news *nntptest.Server) {
	t.Helper()
	host, portStr, _ := net.SplitHostPort(news.Addr())
	port, _ := strconv.Atoi(portStr)
	body := map[string]any{"name": "test", "host": host, "port": port, "username": "u", "password": "p",
		"max_conns": 1, "pipeline_depth": 1, "enabled": true, "role": "primary"}
	if code := c.json("POST", "/api/v1/servers", body, nil); code != http.StatusCreated && code != http.StatusOK {
		t.Fatalf("create server = %d", code)
	}
}

func jobState(c *client, id string) string {
	var d struct {
		Job struct {
			State string `json:"state"`
		} `json:"job"`
	}
	c.do("GET", "/api/v1/jobs/"+id, "", nil, &d)
	return d.Job.State
}

// groupGone reports whether no process of group pgid is running, waiting up
// to d. kill(-pgid, 0) cannot tell: it succeeds while a killed member is still
// a zombie that its new parent (init, or the test runner when it is PID 1 in
// a container) has not reaped yet, which is a matter of milliseconds and says
// nothing about whether the supervisor killed the group.
func groupGone(pgid int, d time.Duration) bool {
	for deadline := time.Now().Add(d); ; time.Sleep(50 * time.Millisecond) {
		out, err := exec.Command("ps", "-A", "-o", "pgid=,stat=").Output() //nolint:gosec // test helper
		if err != nil {
			return syscall.Kill(-pgid, 0) != nil
		}
		running := false
		for _, line := range strings.Split(string(out), "\n") {
			f := strings.Fields(line)
			if len(f) == 2 && f[0] == strconv.Itoa(pgid) && !strings.HasPrefix(f[1], "Z") {
				running = true
			}
		}
		if !running {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
	}
}

// jobBytesDone is how many bytes the job has downloaded, as the API reports.
func jobBytesDone(c *client, id string) int64 {
	var d struct {
		Detail struct {
			Progress struct {
				BytesDone int64 `json:"bytes_done"`
			} `json:"progress"`
		} `json:"detail"`
	}
	c.do("GET", "/api/v1/jobs/"+id, "", nil, &d)
	return d.Detail.Progress.BytesDone
}

// alive reports whether pid is a running process (a zombie awaiting its
// reaper counts as gone).
func alive(pid int) bool {
	if err := syscall.Kill(pid, 0); err != nil {
		return false
	}
	out, err := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output() //nolint:gosec // test helper
	if err != nil {
		return false
	}
	return !strings.HasPrefix(strings.TrimSpace(string(out)), "Z")
}

func slowRelease(name string, seed int64, articles int) nntptest.Release {
	return nntptest.GenerateRelease(seed, nntptest.ReleaseSpec{
		Name: name, Files: []nntptest.FileSpec{{Name: "a.bin", Size: articles * 100_000}}, ArticleSize: 100_000,
	})
}

// TestGracefulShutdownAndBackup covers GONZBD-88 and GONZBD-89.
//
//	sigterm: serve runs as a real subprocess with a download in progress and
//	a worker that ignores SIGTERM. After SIGTERM readiness turns false at
//	once, submissions are refused with 503 (upload and SAB API) while reads
//	still work, the process exits 0 within shutdown_timeout, the job's
//	progress is checkpointed in the database, and neither the worker nor its
//	descendant survives (SIGKILL of the process group).
//	backup: a backup taken through the CLI while a download is active
//	restores (offline, with the secrets warning) to a state in which the job
//	resumes and completes with byte-identical output.
//
// Fails if: readiness stays true after SIGTERM, intake keeps accepting jobs,
// the final checkpoint is skipped, a child process outlives the app, the
// backup is not a consistent snapshot, or restore loses jobs or credentials.
func TestGracefulShutdownAndBackup(t *testing.T) {
	t.Run("sigterm", func(t *testing.T) {
		rel := slowRelease("Slow.Release", 88, 80)
		news := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Username: "u", Password: "p", Latency: 150 * time.Millisecond})
		pidFile := filepath.Join(t.TempDir(), "worker.pids")
		ch := startChild(t, "GONZBD_SHUTDOWN_TIMEOUT=20s", "GONZBD_TEST_SLOW_WORKER="+pidFile,
			"GONZBD_API_KEY="+testMainKey, "GONZBD_NZB_KEY="+testNZBKey)
		waitFor(t, "ready", 20*time.Second, func() bool { return probe(ch.addr, "ready") == http.StatusOK })
		c := setupClient(t, ch.addr)
		addNewsServer(t, c, news)
		id := submitNZB(c, "Slow.Release", rel.NZB)
		waitFor(t, "downloading", 20*time.Second, func() bool { return jobState(c, id) == "downloading" })
		var pids []int
		waitFor(t, "slow worker started", 20*time.Second, func() bool {
			b, err := os.ReadFile(pidFile) //nolint:gosec // test temp path
			if err != nil {
				return false
			}
			pids = nil
			for _, f := range strings.Fields(string(b)) {
				n, _ := strconv.Atoi(f)
				pids = append(pids, n)
			}
			return len(pids) == 2
		})
		// Wait until the download has fetched something instead of sleeping for
		// a fixed time: on a loaded machine 1.5 s may pass before the first
		// article arrives, and then there is no segment to checkpoint.
		waitFor(t, "the first articles", 30*time.Second, func() bool { return jobBytesDone(c, id) > 0 })
		time.Sleep(300 * time.Millisecond)
		for _, p := range pids {
			if !alive(p) {
				t.Fatalf("worker pid %d not running before shutdown", p)
			}
		}

		began := time.Now()
		if err := ch.cmd.Process.Signal(syscall.SIGTERM); err != nil {
			t.Fatal(err)
		}
		// 88.2: readiness is false as soon as shutdown begins.
		waitFor(t, "readiness false", 3*time.Second, func() bool { return probe(ch.addr, "ready") == http.StatusServiceUnavailable })
		if got := probe(ch.addr, "live"); got != http.StatusOK {
			t.Errorf("live = %d during shutdown, want 200", got)
		}
		// 88.1: no new jobs while shutting down, by upload and by the SAB API.
		var mp bytes.Buffer
		w := multipart.NewWriter(&mp)
		fw, _ := w.CreateFormFile("nzb", "Late.Release.nzb")
		_, _ = fw.Write(rel.NZB)
		_ = w.Close()
		if code := c.do("POST", "/api/v1/jobs", w.FormDataContentType(), &mp, nil); code != http.StatusServiceUnavailable {
			t.Errorf("upload during shutdown = %d, want 503", code)
		}
		var sab bytes.Buffer
		sw := multipart.NewWriter(&sab)
		_ = sw.WriteField("mode", "addfile")
		_ = sw.WriteField("apikey", testNZBKey)
		sfw, _ := sw.CreateFormFile("name", "Late.nzb")
		_, _ = sfw.Write(rel.NZB)
		_ = sw.Close()
		resp, err := http.Post("http://"+ch.addr+"/sabnzbd/api", sw.FormDataContentType(), &sab) //nolint:noctx // test
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Errorf("SAB addfile during shutdown = %d, want 503", resp.StatusCode)
		}
		resp, err = http.Get("http://" + ch.addr + "/sabnzbd/api?mode=addurl&apikey=" + testNZBKey + "&name=http://example.invalid/x.nzb") //nolint:noctx // test
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Errorf("SAB addurl during shutdown = %d, want 503", resp.StatusCode)
		}
		if code := c.do("GET", "/api/v1/queue", "", nil, nil); code != http.StatusOK {
			t.Errorf("reading the queue during shutdown = %d, want 200", code)
		}

		select {
		case err := <-ch.exited:
			if err != nil {
				t.Fatalf("serve exited with %v; logs:\n%s", err, ch.logs)
			}
		case <-time.After(25 * time.Second):
			t.Fatalf("serve did not exit within the shutdown timeout; logs:\n%s", ch.logs)
		}
		if took := time.Since(began); took > 20*time.Second {
			t.Errorf("shutdown took %s, want within 20s", took)
		}
		for _, p := range pids {
			if alive(p) {
				t.Errorf("worker process %d survived the shutdown", p)
			}
		}
		if !groupGone(pids[0], 5*time.Second) {
			t.Errorf("process group %d still has running processes", pids[0])
		}
		logs := ch.logs.String()
		for _, want := range []string{"shutting down", "shutdown complete"} {
			if !strings.Contains(logs, want) {
				t.Errorf("logs lack %q:\n%s", want, logs)
			}
		}

		// Progress was checkpointed and the job is still in the database.
		st, err := store.Open(context.Background(), filepath.Join(ch.dir, "state", "gonzbd.db"))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = st.Close() }()
		var state string
		if err := st.Read().QueryRow(`SELECT state FROM jobs WHERE id = ?`, id).Scan(&state); err != nil {
			t.Fatal(err)
		}
		if state != "downloading" && state != "queued" {
			t.Errorf("job state after shutdown = %q, want downloading or queued", state)
		}
		var bitmap []byte
		if err := st.Read().QueryRow(`SELECT bitmap FROM download_files WHERE job_id = ?`, id).Scan(&bitmap); err != nil {
			t.Fatalf("no checkpoint for the job after shutdown: %v", err)
		}
		if len(bytes.Trim(bitmap, "\x00")) == 0 {
			t.Error("the checkpoint has no completed segments")
		}
	})

	t.Run("backup", func(t *testing.T) {
		rel := slowRelease("Backup.Release", 89, 30)
		news := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Username: "u", Password: "p", Latency: 100 * time.Millisecond})
		r := startServe(t, "GONZBD_API_KEY="+testMainKey)
		waitFor(t, "ready", 10*time.Second, func() bool { return probe(r.addr, "ready") == http.StatusOK })
		c := setupClient(t, r.addr)
		addNewsServer(t, c, news)
		id := submitNZB(c, "Backup.Release", rel.NZB)
		waitFor(t, "downloading", 20*time.Second, func() bool { return jobState(c, id) == "downloading" })
		time.Sleep(time.Second)

		state := filepath.Join(r.dir, "state")
		t.Setenv("GONZBD_STATE_DIR", state)
		t.Setenv("GONZBD_BACKUP_PASSWORD", "correct horse")
		t.Setenv("GONZBD_BACKUP_PASSPHRASE", "fake backup passphrase")
		archive := filepath.Join(t.TempDir(), "gonzbd-backup.tar.gz")
		var out, errb bytes.Buffer
		// Offline mode refuses while the instance runs.
		if code := run([]string{"backup", "-o", archive}, &out, &errb); code == 0 || !strings.Contains(errb.String(), "-url") {
			t.Fatalf("offline backup of a running instance: code=%d err=%q", code, errb.String())
		}
		out.Reset()
		errb.Reset()
		if code := run([]string{"backup", "-url", "http://" + r.addr, "-o", archive}, &out, &errb); code != 0 {
			t.Fatalf("online backup = %d: %s", code, errb.String())
		}
		if !strings.Contains(errb.String(), "encrypted") {
			t.Errorf("backup did not say its secrets are encrypted: %q", errb.String())
		}
		if fi, err := os.Stat(archive); err != nil || fi.Mode().Perm() != 0o600 {
			t.Errorf("archive mode: %v %v, want 0600", fi, err)
		}
		if st := jobState(c, id); st != "downloading" {
			t.Logf("job state at backup time was already %s", st)
		}
		waitTerminal(t, c, id)
		r.stop()

		// Restore into a fresh state directory, offline.
		fresh := filepath.Join(t.TempDir(), "state")
		t.Setenv("GONZBD_STATE_DIR", fresh)
		out.Reset()
		errb.Reset()
		if code := run([]string{"restore", archive}, &out, &errb); code != 0 {
			t.Fatalf("restore = %d: %s", code, errb.String())
		}
		st, err := store.Open(context.Background(), filepath.Join(fresh, "gonzbd.db"))
		if err != nil {
			t.Fatal(err)
		}
		checkRestored(t, st, id)
		_ = st.Close()

		// The restored state runs: the job resumes and finishes intact.
		r2 := startServe(t, "GONZBD_STATE_DIR="+fresh)
		waitFor(t, "ready", 10*time.Second, func() bool { return probe(r2.addr, "ready") == http.StatusOK })
		jar, _ := cookiejar.New(nil)
		c2 := &client{t: t, base: "http://" + r2.addr, hc: &http.Client{Jar: jar, Timeout: 10 * time.Second}}
		if code := c2.json("POST", "/api/v1/auth/login", map[string]string{"username": "admin", "password": "correct horse"}, nil); code != http.StatusOK {
			t.Fatalf("login with the restored credentials = %d", code)
		}
		c2.refreshCSRF()
		if s, why := waitTerminal(t, c2, id); s != "completed" {
			t.Fatalf("restored job ended %s: %s\nlogs:\n%s", s, why, r2.logs)
		}
		entries, _ := os.ReadDir(filepath.Join(r2.dir, "complete"))
		if len(entries) != 1 {
			t.Fatalf("complete dir has %d entries, want 1", len(entries))
		}
		got, err := os.ReadFile(filepath.Join(r2.dir, "complete", entries[0].Name(), "a.bin"))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, rel.Files[0].Data) {
			t.Error("output of the restored job differs from the posted data")
		}
	})
}

// checkRestored verifies the restored database is a consistent snapshot with
// settings, secrets and jobs, and that no signed-in session came along.
func checkRestored(t *testing.T, st *store.Store, jobID string) {
	t.Helper()
	q := func(query string, args ...any) (n int) {
		t.Helper()
		if err := st.Read().QueryRow(query, args...).Scan(&n); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		return n
	}
	if q(`SELECT COUNT(*) FROM jobs WHERE id = ?`, jobID) != 1 {
		t.Error("the job is missing from the backup")
	}
	if q(`SELECT COUNT(*) FROM servers WHERE password = 'p'`) != 1 {
		t.Error("the server and its password are missing from the backup")
	}
	if q(`SELECT COUNT(*) FROM api_keys WHERE key = ?`, testMainKey) != 1 {
		t.Error("the API key is missing from the backup")
	}
	if q(`SELECT COUNT(*) FROM users`) != 1 {
		t.Error("the admin user is missing from the backup")
	}
	if q(`SELECT COUNT(*) FROM auth_sessions`) != 0 {
		t.Error("signed-in sessions were carried into the backup")
	}
	rows, err := st.Read().Query(`PRAGMA foreign_key_check`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	if rows.Next() {
		t.Error("the restored database violates foreign keys")
	}
	// Every checkpoint row describes a job that exists.
	var orphans int
	if err := st.Read().QueryRow(`SELECT COUNT(*) FROM download_files WHERE job_id NOT IN (SELECT id FROM jobs)`).Scan(&orphans); err != nil && !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	if orphans != 0 {
		t.Errorf("%d checkpoint rows without a job", orphans)
	}
}
