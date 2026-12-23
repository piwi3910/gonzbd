package remotedl

import (
	"context"
	"fmt"
	"net/url"
	"path"
	"strings"

	"github.com/piwi3910/gonzbd/internal/backup/remote"
)

// Codes of a pasted address that cannot become a remote job; the API answers them as the "reason" of a
// 422.
const (
	// CodeSourceUnknown: no saved remote source is for that server.
	CodeSourceUnknown = "remote_source_unknown"
	// CodeCredentialsInURL: the address carries a password; credentials belong in a remote source.
	CodeCredentialsInURL = "remote_credentials_in_url" //nolint:gosec // a code name, not a credential
	// CodeOutsideSource: the path is not inside the folder of the source.
	CodeOutsideSource = "remote_outside_source"
	// CodeAmbiguous: more than one source fits.
	CodeAmbiguous = "remote_source_ambiguous"
)

// MatchError says why an address cannot be matched to a source. Its text never repeats the address's
// credentials.
type MatchError struct {
	Code string
	Msg  string
}

func (e *MatchError) Error() string { return e.Msg }

func matchErr(code, format string, args ...any) *MatchError {
	return &MatchError{Code: code, Msg: fmt.Sprintf(format, args...)}
}

// Match maps a pasted ftp, ftps, sftp, webdav, webdavs or s3 address onto a saved remote source and a
// path inside it. A bare address never carries its own credentials into a job: a password in it is
// refused (it would otherwise be stored or logged), and the user name, when given, must be the source's.
// The job keeps the source's id and the path, nothing else of the address.
func (r *Sources) Match(ctx context.Context, raw string) (id, rel string, err error) {
	u, perr := url.Parse(strings.TrimSpace(raw))
	if perr != nil || u.Host == "" && u.Scheme != "s3" {
		return "", "", matchErr(CodeSourceUnknown, "the address cannot be read as a remote file address")
	}
	if u.User != nil {
		if _, has := u.User.Password(); has {
			return "", "", matchErr(CodeCredentialsInURL, "the address carries a password: put the credentials in a remote source (Settings, Downloads) and use the address without them")
		}
	}
	all, err := r.List(ctx)
	if err != nil {
		return "", "", err
	}
	scheme := strings.ToLower(u.Scheme)
	urlPath := u.Path
	if strings.Contains(urlPath, "..") {
		// path.Clean below would fold it away; a path that mentions .. is refused instead.
		for _, seg := range strings.Split(urlPath, "/") {
			if seg == ".." {
				return "", "", matchErr(CodeOutsideSource, "the path leaves the folder of the source")
			}
		}
	}
	type hit struct {
		src  Source
		rel  string
		deep int
	}
	var hits []hit
	outside, outsideRoot := "", ""
	for _, s := range all {
		root, ok := matches(s, scheme, u)
		if !ok {
			continue
		}
		p := path.Clean("/" + strings.TrimLeft(urlPath, "/"))
		root = path.Clean("/" + root)
		var in string
		switch {
		case root == "/":
			in = strings.TrimPrefix(p, "/")
		case p == root:
			in = ""
		case strings.HasPrefix(p, root+"/"):
			in = strings.TrimPrefix(p, root+"/")
		default:
			outside, outsideRoot = s.Name, root
			continue
		}
		if c, cerr := remote.CleanRel(in); cerr != nil {
			return "", "", matchErr(CodeOutsideSource, "the path leaves the folder of the source")
		} else {
			in = c
		}
		hits = append(hits, hit{s, in, len(root)})
	}
	if len(hits) == 0 {
		if outside != "" {
			return "", "", matchErr(CodeOutsideSource, "the path is not inside the folder %s of the remote source %q: use a path under it, or add a source for that folder", outsideRoot, outside)
		}
		return "", "", matchErr(CodeSourceUnknown, "no saved remote source is for that server: add one in Settings, Downloads, then add the download again")
	}
	best := hits[0]
	for _, h := range hits[1:] {
		if h.deep > best.deep {
			best = h
		}
	}
	n := 0
	for _, h := range hits {
		if h.deep == best.deep {
			n++
		}
	}
	if n > 1 {
		return "", "", matchErr(CodeAmbiguous, "more than one remote source fits that address: choose the source by name when adding the download")
	}
	return best.src.ID, best.rel, nil
}

// matches reports whether source s is the server the address u (of scheme) names, and returns the
// folder the source is rooted at, in the address's path terms.
func matches(s Source, scheme string, u *url.URL) (root string, ok bool) {
	user := ""
	if u.User != nil {
		user = u.User.Username()
	}
	if user != "" && s.Config.Username != user {
		return "", false
	}
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	samePort := func(def int) bool {
		want := def
		if port != "" {
			want = 0
			_, _ = fmt.Sscan(port, &want)
		}
		have := s.Config.Port
		if have == 0 {
			have = def
		}
		return want == have
	}
	switch s.Kind {
	case remote.KindFTP:
		implicit := s.Config.TLS == remote.TLSImplicit
		def := 21
		if implicit {
			def = 990
		}
		switch scheme {
		case "ftp":
			if implicit {
				return "", false
			}
		case "ftps":
			if s.Config.TLS == remote.TLSNone || s.Config.TLS == "" {
				return "", false
			}
		default:
			return "", false
		}
		return s.Config.Path, strings.EqualFold(s.Config.Host, host) && samePort(def)
	case remote.KindSFTP:
		return s.Config.Path, scheme == "sftp" && strings.EqualFold(s.Config.Host, host) && samePort(22)
	case remote.KindWebDAV:
		su, err := url.Parse(s.Config.URL)
		if err != nil {
			return "", false
		}
		want := "webdav"
		if su.Scheme == "https" {
			want = "webdavs"
		}
		if scheme != want || !strings.EqualFold(su.Hostname(), host) {
			return "", false
		}
		defp := 80
		if su.Scheme == "https" {
			defp = 443
		}
		sp := su.Port()
		if sp == "" {
			sp = fmt.Sprint(defp)
		}
		if port == "" {
			port = fmt.Sprint(defp)
		}
		return strings.TrimRight(su.Path, "/"), sp == port
	case remote.KindS3:
		return s.Config.Path, scheme == "s3" && strings.EqualFold(s.Config.Bucket, host)
	}
	return "", false
}

// ErrorCode is the stable machine code of the refusal (see the Code constants).
func (e *MatchError) ErrorCode() string { return e.Code }
