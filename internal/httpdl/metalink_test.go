package httpdl

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

const pieceLen = 128 << 10

func pieceSums(data []byte, n int) []string {
	var out []string
	for off := 0; off < len(data); off += n {
		s := sha256.Sum256(data[off:min(off+n, len(data))])
		out = append(out, hex.EncodeToString(s[:]))
	}
	return out
}

type testMirror struct {
	url  string
	prio int
}

// meta4 writes a Metalink 4.0 (RFC 5854) document for one file.
func meta4(name string, data []byte, withPieces bool, mirrors []testMirror) []byte {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<metalink xmlns="urn:ietf:params:xml:ns:metalink">` + "\n")
	fmt.Fprintf(&b, ` <file name=%q>`+"\n"+`  <size>%d</size>`+"\n", name, len(data))
	fmt.Fprintf(&b, `  <hash type="sha-256">%s</hash>`+"\n", sha256hex(data))
	if withPieces {
		fmt.Fprintf(&b, `  <pieces length="%d" type="sha-256">`+"\n", pieceLen)
		for _, p := range pieceSums(data, pieceLen) {
			fmt.Fprintf(&b, `   <hash>%s</hash>`+"\n", p)
		}
		b.WriteString("  </pieces>\n")
	}
	for _, m := range mirrors {
		fmt.Fprintf(&b, `  <url location="nl" priority="%d">%s</url>`+"\n", m.prio, m.url)
	}
	b.WriteString(" </file>\n</metalink>\n")
	return []byte(b.String())
}

func parseOne(t *testing.T, doc []byte) MetalinkFile {
	t.Helper()
	files, err := ParseMetalink(doc)
	if err != nil || len(files) != 1 {
		t.Fatalf("ParseMetalink: %v %v", files, err)
	}
	return files[0]
}

func (e *env) metaJob(f MetalinkFile) (job.Job, job.HTTPSource) {
	e.t.Helper()
	src, err := f.Source()
	if err != nil {
		e.t.Fatal(err)
	}
	js, err := e.jobs.SubmitBatch(context.Background(), []job.NewJob{{Name: f.Name, Kind: job.KindHTTP, HTTP: &src}})
	if err != nil {
		e.t.Fatal(err)
	}
	return js[0], src
}

func fileHits(fs *fileServer) int {
	n := 0
	for _, r := range fs.fileRequests() {
		if r.rng != "" {
			n++
		}
	}
	return n
}

// TestMetalinkMirrors fails if a Metalink (RFC 5854 or Metalink 3.0) is not read with its mirrors and
// their priorities, if the ranges of a file are not spread over the mirrors of the best priority, if
// a mirror that errors or serves wrong bytes is not dropped (its piece fetched again from another
// mirror), if a worse-priority mirror is used while a better one works, if the dropped mirrors are
// not remembered across a restart, or if a download whose mirrors all fail does not fail clearly.
func TestMetalinkMirrors(t *testing.T) {
	data := payload(2<<20+777, 11) // 17 pieces of 128 KiB
	bad := payload(len(data), 12)  // same size, wrong bytes

	t.Run("parse", func(t *testing.T) {
		f := parseOne(t, meta4("a b.iso", data, true, []testMirror{{"http://m2.example/f", 5}, {"http://m1.example/f", 1}, {"ftp://old.example/f", 2}}))
		if f.Name != "a b.iso" || f.Size != int64(len(data)) || len(f.Mirrors) != 2 {
			t.Fatalf("file = %+v", f)
		}
		if f.Mirrors[0].URL != "http://m1.example/f" || f.Mirrors[0].Priority != 1 || f.Mirrors[1].Priority != 5 {
			t.Errorf("mirrors are not ordered by priority: %+v", f.Mirrors)
		}
		if len(f.Skipped) != 1 || !strings.Contains(f.Skipped[0], "ftp") {
			t.Errorf("the ftp mirror must be skipped and said so: %v", f.Skipped)
		}
		if len(f.Pieces) != 17 || f.PieceLength != pieceLen || f.PieceType != "sha256" {
			t.Errorf("pieces = %d of %d (%s)", len(f.Pieces), f.PieceLength, f.PieceType)
		}

		v3 := `<?xml version="1.0"?><metalink version="3.0" xmlns="http://www.metalinker.org/"><files>
		  <file name="dir/sub/disk.iso"><size>10</size>
		   <verification><hash type="md5">` + strings.Repeat("a", 32) + `</hash><hash type="sha1">` + strings.Repeat("b", 40) + `</hash></verification>
		   <resources>
		    <url type="http" preference="50" location="de">http://low.example/disk.iso</url>
		    <url type="https" preference="100">https://high.example/disk.iso</url>
		    <url type="bittorrent" preference="100">http://t.example/disk.torrent</url>
		    <url type="ftp" preference="90">ftp://f.example/disk.iso</url>
		   </resources></file></files></metalink>`
		g := parseOne(t, []byte(v3))
		if g.Name != "disk.iso" || len(g.Mirrors) != 2 || g.Mirrors[0].URL != "https://high.example/disk.iso" || g.Mirrors[0].Priority >= g.Mirrors[1].Priority {
			t.Errorf("metalink 3.0 file = %+v (the higher preference must come first, as a lower priority number)", g)
		}
		if src, _ := g.Source(); src.Checksum != "sha1:"+strings.Repeat("b", 40) {
			t.Errorf("the checksum is %q, want the strongest supported (sha1 over md5)", src.Checksum)
		}
		if len(g.Skipped) != 2 {
			t.Errorf("the bittorrent and the ftp source must be skipped: %v", g.Skipped)
		}
	})

	newMirrors := func(t *testing.T) (a, b, c, d, spare *fileServer) {
		a = newFileServer(t, data, true)
		b = newFileServer(t, data, true)
		b.set(func() { b.delay = 40 * time.Millisecond }) // slow
		c = newFileServer(t, data, true)
		c.set(func() { c.status = 500 }) // errors
		d = newFileServer(t, bad, true)  // wrong bytes
		spare = newFileServer(t, data, true)
		return
	}

	t.Run("spread and drop", func(t *testing.T) {
		a, b, c, d, spare := newMirrors(t)
		e := newEnv(t, a)
		e.opt.PerHost = func() int { return 2 }
		doc := meta4("big.iso", data, true, []testMirror{{a.URL + "/file.bin", 1}, {b.URL + "/file.bin", 1}, {c.URL + "/file.bin", 1}, {d.URL + "/file.bin", 1}, {spare.URL + "/file.bin", 9}})
		f := parseOne(t, doc)
		j, src := e.metaJob(f)
		res, err := e.run(New(e.opt), j, src)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(readFile(t, res.Path), data) {
			t.Fatal("the downloaded file differs from the original: wrong bytes of a mirror reached the file")
		}
		if res.Name != "big.iso" || res.Verified != "sha256:"+sha256hex(data) {
			t.Errorf("result = %+v", res)
		}
		if fileHits(a) == 0 || fileHits(b) == 0 {
			t.Errorf("the ranges were not spread over the working mirrors: a=%d b=%d", fileHits(a), fileHits(b))
		}
		if n := len(c.fileRequests()); n == 0 || n > 12 {
			t.Errorf("the failing mirror was asked %d times: it must be tried, then dropped", n)
		}
		if n := len(d.fileRequests()); n == 0 || n > 6 {
			t.Errorf("the mirror with wrong bytes was asked %d times: it must be dropped once a piece fails", n)
		}
		if n := len(spare.fileRequests()); n != 0 {
			t.Errorf("a mirror of a worse priority was used (%d requests) while better ones worked", n)
		}
		st, err := loadState(context.Background(), e.st, j.ID)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(st.Dropped, "pieces") {
			t.Errorf("the mirror that served wrong bytes is not recorded as dropped: %q", st.Dropped)
		}

		// After a restart the mirror with wrong bytes is still dropped, and the verified pieces are not
		// fetched again.
		dBefore, aBefore := len(d.fileRequests()), len(a.fileRequests())
		if _, err := e.run(New(e.opt), j, src); err != nil {
			t.Fatal(err)
		}
		if len(d.fileRequests()) != dBefore {
			t.Error("a mirror dropped for wrong bytes was asked again after a restart")
		}
		if n := len(a.fileRequests()) - aBefore; n > 2 {
			t.Errorf("%d requests after the restart: the verified pieces were fetched again", n)
		}
	})

	t.Run("interrupted run resumes", func(t *testing.T) {
		a, _, _, d, _ := newMirrors(t)
		e := newEnv(t, a)
		e.opt.PerHost = func() int { return 2 }
		f := parseOne(t, meta4("big.iso", data, true, []testMirror{{d.URL + "/file.bin", 1}, {a.URL + "/file.bin", 2}}))
		j, src := e.metaJob(f)
		ctx, cancel := context.WithCancel(context.Background())
		var got atomic.Int64
		req := e.request(j, src)
		req.Throttle = func(ctx context.Context, n int64) error {
			if got.Add(n) > 1<<20 {
				cancel()
			}
			return ctx.Err()
		}
		if _, err := New(e.opt).Run(ctx, req); !errors.Is(err, context.Canceled) {
			t.Fatalf("the interrupted run ended with %v", err)
		}
		st, err := loadState(context.Background(), e.st, j.ID)
		if err != nil {
			t.Fatal(err)
		}
		done := 0
		for i := 0; i < len(st.Done)*8; i++ {
			if bitSet(st.Done, i) {
				done++
			}
		}
		if done == 0 || done >= 17 || !strings.Contains(st.Dropped, "pieces") {
			t.Fatalf("checkpoint: %d chunks verified, dropped = %q; want some pieces verified and the bad mirror recorded", done, st.Dropped)
		}
		dBefore, aBefore := len(d.fileRequests()), len(a.fileRequests())
		res, err := e.run(New(e.opt), j, src)
		if err != nil || !bytes.Equal(readFile(t, res.Path), data) {
			t.Fatalf("resume: %v", err)
		}
		if len(d.fileRequests()) != dBefore {
			t.Error("the dropped mirror was asked again after the restart")
		}
		if n := len(a.fileRequests()) - aBefore; n > 17-done+2 {
			t.Errorf("%d requests after the restart for %d missing chunks: verified pieces were fetched again", n, 17-done)
		}
	})

	t.Run("worse priority takes over", func(t *testing.T) {
		_, _, c, d, spare := newMirrors(t)
		e := newEnv(t, spare)
		f := parseOne(t, meta4("big.iso", data, true, []testMirror{{c.URL + "/file.bin", 1}, {d.URL + "/file.bin", 2}, {spare.URL + "/file.bin", 3}}))
		j, src := e.metaJob(f)
		res, err := e.run(New(e.opt), j, src)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(readFile(t, res.Path), data) || fileHits(spare) == 0 {
			t.Error("the last mirror did not deliver the file after the better ones were dropped")
		}
	})

	t.Run("every mirror fails", func(t *testing.T) {
		_, _, c, d, _ := newMirrors(t)
		e := newEnv(t, c)
		f := parseOne(t, meta4("big.iso", data, true, []testMirror{{c.URL + "/file.bin", 1}, {d.URL + "/file.bin", 1}}))
		j, src := e.metaJob(f)
		_, err := e.run(New(e.opt), j, src)
		var fe *FailError
		if !errors.As(err, &fe) || !strings.Contains(fe.Msg, "every mirror failed") {
			t.Fatalf("err = %v, want a clear failure that every mirror failed", err)
		}
		if !strings.Contains(fe.Msg, "500") || !strings.Contains(fe.Msg, "pieces") {
			t.Errorf("the failure %q does not say why each mirror was dropped", fe.Msg)
		}
	})
}

// TestMetalinkHashes fails if the hashes of a Metalink are not used the way its rules say: the
// strongest supported whole-file hash is verified, piece hashes are verified piece by piece, a
// Metalink whose hashes gonzbd cannot check is refused instead of downloaded unchecked, and a
// download that does not match is never published.
func TestMetalinkHashes(t *testing.T) {
	data := payload(600<<10, 21)
	bad := payload(len(data), 22)

	t.Run("strongest supported", func(t *testing.T) {
		doc := `<metalink xmlns="urn:ietf:params:xml:ns:metalink"><file name="x.bin"><size>3</size>
		 <hash type="md5">` + strings.Repeat("1", 32) + `</hash><hash type="sha-1">` + strings.Repeat("2", 40) + `</hash>
		 <hash type="sha-256">` + strings.Repeat("3", 64) + `</hash><hash type="sha-512">` + strings.Repeat("4", 128) + `</hash><hash type="sha3-256">` + strings.Repeat("5", 64) + `</hash>
		 <url>http://m.example/x.bin</url></file></metalink>`
		src, err := parseOne(t, []byte(doc)).Source()
		if err != nil || src.Checksum != "sha512:"+strings.Repeat("4", 128) {
			t.Errorf("checksum = %q, %v", src.Checksum, err)
		}
	})

	t.Run("unsupported hashes are refused", func(t *testing.T) {
		doc := `<metalink xmlns="urn:ietf:params:xml:ns:metalink"><file name="x.bin"><size>3</size>
		 <hash type="sha3-256">` + strings.Repeat("5", 64) + `</hash><url>http://m.example/x.bin</url></file></metalink>`
		_, err := ParseMetalink([]byte(doc))
		if err == nil || !strings.Contains(err.Error(), "sha3-256") || !strings.Contains(err.Error(), "cannot") {
			t.Errorf("a Metalink with only hashes gonzbd cannot check must be refused, naming them: %v", err)
		}
	})

	t.Run("piece count must match", func(t *testing.T) {
		doc := meta4("x.bin", data, true, []testMirror{{"http://m.example/x.bin", 1}})
		i := strings.Index(string(doc), "<hash>") // the first piece hash
		j := i + strings.Index(string(doc)[i:], "</hash>") + len("</hash>")
		cut := string(doc)[:i] + string(doc)[j:]
		if _, err := ParseMetalink([]byte(cut)); err == nil || !strings.Contains(err.Error(), "piece") {
			t.Errorf("a Metalink with the wrong number of piece hashes must be refused: %v", err)
		}
	})

	t.Run("pieces and whole file verified", func(t *testing.T) {
		srv := newFileServer(t, data, true)
		e := newEnv(t, srv)
		f := parseOne(t, meta4("ok.bin", data, true, []testMirror{{srv.URL + "/file.bin", 1}}))
		j, src := e.metaJob(f)
		res, err := e.run(New(e.opt), j, src)
		if err != nil || res.Verified != "sha256:"+sha256hex(data) {
			t.Fatalf("res = %+v, err = %v", res, err)
		}
	})

	t.Run("wrong piece is never published", func(t *testing.T) {
		srv := newFileServer(t, bad, true)
		e := newEnv(t, srv)
		f := parseOne(t, meta4("x.bin", data, true, []testMirror{{srv.URL + "/file.bin", 1}}))
		j, src := e.metaJob(f)
		_, err := e.run(New(e.opt), j, src)
		var fe *FailError
		if !errors.As(err, &fe) || fe.Reason != job.ReasonChecksumMismatch {
			t.Fatalf("err = %v, want a checksum mismatch failure", err)
		}
		st, _ := loadState(context.Background(), e.st, j.ID)
		for i := 0; i < len(st.Done)*8; i++ {
			if bitSet(st.Done, i) {
				t.Fatalf("chunk %d is recorded as finished although its piece did not match", i)
			}
		}
	})

	t.Run("wrong whole file is never published", func(t *testing.T) {
		srv := newFileServer(t, bad, true)
		e := newEnv(t, srv)
		f := parseOne(t, meta4("x.bin", data, false, []testMirror{{srv.URL + "/file.bin", 1}})) // no pieces: only the whole-file hash
		j, src := e.metaJob(f)
		_, err := e.run(New(e.opt), j, src)
		var fe *FailError
		if !errors.As(err, &fe) || fe.Reason != job.ReasonChecksumMismatch {
			t.Fatalf("err = %v, want a checksum mismatch failure", err)
		}
	})

	t.Run("a mirror of the wrong size is dropped", func(t *testing.T) {
		short := newFileServer(t, data[:len(data)-1000], true)
		good := newFileServer(t, data, true)
		e := newEnv(t, good)
		f := parseOne(t, meta4("x.bin", data, true, []testMirror{{short.URL + "/file.bin", 1}, {good.URL + "/file.bin", 2}}))
		j, src := e.metaJob(f)
		res, err := e.run(New(e.opt), j, src)
		if err != nil || !bytes.Equal(readFile(t, res.Path), data) {
			t.Fatalf("err = %v", err)
		}
	})
}
