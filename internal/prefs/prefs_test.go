package prefs

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
	"strings"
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
	if _, err := r.Update(ctx, "u", Patch{Dashboard: &DashboardPatch{Cards: &rest}}); err != nil {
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

func putRaw(t *testing.T, st *store.Store, user, body string) {
	t.Helper()
	ctx := context.Background()
	if err := st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO user_prefs(user_key, body, updated_at) VALUES(?, ?, '')`, user, body)
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func cardsOf(idl ...string) *[]Card {
	out := make([]Card, len(idl))
	for i, id := range idl {
		out[i] = Card{ID: id, Width: "s"}
	}
	return &out
}

// TestPrefsLayoutPerSizeClass: each size keeps its own card list and a save of one size leaves the others.
// Fails if a size shares its list with another, or a save of one size overwrites the rest.
func TestPrefsLayoutPerSizeClass(t *testing.T) {
	ctx := context.Background()
	r, _ := newRepo(t)
	if _, err := r.Update(ctx, "u", Patch{Dashboard: &DashboardPatch{Layouts: map[string][]Card{
		"compact": *cardsOf("speed", "queue"), "wide": *cardsOf("queue", "speed", "recent"),
	}}}); err != nil {
		t.Fatal(err)
	}
	p, err := r.Get(ctx, "u")
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(p.Dashboard.Layouts["compact"]); len(got) != 2 || got[0] != "speed" {
		t.Errorf("compact = %v", got)
	}
	if got := ids(p.Dashboard.Layouts["wide"]); len(got) != 3 || got[0] != "queue" {
		t.Errorf("wide = %v", got)
	}
	if len(p.Dashboard.Layouts["regular"]) != DefaultCardCount {
		t.Errorf("regular = %v, want the shared default", ids(p.Dashboard.Layouts["regular"]))
	}
	// Saving the regular size changes only that one.
	if _, err := r.Update(ctx, "u", Patch{Dashboard: &DashboardPatch{Layouts: map[string][]Card{"regular": *cardsOf("recent")}}}); err != nil {
		t.Fatal(err)
	}
	p, _ = r.Get(ctx, "u")
	if len(p.Dashboard.Layouts["regular"]) != 1 || len(p.Dashboard.Layouts["compact"]) != 2 || len(p.Dashboard.Layouts["wide"]) != 3 {
		t.Errorf("layouts = %d/%d/%d", len(p.Dashboard.Layouts["compact"]), len(p.Dashboard.Layouts["regular"]), len(p.Dashboard.Layouts["wide"]))
	}
	if _, err := r.Update(ctx, "u", Patch{Dashboard: &DashboardPatch{Layouts: map[string][]Card{"huge": nil}}}); err == nil {
		t.Error("an unknown size was accepted")
	}
}

// TestPrefsOldLayoutUsedForAllSizes: a document saved before sizes existed serves all three sizes, and a
// save of one size leaves the other two on that layout.
// Fails if the sizes of an old document come back empty or default, or editing one size changes the others.
func TestPrefsOldLayoutUsedForAllSizes(t *testing.T) {
	ctx := context.Background()
	r, st := newRepo(t)
	putRaw(t, st, "u", `{"theme":"dark","dashboard":{"version":1,"cards":[{"id":"queue","width":"l","hidden":false},{"id":"speed","width":"s","hidden":true}]}}`)
	p, err := r.Get(ctx, "u")
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range Sizes {
		got := p.Dashboard.Layouts[size]
		if len(got) != 2 || got[0].ID != "queue" || !got[1].Hidden {
			t.Errorf("%s = %+v", size, got)
		}
	}
	if len(p.Dashboard.Cards) != 2 {
		t.Errorf("cards = %v, the shared layout stays readable for a client that knows no sizes", ids(p.Dashboard.Cards))
	}
	if _, err := r.Update(ctx, "u", Patch{Dashboard: &DashboardPatch{Layouts: map[string][]Card{"wide": *cardsOf("recent")}}}); err != nil {
		t.Fatal(err)
	}
	p, _ = r.Get(ctx, "u")
	if len(p.Dashboard.Layouts["wide"]) != 1 || len(p.Dashboard.Layouts["compact"]) != 2 || len(p.Dashboard.Layouts["regular"]) != 2 {
		t.Errorf("layouts = %d/%d/%d", len(p.Dashboard.Layouts["compact"]), len(p.Dashboard.Layouts["regular"]), len(p.Dashboard.Layouts["wide"]))
	}
	// A write of the shared list, as a client without sizes sends it, reaches the sizes not edited.
	if _, err := r.Update(ctx, "u", Patch{Dashboard: &DashboardPatch{Cards: cardsOf("health")}}); err != nil {
		t.Fatal(err)
	}
	p, _ = r.Get(ctx, "u")
	if got := ids(p.Dashboard.Layouts["compact"]); len(got) != 1 || got[0] != "health" {
		t.Errorf("compact after a shared write = %v", got)
	}
	if len(p.Dashboard.Layouts["wide"]) != 1 || p.Dashboard.Layouts["wide"][0].ID != "recent" {
		t.Errorf("wide lost its own layout: %v", ids(p.Dashboard.Layouts["wide"]))
	}
}

// TestPrefsSizeBoundThreeLayouts: three layouts holding every card, next to the shared one, fit in MaxBody;
// a document past it is refused with a message that names the size and the limit.
// Fails if the full set no longer fits, or an oversize document is stored or refused without a clear error.
func TestPrefsSizeBoundThreeLayouts(t *testing.T) {
	ctx := context.Background()
	r, st := newRepo(t)
	all := make([]Card, len(CardIDs))
	for i, id := range CardIDs {
		all[i] = Card{ID: id, Width: "m", Hidden: true}
	}
	long := "en" + strings.Repeat("-abcdefgh", 10)
	if _, err := r.Update(ctx, "u", Patch{Language: &long, Dashboard: &DashboardPatch{Cards: &all, Layouts: map[string][]Card{"compact": all, "regular": all, "wide": all}}}); err != nil {
		t.Fatalf("three full layouts: %v", err)
	}
	var body string
	if err := st.Read().QueryRowContext(ctx, `SELECT body FROM user_prefs WHERE user_key = 'u'`).Scan(&body); err != nil {
		t.Fatal(err)
	}
	if len(body) > MaxBody*3/4 {
		t.Errorf("three full layouts take %d of %d bytes: little room is left", len(body), MaxBody)
	}
	huge := "en" + strings.Repeat("-abcdefgh", MaxBody/9+1)
	_, err := r.Update(ctx, "u", Patch{Language: &huge})
	var ve *ValidationError
	if !errors.As(err, &ve) || ve.Field != "body" || !strings.Contains(ve.Msg, "8192") {
		t.Fatalf("err = %v, want a body error naming the limit", err)
	}
	p, _ := r.Get(ctx, "u")
	if p.Language != long {
		t.Errorf("the refused write changed the stored document: %q", p.Language)
	}
}

// TestPrefsNormaliseEachLayout: in every layout, cards this version does not know are dropped and the cards of
// a newer layout version are added.
// Fails if only the shared layout is cleaned, or a size keeps a card it cannot draw or lacks the added cards.
func TestPrefsNormaliseEachLayout(t *testing.T) {
	ctx := context.Background()
	r, st := newRepo(t)
	card := func(id string) string { return `{"id":"` + id + `","width":"s","hidden":false}` }
	list := `[` + card("speed") + `,` + card("from-the-future") + `,` + card("queue") + `,` + card("speed") + `]`
	putRaw(t, st, "u", `{"dashboard":{"cards":`+list+`,"layouts":{"compact":`+list+`,"wide":`+list+`,"tv":`+list+`}}}`)
	p, err := r.Get(ctx, "u")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := p.Dashboard.Layouts["tv"]; ok {
		t.Error("a size that does not exist was kept")
	}
	for _, size := range Sizes {
		got := ids(p.Dashboard.Layouts[size])
		if slices.Contains(got, "from-the-future") {
			t.Errorf("%s kept an unknown card: %v", size, got)
		}
		if slices.Contains(got[1:], "speed") && slices.Index(got, "speed") != 0 {
			t.Errorf("%s lists speed twice: %v", size, got)
		}
		for _, id := range cardsOfVersion1 {
			if !slices.Contains(got, id) {
				t.Errorf("%s lacks the added card %s: %v", size, id, got)
			}
		}
	}
}

// TestPrefsResetOneOrAll: a reset puts the default layout back for one size, or for every size.
// Fails if resetting one size touches another, "all" leaves a layout of its own, or a bad name is accepted.
func TestPrefsResetOneOrAll(t *testing.T) {
	ctx := context.Background()
	r, _ := newRepo(t)
	mine := map[string][]Card{"compact": *cardsOf("speed"), "regular": *cardsOf("queue"), "wide": *cardsOf("recent")}
	if _, err := r.Update(ctx, "u", Patch{Dashboard: &DashboardPatch{Cards: cardsOf("health"), Layouts: mine}}); err != nil {
		t.Fatal(err)
	}
	one := "regular"
	p, err := r.Update(ctx, "u", Patch{Dashboard: &DashboardPatch{Reset: &one}})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Dashboard.Layouts["regular"]) != DefaultCardCount || len(p.Dashboard.Layouts["compact"]) != 1 || len(p.Dashboard.Layouts["wide"]) != 1 {
		t.Errorf("after resetting regular: %d/%d/%d", len(p.Dashboard.Layouts["compact"]), len(p.Dashboard.Layouts["regular"]), len(p.Dashboard.Layouts["wide"]))
	}
	all := "all"
	if p, err = r.Update(ctx, "u", Patch{Dashboard: &DashboardPatch{Reset: &all}}); err != nil {
		t.Fatal(err)
	}
	for _, size := range Sizes {
		if got := ids(p.Dashboard.Layouts[size]); !slices.Equal(got, CardIDs[:DefaultCardCount]) {
			t.Errorf("%s after reset all = %v", size, got)
		}
	}
	p, _ = r.Get(ctx, "u")
	if !slices.Equal(ids(p.Dashboard.Cards), CardIDs[:DefaultCardCount]) {
		t.Errorf("the shared layout after reset all = %v", ids(p.Dashboard.Cards))
	}
	bad := "tv"
	if _, err = r.Update(ctx, "u", Patch{Dashboard: &DashboardPatch{Reset: &bad}}); err == nil {
		t.Error("an unknown size was reset")
	}
}
