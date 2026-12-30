package notify

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
)

// Held jobs (GONZBD-256). Gonzo holds a single job when it cannot go on without the user or the
// system changing something: an archive no password opens, a file the unwanted list refuses, a
// duplicate, a failed intake health check, a full disk, a quota. The user did not pause it, so the
// job.held event tells the user. A push for it offers Resume only where resuming cannot lose data
// or go past a limit the user set; HoldReasons is that decision, one row per reason, and
// docs/notifications.md repeats it.

// Kinds of hold. The names that a job's hold column stores are job.Hold*; HoldDiskFull is the
// waiting_for_space state, which is not a paused job and has no hold column.
const (
	HoldPassword  = job.HoldEncrypted
	HoldUnwanted  = job.HoldUnwanted
	HoldDuplicate = job.HoldDuplicate
	HoldBackup    = job.HoldBackup
	HoldHealth    = job.HoldHealth
	HoldQuota     = job.HoldQuota
	HoldProtocol  = job.HoldProtocolDisabled
	HoldPaused    = job.HoldProtocolPaused
	HoldDiskFull  = "disk_full"
)

// HoldReason is what the notification layer does for one kind of hold.
type HoldReason struct {
	Kind string
	// Label names the reason in a summary of several holds.
	Label string
	// Notify says whether a hold of this kind is announced. A backup copy that waits for its
	// original is on purpose and ends by itself, so it is not.
	Notify bool
	// Resume says whether the push offers a Resume button: only where resuming cannot lose data
	// and cannot download past a limit the user set.
	Resume bool
	// Release says Gonzo lifts the hold by itself (space returns, the quota renews), so a job
	// that goes in and out of it is announced once in HeldCooldown, not at every swing.
	Release bool
	// Why is the reason for the choice of Resume.
	Why string
}

// HoldReasons is the table of reasons, in the order a summary lists them. A kind that is not here
// is announced and offers Open only: a new reason must be added here before it can offer Resume.
var HoldReasons = []HoldReason{
	{Kind: HoldPassword, Label: "Password needed", Notify: true, Resume: true,
		Why: "resuming retries the archive with the passwords known by then; with none new it holds again, and nothing is lost"},
	{Kind: HoldDuplicate, Label: "Possible duplicate", Notify: true, Resume: true,
		Why: "the user chose to check duplicates by hand; resuming downloads the job as asked, and nothing is lost"},
	{Kind: HoldUnwanted, Label: "Unwanted file", Notify: true,
		Why: "resuming accepts a file the user's own list refuses: a decision to make with the file name in view"},
	{Kind: HoldHealth, Label: "Incomplete on the servers", Notify: true,
		Why: "the health check found the job short of articles; downloading it anyway is a decision to make with the figures in view"},
	{Kind: HoldDiskFull, Label: "Disk full", Notify: true, Release: true,
		Why: "the job waits for space and goes on by itself when there is some; a button cannot make room and must not override the free-space margin"},
	{Kind: HoldQuota, Label: "Quota reached", Notify: true, Release: true,
		Why: "resuming would download past an allowance the user set"},
	{Kind: HoldProtocol, Label: "Protocol switched off",
		Why: "the user switched the protocol off a moment ago and switching it on resumes the job; nobody needs telling"},
	{Kind: HoldPaused, Label: "Protocol paused",
		Why: "the user paused the protocol a moment ago and resuming it resumes the job; nobody needs telling"},
	{Kind: HoldBackup, Label: "Backup copy waiting",
		Why: "a backup release waits for its original on purpose and returns to the queue by itself if the original fails"},
}

// HoldReasonOf returns the row of kind; an unknown kind is announced and offers no Resume.
func HoldReasonOf(kind string) HoldReason {
	for _, r := range HoldReasons {
		if r.Kind == kind {
			return r
		}
	}
	return HoldReason{Kind: kind, Label: "Held", Notify: true, Why: "an unknown reason; Open only"}
}

// HoldResumable reports whether a push may offer Resume for a job held for kind. The API checks
// it again when the button is used, against the hold the job has then.
func HoldResumable(kind string) bool { return HoldReasonOf(kind).Resume }

// Bounds of the aggregation.
const (
	// HeldWindow is how long holds are gathered after the first one before they are sent: a burst
	// of holds in it is one message. It does not extend with each hold, so a message is never
	// more than HeldWindow late.
	HeldWindow = 15 * time.Second
	// MaxHeldBatch bounds the holds kept for one window; more are only counted.
	MaxHeldBatch = 50
	// HeldCooldown is how long a hold that lifts itself (disk full, quota) is not announced again
	// for the same job.
	HeldCooldown = 30 * time.Minute
	// heldFresh is how recent a hold must be for the first sighting of it to count as news; it
	// keeps a restart from announcing every hold already in the queue.
	heldFresh = time.Minute
	// heldSeenCap bounds the jobs the observer remembers.
	heldSeenCap = 4096
)

// HeldJob is a job that was just held.
type HeldJob struct {
	ID, Name string
	// Kind is one of the Hold* kinds.
	Kind string
	// Reason is the explanation the job carries, in words for the user.
	Reason string
	At     time.Time
}

// heldState is the holds gathered in the current window.
type heldState struct {
	mu      sync.Mutex
	pending []HeldJob
	ids     map[string]struct{}
	extra   int // holds past MaxHeldBatch, counted only
	timer   *time.Timer
}

