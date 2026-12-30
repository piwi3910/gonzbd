package remotedl

import (
	"bytes"
	"context"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/backup/remote"
	"github.com/piwi3910/gonzo/internal/store"
)

// probeTree is a tree of a few files in memory.
type probeTree struct {
	files map[string][]byte // path -> data
	opens []string
}

func (p *probeTree) List(_ context.Context, dir string) ([]remote.TreeEntry, error) {
	seen := map[string]bool{}
	var out []remote.TreeEntry
	prefix := dir
	if prefix != "" {
		prefix += "/"
	}
	for f, d := range p.files {
		rest, ok := strings.CutPrefix(f, prefix)
		if !ok {
			continue
		}
		if i := strings.Index(rest, "/"); i >= 0 {
			if !seen[rest[:i]] {
				seen[rest[:i]] = true
				out = append(out, remote.TreeEntry{Name: rest[:i], Dir: true})
			}
			continue
		}
		out = append(out, remote.TreeEntry{Name: rest, Size: int64(len(d))})
	}
	return out, nil
}
func (p *probeTree) Stat(context.Context, string) (remote.TreeEntry, error) {
	return remote.TreeEntry{}, remote.ErrNotFound
}
func (p *probeTree) OpenAt(_ context.Context, name string, _ int64) (io.ReadCloser, error) {
	p.opens = append(p.opens, name)
	return io.NopCloser(bytes.NewReader(p.files[name])), nil
}
func (p *probeTree) Remove(context.Context, string) error { return errors.New("never") }
func (p *probeTree) Close() error                         { return nil }

func TestRemoteProbe(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "g.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	sources := NewSources(st)
	src := Source{Name: "Seedbox", Kind: remote.KindSFTP, MaxParallel: 1,
		Config: remote.Config{Host: "h.example", Username: "u"}, Secrets: remote.Secrets{Password: "hunter2hunter2"}}
	if err := sources.Save(ctx, &src); err != nil {
		t.Fatal(err)
	}
	tree := &probeTree{files: map[string][]byte{"small.bin": make([]byte, 10), "dir/big.bin": make([]byte, 300<<10)}}
	var openErr error
	d := New(Options{Store: st, Sources: sources, Open: func(context.Context, string, remote.Config, remote.Secrets, remote.Env) (remote.Tree, error) {
		return tree, openErr
	}})

	res, err := d.Probe(ctx, src.ID, 1<<20, 5*time.Second)
	if err != nil || res.Bytes != 300<<10 || res.Source != "Seedbox" || res.Capped || len(tree.opens) != 1 || tree.opens[0] != "dir/big.bin" {
		t.Fatalf("got %+v, %v, opened %v", res, err, tree.opens)
	}
	if d.Bytes() != 0 {
		t.Errorf("the statistics counted %d bytes", d.Bytes())
	}
	if res, err = d.Probe(ctx, src.ID, 100<<10, 5*time.Second); err != nil || res.Bytes != 100<<10 || !res.Capped {
		t.Fatalf("capped: %+v, %v", res, err)
	}
	if _, err := d.Probe(ctx, "rs_nope", 1<<20, time.Second); !errors.Is(err, ErrNoSource) {
		t.Fatalf("unknown source: %v", err)
	}
	// Jobs hold the one transfer the source allows: the test does not wait.
	s := d.sem(src)
	_ = s.tryAcquire()
	if _, err := d.Probe(ctx, src.ID, 1<<20, time.Second); !errors.Is(err, ErrBusy) {
		t.Fatalf("busy: %v", err)
	}
	s.release()
	// A secret never comes back in an error.
	openErr = errors.New("login with hunter2hunter2 failed")
	if _, err := d.Probe(ctx, src.ID, 1<<20, time.Second); err == nil || strings.Contains(err.Error(), "hunter2") {
		t.Fatalf("secret in error: %v", err)
	}
	openErr = nil
	tree.files = map[string][]byte{}
	if _, err := d.Probe(ctx, src.ID, 1<<20, time.Second); !errors.Is(err, ErrNoFile) {
		t.Fatalf("empty source: %v", err)
	}
}
