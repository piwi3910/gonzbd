package api

import (
	"context"
	"net/http"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/settings"
)

// Pausing one protocol (GONZBD-311). PUT /status takes paused_protocols (the protocols that are
// paused, replacing the list) and protocol_pause_until (a time per protocol; null lifts the end).
// A paused protocol still takes new jobs: they wait. Its downloading jobs are paused with the hold
// protocol_paused, its queued jobs are held by the engine, the other protocols run on. The global
// pause (downloads_paused) is separate and wins.

// protocolPauseRequest is the part of the PUT /status body about protocols.
type protocolPauseRequest struct {
	Paused *[]string `json:"paused_protocols"`
	// Until maps a protocol to when its pause ends by itself; null clears the end. A protocol named
	// here that is not paused is paused until then.
	Until map[string]*time.Time `json:"protocol_pause_until"`
}

func (p protocolPauseRequest) present() bool { return p.Paused != nil || len(p.Until) > 0 }

// plan validates the request against the pauses in force and returns the paused set to store. It
// answers a 400 itself and reports false when the request is wrong.
func (p protocolPauseRequest) plan(w http.ResponseWriter, cur settings.PausedProtocols, now time.Time) (settings.PausedProtocols, bool) {
	next := settings.PausedProtocols{}
	if p.Paused == nil {
		for k, t := range cur {
			next[k] = t
		}
	} else {
		for _, name := range *p.Paused {
			k, ok := job.ParseKind(name)
			if !ok {
				writeFieldErr(w, "unknown protocol", "use "+knownProtocols(), "paused_protocols")
				return nil, false
			}
			next[k] = cur[k] // a pause that goes on keeps its end
		}
	}
	for name, t := range p.Until {
		k, ok := job.ParseKind(name)
		if !ok {
			writeFieldErr(w, "unknown protocol", "use "+knownProtocols(), "protocol_pause_until."+name)
			return nil, false
		}
		if _, listed := next[k]; !listed && p.Paused != nil {
			writeFieldErr(w, "invalid protocol_pause_until", "a protocol with a timed pause must be in paused_protocols", "protocol_pause_until."+name)
			return nil, false
		}
		switch {
		case t == nil:
			next[k] = time.Time{}
		case !t.After(now) || t.After(now.Add(maxTimedStatus)):
			writeFieldErr(w, "invalid protocol_pause_until", "must be a time in the future, at most a year ahead", "protocol_pause_until."+name)
			return nil, false
		default:
			next[k] = *t
		}
	}
	return next, true
}

// applyProtocolPause stores next and moves the jobs: the protocols that left the set resume their
// jobs, the ones that joined pause their downloading jobs. The setting is written first, so the
// engine already holds the queued jobs when the running ones stop.
func applyProtocolPause(ctx context.Context, set *settings.Store, jobs *job.Repo, cur, next settings.PausedProtocols) error {
	if err := set.SetProtocolsPaused(ctx, next); err != nil {
		return err
	}
	var added, removed []job.Kind
	for _, k := range job.AllKinds {
		_, was := cur[k]
		_, is := next[k]
		switch {
		case is && !was:
			added = append(added, k)
		case was && !is:
			removed = append(removed, k)
		}
	}
	if len(removed) > 0 {
		if _, err := jobs.ResumeProtocolRuns(ctx, removed); err != nil {
			return err
		}
	}
	if len(added) > 0 {
		if _, err := jobs.PauseProtocolRuns(ctx, added); err != nil {
			return err
		}
	}
	return nil
}

// pausedProtocolsDTO lists the paused protocols in the order of job.AllKinds and their ends.
func pausedProtocolsDTO(p settings.PausedProtocols) (list []string, until map[string]time.Time) {
	list = []string{}
	for _, k := range job.AllKinds {
		t, ok := p[k]
		if !ok {
			continue
		}
		list = append(list, string(k))
		if !t.IsZero() {
			if until == nil {
				until = map[string]time.Time{}
			}
			until[string(k)] = t
		}
	}
	return list, until
}
