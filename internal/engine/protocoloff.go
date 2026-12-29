package engine

import "github.com/piwi3910/gonzo/internal/job"

// KindProtocolDisabled is the hold of a queued job whose protocol the user switched off (GONZBD-308).
const KindProtocolDisabled = job.HoldProtocolDisabled

// ProtocolAdmitter holds a queued job while its protocol is switched off. Switching a protocol off
// pauses its jobs; this is the second line, for a job that comes back to the queue anyway (resumed by
// hand, retried, converted from another kind) so that nothing of an off protocol starts. off reads
// memory or a cache, never the network.
func ProtocolAdmitter(off func() map[job.Kind]bool) Admitter {
	return AdmitFunc{Name: KindProtocolDisabled, Fn: func(j job.Job, _ *AdmitSnapshot) (bool, string) {
		if off()[j.Kind.OrNZB()] {
			return false, "The protocol is switched off"
		}
		return true, ""
	}}
}