// JobHeld tells the channels that subscribe to job.held that a job was held. Holds that come in
// the next HeldWindow are sent with it, as one summary when there are several. It never blocks.
func (d *Dispatcher) JobHeld(h HeldJob) {
	if !HoldReasonOf(h.Kind).Notify {
		return
	}
	if h.At.IsZero() {
		h.At = time.Now()
	}
	w := d.o.HeldWindow
	if w <= 0 {
		w = HeldWindow
	}
	s := &d.held
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, dup := s.ids[h.ID]; dup {
		return
	}
	switch {
	case len(s.pending) >= MaxHeldBatch:
		s.extra++
	default:
		if s.ids == nil {
			s.ids = map[string]struct{}{}
		}
		s.ids[h.ID] = struct{}{}
		s.pending = append(s.pending, h)
	}
	if s.timer == nil {
		s.timer = time.AfterFunc(w, d.flushHeld)
	}
}

// flushHeld sends the holds of the window that ended.
func (d *Dispatcher) flushHeld() {
	s := &d.held
	s.mu.Lock()
	batch, extra := s.pending, s.extra
	s.pending, s.ids, s.extra, s.timer = nil, nil, 0, nil
	s.mu.Unlock()
	if len(batch) == 0 {
		return
	}
	ctx := context.Background()
	full := heldMessage(batch, extra)
	d.logEvent(ctx, full, func(eid int64) {
		d.fanOutChannels(ctx, EventJobHeld, full, eid)
		if d.o.Push != nil {
			d.fanOutPush(ctx, EventJobHeld, full, eid, func(p PushSub) (Message, bool) { return d.heldFor(ctx, batch, extra, full, p) })
		}
	})
}

// heldFor is what one device is told: the whole message when it may know every job in it, the
// holds of the jobs it may know otherwise, and nothing when there are none (a user's device is
// told about its own jobs only).
func (d *Dispatcher) heldFor(ctx context.Context, batch []HeldJob, extra int, full Message, p PushSub) (Message, bool) {
	if d.o.PushVisible == nil {
		return full, true
	}
	var mine []HeldJob
	for _, h := range batch {
		if d.o.PushVisible(ctx, p.UserID, Message{Type: EventJobHeld, TargetType: "job", TargetID: h.ID}) {
			mine = append(mine, h)
		}
	}
	switch {
	case len(mine) == 0:
		return Message{}, false
	case len(mine) == len(batch):
		return full, true
	}
	return heldMessage(mine, 0), true
}

// heldMessage is the message of one hold, or the summary of several.
func heldMessage(batch []HeldJob, extra int) Message {
	m := Message{Type: EventJobHeld, At: batch[0].At, Level: "warn", Source: "job"}
	if len(batch) == 1 && extra == 0 {
		h := batch[0]
		m.Title, m.Detail = h.Name+" is held", clip(h.Reason, 300)
		m.TargetType, m.TargetID, m.Hold = "job", h.ID, h.Kind
		return m
	}
	n := len(batch) + extra
	m.Title = fmt.Sprintf("%d jobs are held", n)
	counts := map[string]int{}
	for _, h := range batch {
		counts[h.Kind]++
	}
	var parts []string
	for _, r := range HoldReasons {
		if c := counts[r.Kind]; c > 0 {
			parts = append(parts, fmt.Sprintf("%s: %d", r.Label, c))
			delete(counts, r.Kind)
		}
	}
	for _, k := range slices.Sorted(maps.Keys(counts)) { // kinds this build does not know
		parts = append(parts, fmt.Sprintf("%s: %d", HoldReasonOf(k).Label, counts[k]))
	}
	var names []string
	for _, h := range batch[:min(3, len(batch))] {
		names = append(names, h.Name)
	}
	detail := strings.Join(parts, ", ") + ". " + strings.Join(names, ", ")
	if more := n - len(names); more > 0 {
		detail += fmt.Sprintf(" and %d more", more)
	}
	m.Detail = clip(detail, 300)
	return m
}

// HoldLookup reads the hold a paused job waits on ("" for a pause by the user).
type HoldLookup func(ctx context.Context, id string) (string, error)

// NewHeldObserver returns a job.Repo.OnChange listener that calls tell once for each hold a job
// enters: a paused job that carries a hold, or a job waiting for space. A pause by the user is not
// a hold, a job that stays held through further changes is told once, and a hold already in the
// queue when Gonzo starts is not news. A hold that lifts itself (Release) is told again only
// after HeldCooldown. It does no I/O but the lookup of the hold of a paused job.
func NewHeldObserver(holdOf HoldLookup, tell func(HeldJob)) func(job.Job) {
	var mu sync.Mutex
	held := map[string]string{}
	told := map[string]time.Time{}
	return func(j job.Job) {
		kind := ""
		switch j.State {
		case job.Paused:
			kind, _ = holdOf(context.Background(), j.ID)
		case job.WaitingForSpace:
			kind = HoldDiskFull
		}
		mu.Lock()
		prev, was := held[j.ID]
		if kind == "" {
			delete(held, j.ID)
			mu.Unlock()
			return
		}
		if len(held) >= heldSeenCap {
			clear(held)
		}
		held[j.ID] = kind
		now := time.Now()
		switch {
		case was && prev == kind:
			mu.Unlock()
			return
		case !was && now.Sub(j.UpdatedAt) > heldFresh:
			mu.Unlock()
			return
		}
		if HoldReasonOf(kind).Release {
			key := j.ID + "/" + kind
			if at, ok := told[key]; ok && now.Sub(at) < HeldCooldown {
				mu.Unlock()
				return
			}
			if len(told) >= heldSeenCap {
				clear(told)
			}
			told[key] = now
		}
		mu.Unlock()
		tell(HeldJob{ID: j.ID, Name: j.Name, Kind: kind, Reason: j.Explanation, At: now})
	}
}
