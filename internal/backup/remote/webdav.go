package remote

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"sync"
	"time"
)

// webdavBackend keeps backups in one WebDAV collection: PUT under a
// temporary name then MOVE, PROPFIND for the listing, GET and DELETE. It
// goes through the outbound proxy.
type webdavBackend struct {
	cl       *http.Client
	base     *url.URL // the collection, path without trailing slash
	user     string
	password string

	mu      sync.Mutex
	created bool
}

func openWebDAV(c Config, s Secrets, env Env) (Backend, error) {
	u, err := url.Parse(strings.TrimSpace(c.URL))
	if err != nil {
		return nil, bad("url", "not a valid address")
	}
	u.Path = strings.TrimRight(u.Path, "/")
	u.RawPath = strings.TrimRight(u.RawPath, "/")
	u.RawQuery, u.Fragment = "", ""
	return &webdavBackend{cl: newHTTPClient(c, env), base: u, user: c.Username, password: s.Password}, nil
}

func (w *webdavBackend) urlOf(name string) string {
	u := *w.base
	u.Path = w.base.Path + "/" + name
	u.RawPath = ""
	if name == "" {
		u.Path = w.base.Path + "/"
	}
	return u.String()
}

func (w *webdavBackend) do(ctx context.Context, method, target string, body io.Reader, size int64, hdr map[string]string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.ContentLength = size
	}
	if w.user != "" {
		req.SetBasicAuth(w.user, w.password)
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	return w.cl.Do(req)
}

func davError(resp *http.Response, doing string) error {
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	_ = resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusUnauthorized:
		return fmt.Errorf("%s: the server refused the user name or password (401)", doing)
	case http.StatusForbidden:
		return fmt.Errorf("%s: the server forbids it (403)", doing)
	}
	return fmt.Errorf("%s: the server answered %s", doing, resp.Status)
}

// ensure creates the collection and its parents when they are missing.
func (w *webdavBackend) ensure(ctx context.Context) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.created {
		return nil
	}
	segs := strings.Split(strings.Trim(w.base.Path, "/"), "/")
	cur := ""
	for _, seg := range segs {
		if seg == "" {
			continue
		}
		cur += "/" + seg
		u := *w.base
		u.Path, u.RawPath = cur+"/", ""
		resp, err := w.do(ctx, "MKCOL", u.String(), nil, 0, nil)
		if err != nil {
			return err
		}
		code := resp.StatusCode
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		// 405 means it exists already; 301 is a server that redirects to the
		// collection form of the address.
		if code >= 300 && code != http.StatusMethodNotAllowed && code != http.StatusMovedPermanently {
			return fmt.Errorf("creating the collection %s: the server answered %d", cur, code)
		}
	}
	w.created = true
	return nil
}

func (w *webdavBackend) put(ctx context.Context, name string, r io.ReadSeeker) error {
	size, err := r.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return err
	}
	resp, err := w.do(ctx, http.MethodPut, w.urlOf(name), io.NopCloser(&ctxReader{ctx: ctx, r: r}), size, nil)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return davError(resp, "uploading")
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.Body.Close()
}

func (w *webdavBackend) Put(ctx context.Context, name string, r io.ReadSeeker) error {
	if name == "" || strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("%q is not a file name", name)
	}
	if err := w.ensure(ctx); err != nil {
		return err
	}
	tmp := TempName(name)
	if err := w.put(ctx, tmp, r); err != nil {
		_ = w.Remove(ctx, tmp)
		return err
	}
	resp, err := w.do(ctx, "MOVE", w.urlOf(tmp), nil, 0, map[string]string{"Destination": w.urlOf(name), "Overwrite": "T"})
	if err != nil {
		_ = w.Remove(ctx, tmp)
		return err
	}
	if resp.StatusCode < 300 {
		_, _ = io.Copy(io.Discard, resp.Body)
		return resp.Body.Close()
	}
	code := resp.StatusCode
	_ = davError(resp, "renaming")
	if code == http.StatusMethodNotAllowed || code == http.StatusNotImplemented {
		// A server without MOVE: write the final name directly.
		err := w.put(ctx, name, r)
		_ = w.Remove(ctx, tmp)
		return err
	}
	_ = w.Remove(ctx, tmp)
	return fmt.Errorf("renaming the finished file: the server answered %d", code)
}

type davMultistatus struct {
	Responses []struct {
		Href     string `xml:"href"`
		Propstat []struct {
			Prop struct {
				Type struct {
					Collection *struct{} `xml:"collection"`
				} `xml:"resourcetype"`
				Length   int64  `xml:"getcontentlength"`
				Modified string `xml:"getlastmodified"`
			} `xml:"prop"`
		} `xml:"propstat"`
	} `xml:"response"`
}

func (w *webdavBackend) List(ctx context.Context) ([]Entry, error) {
	const body = `<?xml version="1.0"?><propfind xmlns="DAV:"><prop><resourcetype/><getcontentlength/><getlastmodified/></prop></propfind>`
	resp, err := w.do(ctx, "PROPFIND", w.urlOf(""), strings.NewReader(body),
		int64(len(body)), map[string]string{"Depth": "1", "Content-Type": "application/xml"})
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusNotFound {
		_ = resp.Body.Close()
		return nil, nil
	}
	if resp.StatusCode >= 300 {
		return nil, davError(resp, "listing")
	}
	var ms davMultistatus
	err = xml.NewDecoder(io.LimitReader(resp.Body, 32<<20)).Decode(&ms)
	_ = resp.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("reading the listing: %w", err)
	}
	var out []Entry
	for _, r := range ms.Responses {
		href, err := url.PathUnescape(r.Href)
		if err != nil {
			continue
		}
		if hu, err := url.Parse(r.Href); err == nil && hu.Path != "" {
			href = hu.Path
		}
		name := path.Base(strings.TrimRight(href, "/"))
		if strings.HasSuffix(href, "/") || name == "." || name == "/" || strings.HasPrefix(name, ".") {
			continue
		}
		if path.Dir(strings.TrimRight(href, "/")) != path.Clean("/"+w.base.Path) {
			continue
		}
		for _, ps := range r.Propstat {
			if ps.Prop.Type.Collection != nil {
				continue
			}
			e := Entry{Name: name, Size: ps.Prop.Length}
			if t, err := http.ParseTime(ps.Prop.Modified); err == nil {
				e.ModTime = t
			} else {
				e.ModTime = time.Time{}
			}
			out = append(out, e)
			break
		}
	}
	return out, nil
}

func (w *webdavBackend) Open(ctx context.Context, name string) (io.ReadCloser, error) {
	if name == "" || strings.ContainsAny(name, `/\`) {
		return nil, fmt.Errorf("%q is not a file name", name)
	}
	resp, err := w.do(ctx, http.MethodGet, w.urlOf(name), nil, 0, nil)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 300 {
		return nil, davError(resp, "downloading")
	}
	return resp.Body, nil
}

func (w *webdavBackend) Remove(ctx context.Context, name string) error {
	if name == "" || strings.ContainsAny(name, `/\`) {
		return errors.New("not a file name")
	}
	resp, err := w.do(ctx, http.MethodDelete, w.urlOf(name), nil, 0, nil)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 && resp.StatusCode != http.StatusNotFound {
		return davError(resp, "deleting")
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.Body.Close()
}

func (w *webdavBackend) Close() error {
	w.cl.CloseIdleConnections()
	return nil
}
