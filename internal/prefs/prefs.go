// Package prefs stores the interface preferences of a user: theme, density,
// the default time range, quiet hours for web push and the dashboard cards
// with their order, width and visibility. One JSON document per user is kept
// in the user_prefs table; the empty user key is the single global row that
// every user reads until they save their own (GONZBD-140).
package prefs

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/piwi3910/gonzo/internal/lazyre"
	"github.com/piwi3910/gonzo/internal/store"
)

// Allowed values.
var (
	Themes     = []string{"system", "light", "dark"}
	Densities  = []string{"comfortable", "compact"}
	SpeedUnits = []string{"bytes", "bits"}
	TimeRanges = []string{"15m", "1h", "6h", "24h", "7d", "30d"}
	Widths     = []string{"s", "m", "l"}
)

// LanguageAuto follows the browser. Any other language is a BCP 47 tag such
// as "nl" or "pt-BR"; the interface falls back to English for one it has no
// catalogue for, so the list of languages lives in the frontend only
// (GONZBD-192).
const LanguageAuto = "auto"

var languageTag = lazyre.New(`^[a-z]{2,3}(-[A-Za-z0-9]{2,8})*$`)

// CardIDs are the dashboard cards that exist, in the order of the default layout; the ones after
// DefaultCardCount are the cards a user can add. The first cards are the protocol-neutral ones, then
// come the cards of each protocol (GONZBD-281): the dashboard shows those of a protocol under a
// section of their own, and only for a protocol in use.
var CardIDs = []string{
	"speed", "remaining", "downloads", "throughput", "storage", "protocol-volume",
	"postprocessing", "queue", "recent",
	"connections", "servers", "server-volume",
	"torrent-peers", "torrent-upload", "torrent-ratio", "torrent-seeding",
	"debrid-conversions", "debrid-usage",
	"web-transfers", "web-sources",
	"schedule", "categories", "activity", "bottleneck", "quota",
	"running", "completed", "health", "discover-feed", "peers-map",
}

// DefaultCardCount is how many of CardIDs the default layout holds.
const DefaultCardCount = 20

// MaxBody bounds the stored document.
const MaxBody = 8 << 10

// Card places one dashboard card. A card missing from the list is not on the
// dashboard (the customize screen offers it under "Add cards"); a hidden card
// stays in the list, keeps its place and is not shown.
type Card struct {
	ID     string `json:"id"`
	Width  string `json:"width"`
	Hidden bool   `json:"hidden"`
}

// Sizes are the screen size classes a dashboard layout is kept for (GONZBD-330): compact is up to
// 1100 px wide (phones and narrow windows), regular up to 1599 px and wide from 1600 px on.
var Sizes = []string{"compact", "regular", "wide"}

// Dashboard holds the card layouts. Cards is the shared layout: what every size shows that has no
// layout of its own, so a layout saved before sizes existed keeps serving all of them until the user
// edits one size. Layouts holds the layouts of the sizes that were edited; Get answers with all three
// sizes in it, the ones without their own filled from Cards.
type Dashboard struct {
	Cards   []Card            `json:"cards"`
	Layouts map[string][]Card `json:"layouts,omitempty"`
	// Version is the layout version the cards are at. A stored layout of an older version gets the cards
	// that version added once, when it is read (GONZBD-281); a card the user removes afterwards stays
	// removed, because the next save records the current version. It is read-only: a patch sets cards.
	Version int `json:"version"`
}

// LayoutVersion is the current version of the dashboard layout. 1 added the cards of the protocol
// sections (GONZBD-281).
const LayoutVersion = 1

// cardsOfVersion1 are the cards version 1 added to the default layout.
var cardsOfVersion1 = []string{
	"downloads", "protocol-volume", "server-volume",
	"torrent-peers", "torrent-upload", "torrent-ratio", "torrent-seeding",
	"debrid-conversions", "debrid-usage", "web-transfers", "web-sources",
}

