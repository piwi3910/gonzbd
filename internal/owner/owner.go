// Package owner is who a request acts for (GONZBD-241, GONZBD-ADR-20). Every job has an owner:
// the id of the user that added it, or System (0) for what no person added (the watched folder,
// RSS feeds, an app using a global key). The auth middleware, the SABnzbd API and the MCP
// endpoint put an Actor into the context of a request; the job store reads it there. An actor
// that is Scoped (the user role, or a per-app key a user owns) sees and changes only the jobs it
// owns, in every query of the store, so no handler has to remember a check. Admins and viewers
// are not scoped: they see every job, and the owner of each.
package owner

import "context"

// System owns the jobs no person added.
const System int64 = 0

// Actor is who a request acts for.
type Actor struct {
	// ID is the user the request acts as; System (0) for a request without a person (a global
	// key, the watched folder, RSS).
	ID int64
	// Scoped limits the actor to the jobs it owns.
	Scoped bool
}

type key struct{}

// With returns ctx with the actor.
func With(ctx context.Context, a Actor) context.Context {
	return context.WithValue(ctx, key{}, a)
}

// From returns the actor of ctx; the zero Actor (System, not scoped) when there is none, as in
// the engine and the background jobs.
func From(ctx context.Context) Actor {
	a, _ := ctx.Value(key{}).(Actor)
	return a
}

// Scope returns the owner a scoped ctx is limited to.
func Scope(ctx context.Context) (id int64, scoped bool) {
	a := From(ctx)
	return a.ID, a.Scoped
}

// Cond is the SQL condition, with a leading " AND ", that limits a query on the jobs table to the
// jobs the scoped actor of ctx owns; empty when ctx is not scoped. It is how raw queries that
// read or change jobs by id stay inside the scope.
func Cond(ctx context.Context) (string, []any) {
	if id, scoped := Scope(ctx); scoped {
		return ` AND owner_id = ?`, []any{id}
	}
	return "", nil
}

// Unscoped returns ctx without a scope, for the few places that must look past the limit on
// purpose (the engine acting on a job a user cancelled).
func Unscoped(ctx context.Context) context.Context {
	a := From(ctx)
	a.Scoped = false
	return With(ctx, a)
}
