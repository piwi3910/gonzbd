package debrid

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// TorBox (https://api-docs.torbox.app, OpenAPI at https://api.torbox.app/openapi.json): Bearer API
// key; 300 requests per minute (HTTP 429 with Retry-After), createtorrent 60 uncached per hour; every
// answer is {"success", "error", "detail", "data"}.
//
//	GET  /v1/api/user/me
//	POST /v1/api/torrents/createtorrent     multipart magnet= or file=            -> data.torrent_id
//	GET  /v1/api/torrents/myitem?id=        download_state, progress 0 to 1, download_finished,
//	                                        download_present, files[{id, name, size}]
//	GET  /v1/api/torrents/requestdl         token=, torrent_id=, file_id=         -> data: the address
//	POST /v1/api/torrents/controltorrent    {"operation":"delete","torrent_id"}
//	POST /v1/api/webdl/createwebdownload    link=                                 -> data.webdownload_id
//	GET  /v1/api/webdl/myitem?id=, GET /v1/api/webdl/requestdl (web_id=), POST /v1/api/webdl/controlwebdownload
//
// requestdl takes the key as the token query parameter (documented); the address of that request is
// never logged or put into an error. TorBox does not need a file selection. A hoster link goes through
// the web downloads and is polled like a torrent.
const torBoxURL = "https://api.torbox.app/v1/api"

type torBox struct{ base }

func (c *torBox) Service() Service { return TorBox }

type tbEnvelope struct {
	Success bool            `json:"success"`
	Error   json.RawMessage `json:"error"`
	Detail  string          `json:"detail"`
	Data    json.RawMessage `json:"data"`
}

