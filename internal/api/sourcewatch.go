package api

import (
	"context"
	"time"

	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/notify"
)

// sourceWatchEvery is how often the state of the sources is read. The read connects to nothing.
const sourceWatchEvery = 30 * time.Second

// sourceWatcher raises source.down and source.up (GONZBD-329) when the state of a debrid account, a
// remote source or a site changes to or from down in the sources list (GONZBD-304). Usenet servers
// keep server.down, and the torrent network keeps torrent.killswitch, so neither is raised here. It
// raises on a change only: a source that stays down says nothing more, a source that is switched off
// says nothing at all, and how things are at the start is the baseline, not news.
type sourceWatcher struct {
	list func(context.Context) []sourceDTO
	emit func(activity.Event)
	down map[string]bool // the sources that were down at the last look, by id
	seen bool            // the baseline is taken
}

func newSourceWatcher(list func(context.Context) []sourceDTO, emit func(activity.Event)) *sourceWatcher {
	return &sourceWatcher{list: list, emit: emit, down: map[string]bool{}}
}

// watched says whether a source is one this event covers.
func watched(d sourceDTO) bool {
	switch job.Kind(d.Kind) {
	case job.KindDebrid, job.KindRemote, job.KindHTTP:
		return true
	}
	return false
}

// poll compares the list with what it saw last time.
func (w *sourceWatcher) poll(ctx context.Context) {
	now := map[string]bool{}
	for _, d := range w.list(ctx) {
		if !watched(d) || !d.Enabled || d.State == SourceDisabled {
			continue // a source that is switched off raises nothing, and starts again from nothing
		}
		isDown := d.State == SourceDown
		now[d.ID] = isDown
		if !w.seen {
			continue
		}
		was := w.down[d.ID]
		switch {
		case isDown && !was:
			reason := ""
			if d.StateReason != nil {
				reason = d.StateReason.Code
			}
			w.emit(notify.SourceEvent(true, d.Kind, d.ID, d.Name, reason))
		case !isDown && was:
			w.emit(notify.SourceEvent(false, d.Kind, d.ID, d.Name, ""))
		}
	}
	w.down, w.seen = now, true
}

// RunSourceWatch watches the sources until ctx ends and records each change in the activity log.
func (a *API) RunSourceWatch(ctx context.Context) {
	if a.act == nil {
		return
	}
	w := newSourceWatcher(a.sourceList, a.act.Emit)
	w.poll(ctx)
	t := time.NewTicker(sourceWatchEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			w.poll(ctx)
		}
	}
}
