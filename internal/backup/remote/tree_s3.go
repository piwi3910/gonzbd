package remote

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// s3Tree reads one bucket under a key prefix: ListObjectsV2 with a "/" delimiter for folders, HEAD for
// stat, GET with Range to resume, DELETE to remove. S3 has no symbolic links.
type s3Tree struct{ b *s3Backend }

func openS3Tree(c Config, s Secrets, env Env) (Tree, error) {
	b, err := openS3(c, s, env)
	if err != nil {
		return nil, err
	}
	return &s3Tree{b: b.(*s3Backend)}, nil
}

func (t *s3Tree) key(p string) (string, string, error) {
	rel, err := CleanRel(p)
	if err != nil {
		return "", "", err
	}
	return rel, t.b.prefix + rel, nil
}

func (t *s3Tree) List(ctx context.Context, dir string) ([]TreeEntry, error) {
	rel, err := CleanRel(dir)
	if err != nil {
		return nil, err
	}
	prefix := t.b.prefix
	if rel != "" {
		prefix += rel + "/"
	}
	var out []TreeEntry
	token := ""
	for page := 0; page < 10000; page++ {
		q := map[string][]string{"list-type": {"2"}, "delimiter": {"/"}, "prefix": {prefix}}
		if token != "" {
			q["continuation-token"] = []string{token}
		}
		req, err := t.b.newRequest(ctx, http.MethodGet, "", q, nil, 0, emptyHash)
		if err != nil {
			return nil, err
		}
		resp, err := t.b.do(req)
		if err != nil {
			return nil, err
		}
		var lr listResult
		err = xml.NewDecoder(io.LimitReader(resp.Body, 64<<20)).Decode(&lr)
		_ = resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("reading the listing: %w", err)
		}
		for _, o := range lr.Contents {
			n := strings.TrimPrefix(o.Key, prefix)
			if n == "" || strings.Contains(n, "/") {
				continue // the marker object of the folder itself
			}
			out = append(out, TreeEntry{Name: n, Size: o.Size, ModTime: o.LastModified})
		}
		for _, cp := range lr.CommonPrefixes {
			n := strings.TrimSuffix(strings.TrimPrefix(cp.Prefix, prefix), "/")
			if n != "" && !strings.Contains(n, "/") {
				out = append(out, TreeEntry{Name: n, Dir: true})
			}
		}
		if !lr.IsTruncated || lr.NextContinuationToken == "" {
			break
		}
		token = lr.NextContinuationToken
	}
	if len(out) == 0 && rel != "" {
		return nil, notFound(dir) // S3 has no empty folders: a prefix with nothing under it is not there
	}
	return out, nil
}

func (t *s3Tree) Stat(ctx context.Context, p string) (TreeEntry, error) {
	rel, key, err := t.key(p)
	if err != nil {
		return TreeEntry{}, err
	}
	if rel == "" {
		return TreeEntry{Dir: true}, nil
	}
	req, err := t.b.newRequest(ctx, http.MethodHead, key, nil, nil, 0, emptyHash)
	if err != nil {
		return TreeEntry{}, err
	}
	resp, err := t.b.cl.Do(req)
	if err != nil {
		return TreeEntry{}, err
	}
	_ = resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		// Not an object: it may be a folder (a prefix with objects under it).
		if es, err := t.List(ctx, rel); err == nil && len(es) > 0 {
			return TreeEntry{Name: rel[strings.LastIndex(rel, "/")+1:], Dir: true}, nil
		}
		return TreeEntry{}, notFound(p)
	case resp.StatusCode >= 300:
		return TreeEntry{}, fmt.Errorf("the storage answered %s", resp.Status)
	}
	e := TreeEntry{Name: rel[strings.LastIndex(rel, "/")+1:], Size: resp.ContentLength}
	if tm, err := http.ParseTime(resp.Header.Get("Last-Modified")); err == nil {
		e.ModTime = tm
	}
	return e, nil
}

func (t *s3Tree) OpenAt(ctx context.Context, p string, off int64) (io.ReadCloser, error) {
	rel, key, err := t.key(p)
	if err != nil {
		return nil, err
	}
	if rel == "" {
		return nil, bad("path", "the root of a source is not a file")
	}
	var hdr map[string]string
	if off > 0 {
		hdr = map[string]string{"Range": "bytes=" + strconv.FormatInt(off, 10) + "-"}
	}
	req, err := t.b.newRequestH(ctx, http.MethodGet, key, nil, nil, 0, emptyHash, hdr)
	if err != nil {
		return nil, err
	}
	resp, err := t.b.cl.Do(req)
	if err != nil {
		return nil, err
	}
	switch {
	case resp.StatusCode == http.StatusNotFound:
		_ = resp.Body.Close()
		return nil, notFound(p)
	case resp.StatusCode == http.StatusRequestedRangeNotSatisfiable && off > 0:
		_ = resp.Body.Close()
		return io.NopCloser(strings.NewReader("")), nil // the offset is at the end of the object
	case resp.StatusCode >= 300:
		defer func() { _ = resp.Body.Close() }()
		return nil, s3Error(resp)
	case off > 0 && resp.StatusCode == http.StatusOK:
		if _, err := io.CopyN(io.Discard, resp.Body, off); err != nil {
			_ = resp.Body.Close()
			return nil, err
		}
	}
	return resp.Body, nil
}

func (t *s3Tree) Remove(ctx context.Context, p string) error {
	rel, key, err := t.key(p)
	if err != nil {
		return err
	}
	if rel == "" {
		return bad("path", "the root of a source is not a file")
	}
	req, err := t.b.newRequest(ctx, http.MethodDelete, key, nil, nil, 0, emptyHash)
	if err != nil {
		return err
	}
	resp, err := t.b.do(req)
	if err != nil {
		return err
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.Body.Close()
}

func (t *s3Tree) Close() error { return t.b.Close() }
