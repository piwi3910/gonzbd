package engine

import "github.com/piwi3910/gonzo/internal/job"

// KindProtocolPaused is the hold of a queued job whose protocol the user paused (GONZBD-311).
const KindProtocolPaused = job.HoldProtocolPaused

// ProtocolPausedAdmitter holds a queued job while its protocol is paused: the job is accepted and
// waits, and the jobs of other protocols start as before. Pausing pauses the jobs already
// downloading; this keeps the rest of the protocol from starting. paused reads memory or a cache,
// never the network. The global pause is separate and wins: it holds every job whatever this says.
func ProtocolPausedAdmitter(paused func() map[job.Kind]bool) Admitter {
	return AdmitFunc{Name: KindProtocolPaused, Fn: func(j job.Job, _ *AdmitSnapshot) (bool, string) {
		if paused()[j.Kind.OrNZB()] {
			return false, "The protocol is paused"
		}
		return true, ""
	}}
}
