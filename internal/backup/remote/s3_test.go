package remote

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestSigV4Vector checks the signer against the worked example in the AWS
// documentation (Signature Version 4, "GET Object" with a Range header).
func TestSigV4Vector(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "https://examplebucket.s3.amazonaws.com/test.txt", nil)
	req.Header.Set("Range", "bytes=0-9")
	now := time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC)
	signV4(req, emptyHash, "AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", "us-east-1", now)
	//nolint:gosec // the published AWS documentation example
	want := "AWS4-HMAC-SHA256 Credential=AKIAIOSFODNN7EXAMPLE/20130524/us-east-1/s3/aws4_request, SignedHeaders=host;range;x-amz-content-sha256;x-amz-date, Signature=f0e8bdb87c964420e857bd35b5d6ed310bd44f0170aba48dd91039c6036bdb41"
	if got := req.Header.Get("Authorization"); got != want {
		t.Fatalf("Authorization:\n got %s\nwant %s", got, want)
	}
}

type fakeS3 struct {
	mu      sync.Mutex
	objects map[string][]byte
	bucket  string
	access  string
	secret  string
	region  string
	bad     int // requests whose signature did not verify
}

func (f *fakeS3) verify(r *http.Request) bool {
	auth := r.Header.Get("Authorization")
	i := strings.Index(auth, "SignedHeaders=")
	if i < 0 {
		return false
	}
	signed := strings.Split(strings.SplitN(auth[i+len("SignedHeaders="):], ",", 2)[0], ";")
	chk := r.Clone(context.Background())
	chk.Header = http.Header{}
	chk.Host = r.Host
	for _, h := range signed {
		if h != "host" {
			chk.Header.Set(h, r.Header.Get(h))
		}
	}
	chk.Header.Del("Authorization")
	when, err := time.Parse(amzDate, r.Header.Get("X-Amz-Date"))
	if err != nil {
		return false
	}
	signV4(chk, r.Header.Get("X-Amz-Content-Sha256"), f.access, f.secret, f.region, when)
	return chk.Header.Get("Authorization") == auth
}

