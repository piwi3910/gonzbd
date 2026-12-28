package prefs

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/piwi3910/gonzo/internal/store"
)

func ids(cs []Card) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.ID
	}
	return out
}

func newRepo(t *testing.T) (*Repo, *store.Store) {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "p.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return New(st), st
}

// TestLayoutMigrationAddsTheProtocolCardsOnce: a layout saved before the protocol cards existed (no version)
// gains them once, where the default layout has them; a card the user removes afterwards stays removed.
// Fails if a saved layout never gets the cards, gets them on every read, or a removed card comes back.
func TestLayoutMigrationAddsTheProtocolCardsOnce(t *testing.T) {
	ctx := context.Background()
	r, st := newRepo(t)
	old := `{"theme":"dark","dashboard":{"cards":[{"id":"speed","width":"s","hidden":false},{"id":"servers","width":"s","hidden":true},{"id":"queue","width":"l","hidden":false}]}}`
	if err := st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO user_prefs(user_key, body, updated_at) VALUES('u', ?, '')`, old)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	p, err := r.Get(ctx, "u")
	if err != nil {
		t.Fatal(err)
	}
	if p.Dashboard.Version != LayoutVersion || p.Theme != "dark" {
		t.Fatalf("version %d theme %q", p.Dashboard.Version, p.Theme)
	}
	got := ids(p.Dashboard.Cards)
	// The user's own cards keep their order and state; the new ones follow their default predecessor.
	want := []string{"speed", "downloads", "protocol-volume", "servers", "server-volume", "torrent-peers", "torrent-upload", "torrent-ratio", "torrent-seeding", "debrid-conversions", "debrid-usage", "web-transfers", "web-sources", "queue"}
	if len(got) != len(want) {
		t.Fatalf("cards = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("cards = %v, want %v", got, want)
		}
	}
	if !p.Dashboard.Cards[3].Hidden {
		t.Errorf("the hidden Servers card lost its state: %+v", p.Dashboard.Cards[3])
	}
	// Reading again changes nothing; the user removes a new card and saves.
	rest := []Card{}
	for _, c := range p.Dashboard.Cards {
		if c.ID != "torrent-ratio" {
			rest = append(rest, c)
		}
	}
	if _, err := r.Update(ctx, "u", Patch{Dashboard: &struct {
		Cards *[]Card `json:"cards"`
	}{Cards: &rest}}); err != nil {
		t.Fatal(err)
	}
	p, err = r.Get(ctx, "u")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range ids(p.Dashboard.Cards) {
		if id == "torrent-ratio" {
			t.Fatalf("the removed card came back: %v", ids(p.Dashboard.Cards))
		}
	}
	if len(p.Dashboard.Cards) != len(want)-1 {
		t.Fatalf("cards = %v", ids(p.Dashboard.Cards))
	}
}

// TestLayoutMigrationLeavesDefaultsAndEmptyLayoutsAlone: a user who never saved gets the default layout,
// and one who removed every card does not get them back.
func TestLayoutMigrationLeavesDefaultsAndEmptyLayoutsAlone(t *testing.T) {
	ctx := context.Background()
	r, st := newRepo(t)
	p, err := r.Get(ctx, "nobody")
	if err != nil || len(p.Dashboard.Cards) != DefaultCardCount || p.Dashboard.Version != LayoutVersion {
		t.Fatalf("defaults = %d cards v%d (%v)", len(p.Dashboard.Cards), p.Dashboard.Version, err)
	}
	if err := st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO user_prefs(user_key, body, updated_at) VALUES('e', '{"dashboard":{"cards":[]}}', '')`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if p, err = r.Get(ctx, "e"); err != nil || len(p.Dashboard.Cards) != 0 {
		t.Fatalf("empty layout = %v (%v)", ids(p.Dashboard.Cards), err)
	}
}
