// Command crash is the kill -9 durability harness for GONZBD-5.
//
// The parent starts a copy of itself as a child (selected by an environment
// variable), lets it submit jobs through the real job.Repo path and write
// checkpoint-shaped batches into download_files, kills it with SIGKILL at a
// random moment, then reopens the database and checks that
//
//   - every job the child printed as acknowledged ("ACK <id>", printed only
//     after Create/SubmitBatch returned) is present, and
//   - the last checkpoint the child printed ("CKPT <seq>", printed only after
//     the commit) is present, and all of its rows agree (no torn batch), and
//   - the database opens and PRAGMA integrity_check says ok.
//
// SIGKILL of the process does not discard data that already reached the OS
// page cache, so this tests process-crash durability, not power loss. See
// docs/spikes/sqlite-durability.md.
//
// Usage: go run ./test/crash -iterations 1000 -mode NORMAL
package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	mrand "math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/store"
)

const (
	childEnv = "GONZBD_CRASH_CHILD"
	dbEnv    = "GONZBD_CRASH_DB"
	modeEnv  = "GONZBD_CRASH_MODE"

	ckptRows    = 4    // rows per checkpoint transaction
	ckptBlob    = 1024 // bytes per bitmap blob
	nzbSize     = 2048 // bytes per submitted NZB payload
	resetEvery  = 100  // iterations per database before starting a fresh one
	childMaxRun = 60 * time.Second
)

func main() {
	if os.Getenv(childEnv) != "" {
		os.Exit(child())
	}
	os.Exit(parent(os.Args[1:], os.Stdout, os.Stderr))
}

// child submits jobs and checkpoints until it is killed.
func child() int {
	ctx, cancel := context.WithTimeout(context.Background(), childMaxRun)
	defer cancel()
	st, err := store.OpenWith(ctx, os.Getenv(dbEnv), store.Options{Synchronous: os.Getenv(modeEnv)})
	if err != nil {
		fmt.Fprintln(os.Stderr, "child: open:", err)
		return 2
	}
	repo := job.NewRepo(st)
	// ack is the model of "acknowledged to the client": it runs strictly after
	// the durable write returned. os.Stdout is unbuffered, so the line is in
	// the pipe when Fprintf returns.
	ack := func(id string) { fmt.Fprintf(os.Stdout, "ACK %s\n", id) }

	first, err := repo.Create(ctx, newJob("ckpt-owner"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "child: create:", err)
		return 2
	}
	ack(first.ID) // by convention the first ACK is the checkpoint owner job
	var seq uint64
	for n := 0; ; n++ {
		if n%4 == 3 {
			js, err := repo.SubmitBatch(ctx, []job.NewJob{newJob("b0"), newJob("b1"), newJob("b2")})
			if err != nil {
				fmt.Fprintln(os.Stderr, "child: submit batch:", err)
				return 2
			}
			for _, j := range js {
				ack(j.ID)
			}
		} else {
			j, err := repo.Create(ctx, newJob("single"))
			if err != nil {
				fmt.Fprintln(os.Stderr, "child: create:", err)
				return 2
			}
			ack(j.ID)
		}
		seq++
		if err := writeCheckpoint(ctx, st, first.ID, seq); err != nil {
			fmt.Fprintln(os.Stderr, "child: checkpoint:", err)
			return 2
		}
		fmt.Fprintf(os.Stdout, "CKPT %d\n", seq)
	}
}

func newJob(name string) job.NewJob {
	nzb := make([]byte, nzbSize)
	_, _ = rand.Read(nzb) // incompressible: gzip must not shrink the write
	return job.NewJob{Name: name, Category: "tv", Bytes: 1 << 30, NZB: nzb}
}

// writeCheckpoint upserts ckptRows rows shaped like the engine's checkpoint
// flush (download_files, one bitmap blob each). The blob starts with seq so
// the parent can tell which checkpoint it holds.
func writeCheckpoint(ctx context.Context, st *store.Store, jobID string, seq uint64) error {
	return writeCheckpointRows(ctx, st, jobID, seq, ckptRows)
}