// migrateLayout brings the dashboard of a stored document to LayoutVersion: the cards added since
// are inserted where the default layout has them (after the nearest card before them that the layout
// holds), once, in the shared layout and in each layout of a size. An empty layout, where the user
// removed every card, stays empty.
func migrateLayout(d *Dashboard) {
	if d.Version >= LayoutVersion {
		return
	}
	d.Version = LayoutVersion
	d.Cards = migrateCards(d.Cards)
	for size, cards := range d.Layouts {
		d.Layouts[size] = migrateCards(cards)
	}
}

func migrateCards(cards []Card) []Card {
	if len(cards) == 0 {
		return cards
	}
	def := CardIDs[:DefaultCardCount]
	for _, id := range cardsOfVersion1 {
		if slices.ContainsFunc(cards, func(c Card) bool { return c.ID == id }) {
			continue
		}
		at := 0
		for i := slices.Index(def, id) - 1; i >= 0; i-- {
			if j := slices.IndexFunc(cards, func(c Card) bool { return c.ID == def[i] }); j >= 0 {
				at = j + 1
				break
			}
		}
		width := "s"
		for _, c := range DefaultCards() {
			if c.ID == id {
				width = c.Width
			}
		}
		cards = slices.Insert(cards, at, Card{ID: id, Width: width})
	}
	return cards
}

// knownCards drops the cards this version does not know (a document written by a newer one) and a
// card listed twice, keeping the first.
func knownCards(cards []Card) []Card {
	out := make([]Card, 0, len(cards))
	for _, c := range cards {
		if slices.Contains(CardIDs, c.ID) && !slices.ContainsFunc(out, func(o Card) bool { return o.ID == c.ID }) {
			out = append(out, c)
		}
	}
	return out
}

// normalise cleans every layout of a stored dashboard: unknown cards dropped, the cards a newer
// layout version added put in.
func normalise(d *Dashboard) {
	d.Cards = knownCards(d.Cards)
	for size, cards := range d.Layouts {
		if !slices.Contains(Sizes, size) {
			delete(d.Layouts, size)
			continue
		}
		d.Layouts[size] = knownCards(cards)
	}
	migrateLayout(d)
}

// resolved returns d with a layout for each size: its own, else the shared one.
func (d Dashboard) resolved() Dashboard {
	out := Dashboard{Cards: d.Cards, Version: d.Version, Layouts: make(map[string][]Card, len(Sizes))}
	for _, size := range Sizes {
		if cards, ok := d.Layouts[size]; ok {
			out.Layouts[size] = slices.Clone(cards)
		} else {
			out.Layouts[size] = slices.Clone(d.Cards)
		}
	}
	return out
}

// Prefs is one user's preferences.
type Prefs struct {
	Theme   string `json:"theme"`
	Density string `json:"density"`
	// SpeedUnits only changes how the interface shows and reads speeds; every
	// API value stays bytes per second.
	SpeedUnits string `json:"speed_units"`
	// Language is the language of the interface: "auto" (the browser's) or a
	// language tag. Display only; text the server writes stays English.
	Language  string `json:"language"`
	TimeRange string `json:"time_range"`
	// ShowResources shows Gonzo's CPU and memory next to the speed in the top
	// bar. Display only; on unless the user turns it off.
	ShowResources bool `json:"show_resources"`
	// ShowTorrentFiles shows the file tree of a torrent in the Add download dialog, so the files can
	// be chosen (GONZBD-250). Off takes every file, minus those the unwanted-extension rules refuse,
	// the way an add through the API does. On unless the user turns it off.
	ShowTorrentFiles bool      `json:"show_torrent_files"`
	Dashboard        Dashboard `json:"dashboard"`
}

// DefaultCards is the layout of the Customize artboard.
func DefaultCards() []Card {
	w := map[string]string{"throughput": "m", "protocol-volume": "m", "server-volume": "m", "queue": "l"}
	out := make([]Card, 0, DefaultCardCount)
	for _, id := range CardIDs[:DefaultCardCount] {
		width := w[id]
		if width == "" {
			width = "s"
		}
		out = append(out, Card{ID: id, Width: width})
	}
	return out
}

