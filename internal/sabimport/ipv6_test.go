package sabimport

import (
	"context"
	"fmt"
	"testing"

	"github.com/piwi3910/gonzbd/internal/servers"
)

func iniWith(ipv6 string) []byte {
	misc := "[misc]\n"
	if ipv6 != "" {
		misc += "ipv6_servers = " + ipv6 + "\n"
	}
	return []byte(misc + `[servers]
[[news.one.example]]
host = news.one.example
port = 563
ssl = 1
username = u1
password = p1
connections = 8
enable = 1
[[news.two.example]]
host = news.two.example
port = 119
username = u2
password = p2
connections = 4
enable = 1
`)
}

// TestImportIPv6Servers covers GONZBD-212. SABnzbd's global ipv6_servers
// switch is a boolean (on by default): off makes it resolve its servers over
// IPv4 only, on lets it use IPv6 too.
// Fails if an off switch is not carried to every imported server as an IPv4
// address family and listed in the preview; if an on or missing switch does not
// leave the family automatic; if the switch overrides the family the user chose
// on a server that already exists; or if a rollback leaves the imported family.
func TestImportIPv6Servers(t *testing.T) {
	ctx := context.Background()
	t.Run("off means IPv4 only", func(t *testing.T) {
		st, dir := openStore(t)
		im := newImporter(t, st, dir, nil)
		token, pv, err := im.Preview(ctx, iniWith("0"))
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range pv.Servers {
			if s.IPVersion != servers.IPv4 {
				t.Errorf("preview: %s has family %q, want ipv4", s.Name, s.IPVersion)
			}
			it, ok := itemOf(pv, AreaServer, s.Name, "ipv6_servers")
			if !ok || it.Status != StatusChanged || it.Target != "ip_version ipv4" {
				t.Errorf("preview item for %s: %+v (%v)", s.Name, it, ok)
			}
		}
		if _, err := im.Apply(ctx, token, Choices{}); err != nil {
			t.Fatal(err)
		}
		list, _ := servers.NewRepo(st).List(ctx)
		if len(list) != 2 {
			t.Fatalf("%d servers imported", len(list))
		}
		for _, s := range list {
			if s.IPVersion != servers.IPv4 {
				t.Errorf("%s was stored with family %q, want ipv4", s.Name, s.IPVersion)
			}
		}
	})

	for _, v := range []string{"", "1"} {
		t.Run(fmt.Sprintf("switch %q leaves it automatic", v), func(t *testing.T) {
			st, dir := openStore(t)
			im := newImporter(t, st, dir, nil)
			token, pv, err := im.Preview(ctx, iniWith(v))
			if err != nil {
				t.Fatal(err)
			}
			for _, s := range pv.Servers {
				if s.IPVersion != servers.IPAuto {
					t.Errorf("preview: %s has family %q, want auto", s.Name, s.IPVersion)
				}
			}
			if _, err := im.Apply(ctx, token, Choices{}); err != nil {
				t.Fatal(err)
			}
			list, _ := servers.NewRepo(st).List(ctx)
			for _, s := range list {
				if s.IPVersion != servers.IPAuto {
					t.Errorf("%s was stored with family %q, want auto", s.Name, s.IPVersion)
				}
			}
		})
	}

	t.Run("an existing server keeps the family the user chose unless the switch was off, and a rollback restores it", func(t *testing.T) {
		st, dir := openStore(t)
		repo := servers.NewRepo(st)
		mine, err := repo.Create(ctx, servers.Server{Name: "Mine", Host: "news.one.example", Port: 563, TLS: true, Username: "u1", Password: "old",
			MaxConns: 2, Enabled: true, IPVersion: servers.IPv6})
		if err != nil {
			t.Fatal(err)
		}
		im := newImporter(t, st, dir, nil)
		family := func() string {
			got, err := repo.Get(ctx, mine.ID)
			if err != nil {
				t.Fatal(err)
			}
			return got.IPVersion
		}
		// Switch on: the import overwrites the server but does not turn the user's IPv6-only choice back to automatic.
		token, _, err := im.Preview(ctx, iniWith("1"))
		if err != nil {
			t.Fatal(err)
		}
		res, err := im.Apply(ctx, token, Choices{Servers: []string{"news.one.example"}})
		if err != nil {
			t.Fatal(err)
		}
		if got := family(); got != servers.IPv6 {
			t.Errorf("switch on: the existing server's family became %q, want ipv6 kept", got)
		}
		if _, err := im.Rollback(ctx, res.ImportID); err != nil {
			t.Fatal(err)
		}
		// Switch off: the server is imported as IPv4 only, and a rollback gives the user's choice back.
		token, _, err = im.Preview(ctx, iniWith("0"))
		if err != nil {
			t.Fatal(err)
		}
		res, err = im.Apply(ctx, token, Choices{Servers: []string{"news.one.example"}})
		if err != nil {
			t.Fatal(err)
		}
		if got := family(); got != servers.IPv4 {
			t.Errorf("switch off: the family is %q, want ipv4", got)
		}
		if _, err := im.Rollback(ctx, res.ImportID); err != nil {
			t.Fatal(err)
		}
		if got := family(); got != servers.IPv6 {
			t.Errorf("after the rollback the family is %q, want the user's ipv6", got)
		}
	})
}
