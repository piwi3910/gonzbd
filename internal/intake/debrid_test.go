package intake

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/debrid"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/owner"
)

// An account a user may not choose: a scoped actor's torrents go where the category sends them, and
// nowhere when it sends them nowhere.
func TestDebridScopedActorCannotPickAnAccount(t *testing.T) {
	env := newEnv(t, nil)
	accts := debrid.NewAccounts(env.st)
	env.svc.o.DebridAccounts = accts
	ctx := context.Background()
	a, err := accts.Create(ctx, debrid.Account{Name: "main", Service: debrid.RealDebrid, Token: "t"})
	if err != nil {
		t.Fatal(err)
	}
	user := owner.With(ctx, owner.Actor{ID: 7, Scoped: true})
	_, err = env.svc.Submit(user, Submission{URL: "magnet:?xt=urn:btih:abc", Debrid: a.ID})
	var in *InputError
	if !errors.As(err, &in) || !in.Forbidden {
		t.Fatalf("a scoped actor chose an account: %v", err)
	}
	// Through its category it works, because an admin set the route.
	if err := env.cats.Put(ctx, categories.Category{Name: "tv", PostProcess: 3, DebridAccount: a.ID}); err != nil {
		t.Fatal(err)
	}
	ids, err := env.svc.Submit(owner.With(ctx, owner.Actor{ID: 7}), Submission{URL: "magnet:?xt=urn:btih:abc&dn=x", Category: "tv"})
	if err != nil || len(ids) != 1 {
		t.Fatalf("routed submit: %v %v", ids, err)
	}
	j, _ := env.jobs.Get(ctx, ids[0])
	if j.Kind != job.KindDebrid || strings.Contains(j.Source, "tr=") {
		t.Errorf("job %+v", j)
	}
}
