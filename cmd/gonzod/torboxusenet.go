package main

import (
	"context"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/engine"
	"github.com/piwi3910/gonzo/internal/job"
)

// torboxPolicy tells the engine how a job's category uses TorBox Usenet (GONZBD-296). A category that
// says nothing follows the default category, which says off unless set. The account is the category's
// own TorBox account, else the TorBox account of its debrid route, else the first TorBox account; a
// route without an account (none exists, or the one named was removed) gets an empty AccountID.
func torboxPolicy(cats *categories.Repo, accounts *debrid.Accounts) func(context.Context, job.Job) engine.TorboxPolicy {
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
		for _, id := range []string{account, route} {
			if id == "" || id == categories.DebridNone {
				continue
			}
			if a, err := accounts.Get(ctx, id); err == nil && a.Service == debrid.TorBox {
				pol.AccountID = a.ID
				return pol
			}
		}
		if list, err := accounts.List(ctx); err == nil {
			for _, a := range list {
				if a.Service == debrid.TorBox {
					pol.AccountID = a.ID
					break
				}
			}
		}
		return pol
	}
}