func writeCheckpointRows(ctx context.Context, st *store.Store, jobID string, seq uint64, n int) error {
	blob := make([]byte, ckptBlob)
	_, _ = rand.Read(blob)
	binary.BigEndian.PutUint64(blob, seq)
	now := time.Now().UTC().Format(time.RFC3339Nano)
	return st.Tx(ctx, func(tx *sql.Tx) error {
		for i := range n {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO download_files(job_id, idx, name, size, total_segments, bitmap, updated_at)
				 VALUES (?, ?, ?, ?, ?, ?, ?)
				 ON CONFLICT(job_id, idx) DO UPDATE SET
				   name = excluded.name, size = excluded.size, total_segments = excluded.total_segments,
				   bitmap = excluded.bitmap, updated_at = excluded.updated_at`,
				jobID, i, fmt.Sprintf("f%d.rar", i), 1<<20, ckptBlob*8, blob, now); err != nil {
				return err
			}
		}
		return nil
	})
}

// result is one mode's tally.
type result struct {
	Mode        string
	Iterations  int
	Acks        int    // acknowledged submissions seen across all iterations
	Ckpts       int    // iterations in which the child had printed a checkpoint
	LostAcks    int    // acknowledged submissions missing after the crash
	LostCkpts   int    // iterations whose last printed checkpoint was missing
	LostSeqs    uint64 // total sequence numbers rolled back across those iterations
	TornCkpts   int    // iterations where the checkpoint rows disagreed
	OpenErrors  int    // reopen failed
	IntegrityEr int    // integrity_check did not say ok
	ChildErrors int    // child died on its own before being killed
}

func (r result) bad() bool {
	return r.LostAcks+r.LostCkpts+r.TornCkpts+r.OpenErrors+r.IntegrityEr+r.ChildErrors > 0
}

func (r result) String() string {
	return fmt.Sprintf("mode=%s iterations=%d acks=%d ckpt-iterations=%d lost_acks=%d lost_ckpt_iterations=%d lost_ckpt_seqs=%d torn_ckpts=%d open_errors=%d integrity_errors=%d child_errors=%d",
		r.Mode, r.Iterations, r.Acks, r.Ckpts, r.LostAcks, r.LostCkpts, r.LostSeqs, r.TornCkpts, r.OpenErrors, r.IntegrityEr, r.ChildErrors)
}

func parent(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("crash", flag.ContinueOnError)
	fs.SetOutput(stderr)
	iters := fs.Int("iterations", 1000, "crash iterations")
	mode := fs.String("mode", "NORMAL", "synchronous mode: NORMAL or FULL")
	minMS := fs.Int("min-ms", 5, "earliest kill, ms after the first ACK")
	maxMS := fs.Int("max-ms", 300, "latest kill, ms after the first ACK")
	dir := fs.String("dir", "", "directory for the databases (default: a temp dir)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *minMS < 0 || *maxMS < *minMS {
		fmt.Fprintln(stderr, "crash: need 0 <= min-ms <= max-ms")
		return 2
	}
	if *dir == "" {
		d, err := os.MkdirTemp("", "gonzbd-crash-")
		if err != nil {
			fmt.Fprintln(stderr, "crash:", err)
			return 2
		}
		defer func() { _ = os.RemoveAll(d) }()
		*dir = d
	}
	res, err := run(*mode, *iters, time.Duration(*minMS)*time.Millisecond, time.Duration(*maxMS)*time.Millisecond, *dir, stderr)
	if err != nil {
		fmt.Fprintln(stderr, "crash:", err)
		return 2
	}
	fmt.Fprintln(stdout, res)
	if res.bad() {
		return 1
	}
	return 0
}

func run(mode string, iters int, minKill, maxKill time.Duration, dir string, log io.Writer) (result, error) {
	exe, err := os.Executable()
	if err != nil {
		return result{}, err
	}
	res := result{Mode: strings.ToUpper(mode)}
	dbPath := filepath.Join(dir, "crash.db")
	for i := 0; i < iters; i++ {
		if i%resetEvery == 0 {
			for _, suffix := range []string{"", "-wal", "-shm"} {
				_ = os.Remove(dbPath + suffix)
			}
		}
		delay := minKill
		if maxKill > minKill {
			delay += time.Duration(mrand.Int64N(int64(maxKill - minKill))) //nolint:gosec // kill jitter, not security-sensitive
		}
		acks, lastCkpt, childErr, err := runChild(exe, dbPath, mode, delay)
		if err != nil {
			return res, err
		}
		res.Iterations++
		res.Acks += len(acks)
		if childErr != "" {
			res.ChildErrors++
			fmt.Fprintf(log, "iteration %d: child failed: %s\n", i, childErr)
			continue
		}
		verify(&res, i, dbPath, acks, lastCkpt, log)
	}
	return res, nil
}

// runChild starts the child, waits for its first ACK, then SIGKILLs it after
// delay and returns everything it managed to print.
func runChild(exe, dbPath, mode string, delay time.Duration) (acks []string, lastCkpt uint64, childErr string, err error) {
	cmd := exec.Command(exe) //nolint:gosec // re-executes this binary
	cmd.Env = append(os.Environ(), childEnv+"=1", dbEnv+"="+dbPath, modeEnv+"="+mode)
	var stderrBuf strings.Builder
	cmd.Stderr = &stderrBuf
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, 0, "", err
	}
	if err := cmd.Start(); err != nil {
		return nil, 0, "", err
	}
	lines := make(chan string, 4096)
	go func() {
		sc := bufio.NewScanner(out)
		for sc.Scan() {
			lines <- sc.Text()
		}
		close(lines)
	}()
	var killTimer <-chan time.Time
	var killed bool
	kill := func() {
		if !killed {
			killed = true
			_ = cmd.Process.Kill() // SIGKILL
		}
	}
	// A child that never acks (crashed on its own) must not hang the harness.
	startTimeout := time.After(30 * time.Second)
loop:
	for {
		select {
		case l, ok := <-lines:
			if !ok {
				break loop
			}
			f := strings.Fields(l)
			if len(f) != 2 {
				continue
			}
			switch f[0] {
			case "ACK":
				if len(acks) == 0 {
					killTimer = time.After(delay)
				}
				acks = append(acks, f[1])
			case "CKPT":
				var s uint64
				if _, err := fmt.Sscan(f[1], &s); err == nil {
					lastCkpt = s
				}
			}
		case <-killTimer:
			kill()
			killTimer = nil
		case <-startTimeout:
			kill()
			startTimeout = nil
		}
	}
	waitErr := cmd.Wait()
	if !killed {
		// Reached EOF without our kill: the child exited by itself.
		return acks, lastCkpt, fmt.Sprintf("exited early: %v: %s", waitErr, strings.TrimSpace(stderrBuf.String())), nil
	}
	return acks, lastCkpt, "", nil
}

// verify reopens the database after the crash and checks the invariants.
func verify(res *result, iter int, dbPath string, acks []string, lastCkpt uint64, log io.Writer) {
	ctx := context.Background()
	st, err := store.Open(ctx, dbPath)
	if err != nil {
		res.OpenErrors++
		fmt.Fprintf(log, "iteration %d: reopen: %v\n", iter, err)
		return
	}
	defer func() { _ = st.Close() }()
	db := st.Read()

	var integrity string
	if err := db.QueryRowContext(ctx, `PRAGMA integrity_check`).Scan(&integrity); err != nil || integrity != "ok" {
		res.IntegrityEr++
		fmt.Fprintf(log, "iteration %d: integrity_check: %q %v\n", iter, integrity, err)
	}

	present := make(map[string]bool, len(acks))
	rows, err := db.QueryContext(ctx, `SELECT id FROM jobs`)
	if err != nil {
		res.OpenErrors++
		fmt.Fprintf(log, "iteration %d: list jobs: %v\n", iter, err)
		return
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err == nil {
			present[id] = true
		}
	}
	_ = rows.Close()
	for _, id := range acks {
		if !present[id] {
			res.LostAcks++
			fmt.Fprintf(log, "iteration %d: LOST ACK %s\n", iter, id)
		}
	}

	if lastCkpt == 0 || len(acks) == 0 {
		return
	}
	res.Ckpts++
	crows, err := db.QueryContext(ctx, `SELECT idx, bitmap FROM download_files WHERE job_id = ? ORDER BY idx`, acks[0])
	if err != nil {
		res.OpenErrors++
		fmt.Fprintf(log, "iteration %d: read checkpoint: %v\n", iter, err)
		return
	}
	var seqs []uint64
	for crows.Next() {
		var idx int
		var blob []byte
		if err := crows.Scan(&idx, &blob); err != nil || len(blob) != ckptBlob {
			seqs = append(seqs, 0)
			continue
		}
		seqs = append(seqs, binary.BigEndian.Uint64(blob))
	}
	_ = crows.Close()
	lo, hi := uint64(0), uint64(0)
	if len(seqs) == ckptRows {
		lo, hi = seqs[0], seqs[0]
		for _, s := range seqs {
			lo, hi = min(lo, s), max(hi, s)
		}
	}
	if len(seqs) != ckptRows || lo != hi {
		res.TornCkpts++
		fmt.Fprintf(log, "iteration %d: torn checkpoint rows %v\n", iter, seqs)
	}
	if lo < lastCkpt {
		res.LostCkpts++
		res.LostSeqs += lastCkpt - lo
		fmt.Fprintf(log, "iteration %d: LOST CHECKPOINT: printed %d, found %d\n", iter, lastCkpt, lo)
	}
}
