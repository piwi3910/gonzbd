package intake

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/torrentmeta"
)

// The kinds of file the watched folder takes (GONZBD-291). Besides NZBs, it
// takes every kind the Add download dialog takes, and each goes through the same
// intake as there, with the same duplicate check, the category of its
// sub-folder and the same checks of what it holds:
//
//   - .torrent: a torrent file;
//   - .magnet: a text file holding one magnet link (what the torrent blackhole
//     of Sonarr and Radarr writes when it saves magnet files);
//   - .metalink and .meta4: a Metalink;
//   - .url: a Windows internet shortcut, [InternetShortcut] with a URL= line;
//   - .txt: a list of links, one web, remote or magnet address per line, blank
//     lines and lines that start with # ignored.
//
// A file that is none of what its name says is moved to .failed with the
// reason. Any other file is left where it is.
type watchKind int

const (
	wkNone watchKind = iota
	wkNZB
	wkTorrent
	wkMagnet
	wkMetalink
	wkShortcut
	wkLinkList
)

// maxWatchLinks caps the addresses of one link file, so a large text file is
// not taken for a list of downloads.
const maxWatchLinks = 500

// linkSchemes are the address schemes a link file may hold: web addresses and
// the saved-source protocols of remote downloads (which must name a saved
// source, as a pasted remote address must).
var linkSchemes = map[string]bool{
	"http": true, "https": true, "ftp": true, "ftps": true, "sftp": true,
	"webdav": true, "webdavs": true, "s3": true,
}

// handleOther takes a file that is not an NZB.
func (w *Watcher) handleOther(ctx context.Context, c candidate, sig fileSig, raw []byte) {
	name := filepath.Base(c.path)
	var subs []Submission
	switch kind := watchKindOf(name); kind {
	case wkTorrent, wkMetalink:
		// An upload, as the Add download dialog sends it: intake knows a torrent file
		// or a Metalink by its name and its content.
		subs = []Submission{{NZB: raw, Filename: name, Category: c.category, Kind: KindAuto}}
	default:
		links, err := parseLinkFile(kind, raw)
		if err != nil {
			w.reject(c, sig, RedactText(err.Error()))
			return
		}
		for _, l := range links {
			sub := Submission{URL: l, Category: c.category, Kind: KindAuto}
			if DetectKind(sub) == job.KindTorrent {
				sub.Kind = SubmitTorrent
			}
			subs = append(subs, sub)
		}
	}
	var ids []string
	var bad []string
	for _, sub := range subs {
		got, err := w.o.Submit.Submit(ctx, sub)
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, ErrShuttingDown) {
				return // shutting down: leave the file for the next start
			}
			bad = append(bad, lineReason(len(subs), sub, err))
			continue
		}
		ids = append(ids, got...)
	}
	if len(ids) == 0 {
		w.reject(c, sig, strings.Join(bad, "; "))
		return
	}
	w.added++
	w.log.Info("watched file submitted", "file", name, "category", c.category, "jobs", ids)
	note := ""
	if len(bad) > 0 {
		note = strings.Join(bad, "; ")
		w.log.Warn("watched link file: some links were not added", "file", name, "added", len(ids), "refused", len(bad))
		if w.o.OnRejected != nil {
			w.o.OnRejected(name, fmt.Sprintf("%d of %d links were added; not added: %s", len(ids), len(subs), note))
		}
	}
	if w.o.KeepFiles {
		w.done[c.path] = sig
		return
	}
	if merr := moveAsideNote(w.o.Dir, ProcessedDir, c.path, "", note); merr != nil {
		w.done[c.path] = sig // or the next scan would submit it again
		w.log.Error("moving a submitted file aside", "file", c.path, "err", merr)
	}
}

