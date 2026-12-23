package debrid

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Premiumize (https://www.premiumize.me/api): Bearer API key; no rate limit is documented (the error
// code rate_limit_reached exists); an error is {"status":"error","message"} and often HTTP 200.
//
//	GET  /api/account/info        premium_until
//	POST /api/transfer/create     src=magnet, or a multipart upload in src -> {id}
//	GET  /api/transfer/list       status (queued, running, finished, seeding, error), progress 0 to 1,
//	                              folder_id or file_id when finished, message
//	GET  /api/folder/list?id=     the files with a direct "link"; folders are walked
//	GET  /api/item/details?id=    one file
//	POST /api/transfer/delete     id=
//	POST /api/folder/delete       id=   (the finished files sit in the cloud folder of the transfer)
//	POST /api/transfer/directdl   src=hoster link -> content[{path, size, link}]
//
// The links of a file are direct: nothing more to unrestrict.
const premiumizeURL = "https://www.premiumize.me/api"

type premiumize struct{ base }

func (c *premiumize) Service() Service { return Premiumize }

func (c *premiumize) call(ctx context.Context, method, path string, o reqOpts, out any) error {
	status, raw, h, err := c.do(ctx, method, path, o)
	if err != nil {
		return err
	}
	var env struct {
		Status  string `json:"status"`
		Message string `json:"message"`
		Code    string `json:"code"`
	}
	if jerr := json.Unmarshal(raw, &env); jerr != nil {
		if status >= 200 && status < 300 {
			return c.decode(status, raw, &env)
		}
		return c.httpError(status, h, "", "")
	}
	if env.Status == "error" || status >= 400 {
		ae := c.httpError(status, h, env.Code, env.Message)
		if m := strings.ToLower(env.Message); ae.Code == "" && (strings.Contains(m, "not logged in") || strings.Contains(m, "apikey") || strings.Contains(m, "api key") || strings.Contains(m, "invalid token")) {
			ae.Code = "bad_token"
		}
		if env.Code == "rate_limit_reached" {
			ae.Temporary = true
		}
		if status < 400 {
			ae.Status = 0
		}
		return ae
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(raw, out)
}

func (c *premiumize) Verify(ctx context.Context) (UserInfo, error) {
	var a struct {
		CustomerID   json.Number `json:"customer_id"`
		PremiumUntil *int64      `json:"premium_until"`
	}
	if err := c.call(ctx, http.MethodGet, "/account/info", reqOpts{}, &a); err != nil {
		return UserInfo{}, err
	}
	info := UserInfo{Username: a.CustomerID.String()}
	if a.PremiumUntil != nil && *a.PremiumUntil > 0 {
		info.Expires = time.Unix(*a.PremiumUntil, 0).UTC()
		info.Premium = info.Expires.After(time.Now())
	}
	return info, nil
}

func (c *premiumize) Add(ctx context.Context, in Input) (Added, error) {
	var r struct {
		ID string `json:"id"`
	}
	switch in.Kind {
	case "magnet":
		if err := c.call(ctx, http.MethodPost, "/transfer/create", reqOpts{form: url.Values{"src": {in.Magnet}}}, &r); err != nil {
			return Added{}, err
		}
	case "torrent":
		body, ctype := multipartBody(nil, "src", torrentName(in), in.Torrent)
		if err := c.call(ctx, http.MethodPost, "/transfer/create", reqOpts{body: body, ctype: ctype}, &r); err != nil {
			return Added{}, err
		}
	default:
		var d struct {
			Content []struct {
				Path string `json:"path"`
				Size int64  `json:"size"`
				Link string `json:"link"`
			} `json:"content"`
		}
		if err := c.call(ctx, http.MethodPost, "/transfer/directdl", reqOpts{form: url.Values{"src": {in.Link}}}, &d); err != nil {
			return Added{}, err
		}
		var files []File
		for _, f := range d.Content {
			if f.Link != "" {
				files = append(files, File{Name: fileName(f.Path), Size: f.Size, Ref: f.Link})
			}
		}
		if len(files) == 0 {
			return Added{}, &APIError{Service: Premiumize, Message: "the service cannot serve this link"}
		}
		return Added{Ready: files}, nil
	}
	if r.ID == "" {
		return Added{}, &APIError{Service: Premiumize, Message: "the service gave the transfer no id"}
	}
	return Added{RemoteID: r.ID}, nil
}

type pmTransfer struct {
	ID       string  `json:"id"`
	Status   string  `json:"status"`
	Progress float64 `json:"progress"`
	Message  string  `json:"message"`
	FolderID string  `json:"folder_id"`
	FileID   string  `json:"file_id"`
}

func (c *premiumize) find(ctx context.Context, id string) (pmTransfer, error) {
	var l struct {
		Transfers []pmTransfer `json:"transfers"`
	}
	if err := c.call(ctx, http.MethodGet, "/transfer/list", reqOpts{}, &l); err != nil {
		return pmTransfer{}, err
	}
	for _, t := range l.Transfers {
		if t.ID == id {
			return t, nil
		}
	}
	return pmTransfer{}, ErrNotFound
}

func (c *premiumize) Status(ctx context.Context, id string, _ bool) (Status, error) {
	t, err := c.find(ctx, id)
	if err != nil {
		if err == ErrNotFound { //nolint:errorlint // a sentinel returned as it is
			return Status{State: StateFailed, Message: "the transfer is gone from the service"}, nil
		}
		return Status{}, err
	}
	switch t.Status {
	case "queued", "waiting":
		return Status{State: StateQueued}, nil
	case "running":
		return Status{State: StateDownloading, Percent: min(t.Progress*100, 99)}, nil
	case "finished", "seeding":
		var files []File
		switch {
		case t.FolderID != "":
			if err := c.walk(ctx, t.FolderID, &files, 0); err != nil {
				return Status{}, err
			}
		case t.FileID != "":
			var d struct {
				Name string `json:"name"`
				Size int64  `json:"size"`
				Link string `json:"link"`
			}
			if err := c.call(ctx, http.MethodGet, "/item/details", reqOpts{query: url.Values{"id": {t.FileID}}}, &d); err != nil {
				return Status{}, err
			}
			files = append(files, File{Name: d.Name, Size: d.Size, Ref: d.Link})
		}
		if len(files) == 0 {
			return Status{State: StateFailed, Message: "the service finished the transfer without any file"}, nil
		}
		return Status{State: StateReady, Percent: 100, Files: files}, nil
	}
	msg := t.Message
	if msg == "" {
		msg = "the service reports the transfer as " + t.Status
	}
	return Status{State: StateFailed, Message: msg}, nil
}

func (c *premiumize) walk(ctx context.Context, folder string, out *[]File, depth int) error {
	if depth > 8 {
		return nil
	}
	var l struct {
		Content []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Type string `json:"type"`
			Size int64  `json:"size"`
			Link string `json:"link"`
		} `json:"content"`
	}
	if err := c.call(ctx, http.MethodGet, "/folder/list", reqOpts{query: url.Values{"id": {folder}}}, &l); err != nil {
		return err
	}
	for _, it := range l.Content {
		switch {
		case it.Type == "folder":
			if err := c.walk(ctx, it.ID, out, depth+1); err != nil {
				return err
			}
		case it.Link != "":
			*out = append(*out, File{Name: it.Name, Size: it.Size, Ref: it.Link})
		}
	}
	return nil
}

func (c *premiumize) Resolve(_ context.Context, _ string, _ bool, f File) (string, error) {
	return f.Ref, nil
}

func (c *premiumize) Delete(ctx context.Context, id string, link bool) error {
	if link || id == "" {
		return nil
	}
	t, err := c.find(ctx, id)
	if err != nil {
		if err == ErrNotFound { //nolint:errorlint // a sentinel returned as it is
			return nil
		}
		return err
	}
	if t.FolderID != "" { // the files the transfer made sit in the cloud: gonzbd's own folder goes too
		if err := c.call(ctx, http.MethodPost, "/folder/delete", reqOpts{form: url.Values{"id": {t.FolderID}}}, nil); err != nil {
			return err
		}
	}
	return c.call(ctx, http.MethodPost, "/transfer/delete", reqOpts{form: url.Values{"id": {id}}}, nil)
}
