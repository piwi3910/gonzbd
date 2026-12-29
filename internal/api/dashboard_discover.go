package api

import (
	"net/http"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/piwi3910/gonzo/internal/intake"
)

// The Discover feed card of the dashboard (GONZBD-331). It lists the newest items the user's RSS feeds offered
// that matched one of the feed's rules and were not added: the ones the first fetch of a feed took as the past,
// and the ones that could not be taken. Nothing is fetched when the card is read: the list comes from what
// the feeds already stored.
const (
	discoverDefaultLimit = 10
	discoverMaxLimit     = 25
	discoverMaxTitle     = 200 // characters of a title the card gets
)

func (a *API) dashboardRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/dashboard/discover", a.dashboardDiscover)
}

type discoverItem struct {
	Kind       string    `json:"kind"` // nzb or torrent
	Title      string    `json:"title"`
	Size       int64     `json:"size"`    // bytes, 0 when the feed does not say
	Indexer    string    `json:"indexer"` // the name of the feed the item came from
	FeedID     string    `json:"feed_id"`
	At         time.Time `json:"at"`
	AgeSeconds int64     `json:"age_seconds"`
}

func (a *API) dashboardDiscover(w http.ResponseWriter, r *http.Request) {
	limit := discoverDefaultLimit
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > discoverMaxLimit {
			writeErr(w, http.StatusBadRequest, "invalid limit", "limit must be 1.."+strconv.Itoa(discoverMaxLimit))
			return
		}
		limit = n
	}
	out := struct {
		// Available says an indexer or an RSS feed exists; without one the card is not shown.
		Available bool           `json:"available"`
		Limit     int            `json:"limit"`
		Items     []discoverItem `json:"items"`
	}{Limit: limit, Items: []discoverItem{}}
	now := time.Now()
	if a.indexers != nil {
		list, err := a.indexers.Repo().List(r.Context())
		if err != nil {
			a.fail(w, err)
			return
		}
		for _, ix := range list {
			out.Available = out.Available || ix.Enabled
		}
	}
	if a.rss != nil {
		n, err := a.rss.Repo().EnabledFeeds(r.Context())
		if err != nil {
			a.fail(w, err)
			return
		}
		out.Available = out.Available || n > 0
		if n > 0 {
			rows, err := a.rss.Repo().Candidates(r.Context(), limit)
			if err != nil {
				a.fail(w, err)
				return
			}
			for _, c := range rows {
				kind := "nzb"
				if c.Torrent {
					kind = "torrent"
				}
				age := max(int64(now.Sub(c.At).Seconds()), 0)
				out.Items = append(out.Items, discoverItem{Kind: kind, Title: clipTitle(intake.RedactText(c.Title)), Size: c.Size,
					Indexer: c.FeedName, FeedID: c.FeedID, At: c.At, AgeSeconds: age})
			}
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// clipTitle bounds a title to discoverMaxTitle characters.
func clipTitle(s string) string {
	if utf8.RuneCountInString(s) <= discoverMaxTitle {
		return s
	}
	return string([]rune(s)[:discoverMaxTitle])
}