// Defaults are the preferences of a user who saved none.
func Defaults() Prefs {
	return Prefs{
		Theme: "system", Density: "comfortable", SpeedUnits: "bits", Language: LanguageAuto, TimeRange: "1h", ShowResources: true, ShowTorrentFiles: true,
		Dashboard: Dashboard{Cards: DefaultCards(), Version: LayoutVersion},
	}
}

// Patch is a change: a field left out keeps its stored value.
type Patch struct {
	Theme      *string `json:"theme"`
	Density    *string `json:"density"`
	SpeedUnits *string `json:"speed_units"`
	Language   *string `json:"language"`
	TimeRange  *string `json:"time_range"`
	// ShowResources is a pointer so that false is a change and a missing field is not.
	ShowResources    *bool           `json:"show_resources"`
	ShowTorrentFiles *bool           `json:"show_torrent_files"`
	Dashboard        *DashboardPatch `json:"dashboard"`
}

// DashboardPatch changes the dashboard layouts.
type DashboardPatch struct {
	// Cards replaces the shared layout, the one every size without a layout of its own shows.
	Cards *[]Card `json:"cards"`
	// Layouts replaces the layout of each size named in it; the other sizes keep theirs.
	Layouts map[string][]Card `json:"layouts"`
	// Reset puts the default layout back for one size, or for every size with "all". It is
	// applied before Cards and Layouts.
	Reset *string `json:"reset"`
}

// ValidationError names the field a value is wrong in.
type ValidationError struct{ Field, Msg string }

func (e *ValidationError) Error() string { return e.Field + ": " + e.Msg }

func oneOf(field, v string, allowed []string) error {
	if !slices.Contains(allowed, v) {
		return &ValidationError{field, fmt.Sprintf("must be one of %v", allowed)}
	}
	return nil
}

// Apply returns p with the patch applied, or a *ValidationError.
func (p Prefs) Apply(d Patch) (Prefs, error) {
	if d.Theme != nil {
		if err := oneOf("theme", *d.Theme, Themes); err != nil {
			return p, err
		}
		p.Theme = *d.Theme
	}
	if d.Density != nil {
		if err := oneOf("density", *d.Density, Densities); err != nil {
			return p, err
		}
		p.Density = *d.Density
	}
	if d.SpeedUnits != nil {
		if err := oneOf("speed_units", *d.SpeedUnits, SpeedUnits); err != nil {
			return p, err
		}
		p.SpeedUnits = *d.SpeedUnits
	}
	if d.Language != nil {
		if *d.Language != LanguageAuto && !languageTag.MatchString(*d.Language) {
			return p, &ValidationError{"language", `must be "auto" or a language tag such as "nl"`}
		}
		p.Language = *d.Language
	}
	if d.TimeRange != nil {
		if err := oneOf("time_range", *d.TimeRange, TimeRanges); err != nil {
			return p, err
		}
		p.TimeRange = *d.TimeRange
	}
	if d.ShowResources != nil {
		p.ShowResources = *d.ShowResources
	}
	if d.ShowTorrentFiles != nil {
		p.ShowTorrentFiles = *d.ShowTorrentFiles
	}
	if d.Dashboard != nil {
		var err error
		if p.Dashboard, err = applyDashboard(p.Dashboard, *d.Dashboard); err != nil {
			return p, err
		}
	}
	return p, nil
}

