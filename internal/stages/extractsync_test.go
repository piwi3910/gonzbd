package stages

import (
	"archive/zip"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/archive"
	"github.com/piwi3910/gonzbd/internal/storage"
)

type nopEmitter struct{}

func (nopEmitter) Progress(int64, int64, string) {}
func (nopEmitter) Log(string)                    {}

// TestExtractReportsFsyncedFilesAndPublishSkipsOnlyThose: the extract worker's
// outcome names the big files it fsynced with their stamps; after the main
// process adopts them, publishing fsyncs the files the worker did not report
// (the small one) and nothing else. Fails if the outcome stops carrying the
// stamps through the worker protocol (JSON), if adoption skips a path check or
// a stamp check, or if publish skips a file that was not reported.
func TestExtractReportsFsyncedFilesAndPublishSkipsOnlyThose(t *testing.T) {
	dir := t.TempDir()
	zp := filepath.Join(dir, "a.zip")
	zf, err := os.Create(zp) //nolint:gosec // test
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(zf)
	old := time.Now().Add(-time.Hour)
	for name, size := range map[string]int{"big.bin": 9 << 20, "small.txt": 100} {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store, Modified: old})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(make([]byte, size)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zf.Close(); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(dir, UnpackedDir)
	raw, _ := json.Marshal(map[string]string{"archive": zp, "dest": dest})
	out, err := extractHandler(context.Background(), raw, nopEmitter{})
	if err != nil {
		t.Fatal(err)
	}
	wire, err := json.Marshal(out) // as the worker protocol carries it
	if err != nil {
		t.Fatal(err)
	}
	var got ExtractOutcome
	if err := json.Unmarshal(wire, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Synced) != 1 || got.Synced[0].Path != "big.bin" {
		t.Fatalf("worker reported %+v, want only big.bin", got.Synced)
	}

	durable := storage.NewDurableSet()
	s := New(Options{Publish: storage.PublishOptions{Durable: durable}})
	bad := got.Synced[0]
	bad.Path = "../escape"
	s.adoptSynced(dest, append([]archive.Synced{bad}, got.Synced...))
	if durable.Len() != 1 {
		t.Fatalf("%d files remembered, want 1", durable.Len())
	}

	var mu sync.Mutex
	var synced []string
	o := storage.PublishOptions{
		Durable:  durable,
		SyncFile: func(p string) error { mu.Lock(); synced = append(synced, filepath.Base(p)); mu.Unlock(); return nil },
		SyncDir:  func(string) error { return nil },
	}
	if err := storage.SyncTree(context.Background(), dest, o); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(synced, []string{"small.txt"}) {
		t.Fatalf("publish fsynced %s, want only small.txt", strings.Join(synced, ","))
	}
}
