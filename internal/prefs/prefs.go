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
	"running", "completed", "health",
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

// Dashboard holds the card layout.
type Dashboard struct {
	Cards []Card `json:"cards"`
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
// holds), once. An empty layout, where the user removed every card, stays empty.
func migrateLayout(d *Dashboard) {
	if d.Version >= LayoutVersion {
		return
	}
	d.Version = LayoutVersion
	if len(d.Cards) == 0 {
		return
	}
	def := CardIDs[:DefaultCardCount]
	for _, id := range cardsOfVersion1 {
		if slices.ContainsFunc(d.Cards, func(c Card) bool { return c.ID == id }) {
			continue
		}
		at := 0
		for i := slices.Index(def, id) - 1; i >= 0; i-- {
			if j := slices.IndexFunc(d.Cards, func(c Card) bool { return c.ID == def[i] }); j >= 0 {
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
		d.Cards = slices.Insert(d.Cards, at, Card{ID: id, Width: width})
	}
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
	ShowResources    *bool `json:"show_resources"`
	ShowTorrentFiles *bool `json:"show_torrent_files"`
	Dashboard        *struct {
		Cards *[]Card `json:"cards"`
	} `json:"dashboard"`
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
	if d.Dashboard != nil && d.Dashboard.Cards != nil {
		cards := *d.Dashboard.Cards
		seen := map[string]bool{}
		for _, c := range cards {
			switch {
			case !slices.Contains(CardIDs, c.ID):
				return p, &ValidationError{"dashboard.cards", "unknown card " + c.ID}
			case seen[c.ID]:
				return p, &ValidationError{"dashboard.cards", "card " + c.ID + " is listed twice"}
			}
			if err := oneOf("dashboard.cards.width", c.Width, Widths); err != nil {
				return p, err
			}
			seen[c.ID] = true
		}
		p.Dashboard.Cards = slices.Clone(cards)
	}
	return p, nil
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
func (r *Repo) Get(ctx context.Context, user string) (Prefs, error) {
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
		migrateLayout(&p.Dashboard)
		return p, nil
	}
	return p, nil
}

// Update applies the patch to what Get reads for user and stores the result
// under user's own key.
func (r *Repo) Update(ctx context.Context, user string, d Patch) (Prefs, error) {
	cur, err := r.Get(ctx, user)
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
		return cur, &ValidationError{"body", "too large"}
	}
	err = r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO user_prefs(user_key, body, updated_at) VALUES(?, ?, ?)
			 ON CONFLICT(user_key) DO UPDATE SET body = excluded.body, updated_at = excluded.updated_at`,
			user, string(body), time.Now().UTC().Format(time.RFC3339Nano))
		return err
	})
	return next, err
}