func applyDashboard(cur Dashboard, d DashboardPatch) (Dashboard, error) {
	next := Dashboard{Cards: cur.Cards, Version: cur.Version, Layouts: map[string][]Card{}}
	for size, cards := range cur.Layouts {
		next.Layouts[size] = cards
	}
	if d.Reset != nil {
		switch {
		case *d.Reset == "all":
			next.Cards, next.Layouts = DefaultCards(), map[string][]Card{}
		case slices.Contains(Sizes, *d.Reset):
			next.Layouts[*d.Reset] = DefaultCards()
		default:
			return cur, &ValidationError{"dashboard.reset", fmt.Sprintf("must be one of %v or all", Sizes)}
		}
	}
	if d.Cards != nil {
		if err := validateCards("dashboard.cards", *d.Cards); err != nil {
			return cur, err
		}
		next.Cards = slices.Clone(*d.Cards)
	}
	for size, cards := range d.Layouts {
		if err := oneOf("dashboard.layouts", size, Sizes); err != nil {
			return cur, err
		}
		if err := validateCards("dashboard.layouts."+size, cards); err != nil {
			return cur, err
		}
		next.Layouts[size] = slices.Clone(cards)
	}
	if len(next.Layouts) == 0 {
		next.Layouts = nil
	}
	return next, nil
}

func validateCards(field string, cards []Card) error {
	seen := map[string]bool{}
	for _, c := range cards {
		switch {
		case !slices.Contains(CardIDs, c.ID):
			return &ValidationError{field, "unknown card " + c.ID}
		case seen[c.ID]:
			return &ValidationError{field, "card " + c.ID + " is listed twice"}
		}
		if err := oneOf(field+".width", c.Width, Widths); err != nil {
			return err
		}
		seen[c.ID] = true
	}
	return nil
}

// Repo reads and writes the preference documents.
type Repo struct{ st *store.Store }

// New returns a Repo on st.
func New(st *store.Store) *Repo { return &Repo{st: st} }

func (r *Repo) row(ctx context.Context, key string) (string, bool, error) {
	var body string
	err := r.st.Read().QueryRowContext(ctx, `SELECT body FROM user_prefs WHERE user_key = ?`, key).Scan(&body)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return body, err == nil, err
}

// Get returns the preferences of user: their own row, else the global row,
// else the defaults. Fields a stored document does not have take the default.
// The dashboard has a layout for every size.
func (r *Repo) Get(ctx context.Context, user string) (Prefs, error) {
	p, err := r.load(ctx, user)
	p.Dashboard = p.Dashboard.resolved()
	return p, err
}

// load reads the stored form: only the sizes the user edited have a layout of their own.
func (r *Repo) load(ctx context.Context, user string) (Prefs, error) {
	p := Defaults()
	for _, key := range []string{user, ""} {
		body, ok, err := r.row(ctx, key)
		if err != nil {
			return p, err
		}
		if !ok {
			continue
		}
		// A stored document without a layout version is at version 0, not at the default's.
		p.Dashboard.Version = 0
		if err := json.Unmarshal([]byte(body), &p); err != nil {
			return Defaults(), fmt.Errorf("prefs: stored document of %q: %w", key, err)
		}
		normalise(&p.Dashboard)
		return p, nil
	}
	return p, nil
}

// Update applies the patch to what Get reads for user and stores the result
// under user's own key.
func (r *Repo) Update(ctx context.Context, user string, d Patch) (Prefs, error) {
	cur, err := r.load(ctx, user)
	if err != nil {
		return cur, err
	}
	next, err := cur.Apply(d)
	if err != nil {
		return cur, err
	}
	body, err := json.Marshal(next)
	if err != nil {
		return cur, err
	}
	if len(body) > MaxBody {
		return cur, &ValidationError{"body", fmt.Sprintf("the preferences take %d bytes, more than the %d allowed", len(body), MaxBody)}
	}
	err = r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO user_prefs(user_key, body, updated_at) VALUES(?, ?, ?)
			 ON CONFLICT(user_key) DO UPDATE SET body = excluded.body, updated_at = excluded.updated_at`,
			user, string(body), time.Now().UTC().Format(time.RFC3339Nano))
		return err
	})
	next.Dashboard = next.Dashboard.resolved()
	return next, err
}
