package main

import (
	"context"
	"slices"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/engine"
	"github.com/piwi3910/gonzo/internal/job"
)

// torboxPolicy tells the engine how a job's category uses TorBox Usenet (GONZBD-296). A category that
// says nothing follows the default category, which says off unless set. The account is the category's
// own TorBox account, else the TorBox account of its debrid route, else the first TorBox account; a
// route without an account (none exists, or the one named was removed) gets an empty AccountID.
func torboxPolicy(cats *categories.Repo, mgr *debrid.Manager) func(context.Context, job.Job) engine.TorboxPolicy {
	return func(ctx context.Context, j job.Job) engine.TorboxPolicy {
		c, err := cats.Get(ctx, j.Category)
		if err != nil {
			if c, err = cats.Get(ctx, ""); err != nil {
				return engine.TorboxPolicy{}
			}
		}
		def := c
		if c.Name != categories.Default {
			if d, err := cats.Get(ctx, ""); err == nil {
				def = d
			}
		}
		mode, account, route := c.TorboxUsenet, c.TorboxAccount, c.DebridAccount
		if mode == "" {
			mode = def.TorboxUsenet
		}
		if account == "" {
			account = def.TorboxAccount
		}
		if route == "" {
			route = def.DebridAccount
		}
		if mode != job.TorboxFallback && mode != job.TorboxAlways {
			return engine.TorboxPolicy{Mode: job.TorboxOff}
		}
		pol := engine.TorboxPolicy{Mode: mode}
		// The TorBox accounts in order of preference: the one the category names, the category's own
		// debrid account (or its group) when it is a TorBox one, then every other TorBox account.
		// The first that is healthy with a free slot takes the job (GONZBD-295); when none is, the
		// first that exists does, as before.
		var prefer []string
		for _, id := range append([]string{account, route}, c.DebridAccounts...) {
			if id != "" && id != categories.DebridNone {
				prefer = append(prefer, id)
			}
		}
		if list, err := mgr.Accounts().List(ctx); err == nil {
			for _, a := range list {
				prefer = append(prefer, a.ID)
			}
		}
		var cands []string
		for _, id := range prefer {
			if a, err := mgr.Accounts().Get(ctx, id); err == nil && a.Service == debrid.TorBox && !slices.Contains(cands, id) {
				cands = append(cands, id)
			}
		}
		if len(cands) == 0 {
			return pol
		}
		pol.AccountID = cands[0]
		if a, _, err := mgr.PickAccount(ctx, cands); err == nil {
			pol.AccountID = a.ID
		}
		return pol
	}
}
