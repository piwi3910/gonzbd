package sabimport

import (
	"context"
	"testing"

	"github.com/piwi3910/gonzbd/internal/servers"
)

// TestImportMapsServersToEndpoints: GONZBD-247. Each SABnzbd server becomes one
// server entry with exactly one endpoint (its host, port and TLS setting); an
// alternative endpoint the user added to a server survives importing the same
// server again, and a rollback leaves the entries as they were.
// Fails if: an imported server has no endpoint or more than one, the endpoint
// differs from the server's address, a re-import drops the user's alternative
// endpoint, or a rollback leaves an imported server's endpoint behind.
func TestImportMapsServersToEndpoints(t *testing.T) {
	ctx := context.Background()
	st, dir := openStore(t)
	im := newImporter(t, st, dir, nil)
	repo := servers.NewRepo(st)

	token, _, err := im.Preview(ctx, iniWith(""))
	if err != nil {
		t.Fatal(err)
	}
	res, err := im.Apply(ctx, token, Choices{})
	if err != nil {
		t.Fatal(err)
	}
	list, _ := repo.List(ctx)
	if len(list) != 2 {
		t.Fatalf("%d servers imported", len(list))
	}
	for _, s := range list {
		if len(s.Endpoints) != 1 || s.Endpoints[0].Host != s.Host || s.Endpoints[0].Port != s.Port || s.Endpoints[0].TLS != s.TLS {
			t.Errorf("%s: endpoints %+v for %s:%d tls=%v, want exactly its own address", s.Name, s.Endpoints, s.Host, s.Port, s.TLS)
		}
		if s.Mode() != servers.EndpointFailover || !s.TuneEndpoints() {
			t.Errorf("%s: mode %q tuning %v", s.Name, s.Mode(), s.TuneEndpoints())
		}
	}

	// Rolling back removes what the import created, endpoints included.
	if _, err := im.Rollback(ctx, res.ImportID); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := st.Read().QueryRow(`SELECT COUNT(*) FROM server_endpoints`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("%d endpoint rows (%v) left after rolling the import back", n, err)
	}

	// Import again; the user adds an alternative endpoint to one server; the
	// same server imported once more keeps it.
	token, _, err = im.Preview(ctx, iniWith(""))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := im.Apply(ctx, token, Choices{}); err != nil {
		t.Fatal(err)
	}
	list, _ = repo.List(ctx)
	one := list[0]
	one.Endpoints = append(one.Endpoints, servers.Endpoint{Host: "alt." + one.Host, Port: 443, TLS: true, Label: "Alt"})
	one.Password = ""
	if one, err = repo.Update(ctx, one); err != nil {
		t.Fatal(err)
	}
	token, _, err = im.Preview(ctx, iniWith(""))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := im.Apply(ctx, token, Choices{Servers: []string{"news.one.example", "news.two.example"}}); err != nil {
		t.Fatal(err)
	}
	again, err := repo.Get(ctx, one.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(again.Endpoints) != 2 || again.Endpoints[1].Label != "Alt" || again.Endpoints[0].Host != one.Host {
		t.Fatalf("re-import changed the endpoints: %+v", again.Endpoints)
	}
}
