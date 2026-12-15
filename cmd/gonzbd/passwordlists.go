package main

import (
	"context"
	"log/slog"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/mcp"
	"github.com/piwi3910/gonzbd/internal/passwordsrc"
	"github.com/piwi3910/gonzbd/internal/stages"
	"github.com/piwi3910/gonzbd/internal/store"
)

// withSubscribedPasswords adds the subscribed password lists to a policy
// (GONZBD-235). The password list of the policy is the hand-kept one; the
// result holds it first, then the subscribed lists, de-duplicated, with the
// passwords that opened an archive before first in their list. The attempt
// limit of the policy counts them all, and a password that opens an archive is
// remembered. get returns nil until the service exists.
func withSubscribedPasswords(base func(context.Context, job.Job) stages.Policy, get func() *passwordsrc.Service, logger *slog.Logger) func(context.Context, job.Job) stages.Policy {
	return func(ctx context.Context, j job.Job) stages.Policy {
		p := base(ctx, j)
		svc := get()
		if svc == nil {
			return p
		}
		list, err := svc.Passwords(ctx, p.Passwords)
		if err != nil {
			logger.Warn("reading the subscribed password lists", "err", err)
			return p
		}
		p.Passwords, p.Opened = list, svc.Opened
		return p
	}
}

// databaseSecrets lists the literal secrets stored in the database, read from
// its schema: every column that holds one, the subscribed password lists, the
// addresses and headers of their sources and the hand-kept list line by line
// among them (GONZBD-235). The support bundle scrubs its files of them.
func databaseSecrets(ctx context.Context, st *store.Store) []string {
	list, err := mcp.Secrets(ctx, st.Read())
	if err != nil {
		return nil
	}
	return list
}
