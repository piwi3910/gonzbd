package debrid

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// Real-Debrid, REST 1.0 (https://api.real-debrid.com): Bearer token; 250 requests per minute and
// HTTP 429 beyond it; errors are JSON {"error", "error_code"} with an HTTP 4xx or 5xx status.
//
//	GET    /user                       who the token belongs to
//	POST   /torrents/addMagnet         magnet=...           -> {id}
//	PUT    /torrents/addTorrent        the .torrent as body -> {id}
//	POST   /torrents/selectFiles/{id}  files=all            (when the status is waiting_files_selection)
//	GET    /torrents/info/{id}         status, progress (0 to 100), files, links
//	DELETE /torrents/delete/{id}
//	POST   /unrestrict/link            link=...             -> {filename, filesize, download}
//
// The links of a finished torrent are hoster links: each goes through /unrestrict/link when its
// file is wanted.
const realDebridURL = "https://api.real-debrid.com/rest/1.0"

type realDebrid struct{ base }

func (c *realDebrid) Service() Service { return RealDebrid }

type rdError struct {
	Error     string `json:"error"`
	ErrorCode int    `json:"error_code"`
}

// call sends a request and decodes a successful answer into out (nil to ignore it).
func (c *realDebrid) call(ctx context.Context, method, path string, o reqOpts, out any) error {
	status, raw, h, err := c.do(ctx, method, path, o)
	if err != nil {
		return err
	}
	if status >= 200 && status < 300 {
		if out == nil || len(raw) == 0 {
			return nil
		}
		return c.decode(status, raw, out)
	}
	var e rdError
	_ = c.decode(status, raw, &e)
	code := ""
	if e.ErrorCode != 0 {
		code = strconv.Itoa(e.ErrorCode)
	}
	ae := c.httpError(status, h, code, e.Error)
	if e.ErrorCode == 34 || e.ErrorCode == 5 { // too many requests, slow down
		ae.Temporary = true
	}
	return ae
}

func (c *realDebrid) Verify(ctx context.Context) (UserInfo, error) {
	var u struct {
		Username   string `json:"username"`
		Type       string `json:"type"`
		Expiration string `json:"expiration"`
	}
	if err := c.call(ctx, http.MethodGet, "/user", reqOpts{}, &u); err != nil {
		return UserInfo{}, err
	}
	info := UserInfo{Username: u.Username, Premium: u.Type == "premium"}
	if t, err := time.Parse(time.RFC3339, u.Expiration); err == nil {
		info.Expires = t
	}
	return info, nil
}

func (c *realDebrid) Add(ctx context.Context, in Input) (Added, error) {
	switch in.Kind {
	case "magnet":
		var r struct {
			ID string `json:"id"`
		}
		if err := c.call(ctx, http.MethodPost, "/torrents/addMagnet", reqOpts{form: url.Values{"magnet": {in.Magnet}}}, &r); err != nil {
			return Added{}, err
		}
		return Added{RemoteID: r.ID}, nil
	case "torrent":
		// PUT /torrents/addTorrent is documented ("Add a torrent file to download, return a 201 HTTP code",
		// https://api.real-debrid.com) but the page does not say how the file is attached. The .torrent
		// bytes are sent as the raw request body, which is how the PUT verb is used for files by this API's
		// clients; this one point is not confirmed by the documentation.
		var r struct {
			ID string `json:"id"`
		}
		if err := c.call(ctx, http.MethodPut, "/torrents/addTorrent", reqOpts{body: in.Torrent, ctype: "application/x-bittorrent"}, &r); err != nil {
			return Added{}, err
		}
		return Added{RemoteID: r.ID}, nil
	}
	u, err := c.unrestrict(ctx, in.Link)
	if err != nil {
		return Added{}, err
	}
	return Added{Ready: []File{{Name: u.Filename, Size: u.Filesize, Ref: in.Link}}}, nil
}

type rdUnrestrict struct {
	Filename string `json:"filename"`
	Filesize int64  `json:"filesize"`
	Download string `json:"download"`
}

func (c *realDebrid) unrestrict(ctx context.Context, link string) (rdUnrestrict, error) {
	var u rdUnrestrict
	err := c.call(ctx, http.MethodPost, "/unrestrict/link", reqOpts{form: url.Values{"link": {link}}}, &u)
	if err == nil && u.Download == "" {
		err = &APIError{Service: RealDebrid, Message: "the service gave no download address for this link"}
	}
	return u, err
}

type rdTorrent struct {
	Filename string  `json:"filename"`
	Status   string  `json:"status"`
	Progress float64 `json:"progress"`
	Bytes    int64   `json:"bytes"`
	Files    []struct {
		Path     string `json:"path"`
		Bytes    int64  `json:"bytes"`
		Selected int    `json:"selected"`
	} `json:"files"`
	Links []string `json:"links"`
}

func (c *realDebrid) Status(ctx context.Context, id string, _ bool) (Status, error) {
	var t rdTorrent
	if err := c.call(ctx, http.MethodGet, "/torrents/info/"+url.PathEscape(id), reqOpts{}, &t); err != nil {
		return Status{}, err
	}
	switch t.Status {
	case "magnet_conversion", "queued":
		return Status{State: StateQueued}, nil
	case "waiting_files_selection":
		// The torrent is known; gonzbd wants all of it.
		if err := c.call(ctx, http.MethodPost, "/torrents/selectFiles/"+url.PathEscape(id), reqOpts{form: url.Values{"files": {"all"}}}, nil); err != nil {
			return Status{}, err
		}
		return Status{State: StateQueued}, nil
	case "downloading", "compressing", "uploading":
		return Status{State: StateDownloading, Percent: t.Progress}, nil
	case "downloaded":
		var selected []int
		for i, f := range t.Files {
			if f.Selected == 1 {
				selected = append(selected, i)
			}
		}
		files := make([]File, len(t.Links))
		for i, l := range t.Links {
			files[i] = File{Ref: l, Name: t.Filename}
			if len(selected) == len(t.Links) { // one link per selected file
				f := t.Files[selected[i]]
				files[i].Name, files[i].Size = fileName(f.Path), f.Bytes
			} else if len(t.Links) == 1 {
				files[i].Size = t.Bytes
			}
		}
		if len(files) == 0 {
			return Status{State: StateFailed, Message: "the service finished the torrent without any file"}, nil
		}
		return Status{State: StateReady, Percent: 100, Files: files}, nil
	case "magnet_error", "error", "virus", "dead":
		return Status{State: StateFailed, Message: "the service reports the torrent as " + t.Status}, nil
	}
	return Status{State: StateQueued}, nil
}

func (c *realDebrid) Resolve(ctx context.Context, _ string, _ bool, f File) (string, error) {
	u, err := c.unrestrict(ctx, f.Ref)
	return u.Download, err
}

func (c *realDebrid) Delete(ctx context.Context, id string, link bool) error {
	if link || id == "" {
		return nil // an unrestricted link leaves nothing at the service
	}
	err := c.call(ctx, http.MethodDelete, "/torrents/delete/"+url.PathEscape(id), reqOpts{}, nil)
	if isNotFound(err) {
		return nil
	}
	return err
}

func isNotFound(err error) bool {
	ae, ok := err.(*APIError) //nolint:errorlint // our own type, never wrapped here
	return ok && ae.Is(ErrNotFound)
}
