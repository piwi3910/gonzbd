package intake

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"
)

// WatchSettings are the live settings of the watched folder.
type WatchSettings struct {
	// Path is the folder; "" disables watching.
	Path string
	// Interval is how often the folder is scanned; DefaultWatchInterval when 0.
	Interval time.Duration
	// CategoryFromSubfolder files <dir>/<category>/x.nzb in that category.
	CategoryFromSubfolder bool
}

// ScanResult is the outcome of one scan.
type ScanResult struct {
	At     time.Time `json:"at"`
	Added  int       `json:"added"`
	Failed int       `json:"failed"`
}

// ErrNotWatching means no folder is being watched.
var ErrNotWatching = errors.New("intake: no folder is watched")

// WatchController runs the watcher for the current WatchSettings and
// restarts it when they change, so the folder can be set at run time.
type WatchController struct {
	sub Submitter
	log *slog.Logger
	ctx context.Context

	// OnRefused, set before Apply, is passed to the watcher (WatchOptions.OnRefused).
	OnRefused func(file string, taken int, refused []Refusal)
	// OnRejected, set before Apply, is passed to the watcher (WatchOptions.OnRejected).
	OnRejected func(file, reason string)

	mu      sync.Mutex
	cur     WatchSettings
	cancel  context.CancelFunc
	done    chan struct{}
	w       *Watcher
	scanned time.Time   // the latest scan, whatever it found
	last    *ScanResult // the latest scan that handled a file
}

// NewWatchController returns a controller that watches nothing until Apply.
// Its watcher stops when ctx ends.
func NewWatchController(ctx context.Context, sub Submitter, log *slog.Logger) *WatchController {
	if log == nil {
		log = slog.Default()
	}
	return &WatchController{sub: sub, log: log, ctx: ctx}
}

// Apply starts, restarts or stops the watcher for s. A scan in progress
// finishes first.
func (c *WatchController) Apply(s WatchSettings) {
	c.mu.Lock()
	c.stopLocked()
	c.cur = s
	if s.Path == "" {
		c.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(c.ctx)
	w := NewWatcher(WatchOptions{
		Dir: s.Path, Submit: c.sub, Interval: s.Interval, Logger: c.log,
		NoSubfolderCategory: !s.CategoryFromSubfolder,
		OnScan:              c.record,
		OnRefused:           c.OnRefused,
		OnRejected:          c.OnRejected,
	})
	done := make(chan struct{})
	c.cancel, c.done, c.w = cancel, done, w
	c.mu.Unlock()
	c.log.Info("watching folder for downloads", "dir", s.Path)
	go func() {
		defer close(done)
		_ = w.Run(ctx)
	}()
}

func (c *WatchController) stopLocked() {
	if c.cancel == nil {
		return
	}
	c.cancel()
	done := c.done
	c.cancel, c.done, c.w = nil, nil, nil
	c.mu.Unlock()
	<-done
	c.mu.Lock()
}

// Stop stops the watcher and waits for it.
func (c *WatchController) Stop() {
	c.mu.Lock()
	c.stopLocked()
	c.mu.Unlock()
}

// Settings returns the settings the watcher runs with.
func (c *WatchController) Settings() WatchSettings {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cur
}

func (c *WatchController) record(added, failed int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.scanned = time.Now()
	if added+failed > 0 {
		c.last = &ScanResult{At: c.scanned, Added: added, Failed: failed}
	}
}

// Last returns the latest scan that submitted or rejected a file (nil when
// none has) and the time of the latest scan of any kind.
func (c *WatchController) Last() (last *ScanResult, scanned time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.last != nil {
		l := *c.last
		last = &l
	}
	return last, c.scanned
}

// scanGap is the pause between the two scans of a manual scan: a file is
// only submitted once it was unchanged in two scans.
const scanGap = time.Second

// Scan scans the folder now, outside the timer, and returns what it did.
func (c *WatchController) Scan(ctx context.Context) (ScanResult, error) {
	c.mu.Lock()
	w := c.w
	c.mu.Unlock()
	if w == nil {
		return ScanResult{}, ErrNotWatching
	}
	added, failed, err := w.ScanStable(ctx, scanGap)
	if err != nil {
		return ScanResult{}, err
	}
	res := ScanResult{Added: added, Failed: failed, At: time.Now()}
	c.record(res.Added, res.Failed)
	return res, nil
}
