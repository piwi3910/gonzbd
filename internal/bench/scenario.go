package bench

import "time"

// Scenarios are the spec section 17 download scenarios the M1 harness can
// run, with the corpus parameters that define them (docs/spikes/benchmarks.md).
// Scenarios that need M2 (PAR2 repair, obfuscated or RAR releases) and slow
// storage (a healthy run with -dir on a slow volume) are rejected by Prepare
// with an explanation.
var Scenarios = []string{"healthy", "many-small", "few-huge", "missing-fallback", "high-latency"}

// Preset returns the configuration that defines scenario. Unknown or
// not-yet-runnable scenarios return the healthy defaults; Prepare reports why
// they cannot run.
func Preset(scenario string) Config {
	c := Config{Scenario: scenario, Size: 1 << 30, Files: 10, Servers: 1, Conns: 20, Depth: 1, Seed: 1, Verify: true}
	switch scenario {
	case "many-small":
		c.Size, c.Files = 256<<20, 2000
	case "few-huge":
		c.Size, c.Files = 2<<30, 2
	case "missing-fallback":
		c.Servers, c.MissingRatio = 2, 0.05
	case "high-latency":
		c.Latency, c.Depth = 80*time.Millisecond, 4
	}
	return c
}
