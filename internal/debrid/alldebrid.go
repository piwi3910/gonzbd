package debrid

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// AllDebrid, API v4 (https://docs.alldebrid.com): the Authentication section says "You must send the
// apikey either in an Authorization: Bearer YourApikeyHere header" (a few examples of the page put it in
// the URL instead; gonzbd uses the header so the key is never in an address); "Removed agent and version
// requirements" (changelog 15/01/2025), so no agent parameter is sent; 12 requests per second and 600 per
// minute (429 or 503 beyond it); answers are {"status":"success","data":...} or
// {"status":"error","error":{"code","message"}}. The "agent" and "version" parameters are no longer
// required (changelog of 2025-01-15).
//
//	GET  /v4/user                        who the key belongs to
//	POST /v4/magnet/upload               magnets[]=...        -> data.magnets[{id}]
//	POST /v4/magnet/upload/file          multipart files[]    -> data.files[{id}]
//	POST /v4.1/magnet/status             id=...               -> statusCode, size, downloaded
//	POST /v4/magnet/files                id[]=...             -> a tree of files {n, s, l}
//	POST /v4/magnet/delete               id=...
//	POST /v4/link/unlock                 link=...             -> {link, filename, filesize}
//
// AllDebrid downloads a whole magnet, so there is no file selection. The links of a finished magnet
// are hoster links: each goes through /link/unlock when its file is wanted.
const allDebridURL = "https://api.alldebrid.com"

type allDebrid struct{ base }

func (c *allDebrid) Service() Service { return AllDebrid }

