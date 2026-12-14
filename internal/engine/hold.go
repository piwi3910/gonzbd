package engine

// DownloadHold reports whether downloads are held because a required server is
// unreachable (GONZBD-179), and why. The hold lifts by itself once the server
// answers a probe; it does not change the global pause switch.
func (e *Engine) DownloadHold() (reason string, held bool) {
	reason, _ = e.health.requiredDown()
	return reason, reason != ""
}
