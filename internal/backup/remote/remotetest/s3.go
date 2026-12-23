package remotetest

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// S3Server is an in-memory S3 bucket: GetObject with ranges, HeadObject, DeleteObject and
// ListObjectsV2 with a delimiter and pages of two. It checks that a request is signed by the access
// key but does not verify the signature (package remote tests the signer against the AWS vectors).
type S3Server struct {
	*httptest.Server
	Bucket string
	Access string

	mu      sync.Mutex
	objects map[string][]byte
	mod     map[string]time.Time
	ranges  []string
}

// StartS3 starts a server for bucket and access key; it is closed when the test ends.
func StartS3(t *testing.T, bucket, access string) *S3Server {
	t.Helper()
	s := &S3Server{Bucket: bucket, Access: access, objects: map[string][]byte{}, mod: map[string]time.Time{}}
	s.Server = httptest.NewServer(s)
	t.Cleanup(s.Close)
	return s
}

// Put stores an object.
func (s *S3Server) Put(key string, data []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objects[key] = data
	s.mod[key] = time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
}

// Has reports whether the object exists.
func (s *S3Server) Has(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.objects[key]
	return ok
}

// Ranges lists the Range header of each GetObject (""  for none).
func (s *S3Server) Ranges() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.ranges...)
}

func (s *S3Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fail := func(code int, c, m string) {
		w.WriteHeader(code)
		_, _ = fmt.Fprintf(w, `<?xml version="1.0"?><Error><Code>%s</Code><Message>%s</Message></Error>`, c, m)
	}
	if !strings.Contains(r.Header.Get("Authorization"), "Credential="+s.Access+"/") {
		fail(403, "InvalidAccessKeyId", "the access key is not known")
		return
	}
	p := strings.TrimPrefix(r.URL.Path, "/")
	if p != s.Bucket && !strings.HasPrefix(p, s.Bucket+"/") {
		fail(404, "NoSuchBucket", "no such bucket")
		return
	}
	key := strings.TrimPrefix(strings.TrimPrefix(p, s.Bucket), "/")
	switch {
	case r.Method == http.MethodGet && key == "":
		q := r.URL.Query()
		prefix, delim := q.Get("prefix"), q.Get("delimiter")
		var keys, dirs []string
		seen := map[string]bool{}
		for k := range s.objects {
			if !strings.HasPrefix(k, prefix) {
				continue
			}
			rest := strings.TrimPrefix(k, prefix)
			if delim != "" {
				if i := strings.Index(rest, delim); i >= 0 {
					d := prefix + rest[:i+1]
					if !seen[d] {
						seen[d] = true
						dirs = append(dirs, d)
					}
					continue
				}
			}
			keys = append(keys, k)
		}
		sort.Strings(keys)
		sort.Strings(dirs)
		start := 0
		if tok := q.Get("continuation-token"); tok != "" {
			start, _ = strconv.Atoi(tok)
		}
		end := min(start+2, len(keys))
		type obj struct {
			Key          string
			Size         int
			LastModified string
		}
		type pfx struct{ Prefix string }
		res := struct {
			XMLName               xml.Name `xml:"ListBucketResult"`
			IsTruncated           bool
			NextContinuationToken string `xml:",omitempty"`
			Contents              []obj
			CommonPrefixes        []pfx
		}{IsTruncated: end < len(keys)}
		if res.IsTruncated {
			res.NextContinuationToken = strconv.Itoa(end)
		}
		for _, k := range keys[start:end] {
			res.Contents = append(res.Contents, obj{k, len(s.objects[k]), s.mod[k].Format("2006-01-02T15:04:05.000Z")})
		}
		if start == 0 {
			for _, d := range dirs {
				res.CommonPrefixes = append(res.CommonPrefixes, pfx{d})
			}
		}
		_ = xml.NewEncoder(w).Encode(res)
	case r.Method == http.MethodGet || r.Method == http.MethodHead:
		b, ok := s.objects[key]
		if !ok {
			if r.Method == http.MethodHead {
				w.WriteHeader(404)
				return
			}
			fail(404, "NoSuchKey", "The specified key does not exist.")
			return
		}
		w.Header().Set("Last-Modified", s.mod[key].Format(http.TimeFormat))
		w.Header().Set("Content-Length", strconv.Itoa(len(b)))
		w.Header().Set("ETag", `"`+strconv.Itoa(len(b))+`"`)
		if r.Method == http.MethodHead {
			return
		}
		rg := r.Header.Get("Range")
		s.ranges = append(s.ranges, rg)
		if off, ok := strings.CutPrefix(rg, "bytes="); ok {
			from, _, _ := strings.Cut(off, "-")
			n, err := strconv.Atoi(from)
			if err != nil || n < 0 || n > len(b) {
				fail(416, "InvalidRange", "the range is not satisfiable")
				return
			}
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", n, len(b)-1, len(b)))
			w.Header().Set("Content-Length", strconv.Itoa(len(b)-n))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(b[n:])
			return
		}
		_, _ = w.Write(b)
	case r.Method == http.MethodPut:
		b, _ := io.ReadAll(r.Body)
		s.objects[key] = b
		s.mod[key] = time.Now()
	case r.Method == http.MethodDelete:
		delete(s.objects, key)
		w.WriteHeader(204)
	default:
		fail(405, "MethodNotAllowed", "")
	}
}