// lineReason says why one submission of a file was not added, naming the link
// (redacted) when the file holds several.
func lineReason(total int, sub Submission, err error) string {
	reason := err.Error()
	var dup *ErrDuplicate
	if errors.As(err, &dup) {
		reason = "duplicate of job " + dup.ExistingID + " (" + dup.ExistingName + ")"
	}
	reason = RedactText(reason)
	if sub.URL != "" && total > 1 {
		return RedactURL(sub.URL) + ": " + reason
	}
	return reason
}

// parseLinkFile reads the addresses of a .magnet, .url or .txt file. It is
// strict: a file that holds anything else is refused with the reason, and no
// address is taken from a file that has one bad line.
func parseLinkFile(kind watchKind, raw []byte) ([]string, error) {
	raw = bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))
	if !utf8.Valid(raw) || bytes.IndexByte(raw, 0) >= 0 {
		return nil, errors.New("the file is not a text file in UTF-8")
	}
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	var links []string
	switch kind {
	case wkShortcut:
		l, err := shortcutURL(text)
		if err != nil {
			return nil, err
		}
		links = []string{l}
	case wkMagnet:
		links = textLines(text)
		if len(links) != 1 {
			return nil, fmt.Errorf("a .magnet file holds one magnet link, this one holds %d lines of text", len(links))
		}
		if !torrentmeta.LooksLikeMagnet(links[0]) {
			return nil, errors.New("the file does not hold a magnet link")
		}
	default:
		links = textLines(text)
		if len(links) == 0 {
			return nil, errors.New("the file holds no link: a link file has one address per line")
		}
		if len(links) > maxWatchLinks {
			return nil, fmt.Errorf("the file holds %d links; the limit is %d", len(links), maxWatchLinks)
		}
	}
	for i, l := range links {
		if err := checkLink(l); err != nil {
			if len(links) == 1 {
				return nil, err
			}
			return nil, fmt.Errorf("link %d: %w", i+1, err)
		}
	}
	return links, nil
}

// textLines returns the lines that hold something: blank lines and lines that
// start with # are dropped, the others are trimmed.
func textLines(text string) []string {
	var out []string
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		out = append(out, l)
	}
	return out
}

// shortcutURL reads the address of a Windows internet shortcut.
func shortcutURL(text string) (string, error) {
	inSection, found := false, false
	addr := ""
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "[") && strings.HasSuffix(l, "]") {
			inSection = strings.EqualFold(l, "[InternetShortcut]")
			found = found || inSection
			continue
		}
		if !inSection {
			continue
		}
		if k, v, ok := strings.Cut(l, "="); ok && strings.EqualFold(strings.TrimSpace(k), "URL") {
			if addr != "" {
				return "", errors.New("the shortcut has more than one URL line")
			}
			addr = strings.TrimSpace(v)
		}
	}
	if !found {
		return "", errors.New("not an internet shortcut: there is no [InternetShortcut] section")
	}
	if addr == "" {
		return "", errors.New("the internet shortcut has no URL line")
	}
	return addr, nil
}

// checkLink checks that raw is a magnet link or a web or remote address. The
// reason never repeats the address, which may carry a key.
func checkLink(raw string) error {
	if strings.ContainsAny(raw, " \t") {
		return errors.New("a line that is not an address (it holds spaces)")
	}
	if torrentmeta.LooksLikeMagnet(raw) {
		if _, err := torrentmeta.ParseMagnet(raw); err != nil {
			return fmt.Errorf("invalid magnet link: %w", err)
		}
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil {
		return errors.New("an address that cannot be parsed")
	}
	if u.Scheme == "" {
		return errors.New("a line that is not an address: it has no scheme (use http, https, ftp, sftp, webdav, s3 or magnet)")
	}
	if !linkSchemes[strings.ToLower(u.Scheme)] {
		return fmt.Errorf("unsupported address scheme %q (use http, https, ftp, ftps, sftp, webdav, webdavs, s3 or magnet)", u.Scheme)
	}
	if u.Hostname() == "" {
		return errors.New("an address without a host")
	}
	return nil
}
