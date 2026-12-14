package sabimport

import (
	"context"
	"testing"

	"github.com/piwi3910/gonzbd/internal/servers"
)

const flagsIni = `[misc]
host = 0.0.0.0
[servers]
[[req.example.com]]
displayname = Must have
host = req.example.com
port = 563
ssl = 1
username = u1
password = p1
connections = 8
required = 1
optional = 0
[[opt.example.com]]
displayname = Nice to have
host = opt.example.com
port = 563
ssl = 1
username = u2
password = p2
connections = 8
required = 0
optional = 1
priority = 1
[[both.example.com]]
displayname = Both set
host = both.example.com
port = 119
username = u3
password = p3
connections = 4
required = 1
optional = 1
[[plain.example.com]]
displayname = Neither
host = plain.example.com
port = 119
username = u4
password = p4
connections = 4
required = 0
optional = 0
`

// TestImportServerFlags: GONZBD-179. SABnzbd's required and optional server
// switches are imported as the server's roles, shown in the preview as
// supported, a server with both becomes required, an update keeps the user's
// provider group, and a rollback restores the previous roles.
// Fails if: a flag is dropped or listed unsupported, both flags end up set,
// the import wipes a provider group, or rollback leaves a flag behind.
func TestImportServerFlags(t *testing.T) {
	ctx := context.Background()
	st, dir := openStore(t)
	repo := servers.NewRepo(st)
	// The same host, port and user as "Must have": importing updates it.
	if _, err := repo.Create(ctx, servers.Server{Name: "Must have", Host: "req.example.com", Port: 563, TLS: true, Username: "u1",
		Password: "old", MaxConns: 2, Enabled: true, ProviderGroup: "mine", Optional: true}); err != nil {
		t.Fatal(err)
	}
	before := dump(t, st)
	im := newImporter(t, st, dir, nil)
	token, pv, err := im.Preview(ctx, []byte(flagsIni))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		server, setting string
		want            Status
	}{
		{"Must have", "required", StatusSupported},
		{"Nice to have", "optional", StatusSupported},
		{"Both set", "required", StatusSupported},
		{"Both set", "optional", StatusChanged},
	} {
		it, ok := itemOf(pv, AreaServer, c.server, c.setting)
		if !ok || it.Status != c.want {
			t.Errorf("%s %s: %+v (found %v), want %s", c.server, c.setting, it, ok, c.want)
		}
	}
	if _, ok := itemOf(pv, AreaServer, "Neither", "required"); ok {
		t.Error("a switch that is off is listed")
	}
	if _, err := im.Apply(ctx, token, Choices{Servers: []string{"req.example.com", "opt.example.com", "both.example.com", "plain.example.com"}}); err != nil {
		t.Fatal(err)
	}
	got := map[string]servers.Server{}
	list, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range list {
		got[s.Name] = s
	}
	for name, want := range map[string][2]bool{
		"Must have": {true, false}, "Nice to have": {false, true}, "Both set": {true, false}, "Neither": {false, false},
	} {
		if s := got[name]; s.Required != want[0] || s.Optional != want[1] {
			t.Errorf("%s: required %v optional %v, want %v", name, s.Required, s.Optional, want)
		}
	}
	if g := got["Must have"].ProviderGroup; g != "mine" {
		t.Errorf("the update replaced the provider group with %q", g)
	}
	if _, err := im.Rollback(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if after := dump(t, st); after != before {
		t.Fatalf("rollback is not exact\nbefore:\n%s\nafter:\n%s", before, after)
	}
}
