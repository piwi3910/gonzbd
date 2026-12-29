package api

import (
	"context"
	"errors"

	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/httpdl"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/redact"
	"github.com/piwi3910/gonzo/internal/remotedl"
)

// The source detail of a job (GONZBD-277): where a web, remote or debrid download comes from and how it is
// going, in the "detail" block of the job. Read only. Nothing in it is a secret: addresses go through
// redact.URL (no user info, no secret query parameter), a remote source and a debrid account are named by their
// name, never by their credentials, and what a debrid job sent to the service (a magnet link, a hoster link, a
// .torrent file) and the addresses the service answered with are not shown at all.

// HTTPControl is what the API needs from the web file downloader.
type HTTPControl interface {
	// Detail is what the downloader knows of the job beyond its source: the server's answer, the mirrors of a
	// Metalink and the running download.
	Detail(ctx context.Context, id string, src job.HTTPSource) httpdl.Detail
}

// httpDTO is the "http" part of a web file job's detail.
type httpDTO struct {
	// URL is the address without credentials; Host its host.
	URL      string `json:"url"`
	Host     string `json:"host"`
	Filename string `json:"filename,omitempty"`
	// Size is the size the server stated, 0 while unknown.
	Size int64 `json:"size"`
	// Resume says the server serves byte ranges (an interrupted download continues): null until the first
	// request was answered.
	Resume *bool `json:"resume"`
	// ServedBy are the hosts that delivered a part of the file; Retries counts the requests that had to be tried
	// again over every run of the job. Both stay once the job is over, which is what its history shows.
	ServedBy []string `json:"served_by,omitempty"`
	Retries  int      `json:"retries"`
	// Mirrors lists the mirrors of a Metalink file, best priority first; absent for a plain address.
	Mirrors []mirrorDTO `json:"mirrors,omitempty"`
	// Checksum is the checksum the download is verified against; absent when none was given.
	Checksum *checksumDTO `json:"checksum,omitempty"`
	// Live is the running download; absent while the job does not run.
	Live *httpLiveDTO `json:"live,omitempty"`
}

type mirrorDTO struct {
	Host     string `json:"host"`
	URL      string `json:"url"`
	Priority int    `json:"priority"`
	// State is active (a request goes to it now), standby or dropped; Reason says why a mirror was dropped.
	State  string `json:"state"`
	Reason string `json:"reason,omitempty"`
}

type checksumDTO struct {
	Algorithm string `json:"algorithm"`
	Value     string `json:"value"`
	// State is pending, verifying, verified or mismatch.
	State string `json:"state"`
}

type httpLiveDTO struct {
	Connections int `json:"connections"`
	// Retries counts the requests of this run that were tried again after a transient error.
	Retries int `json:"retries"`
}

// remoteJobDTO is the "remote" part of a remote file job's detail.
type remoteJobDTO struct {
	// Source is the name of the saved remote source, "" when it was deleted; Kind its protocol (ftp, sftp,
	// webdav or s3) and Host the server it names, "" when it has none.
	Source string `json:"source"`
	Kind   string `json:"kind,omitempty"`
	Host   string `json:"host,omitempty"`
	// Path is the file or folder on the source.
	Path         string `json:"path"`
	DeleteRemote bool   `json:"delete_remote"`
	// Files counts the files of the job (known once the source was listed) and the ones fetched whole.
	Files     int   `json:"files"`
	FilesDone int   `json:"files_done"`
	Bytes     int64 `json:"bytes"`
	BytesDone int64 `json:"bytes_done"`
}

// debridDTO is the "debrid" part of a debrid job's detail.
type debridDTO struct {
	// Service is the debrid service and Account the name the user gave the account, "" when it was deleted.
	Service      string `json:"service,omitempty"`
	ServiceLabel string `json:"service_label,omitempty"`
	Account      string `json:"account,omitempty"`
	// MovedFrom names the accounts the job left because they failed before its transfer started
	// (GONZBD-295); the reason of each move is in the activity log.
	MovedFrom []string `json:"moved_from,omitempty"`
	// Input is what was sent to the service: magnet, torrent or link.
	Input string `json:"input"`
	// Status is what the service last reported: queued, downloading or ready; Percent is its progress converting
	// the item (0 to 100).
	Status  string  `json:"status"`
	Percent float64 `json:"percent"`
	// RemoteDeleted says the item is gone from the service.
	RemoteDeleted bool `json:"remote_deleted"`
	// Files are the links the service produced for the item: the files it serves, and how many are fetched.
	Files     []debridFileDTO `json:"files"`
	FilesDone int             `json:"files_done"`
}

type debridFileDTO struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	// Done says the file was fetched from the service.
	Done bool `json:"done"`
}

// sourceDetail fills the part of the detail that is the job's kind's own.
func (a *API) sourceDetail(ctx context.Context, j job.Job, d *jobDetailDTO) {
	switch j.Kind {
	case job.KindHTTP:
		d.HTTP = a.httpOf(ctx, j)
	case job.KindRemote:
		d.Remote = a.remoteOf(ctx, j)
	case job.KindDebrid:
		d.Debrid = a.debridOf(ctx, j)
	case job.KindNZB:
		d.Torbox = a.torboxOf(ctx, j)
	}
}

