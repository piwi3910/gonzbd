package debrid_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/debrid"
	"github.com/piwi3910/gonzbd/internal/debrid/debridtest"
	"github.com/piwi3910/gonzbd/internal/outbound"
	"github.com/piwi3910/gonzbd/internal/store"
)

func openAccounts(t *testing.T) (*debrid.Accounts, *store.Store) {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "g.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return debrid.NewAccounts(st), st
}

func managerFor(t *testing.T, acc *debrid.Accounts, fakes ...*debridtest.Fake) *debrid.Manager {
	t.Helper()
	urls := map[debrid.Service]string{}
	for _, f := range fakes {
		urls[f.Svc] = f.BaseURL()
	}
	return debrid.NewManager(debrid.Options{
		Accounts: acc,
		HTTP:     debrid.NewHTTPClient(outbound.Guard{AllowPrivate: func(context.Context) bool { return true }}, nil),
		BaseURL:  func(s debrid.Service) string { return urls[s] },
	})
}

// TestDebridAccounts: an account of each service is saved with its token, the token is a sealed secret,
// and the test of an account calls the service's own "who am I" endpoint the way its documentation
// describes (host, path, Bearer token) and tells a refused token from a good one.
func TestDebridAccounts(t *testing.T) {
	for _, svc := range debrid.Services {
		t.Run(string(svc), func(t *testing.T) {
			acc, _ := openAccounts(t)
			fake := debridtest.New(t, svc)
			m := managerFor(t, acc, fake)
			ctx := context.Background()

			a, err := acc.Create(ctx, debrid.Account{Name: "main", Service: svc, Token: debridtest.Token})
			if err != nil || a.ID == "" {
				t.Fatalf("create: %v", err)
			}
			if _, err := acc.Create(ctx, debrid.Account{Name: "MAIN", Service: svc, Token: "x"}); !errors.Is(err, debrid.ErrExists) {
				t.Errorf("a second account of the same name: %v", err)
			}
			if _, err := acc.Create(ctx, debrid.Account{Name: "bad", Service: "nope", Token: "x"}); !errors.Is(err, debrid.ErrInvalid) {
				t.Errorf("unknown service: %v", err)
			}
			if _, err := acc.Create(ctx, debrid.Account{Name: "blank", Service: svc, Token: " "}); !errors.Is(err, debrid.ErrInvalid) {
				t.Errorf("empty token: %v", err)
			}

			cl, err := m.Client(ctx, a.ID)
			if err != nil {
				t.Fatal(err)
			}
			info, err := cl.Verify(ctx)
			if err != nil {
				t.Fatalf("verify: %v", err)
			}
			if info.Username == "" || !info.Premium {
				t.Errorf("who am I: %+v", info)
			}
			if info.Expires.IsZero() {
				t.Errorf("the premium expiry is missing: %+v", info)
			}
			calls := fake.CallList()
			want := map[debrid.Service]string{
				debrid.RealDebrid: "GET /rest/1.0/user", debrid.AllDebrid: "GET /v4/user",
				debrid.Premiumize: "GET /api/account/info", debrid.TorBox: "GET /v1/api/user/me",
			}[svc]
			if len(calls) != 1 || calls[0] != want {
				t.Errorf("calls = %v, want [%s]", calls, want)
			}

			// A refused token is told apart from a service that is down.
			bad, _ := acc.Create(ctx, debrid.Account{Name: "bad token", Service: svc, Token: "wrong-token"})
			bc, _ := m.Client(ctx, bad.ID)
			if _, err := bc.Verify(ctx); !errors.Is(err, debrid.ErrAuth) {
				t.Errorf("a wrong token: %v, want ErrAuth", err)
			} else if strings.Contains(err.Error(), "wrong-token") {
				t.Errorf("the error repeats the token: %v", err)
			}

			// Editing keeps the token when the form sends the mask back.
			u, err := acc.Update(ctx, a.ID, debrid.Account{Name: "renamed", Service: svc, Token: debrid.Masked})
			if err != nil || u.Token != debridtest.Token || u.Name != "renamed" {
				t.Errorf("update with the mask: %+v %v", u, err)
			}
			if ok, err := acc.Delete(ctx, a.ID); !ok || err != nil {
				t.Errorf("delete: %v %v", ok, err)
			}
			if _, err := acc.Get(ctx, a.ID); !errors.Is(err, debrid.ErrAccountNotFound) {
				t.Errorf("get after delete: %v", err)
			}
		})
	}
}

// The token goes to the service's own host only: a redirect to another host is refused and the other
// host never sees the Authorization header.
func TestDebridTokenStaysAtTheService(t *testing.T) {
	other := debridtest.New(t, debrid.RealDebrid)
	srv := redirector(t, other.Server.URL+"/rest/1.0/user")
	acc, _ := openAccounts(t)
	m := debrid.NewManager(debrid.Options{
		Accounts: acc,
		HTTP:     debrid.NewHTTPClient(outbound.Guard{AllowPrivate: func(context.Context) bool { return true }}, nil),
		BaseURL:  func(debrid.Service) string { return srv },
	})
	cl, err := m.For(debrid.Account{Name: "x", Service: debrid.RealDebrid, Token: debridtest.Token})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cl.Verify(context.Background()); err == nil {
		t.Fatal("a redirect to another host was followed")
	} else if strings.Contains(err.Error(), debridtest.Token) {
		t.Errorf("the error repeats the token: %v", err)
	}
	if calls := other.CallList(); len(calls) != 0 {
		t.Errorf("the other host was called: %v", calls)
	}
}

func redirector(t *testing.T, to string) string {
	t.Helper()
	s := newServer(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		http.Redirect(w, r, to, http.StatusFound)
	})
	t.Cleanup(s.Close)
	return s.URL
}
