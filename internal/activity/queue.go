package activity

import (
	"context"
	"fmt"
	"time"
)

// Why the queue is paused, as QueueState.Kind names it.
const (
	PauseManual   = "manual"   // someone paused it (GUI, API or the SABnzbd API)
	PauseTimed    = "timed"    // a pause that ends by itself at Until
	PauseVacation = "vacation" // vacation mode is in force
	PauseRule     = "rule"     // a schedule rule named Name pauses downloads
)

// QueueState is whether the queue issues downloads, and why not. It is read
// from the stored switches, so a transient pause (a backup restore, a full
// disk) is not part of it.
type QueueState struct {
	Paused bool
	// Kind says why it is paused (Pause* above); for a queue that runs it
	// says what holds it running: PauseManual when someone resumed it by hand
	// against a rule, empty otherwise.
	Kind string
	// Name is the schedule rule, when Kind is PauseRule.
	Name string
	// Until is when the pause ends by itself, when known.
	Until time.Time
}

// SetQueueState gives the service the function that reads the queue's state.
// Without it queue pauses are not recorded.
func (s *Service) SetQueueState(f func(ctx context.Context) (QueueState, error)) {
	s.mu.Lock()
	s.queueState = f
	s.mu.Unlock()
}

// ObserveQueue compares the state of the queue with the last one seen and
// records "queue.paused" or "queue.resumed" when it changed, with the reason.
// It is called when something changes the pause switch and by the watcher at
// every poll, so a change is recorded once however it is noticed, and a
// pause followed by a resume between two polls still leaves both entries
// when the caller observes each. The first observation only sets the
// baseline: a pause that was stored before the start is not news.
func (s *Service) ObserveQueue(ctx context.Context) {
	s.mu.Lock()
	f := s.queueState
	s.mu.Unlock()
	if f == nil {
		return
	}
	// Reading and comparing happen under one lock, so two observers cannot
	// swap the order of two changes.
	s.queueMu.Lock()
	defer s.queueMu.Unlock()
	st, err := f(ctx)
	if err != nil {
		return
	}
	if !s.queueKnown {
		s.queueKnown, s.queueLast = true, st
		return
	}
	prev := s.queueLast
	if st.Paused == prev.Paused {
		if st.Paused {
			s.queueLast = st // the reason may have changed; the pause did not
		}
		return
	}
	s.queueLast = st
	e := Event{Source: SourceQueue, Level: LevelInfo}
	if st.Paused {
		e.Type, e.Title, e.Detail = "queue.paused", "Queue paused", pauseReason(st)
	} else {
		e.Type, e.Level, e.Title, e.Detail = "queue.resumed", LevelSuccess, "Queue resumed", resumeReason(prev, st, s.now())
	}
	s.Note(ctx, e)
}

func hhmm(t time.Time) string { return t.Local().Format("15:04") }

func pauseReason(st QueueState) string {
	until := ""
	if !st.Until.IsZero() {
		until = " until " + hhmm(st.Until)
	}
	switch st.Kind {
	case PauseTimed:
		return "Timed pause" + until
	case PauseVacation:
		return "Vacation mode" + until
	case PauseRule:
		return fmt.Sprintf("Schedule rule %q%s", st.Name, until)
	}
	return "Paused manually"
}

func resumeReason(prev, now QueueState, at time.Time) string {
	// A timed pause that reached its end ended by itself, even if the
	// scheduler has not yet let go of the manual hold it left.
	if prev.Kind == PauseTimed && !prev.Until.IsZero() && !at.Before(prev.Until) {
		return "The timed pause ended"
	}
	if now.Kind == PauseManual {
		return "Resumed manually"
	}
	switch prev.Kind {
	case PauseTimed:
		return "Resumed manually"
	case PauseVacation:
		return "Vacation mode ended"
	case PauseRule:
		return fmt.Sprintf("Schedule rule %q ended", prev.Name)
	}
	return "Resumed"
}