// torboxDTO is the "torbox" part of an NZB job's detail (GONZBD-296).
type torboxDTO struct {
	// Route is "fallback" (the own servers first) or "always".
	Route string `json:"route"`
	// Account is the name of the TorBox account, "" when it was deleted.
	Account string `json:"account,omitempty"`
	// OwnFailure is why the own servers could not complete the job; empty for "always". OwnReason is the
	// reason code of that failure.
	OwnFailure string `json:"own_failure,omitempty"`
	OwnReason  string `json:"own_reason,omitempty"`
	// Status is what TorBox last reported: queued, downloading or ready; Percent is its progress.
	Status  string  `json:"status"`
	Percent float64 `json:"percent"`
	// RemoteDeleted says the item is gone from TorBox.
	RemoteDeleted bool `json:"remote_deleted"`
	// Files are the files TorBox serves, and how many are fetched.
	Files     []debridFileDTO `json:"files"`
	FilesDone int             `json:"files_done"`
}

func (a *API) torboxOf(ctx context.Context, j job.Job) *torboxDTO {
	tr, err := a.jobs.TorboxRoute(ctx, j.ID)
	if err != nil {
		return nil
	}
	out := &torboxDTO{
		Route: tr.Route, OwnFailure: tr.OwnFailure, OwnReason: string(tr.OwnReason),
		Status: tr.RemoteStatus, Percent: tr.Percent, RemoteDeleted: tr.RemoteDeleted,
		Files: make([]debridFileDTO, 0, len(tr.Files)), FilesDone: min(tr.FileIdx, len(tr.Files)),
	}
	if a.debrid != nil {
		if acc, err := a.debrid.Accounts().Get(ctx, tr.AccountID); err == nil {
			out.Account = acc.Name
		}
	}
	for i, f := range tr.Files {
		out.Files = append(out.Files, debridFileDTO{Name: f.Name, Size: f.Size, Done: i < tr.FileIdx})
	}
	return out
}

func (a *API) httpOf(ctx context.Context, j job.Job) *httpDTO {
	src, err := a.jobs.HTTPSource(ctx, j.ID)
	if err != nil {
		return nil
	}
	out := &httpDTO{URL: redact.URL(src.URL), Host: job.HostOf(src.URL)}
	var running bool
	if a.http != nil {
		det := a.http.Detail(ctx, j.ID, src)
		out.Filename, out.Size, out.Resume = det.Filename, det.Size, det.Resume
		out.ServedBy, out.Retries = det.ServedBy, det.Retries
		for _, m := range det.Mirrors {
			state := "standby"
			switch {
			case m.Dropped:
				state = "dropped"
			case m.InUse:
				state = "active"
			}
			out.Mirrors = append(out.Mirrors, mirrorDTO{Host: m.Host, URL: m.URL, Priority: m.Priority, State: state, Reason: m.Reason})
		}
		if det.Live != nil {
			out.Live = &httpLiveDTO{Connections: det.Live.Connections, Retries: det.Live.Retries}
			running = det.Live.Verifying
		}
	}
	if sum, err := httpdl.ParseChecksum(src.Checksum); err == nil && sum.Algo != "" {
		state := "pending"
		switch {
		case j.State == job.Completed:
			state = "verified" // nothing is published before the checksum matched
		case j.State == job.Failed && j.Reason.Code == job.ReasonChecksumMismatch:
			state = "mismatch"
		case running:
			state = "verifying"
		}
		out.Checksum = &checksumDTO{Algorithm: sum.Algo, Value: sum.Hex, State: state}
	}
	return out
}

func (a *API) remoteOf(ctx context.Context, j job.Job) *remoteJobDTO {
	src, err := a.jobs.RemoteSource(ctx, j.ID)
	if err != nil {
		return nil
	}
	out := &remoteJobDTO{Path: src.Path, DeleteRemote: src.DeleteRemote}
	if a.remoteSources != nil {
		if s, err := a.remoteSources.Get(ctx, src.SourceID); err == nil {
			out.Source, out.Kind, out.Host = s.Name, s.Kind, s.Config.Host
		}
	}
	if a.store != nil {
		if f, err := remotedl.JobFiles(ctx, a.store, j.ID); err == nil {
			out.Files, out.FilesDone, out.Bytes, out.BytesDone = f.Total, f.Done, f.Bytes, f.BytesDone
		}
	}
	return out
}

func (a *API) debridOf(ctx context.Context, j job.Job) *debridDTO {
	src, err := a.jobs.DebridSource(ctx, j.ID)
	if err != nil {
		return nil
	}
	out := &debridDTO{Input: src.Input, Status: src.RemoteStatus, Percent: src.Percent, RemoteDeleted: src.RemoteDeleted, Files: make([]debridFileDTO, 0, len(src.Files))}
	if a.debrid != nil {
		if acc, err := a.debrid.Accounts().Get(ctx, src.AccountID); err == nil {
			out.Service, out.ServiceLabel, out.Account = string(acc.Service), acc.Service.Label(), acc.Name
		} else if !errors.Is(err, debrid.ErrAccountNotFound) {
			a.log.Debug("api: reading the debrid account of a job", "job", j.ID, "err", err)
		}
	}
	if a.debrid != nil {
		for _, id := range src.Tried {
			if acc, err := a.debrid.Accounts().Get(ctx, id); err == nil {
				out.MovedFrom = append(out.MovedFrom, acc.Name)
			}
		}
	}
	for i, f := range src.Files {
		out.Files = append(out.Files, debridFileDTO{Name: f.Name, Size: f.Size, Done: i < src.FileIdx})
	}
	out.FilesDone = min(src.FileIdx, len(src.Files))
	return out
}
