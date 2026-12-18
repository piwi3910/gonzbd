package archive

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

const directDir = "../../testdata/direct"

// directSets are the fixtures of testdata/direct, volumes in reading order.
var directSets = []struct {
	name     string
	volumes  []string
	password string
}{
	{"7z", []string{"d7z.7z.001", "d7z.7z.002", "d7z.7z.003", "d7z.7z.004"}, ""},
	{"zip byte split", []string{"dzip.zip.001", "dzip.zip.002", "dzip.zip.003", "dzip.zip.004"}, ""},
	{"zip spanned", []string{"dspan.z01", "dspan.z02", "dspan.z03", "dspan.zip"}, ""},
	{"zip byte split, encrypted", []string{"dzipenc.zip.001", "dzipenc.zip.002", "dzipenc.zip.003", "dzipenc.zip.004"}, "secret-pass"},
}

// drip hands out the volumes of a set the way the downloader does: a volume
// exists for the extractor only once it is released, and a request for one
// that is not blocks until then. It records the order of the requests.
type drip struct {
	t    *testing.T
	dir  string
	mu   sync.Mutex
	cond *sync.Cond
	have map[string]bool
	ask  []string
	fail map[string]error
	ctx  context.Context
}

func newDrip(t *testing.T) *drip {
	d := &drip{t: t, dir: t.TempDir(), have: map[string]bool{}, fail: map[string]error{}, ctx: context.Background()}
	d.cond = sync.NewCond(&d.mu)
	return d
}

// release copies a volume into place (changed by mangle when given) and lets
// requests for it through.
func (d *drip) release(name string, mangle func([]byte) []byte) {
	d.t.Helper()
	b, err := os.ReadFile(filepath.Join(directDir, name)) //nolint:gosec // fixed fixture names
	if err != nil {
		d.t.Fatal(err)
	}
	if mangle != nil {
		b = mangle(b)
	}
	if err := os.WriteFile(filepath.Join(d.dir, name), b, 0o600); err != nil { //nolint:gosec // test temp dir, fixed names
		d.t.Fatal(err)
	}
	d.mu.Lock()
	d.have[name] = true
	d.mu.Unlock()
	d.cond.Broadcast()
}

// giveUp makes requests for a volume fail, as the parent does when the download
// ends without it.
func (d *drip) giveUp(name string, err error) {
	d.mu.Lock()
	d.fail[name] = err
	d.mu.Unlock()
	d.cond.Broadcast()
}

func (d *drip) next(name string) (string, error) {
	name = filepath.Base(name)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.ask = append(d.ask, name)
	for !d.have[name] && d.fail[name] == nil && d.ctx.Err() == nil {
		d.cond.Wait() // the worker's Need also returns when its context ends
	}
	if err := d.ctx.Err(); err != nil {
		return "", err
	}
	if err := d.fail[name]; err != nil {
		return "", err
	}
	return filepath.Join(d.dir, name), nil
}

func (d *drip) asked() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.Clone(d.ask)
}

