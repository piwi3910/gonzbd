package nntp

import (
	"context"
	"errors"
)

// ErrNoSpareConnection is returned by Probe when every connection the pool
// may hold (or the shared account allowance) is busy downloading.
var ErrNoSpareConnection = errors.New("nntp: no spare connection to probe with")

// Probe asks the server with STAT, on a connection of its own, which of ids
// it has, without transferring any article. It counts toward the pool's
// connection ceiling and the account allowance like a download connection,
// and it gives up with ErrNoSpareConnection instead of waiting when both are
// used up. found[i] says whether ids[i] exists; when a probe fails other than
// by a missing article, found holds the answers so far (a prefix of ids) next
// to the error.
func (p *Pool) Probe(ctx context.Context, ids []string) (found []bool, err error) {
	for _, id := range ids {
		if err := validID(id); err != nil {
			return nil, err
		}
	}
	if err := p.reserveProbe(); err != nil {
		return nil, err
	}
	defer p.releaseProbe()
	c, err := Dial(ctx, p.cfg)
	if err != nil {
		return nil, err
	}
	defer func() { _ = c.Close() }()
	found = make([]bool, 0, len(ids))
	for _, id := range ids {
		switch err := c.Stat(ctx, id); {
		case err == nil:
			found = append(found, true)
		case errors.Is(err, ErrArticleNotFound):
			found = append(found, false)
		default:
			return found, err
		}
	}
	return found, nil
}

// reserveProbe takes a dial slot and an account slot, closing an idle
// download connection to make room when the pool is at its ceiling.
func (p *Pool) reserveProbe() error {
	for range 3 {
		p.mu.Lock()
		if p.closed {
			p.mu.Unlock()
			return ErrPoolClosed
		}
		if p.liveLocked()+p.dialing < p.ceilingLocked() {
			p.dialing++
			p.mu.Unlock()
			if p.o.Account != nil && !p.o.Account.tryAcquire() && (!p.o.Account.reclaimIdle(p) || !p.o.Account.tryAcquire()) {
				p.mu.Lock()
				p.dialing--
				p.notifyLocked()
				p.mu.Unlock()
				return ErrNoSpareConnection
			}
			return nil
		}
		p.mu.Unlock()
		if !p.closeOneIdle() {
			break
		}
	}
	return ErrNoSpareConnection
}

func (p *Pool) releaseProbe() {
	p.mu.Lock()
	p.dialing--
	p.notifyLocked()
	p.mu.Unlock()
	if p.o.Account != nil {
		p.o.Account.release()
	}
}
