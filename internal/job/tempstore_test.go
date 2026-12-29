package job

import (
	"context"
	"fmt"
	"testing"
)

// TestSubmitTorrentNeedsNoTempDir: the image runs with a read-only root filesystem and no tmpfs, so
// none of the places SQLite looks for a temporary file (SQLITE_TMPDIR, TMPDIR, /var/tmp, /usr/tmp,
// /tmp, the working directory) can be written. A torrent added by a client (Sonarr, Radarr) whose
// row outgrew a page failed with "disk I/O error: permission denied": recording the client is an
// INSERT ... SELECT with an upsert, which SQLite gave a statement journal in a temporary file.
//
// The test points the two variables at a directory that does not exist, so it fails before the fix
// wherever the other places are not writable too: run it in a container with --read-only and a
// read-only working directory (the store test TestEveryConnectionKeepsTempFilesInMemory guards the
// cause on any machine).
func TestSubmitTorrentNeedsNoTempDir(t *testing.T) {
	r, _ := newRepo(t)
	t.Setenv("SQLITE_TMPDIR", "/nonexistent")
	t.Setenv("TMPDIR", "/nonexistent")

	files := make([]TorrentFileInfo, 700)
	for i := range files {
		files[i] = TorrentFileInfo{Index: i, Path: fmt.Sprintf("Season 01/BDMV/STREAM/%05d.m2ts", i), Size: 1 << 30}
	}
	_, err := r.SubmitBatch(context.Background(), []NewJob{{
		Name: "season pack", Category: "tv", Kind: KindTorrent, NZBHash: "torrent:abc", ViaAPI: true, Client: "Sonarr",
		Torrent: &TorrentSource{Input: TorrentFile, Torrent: make([]byte, 40<<10), InfoHash: "abc", Files: files},
	}})
	if err != nil {
		t.Fatalf("submit of a %d-file torrent with no writable temp directory: %v", len(files), err)
	}
}