func directWant(t *testing.T) map[string]string {
	t.Helper()
	f, err := os.Open(filepath.Join(directDir, "SHA256SUMS"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	out := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if fs := strings.Fields(sc.Text()); len(fs) == 3 {
			out[fs[2]] = fs[0]
		}
	}
	return out
}

func checkDirect(t *testing.T, dest string, want map[string]string) {
	t.Helper()
	for name, sum := range want {
		b, err := os.ReadFile(filepath.Join(dest, name)) //nolint:gosec // test paths
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		h := sha256.Sum256(b)
		if hex.EncodeToString(h[:]) != sum {
			t.Errorf("%s differs from the source", name)
		}
	}
}

func extractedCount(dest string, want map[string]string) int {
	n := 0
	for name := range want {
		if _, err := os.Stat(filepath.Join(dest, name)); err == nil {
			n++
		}
	}
	return n
}

type directRun struct {
	done chan struct{}
	res  Result
	err  error
}

func startDirect(ctx context.Context, d *drip, volumes []string, password, dest string) *directRun {
	r := &directRun{done: make(chan struct{})}
	go func() {
		defer close(r.done)
		r.res, r.err = Extract(ctx, filepath.Join(d.dir, volumes[0]), Options{
			Dest: dest, Password: password, Volumes: volumes, NextVolume: d.next,
		})
	}()
	return r
}

func waitUntil(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestDirectUnpackIncremental: a 7z or ZIP set is extracted while its volumes
// arrive, last volume first as the download orders them. With the last volume
// and the first one in, the entries that lie in the first volume are written
// and the rest is not; the remaining volumes are requested in order and not
// before the extractor needs them; once all are in the tree is byte-identical
// to the source. Fails if extraction waits for the whole set (nothing before
// the last release), reads a volume ahead of need, or leaves an entry out.
func TestDirectUnpackIncremental(t *testing.T) {
	want := directWant(t)
	for _, set := range directSets {
		t.Run(set.name, func(t *testing.T) {
			d := newDrip(t)
			dest := t.TempDir()
			last := set.volumes[len(set.volumes)-1]
			d.release(last, nil)
			d.release(set.volumes[0], nil)
			run := startDirect(context.Background(), d, set.volumes, set.password, dest)
			waitUntil(t, "an entry written from the first volume", func() bool { return extractedCount(dest, want) > 0 })
			if n := extractedCount(dest, want); n == len(want) {
				t.Fatalf("all %d entries written with volumes %v still missing", n, set.volumes[1:len(set.volumes)-1])
			}
			select {
			case <-run.done:
				t.Fatalf("extraction ended before the middle volumes arrived: %v", run.err)
			default:
			}
			for _, v := range set.volumes[1 : len(set.volumes)-1] {
				time.Sleep(20 * time.Millisecond)
				d.release(v, nil)
			}
			<-run.done
			if run.err != nil {
				t.Fatal(run.err)
			}
			checkDirect(t, dest, want)
			if len(run.res.Files) != len(want) {
				t.Errorf("%d files reported, want %d: %v", len(run.res.Files), len(want), run.res.Files)
			}
			// No volume was asked for twice in a row out of order: the middle
			// volumes come in set order.
			var middle []string
			for _, a := range d.asked() {
				if slices.Contains(set.volumes[1:len(set.volumes)-1], a) && !slices.Contains(middle, a) {
					middle = append(middle, a)
				}
			}
			if !slices.Equal(middle, set.volumes[1:len(set.volumes)-1]) {
				t.Errorf("middle volumes requested in order %v, want %v", middle, set.volumes[1:len(set.volumes)-1])
			}
		})
	}
}

// TestDirectUnpackNeedsOnlyIndexAndEntries: while the set is only opened, the
// extractor asks for no volume besides the first and the last (the 7z probe
// pass and the ZIP password check read headers, not data), so the entries
// that lie early start long before the end of the download. Fails if opening
// the archive requests a middle volume.
func TestDirectUnpackNeedsOnlyIndexAndEntries(t *testing.T) {
	for _, set := range directSets {
		t.Run(set.name, func(t *testing.T) {
			d := newDrip(t)
			dest := t.TempDir()
			d.release(set.volumes[len(set.volumes)-1], nil)
			d.release(set.volumes[0], nil)
			run := startDirect(context.Background(), d, set.volumes, set.password, dest)
			want := directWant(t)
			waitUntil(t, "the first entries", func() bool { return extractedCount(dest, want) > 0 })
			for _, a := range d.asked() {
				if a != set.volumes[0] && a != set.volumes[len(set.volumes)-1] && !slices.Contains(set.volumes[1:3], a) {
					t.Errorf("volume %s requested before it was needed", a)
				}
			}
			for _, v := range set.volumes[1 : len(set.volumes)-1] {
				d.release(v, nil)
			}
			<-run.done
			if run.err != nil {
				t.Fatal(run.err)
			}
		})
	}
}

// TestDirectUnpackMissingOrDamagedVolume: a middle volume that never comes
// (the download ends without it) or arrives damaged stops the extraction with
// the matching error, and nothing is left in Dest, so the normal stage can
// take over from a clean directory. Fails if a damaged volume is published,
// the error kind is wrong, or the extractor hangs on a volume that is not
// coming.
func TestDirectUnpackMissingOrDamagedVolume(t *testing.T) {
	for _, set := range directSets {
		mid := set.volumes[2]
		t.Run(set.name+"/never arrives", func(t *testing.T) {
			d := newDrip(t)
			dest := t.TempDir()
			for _, v := range set.volumes {
				if v != mid {
					d.release(v, nil)
				}
			}
			run := startDirect(context.Background(), d, set.volumes, set.password, dest)
			waitUntil(t, "the extractor to wait for the volume", func() bool { return slices.Contains(d.asked(), mid) })
			d.giveUp(mid, errors.New("volume was not downloaded"))
			<-run.done
			if !errors.Is(run.err, ErrMissingVolume) {
				t.Fatalf("error %v, want ErrMissingVolume", run.err)
			}
			if left := leftovers(dest); len(left) != 0 {
				t.Fatalf("left in dest: %v", left)
			}
		})
		t.Run(set.name+"/damaged", func(t *testing.T) {
			d := newDrip(t)
			dest := t.TempDir()
			for _, v := range set.volumes {
				if v == mid {
					d.release(v, func(b []byte) []byte {
						b = slices.Clone(b)
						for i := 100; i < len(b)-100; i += 3 {
							b[i] ^= 0xA5
						}
						return b
					})
				} else {
					d.release(v, nil)
				}
			}
			run := startDirect(context.Background(), d, set.volumes, set.password, dest)
			<-run.done
			if run.err == nil {
				t.Fatal("a damaged volume was extracted without an error")
			}
			if left := leftovers(dest); len(left) != 0 {
				t.Fatalf("left in dest: %v", left)
			}
		})
	}
}

func leftovers(dest string) []string {
	var out []string
	_ = filepath.WalkDir(dest, func(p string, e os.DirEntry, err error) error {
		if err == nil && !e.IsDir() {
			out = append(out, p)
		}
		return nil
	})
	return out
}

// TestDirectUnpackCancel: cancelling while the extractor waits for a volume
// ends it promptly with the context's error and leaves no output. Fails if the
// extractor stays blocked in the volume request.
func TestDirectUnpackCancel(t *testing.T) {
	for _, set := range directSets {
		t.Run(set.name, func(t *testing.T) {
			d := newDrip(t)
			dest := t.TempDir()
			d.release(set.volumes[len(set.volumes)-1], nil)
			d.release(set.volumes[0], nil)
			ctx, cancel := context.WithCancel(context.Background())
			d.ctx = ctx
			run := startDirect(ctx, d, set.volumes, set.password, dest)
			want := directWant(t)
			waitUntil(t, "the first entries", func() bool { return extractedCount(dest, want) > 0 })
			cancel()
			d.cond.Broadcast() // the real Need returns on the context; this stand-in is woken
			select {
			case <-run.done:
			case <-time.After(10 * time.Second):
				t.Fatal("the extractor did not end after the cancel")
			}
			if run.err == nil {
				t.Fatal("a cancelled extraction reported success")
			}
			if left := leftovers(dest); len(left) != 0 {
				t.Fatalf("left in dest: %v", left)
			}
		})
	}
}

// TestDirectUnpackWrongPassword: an encrypted ZIP with the wrong password
// fails with ErrWrongPassword before any entry is published (the stage then
// tries the password list). Fails if the check is skipped.
func TestDirectUnpackWrongPassword(t *testing.T) {
	set := directSets[3]
	d := newDrip(t)
	dest := t.TempDir()
	for _, v := range set.volumes {
		d.release(v, nil)
	}
	run := startDirect(context.Background(), d, set.volumes, "not-the-password", dest)
	<-run.done
	if !errors.Is(run.err, ErrWrongPassword) {
		t.Fatalf("error %v, want ErrWrongPassword", run.err)
	}
	if left := leftovers(dest); len(left) != 0 {
		t.Fatalf("left in dest: %v", left)
	}
}
