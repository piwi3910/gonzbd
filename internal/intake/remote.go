package intake

import (
	"context"
	"errors"
	"net/url"
	"path"
	"strings"

	"github.com/piwi3910/gonzo/internal/backup/remote"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/owner"
)

// Remote downloads (GONZBD-226, GONZBD-ADR-19). A job names a saved remote source and a path inside it.
// A pasted ftp, ftps, sftp, webdav, webdavs or s3 address is not stored: it is matched to the saved
// source of that server, and the job keeps the source's id and the path. An address that carries a
// password, or names a server with no saved source, is refused (never stored as given), so no credential
// reaches a job, a log or the API through a pasted link.

// codeOf returns the stable code of an error that has one, "" otherwise.
func codeOf(err error) string {
	var c interface{ ErrorCode() string }
	if errors.As(err, &c) {
		return c.ErrorCode()
	}
	return ""
}

// remoteAllowed refuses a scoped actor (a user of the user role): the saved remote sources are an admin's,
// with their credentials, so only an admin pulls from them.
func remoteAllowed(ctx context.Context) error {
	if _, scoped := owner.Scope(ctx); scoped {
		return &InputError{Title: "remote downloads are not allowed", Detail: "the remote sources are an admin's: ask an admin to add the download", Forbidden: true}
	}
	return nil
}

// ResolveRemote turns every submission that is a pasted remote address (Kind auto or remote) into one
// that holds the saved source and the path. Other submissions, and every submission when no remote
// downloader is configured, are returned unchanged (and a remote address is then refused by CheckKinds).
// It is safe to call twice.
func (s *Service) ResolveRemote(ctx context.Context, subs []Submission) ([]Submission, error) {
	if s.o.Remote == nil {
		return subs, nil
	}
	var out []Submission
	for i, sub := range subs {
		raw := strings.TrimSpace(sub.URL)
		if sub.Remote != nil || raw == "" || len(sub.NZB) > 0 || (sub.Kind != KindAuto && sub.Kind != SubmitRemote) || kindOfURL(raw) != job.KindRemote {
			if out != nil {
				out = append(out, sub)
			}
			continue
		}
		if err := remoteAllowed(ctx); err != nil {
			return nil, err
		}
		id, rel, err := s.o.Remote.Match(ctx, raw)
		if err != nil {
			// The error is about the address: it never repeats the address itself.
			return nil, &InputError{Title: "remote address not usable", Detail: err.Error(), Code: codeOf(err)}
		}
		if out == nil {
			out = append(out, subs[:i]...)
		}
		sub.URL = ""
		sub.Remote = &RemoteRef{SourceID: id, Path: rel}
		sub.Kind = SubmitRemote
		out = append(out, sub)
	}
	if out == nil {
		return subs, nil
	}
	return out, nil
}

// prepareRemote builds the job of a remote download.
func (s *Service) prepareRemote(ctx context.Context, sub Submission) (job.NewJob, error) {
	if s.o.Remote == nil {
		return job.NewJob{}, &InputError{Title: "remote downloads are not available", Detail: "this installation has no remote downloader", Code: CodeKindNotSupported}
	}
	if err := remoteAllowed(ctx); err != nil {
		return job.NewJob{}, err
	}
	rel, err := remote.CleanRel(sub.Remote.Path)
	if err != nil {
		return job.NewJob{}, &InputError{Title: "invalid remote path", Detail: err.Error()}
	}
	srcName, err := s.o.Remote.Describe(ctx, sub.Remote.SourceID)
	if err != nil {
		return job.NewJob{}, &InputError{Title: "no such remote source", Detail: err.Error(), Code: codeOf(err)}
	}
	category, dir, prio, pp, err := s.options(ctx, sub, nil)
	if err != nil {
		return job.NewJob{}, err
	}
	n := strings.TrimSpace(sub.Name)
	if n == "" && rel != "" {
		n = path.Base(rel)
	}
	if n == "" {
		n = srcName
	}
	name, pw := jobName(Submission{Name: n, Password: sub.Password})
	display := "remote://" + url.PathEscape(srcName)
	if rel != "" {
		display += "/" + rel
	}
	return job.NewJob{
		Name: name, Category: category, Password: pw, Priority: prio, Kind: job.KindRemote,
		OutputDir: dir, PostProcess: &pp, Source: display, NZBHash: job.RemoteHash(sub.Remote.SourceID, rel),
		StartPaused: sub.StartPaused, ViaAPI: sub.ViaAPI, Client: sub.Client, Origin: sub.Origin,
		Remote: &job.RemoteSource{SourceID: sub.Remote.SourceID, Path: rel, DeleteRemote: sub.Remote.DeleteRemote, Item: sub.Remote.Item},
	}, nil
}
