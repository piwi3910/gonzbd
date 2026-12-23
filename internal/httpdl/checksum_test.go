package httpdl

import (
	"context"
	"crypto/md5" //nolint:gosec // a test of the md5 checksum
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

func b64sha256(b []byte) string {
	raw, _ := hex.DecodeString(sha256hex(b))
	return base64.StdEncoding.EncodeToString(raw)
}

// TestHTTPChecksum fails if a checksum given with the job, stated by the server (Digest headers) or
// published beside the file (.sha256) is not verified, if a mismatch does not fail the job with the
// checksum reason and leave nothing of the file behind, or if a retry after a mismatch continues
// from the bad file instead of starting over.
func TestHTTPChecksum(t *testing.T) {
	data := payload(400<<10, 7)
	wrong := strings.Repeat("0", 64)

	type tc struct {
		name     string
		checksum string
		setup    func(*fileServer)
		wantErr  bool
		verified string
	}
	cases := []tc{
		{name: "given with the job", checksum: "sha256:" + sha256hex(data), verified: "sha256:" + sha256hex(data)},
		{name: "given bare", checksum: sha256hex(data), verified: "sha256:" + sha256hex(data)},
		{name: "given wrong", checksum: "sha256:" + wrong, wantErr: true},
		{name: "Digest header", setup: func(s *fileServer) { s.headers["Digest"] = "sha-256=" + b64sha256(data) }, verified: "sha256:" + sha256hex(data)},
		{name: "Digest header wrong", setup: func(s *fileServer) { s.headers["Digest"] = "sha-256=" + b64sha256([]byte("other")) }, wantErr: true},
		{name: "Repr-Digest header", setup: func(s *fileServer) { s.headers["Repr-Digest"] = "sha-256=:" + b64sha256(data) + ":" }, verified: "sha256:" + sha256hex(data)},
		{name: "Content-MD5 on a stream", setup: func(s *fileServer) {
			s.ranges = false
			sum := md5.Sum(data) //nolint:gosec // see above
			s.headers["Content-MD5"] = base64.StdEncoding.EncodeToString(sum[:])
		}, verified: "md5:" + func() string { s := md5.Sum(data); return hex.EncodeToString(s[:]) }()}, //nolint:gosec // see above
		{name: "sidecar", setup: func(s *fileServer) { s.sidecar["/file.bin.sha256"] = sha256hex(data) + "  file.bin\n" }, verified: "sha256:" + sha256hex(data)},
		{name: "sidecar wrong", setup: func(s *fileServer) { s.sidecar["/file.bin.sha256"] = wrong + "  file.bin\n" }, wantErr: true},
		{name: "sidecar with several files", setup: func(s *fileServer) {
			s.sidecar["/file.bin.sha256"] = wrong + "  other.bin\n" + sha256hex(data) + " *file.bin\n"
		}, verified: "sha256:" + sha256hex(data)},
		{name: "the job's checksum wins over the server's", checksum: "sha256:" + sha256hex(data),
			setup: func(s *fileServer) { s.headers["Digest"] = "sha-256=" + b64sha256([]byte("other")) }, verified: "sha256:" + sha256hex(data)},
		{name: "nothing to verify against"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := newFileServer(t, data, true)
			if c.setup != nil {
				c.setup(srv)
			}
			e := newEnv(t, srv)
			d := New(e.opt)
			j, src := e.newJob(srv.URL+"/file.bin", c.checksum)
			res, err := e.run(d, j, src)
			if !c.wantErr {
				if err != nil {
					t.Fatal(err)
				}
				if res.Verified != c.verified {
					t.Errorf("verified against %q, want %q", res.Verified, c.verified)
				}
				return
			}
			var fe *FailError
			if !errors.As(err, &fe) || fe.Reason != job.ReasonChecksumMismatch {
				t.Fatalf("a wrong checksum ended with %v, want a checksum mismatch", err)
			}
			if _, err := os.Stat(filepath.Join(e.dir, j.ID, "file.bin")); !os.IsNotExist(err) {
				t.Errorf("the file that failed its checksum is still there (%v)", err)
			}
			if st, _ := loadState(context.Background(), e.st, j.ID); st.Size != 0 || len(st.Done) != 0 {
				t.Errorf("the progress of a download that failed its checksum was kept: %+v", st)
			}
			// A retry downloads the file again, from the start.
			srv.set(func() { srv.reqs = nil })
			_, err = e.run(d, j, src)
			if !errors.As(err, &fe) {
				t.Fatalf("the retry ended with %v", err)
			}
			if n := len(srv.fileRequests()); n < 4 {
				t.Errorf("the retry made %d requests: it did not fetch the whole file again", n)
			}
		})
	}

	t.Run("a checksum that is not valid", func(t *testing.T) {
		srv := newFileServer(t, data, true)
		e := newEnv(t, srv)
		j, src := e.newJob(srv.URL+"/file.bin", "sha256:xyz")
		if _, err := e.run(New(e.opt), j, src); err == nil || !strings.Contains(err.Error(), "checksum") {
			t.Errorf("an invalid checksum ended with %v", err)
		}
		if n := len(srv.requests()); n != 0 {
			t.Errorf("%d requests were made before the invalid checksum was noticed", n)
		}
	})
}

func TestParseChecksum(t *testing.T) {
	h := sha256hex([]byte("x"))
	for in, want := range map[string]string{
		"": "", "sha256:" + h: "sha256:" + h, "SHA-256=" + strings.ToUpper(h): "sha256:" + h, h: "sha256:" + h,
		strings.Repeat("a", 32): "md5:" + strings.Repeat("a", 32), strings.Repeat("b", 40): "sha1:" + strings.Repeat("b", 40),
	} {
		got, err := ParseChecksum(in)
		if err != nil || got.String() != want {
			t.Errorf("ParseChecksum(%q) = %q, %v, want %q", in, got.String(), err, want)
		}
	}
	for _, bad := range []string{"sha256:abc", "crc32:1234", "zz", strings.Repeat("a", 33), "sha256:" + strings.Repeat("g", 64)} {
		if _, err := ParseChecksum(bad); err == nil {
			t.Errorf("ParseChecksum(%q) accepted it", bad)
		}
	}
}

var _ = http.StatusOK
