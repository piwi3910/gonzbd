package remotedl

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/piwi3910/gonzo/internal/backup/remote"
)

// Errors of Probe.
var (
	// ErrBusy means every transfer the source allows is in use.
	ErrBusy = errors.New("remotedl: every transfer of the source is in use")
	// ErrNoFile means the source's folder holds no file to read.
	ErrNoFile = errors.New("remotedl: the source holds no file to read")
)

// ProbeResult is what a timed read measured.
type ProbeResult struct {
	// Source is the name the user gave the source.
	Source      string
	Bytes       int64
	FirstByteMs int64
	Seconds     float64
	// Capped says the read ended on its byte or time limit before the file ended.
	Capped bool
}

// probeFolders is how many folders directly in the root Probe lists at most to find a file.
const probeFolders = 20

// Probe reads the largest file it finds in the source's folder (that folder and the folders directly in
// it), for at most maxBytes and limit, and throws the bytes away: a speed test of the source. It takes one
// of the source's transfers and never waits for one: when jobs hold them all it returns ErrBusy. Nothing
// is written, and the bytes are not counted in the statistics. An error never holds the source's secrets.
func (d *Downloader) Probe(ctx context.Context, sourceID string, maxBytes int64, limit time.Duration) (ProbeResult, error) {
	src, err := d.o.Sources.Get(ctx, sourceID)
	if err != nil {
		return ProbeResult{}, err
	}
	res := ProbeResult{Source: src.Name}
	sem := d.sem(src)
	if !sem.tryAcquire() {
		return res, ErrBusy
	}
	defer sem.release()
	tctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	var env remote.Env
	if d.o.Env != nil {
		env = d.o.Env()
	}
	tr, err := d.o.Open(tctx, src.Kind, src.Config, src.Secrets, env)
	if err != nil {
		return res, Scrub(err, src.Secrets)
	}
	defer func() { _ = tr.Close() }()
	file, err := probeFile(tctx, tr)
	if err != nil {
		if ctx.Err() != nil {
			return res, ctx.Err()
		}
		if errors.Is(err, ErrNoFile) {
			return res, err
		}
		return res, Scrub(err, src.Secrets)
	}
	start := time.Now()
	rc, err := tr.OpenAt(tctx, file, 0)
	if err != nil {
		if ctx.Err() != nil {
			return res, ctx.Err()
		}
		return res, Scrub(err, src.Secrets)
	}
	defer func() { _ = rc.Close() }()
	buf := make([]byte, copyBuf)
	var first time.Time
	for res.Bytes < maxBytes {
		want := buf
		if rest := maxBytes - res.Bytes; int64(len(want)) > rest {
			want = want[:rest]
		}
		n, rerr := rc.Read(want)
		if n > 0 {
			if first.IsZero() {
				first = time.Now()
				res.FirstByteMs = first.Sub(start).Milliseconds()
			}
			res.Bytes += int64(n)
		}
		if rerr != nil {
			if errors.Is(rerr, io.EOF) {
				break
			}
			if ctx.Err() != nil {
				return res, ctx.Err()
			}
			if tctx.Err() != nil {
				res.Capped = true // the time ran out
				break
			}
			return res, Scrub(rerr, src.Secrets)
		}
	}
	if !first.IsZero() {
		res.Seconds = time.Since(first).Seconds()
	}
	if res.Bytes >= maxBytes {
		res.Capped = true
	}
	return res, nil
}

// probeFile finds the largest file in the root folder of tr and in the folders directly in it.
func probeFile(ctx context.Context, tr remote.Tree) (string, error) {
	var best string
	var bestSize int64
	scan := func(dir string) ([]string, error) {
		es, err := tr.List(ctx, dir)
		if err != nil {
			return nil, err
		}
		var dirs []string
		for _, e := range es {
			if safeName(e.Name) != nil {
				continue
			}
			p := e.Name
			if dir != "" {
				p = dir + "/" + e.Name
			}
			if e.Dir {
				dirs = append(dirs, p)
			} else if e.Size > bestSize {
				best, bestSize = p, e.Size
			}
		}
		return dirs, nil
	}
	dirs, err := scan("")
	if err != nil {
		return "", err
	}
	for i, d := range dirs {
		if i >= probeFolders {
			break
		}
		if _, err := scan(d); err != nil && ctx.Err() != nil {
			return "", ctx.Err()
		}
	}
	if best == "" {
		return "", ErrNoFile
	}
	return best, nil
}