func (c *torBox) call(ctx context.Context, method, path string, o reqOpts, out any) error {
	status, raw, h, err := c.do(ctx, method, path, o)
	if err != nil {
		return err
	}
	var env tbEnvelope
	if jerr := json.Unmarshal(raw, &env); jerr != nil {
		if status >= 200 && status < 300 {
			return c.decode(status, raw, &env)
		}
		return c.httpError(status, h, "", "")
	}
	if status >= 400 || !env.Success {
		code := strings.Trim(string(env.Error), `"`)
		if code == "null" {
			code = ""
		}
		ae := c.httpError(status, h, code, env.Detail)
		if status < 400 {
			ae.Status = 0
		}
		if code == "RATE_LIMIT_EXCEEDED" {
			ae.Temporary = true
		}
		return ae
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(env.Data, out)
}

func (c *torBox) Verify(ctx context.Context) (UserInfo, error) {
	var d struct {
		Email     string `json:"email"`
		Plan      int    `json:"plan"`
		ExpiresAt string `json:"premium_expires_at"`
	}
	if err := c.call(ctx, http.MethodGet, "/user/me", reqOpts{}, &d); err != nil {
		return UserInfo{}, err
	}
	info := UserInfo{Username: d.Email, Premium: d.Plan > 0}
	if t, err := time.Parse(time.RFC3339, d.ExpiresAt); err == nil {
		info.Expires = t
	}
	return info, nil
}

func (c *torBox) Add(ctx context.Context, in Input) (Added, error) {
	switch in.Kind {
	case "magnet", "torrent":
		var body []byte
		var ctype string
		if in.Kind == "magnet" {
			body, ctype = multipartBody(map[string]string{"magnet": in.Magnet}, "", "", nil)
		} else {
			body, ctype = multipartBody(nil, "file", torrentName(in), in.Torrent)
		}
		var d struct {
			TorrentID json.Number `json:"torrent_id"`
		}
		if err := c.call(ctx, http.MethodPost, "/torrents/createtorrent", reqOpts{body: body, ctype: ctype}, &d); err != nil {
			return Added{}, err
		}
		if d.TorrentID == "" {
			return Added{}, &APIError{Service: TorBox, Message: "the service queued the torrent without an id; try again later"}
		}
		return Added{RemoteID: d.TorrentID.String()}, nil
	}
	// POST /webdl/createwebdownload (form: link); the answer's data has hash, webdownload_id, auth_id
	// (OpenAPI, https://api.torbox.app/openapi.json).
	var d struct {
		ID json.Number `json:"webdownload_id"`
	}
	if err := c.call(ctx, http.MethodPost, "/webdl/createwebdownload", reqOpts{form: url.Values{"link": {in.Link}}}, &d); err != nil {
		return Added{}, err
	}
	if d.ID == "" {
		return Added{}, &APIError{Service: TorBox, Message: "the service gave the web download no id"}
	}
	return Added{RemoteID: d.ID.String()}, nil
}

type tbItem struct {
	Name          string  `json:"name"`
	Size          int64   `json:"size"`
	DownloadState string  `json:"download_state"`
	Progress      float64 `json:"progress"`
	Finished      bool    `json:"download_finished"`
	Present       bool    `json:"download_present"`
	Files         []struct {
		ID        int64  `json:"id"`
		Name      string `json:"name"`
		ShortName string `json:"short_name"`
		Size      int64  `json:"size"`
	} `json:"files"`
}

func (c *torBox) Status(ctx context.Context, id string, link bool) (Status, error) {
	// GET /torrents/myitem and /webdl/myitem take id (required) and bypass_cache and answer one object;
	// the id parameter of mylist is documented as deprecated ("use /v1/api/webdl/myitem").
	// https://api.torbox.app/openapi.json
	path := "/torrents/myitem"
	if link {
		path = "/webdl/myitem"
	}
	var it tbItem
	if err := c.call(ctx, http.MethodGet, path, reqOpts{query: url.Values{"id": {id}, "bypass_cache": {"true"}}}, &it); err != nil {
		return Status{}, err
	}
	state := strings.ToLower(it.DownloadState)
	switch {
	case it.Finished && it.Present:
		var files []File
		for _, f := range it.Files {
			n := f.ShortName
			if n == "" {
				n = fileName(f.Name)
			}
			files = append(files, File{Name: n, Size: f.Size, Ref: strconv.FormatInt(f.ID, 10)})
		}
		if len(files) == 0 {
			files = []File{{Name: it.Name, Size: it.Size, Ref: ""}}
		}
		return Status{State: StateReady, Percent: 100, Files: files}, nil
	case state == "error" || state == "missingfiles" || strings.HasPrefix(state, "failed"):
		return Status{State: StateFailed, Message: "the service reports the download as " + it.DownloadState}, nil
	case state == "metadl" || state == "checkingresumedata" || state == "queued" || state == "paused":
		return Status{State: StateQueued}, nil
	}
	return Status{State: StateDownloading, Percent: min(it.Progress*100, 99)}, nil
}

func (c *torBox) Resolve(ctx context.Context, id string, link bool, f File) (string, error) {
	// requestdl: token, torrent_id (webdl: web_id) required; file_id optional (default 0); the answer's
	// data is the address as a string. https://api.torbox.app/openapi.json
	path, idKey := "/torrents/requestdl", "torrent_id"
	if link {
		path, idKey = "/webdl/requestdl", "web_id"
	}
	q := url.Values{"token": {c.token}, idKey: {id}}
	if f.Ref != "" {
		q.Set("file_id", f.Ref)
	}
	var addr string
	if err := c.call(ctx, http.MethodGet, path, reqOpts{query: q}, &addr); err != nil {
		return "", err
	}
	if addr == "" {
		return "", &APIError{Service: TorBox, Message: "the service gave no download address"}
	}
	return addr, nil
}

func (c *torBox) Delete(ctx context.Context, id string, link bool) error {
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil
	}
	path, body := "/torrents/controltorrent", map[string]any{"operation": "delete", "torrent_id": n}
	if link {
		path, body = "/webdl/controlwebdownload", map[string]any{"operation": "delete", "webdl_id": n}
	}
	err = c.call(ctx, http.MethodPost, path, reqOpts{json: body}, nil)
	if isNotFound(err) {
		return nil
	}
	return err
}
