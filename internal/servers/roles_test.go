package servers

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

// TestServerRolesStored: GONZBD-179. Required, optional and the provider group
// are stored, come back through the API form and reach the engine's view of the
// server; both switches at once are refused; an entry on a shared account is
// grouped with the rest of the account unless it names a group.
// Fails if: a field is lost on write or read, both switches are accepted, or
// the engine's group differs from the rules above.
func TestServerRolesStored(t *testing.T) {
	ctx := context.Background()
	st := openStore(t, filepath.Join(t.TempDir(), "g.db"))
	repo := NewRepo(st)
	base := Server{Name: "a", Host: "a.example.com", Port: 563, MaxConns: 2, Enabled: true}

	both := base
	both.Required, both.Optional = true, true
	var ve *ValidationError
	if _, err := repo.Create(ctx, both); !errors.As(err, &ve) || ve.Field != "optional" {
		t.Fatalf("required and optional together: %v, want a validation error on optional", err)
	}

	req := base
	req.Required, req.ProviderGroup = true, "  Provider One "
	got, err := repo.Create(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	back, err := repo.Get(ctx, got.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !back.Required || back.Optional || back.ProviderGroup != "Provider One" {
		t.Fatalf("stored %+v, want required with the trimmed group", back)
	}
	if j := toJSON(back); !j.Required || j.Optional || j.ProviderGroup != "Provider One" || !j.server().Required {
		t.Fatalf("API form %+v lost a field", j)
	}
	back.Required, back.Optional = false, true
	if back, err = repo.Update(ctx, back); err != nil || back.Required || !back.Optional {
		t.Fatalf("update: %+v %v", back, err)
	}

	if g := (Server{ProviderGroup: "x", AccountID: "acc"}).group(); g != "g:x" {
		t.Errorf("group = %q, want the named group to win", g)
	}
	if g := (Server{AccountID: "acc"}).group(); g != "a:acc" {
		t.Errorf("group = %q, want the shared account", g)
	}
	if g := (Server{}).group(); g != "" {
		t.Errorf("group = %q, want none", g)
	}
}
