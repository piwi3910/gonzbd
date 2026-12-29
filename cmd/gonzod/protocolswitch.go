package main

import (
	"context"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/settings"
)

// protocolSwitch is the on/off switch of each protocol as the engine and the queue list see it
// (GONZBD-308). They ask many times a second, so Disabled reads the setting once a second at most. The
// job repo asks the settings itself, before it records a job.
type protocolSwitch struct {
	sets *settings.Store
	mu   sync.Mutex
	at   time.Time
	off  map[job.Kind]bool
}

func newProtocolSwitch(sets *settings.Store) *protocolSwitch { return &protocolSwitch{sets: sets} }

// Disabled returns the protocols that are off.
func (p *protocolSwitch) Disabled() map[job.Kind]bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.off == nil || time.Since(p.at) > time.Second {
		off, err := p.sets.ProtocolsDisabled(context.Background())
		if err != nil {
			return p.off // keep the last answer; a read that failed does not switch a protocol off
		}
		p.off, p.at = off, time.Now()
	}
	return p.off
}
