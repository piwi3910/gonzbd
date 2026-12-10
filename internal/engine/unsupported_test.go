package engine

import (
	"bytes"
	"html"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
	"github.com/piwi3910/gonzbd/internal/nzb"
)

// withArticles returns rel with articles replaced by mod's result for the
// chosen id (the other articles are shared, unchanged).
func withArticles(rel nntptest.Release, id string, mod func([]byte) []byte) map[string][]byte {
	out := make(map[string][]byte, len(rel.Articles))
	for k, v := range rel.Articles {
		out[k] = v
	}
	out[id] = mod(bytes.Clone(rel.Articles[id]))
	return out
}

// flipFirstDataByte changes the first encoded data byte of a single article
// to a plain character so size and structure survive and only the CRC breaks.
func flipFirstDataByte(b []byte) []byte {
	// Skip =ybegin and =ypart lines.
	i := 0
	for range 2 {
		i += bytes.IndexByte(b[i:], '\n') + 1
	}
	if b[i] == 'x' {
		b[i] = 'y'
	} else {
		b[i] = 'x'
	}
	return b
}

// completeDirEmpty reports whether nothing was published under dir.
func completeDirEmpty(t *testing.T, dir string) bool {
	t.Helper()
	ents, err := os.ReadDir(dir)
	if err != nil {
		return os.IsNotExist(err)
	}
	return len(ents) == 0
}

