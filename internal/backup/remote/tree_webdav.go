package remote

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
)

// webdavTree reads one WebDAV collection: PROPFIND to list and stat, GET (with Range to resume) to read,
// DELETE to remove. It goes through the outbound proxy like the backup destination does.
type webdavTree struct{ w *webdavBackend }

func openWebDAVTree(c Config, s Secrets, env Env) (Tree, error) {
	b, err := openWebDAV(c, s, env)
	if err != nil {
		return nil, err
	}
	return &webdavTree{w: b.(*webdavBackend)}, nil
}

// target is the address of p, with the trailing slash of a collection when dir is set.
func (t *webdavTree) target(p string, dir bool) (string, error) {
	rel, err := CleanRel(p)
	if err != nil {
		return "", err
	}
	u := t.w.urlOf(rel)
	if rel == "" {
		u = t.w.urlOf("")
	} else if dir {
		u += "/"
	}
	return u, nil
}

const propfindBody = `<?xml version="1.0"?><propfind xmlns="DAV:"><prop><resourcetype/><getcontentlength/><getlastmodified/></prop></propfind>`

func (t *webdavTree) propfind(ctx context.Context, target, depth string) (*davMultistatus, error) {
	resp, err := t.w.do(ctx, "PROPFIND", target, strings.NewReader(propfindBody), int64(len(propfindBody)),
		map[string]string{"Depth": depth, "Content-Type": "application/xml"})
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusNotFound {
		_ = resp.Body.Close()
		return nil, ErrNotFound
	}
	if resp.StatusCode >= 300 {
		return nil, davError(resp, "listing")
	}
	var ms davMultistatus
	err = xml.NewDecoder(io.LimitReader(resp.Body, 64<<20)).Decode(&ms)
	_ = resp.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("reading the listing: %w", err)
	}
	return &ms, nil
}

type davItem struct {
	href string // decoded path, no trailing slash
	TreeEntry
}

func davItems(ms *davMultistatus) []davItem {
	var out []davItem
	for _, r := range ms.Responses {
		href := r.Href
		if hu, err := url.Parse(r.Href); err == nil && hu.Path != "" {
			href = hu.Path
		}
		clean := path.Clean("/" + strings.TrimRight(href, "/"))
		for _, ps := range r.Propstat {
			if ps.Prop.Type.Collection == nil && ps.Prop.Length == 0 && ps.Prop.Modified == "" && !strings.HasSuffix(href, "/") {
				// a propstat without properties (a 404 propstat): look at the next
				continue
			}
			e := TreeEntry{Name: path.Base(clean), Dir: ps.Prop.Type.Collection != nil, Size: ps.Prop.Length}
			if e.Dir {
				e.Size = 0
			}
			if tm, err := http.ParseTime(ps.Prop.Modified); err == nil {
				e.ModTime = tm
			}
			out = append(out, davItem{href: clean, TreeEntry: e})
			break
		}
	}
	return out
}

func (t *webdavTree) List(ctx context.Context, dir string) ([]TreeEntry, error) {
	target, err := t.target(dir, true)
	if err != nil {
		return nil, err
	}
	ms, err := t.propfind(ctx, target, "1")
	if err != nil {
		if err == ErrNotFound { //nolint:errorlint // the sentinel itself
			return nil, notFound(dir)
		}
		return nil, err
	}
	rel, _ := CleanRel(dir)
	self := path.Clean("/" + t.w.base.Path + "/" + rel)
	var out []TreeEntry
	for _, it := range davItems(ms) {
		if it.href == self || path.Dir(it.href) != self || it.Name == "" || it.Name == "/" {
			continue
		}
		out = append(out, it.TreeEntry)
	}
	return out, nil
}

func (t *webdavTree) Stat(ctx context.Context, p string) (TreeEntry, error) {
	target, err := t.target(p, false)
	if err != nil {
		return TreeEntry{}, err
	}
	ms, err := t.propfind(ctx, target, "0")
	if err != nil {
		if err == ErrNotFound { //nolint:errorlint // the sentinel itself
			return TreeEntry{}, notFound(p)
		}
		return TreeEntry{}, err
	}
	items := davItems(ms)
	if len(items) == 0 {
		return TreeEntry{}, notFound(p)
	}
	return items[0].TreeEntry, nil
}

func (t *webdavTree) OpenAt(ctx context.Context, p string, off int64) (io.ReadCloser, error) {
	rel, err := CleanRel(p)
	if err != nil {
		return nil, err
	}
	if rel == "" {
		return nil, bad("path", "the root of a source is not a file")
	}
	target, _ := t.target(p, false)
	var hdr map[string]string
	if off > 0 {
		hdr = map[string]string{"Range": "bytes=" + strconv.FormatInt(off, 10) + "-"}
	}
	resp, err := t.w.do(ctx, http.MethodGet, target, nil, 0, hdr)
	if err != nil {
		return nil, err
	}
	switch {
	case resp.StatusCode == http.StatusNotFound:
		_ = resp.Body.Close()
		return nil, notFound(p)
	case resp.StatusCode == http.StatusRequestedRangeNotSatisfiable && off > 0:
		_ = resp.Body.Close()
		return io.NopCloser(strings.NewReader("")), nil // the offset is at the end of the file
	case resp.StatusCode >= 300:
		return nil, davError(resp, "downloading")
	case off > 0 && resp.StatusCode == http.StatusOK:
		// The server ignored the range and sent the whole file: skip what is already here.
		if _, err := io.CopyN(io.Discard, resp.Body, off); err != nil {
			_ = resp.Body.Close()
			return nil, err
		}
	}
	return resp.Body, nil
}

func (t *webdavTree) Remove(ctx context.Context, p string) error {
	rel, err := CleanRel(p)
	if err != nil {
		return err
	}
	if rel == "" {
		return bad("path", "the root of a source is not a file")
	}
	// A DELETE on a collection removes everything in it: refuse unless p is a file.
	e, err := t.Stat(ctx, p)
	if err != nil {
		return err
	}
	if e.Dir {
		return fmt.Errorf("%s is a folder: folders are never removed", p)
	}
	target, _ := t.target(p, false)
	resp, err := t.w.do(ctx, http.MethodDelete, target, nil, 0, nil)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 && resp.StatusCode != http.StatusNotFound {
		return davError(resp, "deleting")
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.Body.Close()
}

func (t *webdavTree) Close() error { return t.w.Close() }