type adEnvelope struct {
	Status string          `json:"status"`
	Data   json.RawMessage `json:"data"`
	Error  *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func (c *allDebrid) call(ctx context.Context, method, path string, o reqOpts, out any) error {
	status, raw, h, err := c.do(ctx, method, path, o)
	if err != nil {
		return err
	}
	var env adEnvelope
	if jerr := json.Unmarshal(raw, &env); jerr != nil {
		if status >= 200 && status < 300 {
			return c.decode(status, raw, &env)
		}
		return c.httpError(status, h, "", "")
	}
	if env.Status == "error" || env.Error != nil {
		code, msg := "", ""
		if env.Error != nil {
			code, msg = env.Error.Code, env.Error.Message
		}
		ae := c.httpError(status, h, code, msg)
		if status < 400 {
			ae.Status = 0
		}
		return ae
	}
	if status < 200 || status >= 300 {
		return c.httpError(status, h, "", "")
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(env.Data, out)
}

func (c *allDebrid) Verify(ctx context.Context) (UserInfo, error) {
	var d struct {
		User struct {
			Username     string `json:"username"`
			IsPremium    bool   `json:"isPremium"`
			PremiumUntil int64  `json:"premiumUntil"`
		} `json:"user"`
	}
	if err := c.call(ctx, http.MethodGet, "/v4/user", reqOpts{}, &d); err != nil {
		return UserInfo{}, err
	}
	info := UserInfo{Username: d.User.Username, Premium: d.User.IsPremium}
	if d.User.PremiumUntil > 0 {
		info.Expires = time.Unix(d.User.PremiumUntil, 0).UTC()
	}
	return info, nil
}

type adItemError struct {
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func (c *allDebrid) Add(ctx context.Context, in Input) (Added, error) {
	switch in.Kind {
	case "magnet":
		var d struct {
			Magnets []struct {
				adItemError
				ID json.Number `json:"id"`
			} `json:"magnets"`
		}
		if err := c.call(ctx, http.MethodPost, "/v4/magnet/upload", reqOpts{form: url.Values{"magnets[]": {in.Magnet}}}, &d); err != nil {
			return Added{}, err
		}
		if len(d.Magnets) == 0 {
			return Added{}, &APIError{Service: AllDebrid, Message: "the service did not take the magnet link"}
		}
		if e := d.Magnets[0].Error; e != nil {
			return Added{}, &APIError{Service: AllDebrid, Code: e.Code, Message: e.Message}
		}
		return Added{RemoteID: d.Magnets[0].ID.String()}, nil
	case "torrent":
		body, ctype := multipartBody(nil, "files[]", torrentName(in), in.Torrent)
		var d struct {
			Files []struct {
				adItemError
				ID json.Number `json:"id"`
			} `json:"files"`
		}
		if err := c.call(ctx, http.MethodPost, "/v4/magnet/upload/file", reqOpts{body: body, ctype: ctype}, &d); err != nil {
			return Added{}, err
		}
		if len(d.Files) == 0 {
			return Added{}, &APIError{Service: AllDebrid, Message: "the service did not take the torrent file"}
		}
		if e := d.Files[0].Error; e != nil {
			return Added{}, &APIError{Service: AllDebrid, Code: e.Code, Message: e.Message}
		}
		return Added{RemoteID: d.Files[0].ID.String()}, nil
	}
	u, err := c.unlock(ctx, in.Link)
	if err != nil {
		return Added{}, err
	}
	return Added{Ready: []File{{Name: u.Filename, Size: u.Filesize, Ref: in.Link}}}, nil
}

type adUnlock struct {
	Link     string          `json:"link"`
	Filename string          `json:"filename"`
	Filesize int64           `json:"filesize"`
	Delayed  json.RawMessage `json:"delayed"`
}

func (c *allDebrid) unlock(ctx context.Context, link string) (adUnlock, error) {
	var u adUnlock
	if err := c.call(ctx, http.MethodPost, "/v4/link/unlock", reqOpts{form: url.Values{"link": {link}}}, &u); err != nil {
		return u, err
	}
	if u.Link == "" {
		msg := "the service gave no download address for this link"
		if len(u.Delayed) > 0 {
			msg = "the service prepares this link later (a delayed link), which is not supported"
		}
		return u, &APIError{Service: AllDebrid, Message: msg}
	}
	return u, nil
}

// adFailures names the status codes of a magnet that ended badly.
var adFailures = map[int]string{
	5: "the upload failed", 6: "unpacking failed at the service", 7: "the magnet was not downloaded within 20 minutes",
	8: "the files are too big", 9: "an internal error at the service", 10: "the download took more than 72 hours",
	11: "the files were deleted on the hoster", 12: "processing failed", 13: "processing failed",
	14: "the tracker could not be reached", 15: "no peers",
}

type adMagnet struct {
	Size       int64 `json:"size"`
	Downloaded int64 `json:"downloaded"`
	StatusCode int   `json:"statusCode"`
}

func (c *allDebrid) Status(ctx context.Context, id string, _ bool) (Status, error) {
	var d struct {
		Magnets json.RawMessage `json:"magnets"`
	}
	if err := c.call(ctx, http.MethodPost, "/v4.1/magnet/status", reqOpts{form: url.Values{"id": {id}}}, &d); err != nil {
		return Status{}, err
	}
	var m adMagnet
	raw := strings.TrimSpace(string(d.Magnets))
	switch {
	case strings.HasPrefix(raw, "["):
		var list []adMagnet
		if err := json.Unmarshal(d.Magnets, &list); err != nil || len(list) == 0 {
			return Status{}, ErrNotFound
		}
		m = list[0]
	case strings.HasPrefix(raw, "{"):
		if err := json.Unmarshal(d.Magnets, &m); err != nil {
			return Status{}, err
		}
	default:
		return Status{}, ErrNotFound
	}
	switch m.StatusCode {
	case 0:
		return Status{State: StateQueued}, nil
	case 1:
		p := 0.0
		if m.Size > 0 {
			p = float64(m.Downloaded) / float64(m.Size) * 100
		}
		return Status{State: StateDownloading, Percent: min(p, 99)}, nil
	case 2, 3:
		return Status{State: StateDownloading, Percent: 99}, nil
	case 4:
		files, err := c.files(ctx, id)
		if err != nil {
			return Status{}, err
		}
		if len(files) == 0 {
			return Status{State: StateFailed, Message: "the service finished the magnet without any file"}, nil
		}
		return Status{State: StateReady, Percent: 100, Files: files}, nil
	}
	msg, ok := adFailures[m.StatusCode]
	if !ok {
		msg = fmt.Sprintf("the service reports status %d", m.StatusCode)
	}
	return Status{State: StateFailed, Message: msg}, nil
}

type adNode struct {
	Name     string   `json:"n"`
	Size     int64    `json:"s"`
	Link     string   `json:"l"`
	Children []adNode `json:"e"`
}

func (c *allDebrid) files(ctx context.Context, id string) ([]File, error) {
	var d struct {
		Magnets []struct {
			Files []adNode `json:"files"`
		} `json:"magnets"`
	}
	if err := c.call(ctx, http.MethodPost, "/v4/magnet/files", reqOpts{form: url.Values{"id[]": {id}}}, &d); err != nil {
		return nil, err
	}
	var out []File
	var walk func([]adNode)
	walk = func(ns []adNode) {
		for _, n := range ns {
			if len(n.Children) > 0 {
				walk(n.Children)
			} else if n.Link != "" {
				out = append(out, File{Name: n.Name, Size: n.Size, Ref: n.Link})
			}
		}
	}
	if len(d.Magnets) > 0 {
		walk(d.Magnets[0].Files)
	}
	return out, nil
}

func (c *allDebrid) Resolve(ctx context.Context, _ string, _ bool, f File) (string, error) {
	u, err := c.unlock(ctx, f.Ref)
	return u.Link, err
}

func (c *allDebrid) Delete(ctx context.Context, id string, link bool) error {
	if link || id == "" {
		return nil
	}
	err := c.call(ctx, http.MethodPost, "/v4/magnet/delete", reqOpts{form: url.Values{"id": {id}}}, nil)
	if ae, ok := err.(*APIError); ok && ae.Code == "MAGNET_INVALID_ID" { //nolint:errorlint // our own type
		return nil
	}
	return err
}