// TestUnsupportedInputsFailClearly: unsupported or corrupt inputs make the job
// fail with an explanation, and nothing is published to the complete dir.
func TestUnsupportedInputsFailClearly(t *testing.T) {
	// failsOn runs a one-server job over arts and requires state Failed with
	// the explanation containing want and nothing published.
	failsOn := func(t *testing.T, rel nntptest.Release, arts map[string][]byte, want string) {
		t.Helper()
		v := newEnv(t)
		srv := nntptest.NewServer(t, nntptest.Options{Articles: arts})
		v.servers.set(dl.Server{ID: "s1", Slots: 4, Fetcher: newConnFetcher(t, srv.Addr(), 4)})
		j := v.submit("bad", rel)
		v.start(v.engine(nil))
		d := v.waitState(j.ID, wait, job.Completed, job.Failed)
		if d.State != job.Failed {
			t.Fatalf("job %s (%q), want Failed", d.State, d.Explanation)
		}
		if !strings.Contains(d.Explanation, want) {
			t.Fatalf("explanation %q does not contain %q", d.Explanation, want)
		}
		if !completeDirEmpty(t, v.comp) {
			t.Fatalf("output published to %s despite the failure", v.comp)
		}
	}

	t.Run("nzb_skips_a_middle_segment", func(t *testing.T) {
		// Fails if: gaps in an NZB's segment numbering are published as a zero-filled hole.
		rel := smallRelease(36)
		rel.NZB = dropSegment(t, rel.NZB, false)
		failsOn(t, rel, rel.Articles, "lacks 1 segment")
	})
	t.Run("nzb_omits_the_last_segment", func(t *testing.T) {
		// Fails if: a file shorter than its =ybegin size is published.
		rel := smallRelease(37)
		rel.NZB = dropSegment(t, rel.NZB, true)
		failsOn(t, rel, rel.Articles, "not fully covered")
	})
	t.Run("crc_mismatch_on_only_server", func(t *testing.T) {
		// Fails if: the engine writes an article whose CRC check failed, or counts it as fetched.
		rel := smallRelease(31)
		id := sortedIDs(rel)[2]
		failsOn(t, rel, withArticles(rel, id, flipFirstDataByte), "1 of")
	})
	t.Run("uuencoded_article", func(t *testing.T) {
		// Fails if: non-yEnc article bodies are written into the output file.
		rel := smallRelease(32)
		id := sortedIDs(rel)[0]
		uu := func([]byte) []byte { return []byte("begin 644 a.bin\r\nM86)C9&5F9VAI:FMLUUUU\r\n`\r\nend\r\n") }
		failsOn(t, rel, withArticles(rel, id, uu), "could not be fetched")
	})
	t.Run("part_outside_declared_file_size", func(t *testing.T) {
		// Fails if: the engine trusts =ypart offsets without checking them against =ybegin size.
		rel := smallRelease(33)
		id := sortedIDs(rel)[1]
		shrink := func(b []byte) []byte {
			return regexp.MustCompile(` size=\d+ `).ReplaceAll(b, []byte(" size=1 "))
		}
		failsOn(t, rel, withArticles(rel, id, shrink), "could not be fetched")
	})
	t.Run("truncated_article", func(t *testing.T) {
		// Fails if: an article without =yend is accepted as complete.
		rel := smallRelease(34)
		id := sortedIDs(rel)[3]
		cut := func(b []byte) []byte { return b[:bytes.LastIndex(b[:len(b)/2], []byte("\r\n"))+2] }
		failsOn(t, rel, withArticles(rel, id, cut), "could not be fetched")
	})
	for name, nzbData := range map[string]string{
		"nzb_without_files":  `<nzb></nzb>`,
		"nzb_malformed_xml":  `<nzb><file>`,
		"nzb_is_rar_archive": "Rar!\x1a\x07\x00 not an nzb",
	} {
		t.Run(name, func(t *testing.T) {
			// Fails if: a job with an unsupported NZB starts downloading or is published.
			v := newEnv(t)
			j := v.submit("bad", nntptest.Release{NZB: []byte(nzbData)})
			v.start(v.engine(nil))
			d := v.waitState(j.ID, wait, job.Completed, job.Failed)
			if d.State != job.Failed || !strings.Contains(d.Explanation, "cannot start download") {
				t.Fatalf("job %s (%q), want Failed with cannot start download", d.State, d.Explanation)
			}
			if !completeDirEmpty(t, v.comp) {
				t.Fatalf("output published for an unsupported NZB")
			}
		})
	}

	t.Run("corrupt_article_is_refetched_from_fallback", func(t *testing.T) {
		// Fails if: a corrupt article is final on the first server instead of being tried on the next one.
		v := newEnv(t)
		rel := smallRelease(35)
		id := sortedIDs(rel)[2]
		primary := nntptest.NewServer(t, nntptest.Options{Articles: withArticles(rel, id, flipFirstDataByte)})
		fallback := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
		v.servers.set(
			dl.Server{ID: "primary", Slots: 4, Fetcher: newConnFetcher(t, primary.Addr(), 4)},
			dl.Server{ID: "fallback", Fallback: true, Slots: 4, Fetcher: newConnFetcher(t, fallback.Addr(), 4)},
		)
		j := v.submit("fb", rel)
		v.start(v.engine(nil))
		if d := v.waitState(j.ID, wait, job.Completed, job.Failed); d.State != job.Completed {
			t.Fatalf("job %s: %s", d.State, d.Explanation)
		}
		checkOutput(t, v.comp+"/fb", rel)
		if n := fallback.Stats().BodyRequests[id]; n != 1 {
			t.Fatalf("fallback asked for the corrupt article %d times, want 1", n)
		}
	})
}

// dropSegment removes one <segment> of the first multi-segment file from an
// NZB: its last one when last is set, else one from the middle.
func dropSegment(t *testing.T, raw []byte, last bool) []byte {
	t.Helper()
	nz, err := nzb.Parse(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range nz.Files {
		if len(f.Segments) < 3 {
			continue
		}
		seg := f.Segments[1]
		if last {
			seg = f.Segments[len(f.Segments)-1]
		}
		re := regexp.MustCompile(`<segment[^>]*>` + regexp.QuoteMeta(html.EscapeString(seg.MessageID)) + `</segment>\s*`)
		out := re.ReplaceAll(raw, nil)
		if bytes.Equal(out, raw) {
			t.Fatalf("segment %s not found in NZB", seg.MessageID)
		}
		return out
	}
	t.Fatal("no file with three or more segments")
	return nil
}
