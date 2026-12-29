package debrid

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// TorBox Usenet (GONZBD-296): the account's Usenet downloader fetches an NZB on TorBox's side and
// serves the files over HTTPS, so the files come through httpdl like any debrid file. Endpoints as
// read in the OpenAPI document https://api.torbox.app/openapi.json and https://api-docs.torbox.app on
// 2026-12-29:
//
//	POST /v1/api/usenet/createusenetdownload  multipart file= (the NZB; link= is not used), name=,
//	                                          post_processing=0 (none: every file, PAR2 included, so the
//	                                          post-processing stays Gonzo's), as_queued=true
//	                                          -> data.usenetdownload_id (failures 4xx with error codes
//	                                          such as BOZO_NZB, ACTIVE_LIMIT, PLAN_RESTRICTED_FEATURE)
//	GET  /v1/api/usenet/myitem?id=            download_state, progress 0 to 1, download_finished,
//	                                          download_present, files[{id, name, short_name, size}];
//	                                          an unknown id answers 404
//	GET  /v1/api/usenet/requestdl             token=, usenet_id=, file_id= -> data: the address (the key
//	                                          is a query parameter there, as for torrents)
//	POST /v1/api/usenet/controlusenetdownload {"operation":"delete","usenet_id"}
//
// The NZB file and the name sent with it leave Gonzo for TorBox; nothing else of the job does (no
// password, no category, no path). The NZB can be 100 MB at most (TOO_MUCH_DATA).

// UsenetClient is a service that fetches an NZB on its side. Only TorBox has one.
type UsenetClient interface {
	Service() Service
	// UsenetAdd sends the NZB, under name, and returns the item's id at the service.
	UsenetAdd(ctx context.Context, nzb []byte, name string) (string, error)
	// UsenetStatus polls an item added with UsenetAdd.
	UsenetStatus(ctx context.Context, id string) (Status, error)
	// UsenetResolve returns the download address of a file of the item; addresses are not kept.
	UsenetResolve(ctx context.Context, id string, f File) (string, error)
	// UsenetDelete removes an item Gonzo added; one that is gone already is not an error.
	UsenetDelete(ctx context.Context, id string) error
}

// ErrNoUsenet means the account's service has no Usenet downloader.
var ErrNoUsenet = errors.New("the debrid service has no Usenet downloader (only TorBox has one)")

// Usenet returns the Usenet downloader of account id.
func (m *Manager) Usenet(ctx context.Context, id string) (UsenetClient, error) {
	a, err := m.o.Accounts.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	cl, err := m.For(a)
	if err != nil {
		return nil, err
	}
	uc, ok := cl.(UsenetClient)
	if !ok {
		return nil, ErrNoUsenet
	}
	return uc, nil
}

func (c *torBox) UsenetAdd(ctx context.Context, nzb []byte, name string) (string, error) {
	fields := map[string]string{"post_processing": "0", "as_queued": "true"}
	if name != "" {
		fields["name"] = name
	}
	body, ctype := multipartBody(fields, "file", usenetFileName(name), nzb)
	var d struct {
		ID json.Number `json:"usenetdownload_id"`
	}
	if err := c.call(ctx, http.MethodPost, "/usenet/createusenetdownload", reqOpts{body: body, ctype: ctype}, &d); err != nil {
		return "", err
	}
	if d.ID == "" || d.ID == "0" {
		return "", &APIError{Service: TorBox, Message: "the service queued the NZB without an id; try again later"}
	}
	return d.ID.String(), nil
}

func usenetFileName(name string) string {
	name = strings.NewReplacer("/", "_", "\\", "_", "\"", "_", "\r", "_", "\n", "_").Replace(strings.TrimSpace(name))
	if name == "" {
		return "upload.nzb"
	}
	return name + ".nzb"
}

func (c *torBox) UsenetStatus(ctx context.Context, id string) (Status, error) {
	var it tbItem
	if err := c.call(ctx, http.MethodGet, "/usenet/myitem", reqOpts{query: url.Values{"id": {id}, "bypass_cache": {"true"}}}, &it); err != nil {
		return Status{}, err
	}
	return usenetStatus(it), nil
}

// usenetStatus maps a Usenet item to a Status. The states of a Usenet item are not listed in the
// OpenAPI document (the torrent ones are, and TorBox says the others are qBittorrent's), so only the
// answers that mean the end are read: finished and present is ready, an error or failed state is
// failed, and anything else is the service still working.
func usenetStatus(it tbItem) Status {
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
		return Status{State: StateReady, Percent: 100, Files: files}
	case state == "error" || state == "missingfiles" || strings.HasPrefix(state, "failed"):
		return Status{State: StateFailed, Message: "TorBox reports the download as " + it.DownloadState}
	case state == "" || state == "queued" || state == "paused" || state == "checking":
		return Status{State: StateQueued}
	}
	return Status{State: StateDownloading, Percent: min(it.Progress*100, 99)}
}

func (c *torBox) UsenetResolve(ctx context.Context, id string, f File) (string, error) {
	q := url.Values{"token": {c.token}, "usenet_id": {id}}
	if f.Ref != "" {
		q.Set("file_id", f.Ref)
	}
	var addr string
	if err := c.call(ctx, http.MethodGet, "/usenet/requestdl", reqOpts{query: q}, &addr); err != nil {
		return "", err
	}
	if addr == "" {
		return "", &APIError{Service: TorBox, Message: "the service gave no download address"}
	}
	return addr, nil
}

func (c *torBox) UsenetDelete(ctx context.Context, id string) error {
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil
	}
	err = c.call(ctx, http.MethodPost, "/usenet/controlusenetdownload", reqOpts{json: map[string]any{"operation": "delete", "usenet_id": n}}, nil)
	if isNotFound(err) {
		return nil
	}
	return err
}