func (f *fakeS3) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fail := func(code int, c, m string) {
		w.WriteHeader(code)
		fmt.Fprintf(w, `<?xml version="1.0"?><Error><Code>%s</Code><Message>%s</Message></Error>`, c, m)
	}
	if !f.verify(r) {
		f.bad++
		fail(403, "SignatureDoesNotMatch", "The request signature we calculated does not match")
		return
	}
	body, _ := io.ReadAll(r.Body)
	if r.Method == http.MethodPut {
		sum := sha256.Sum256(body)
		if hex.EncodeToString(sum[:]) != r.Header.Get("X-Amz-Content-Sha256") {
			fail(400, "XAmzContentSHA256Mismatch", "payload hash")
			return
		}
	}
	p := strings.TrimPrefix(r.URL.Path, "/")
	if !strings.HasPrefix(p, f.bucket) {
		fail(404, "NoSuchBucket", "no such bucket")
		return
	}
	key := strings.TrimPrefix(strings.TrimPrefix(p, f.bucket), "/")
	switch {
	case r.Method == http.MethodGet && key == "":
		q := r.URL.Query()
		prefix := q.Get("prefix")
		var keys []string
		for k := range f.objects {
			if strings.HasPrefix(k, prefix) && !strings.Contains(strings.TrimPrefix(k, prefix), "/") {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		start := 0
		if t := q.Get("continuation-token"); t != "" {
			start, _ = strconv.Atoi(t)
		}
		end := min(start+2, len(keys)) // two per page, to exercise paging
		type obj struct {
			Key          string
			Size         int
			LastModified string
		}
		res := struct {
			XMLName               xml.Name `xml:"ListBucketResult"`
			IsTruncated           bool
			NextContinuationToken string `xml:",omitempty"`
			Contents              []obj
		}{IsTruncated: end < len(keys)}
		if res.IsTruncated {
			res.NextContinuationToken = strconv.Itoa(end)
		}
		for _, k := range keys[start:end] {
			res.Contents = append(res.Contents, obj{k, len(f.objects[k]), "2026-12-14T10:00:00.000Z"})
		}
		_ = xml.NewEncoder(w).Encode(res)
	case r.Method == http.MethodPut:
		f.objects[key] = body
	case r.Method == http.MethodGet:
		b, ok := f.objects[key]
		if !ok {
			fail(404, "NoSuchKey", "The specified key does not exist.")
			return
		}
		_, _ = w.Write(b)
	case r.Method == http.MethodDelete:
		delete(f.objects, key)
		w.WriteHeader(204)
	default:
		fail(405, "MethodNotAllowed", "")
	}
}

func TestS3Destination(t *testing.T) {
	f := &fakeS3{objects: map[string][]byte{}, bucket: "gonzbd-backups", access: "AKIATEST", secret: "s3cr3t/key+value", region: "eu-west-1"}
	f.objects["other/keep-me.txt"] = []byte("not ours")
	srv := httptest.NewServer(f)
	defer srv.Close()
	cfg := Config{Endpoint: srv.URL, Region: "eu-west-1", Bucket: "gonzbd-backups", PathStyle: true, Path: "/nas/prod", AccessKey: "AKIATEST"}
	b, err := Open(context.Background(), KindS3, cfg, Secrets{SecretKey: "s3cr3t/key+value"}, Env{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = b.Close() }()
	exercise(t, b) // lists across pages: two per page
	if f.bad != 0 {
		t.Errorf("%d requests had a signature the server could not verify", f.bad)
	}
	if _, ok := f.objects["nas/prod/backup-20261214T100000Z.tar.gz"]; !ok {
		var keys []string
		for k := range f.objects {
			keys = append(keys, k)
		}
		t.Errorf("object not under the prefix: %v", keys)
	}
	if string(f.objects["other/keep-me.txt"]) != "not ours" {
		t.Error("an object outside the prefix changed")
	}

	// A wrong secret is refused with the storage's own reason.
	bad, _ := Open(context.Background(), KindS3, cfg, Secrets{SecretKey: "wrong"}, Env{})
	err = bad.Put(context.Background(), "backup-20261214T100000Z.tar.gz", bytes.NewReader([]byte("x")))
	if err == nil || !strings.Contains(err.Error(), "SignatureDoesNotMatch") {
		t.Errorf("wrong secret: %v", err)
	}
}

func TestS3Addressing(t *testing.T) {
	mk := func(c Config) *s3Backend {
		b, err := openS3(c, Secrets{SecretKey: "k"}, Env{})
		if err != nil {
			t.Fatal(err)
		}
		return b.(*s3Backend)
	}
	url1 := func(b *s3Backend, key string) string {
		r, err := b.newRequest(context.Background(), "GET", key, nil, nil, 0, emptyHash)
		if err != nil {
			t.Fatal(err)
		}
		return r.URL.String()
	}
	if got := url1(mk(Config{Bucket: "bk", Region: "eu-west-1", AccessKey: "a"}), "dir/a b.tar.gz"); got != "https://bk.s3.eu-west-1.amazonaws.com/dir/a%20b.tar.gz" {
		t.Errorf("AWS virtual-hosted: %s", got)
	}
	if got := url1(mk(Config{Bucket: "bk", Endpoint: "s3.us-west-004.backblazeb2.com", PathStyle: true, AccessKey: "a"}), "x"); got != "https://s3.us-west-004.backblazeb2.com/bk/x" {
		t.Errorf("B2 path-style: %s", got)
	}
	if got := url1(mk(Config{Bucket: "bk", Endpoint: "https://acct.r2.cloudflarestorage.com", Region: "auto", PathStyle: true, AccessKey: "a"}), ""); got != "https://acct.r2.cloudflarestorage.com/bk" {
		t.Errorf("R2 bucket address: %s", got)
	}
	if _, err := parseEndpoint("https://host/with/path"); err == nil {
		t.Error("an endpoint with a path was accepted")
	}
	if u, _ := url.Parse("x"); u == nil {
		t.Fatal()
	}
}
