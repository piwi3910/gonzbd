package integrations

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// KindProwlarr is the Prowlarr integration (GONZBD-245). Like MQTT it is not a
// set of actions run on triggers: the saved address and key let gonzbd keep
// its indexers in step with Prowlarr's (mode "sync") or send its searches to
// Prowlarr (mode "search"); see package indexers. The kind lives in this table
// so it is listed, stored, sealed and tested like the other integrations.
const KindProwlarr = "prowlarr"

// Prowlarr field names and values the package indexers reads.
const (
	ProwlarrMode      = "mode"
	ProwlarrSyncEvery = "sync_every"
	ModeSync          = "sync"
	ModeSearch        = "search"
)

// GroupIndexers is the Add dialog's group of the apps that manage indexers.
const GroupIndexers = "Indexers"

// ProwlarrEvery returns the interval of the scheduled sync of a Prowlarr
// integration's fields; an hour when it names none.
func ProwlarrEvery(f map[string]string) time.Duration {
	if m, err := strconv.Atoi(f[ProwlarrSyncEvery]); err == nil && m >= 5 && m <= 7*24*60 {
		return time.Duration(m) * time.Minute
	}
	return time.Hour
}

func prowlarrApp() *App {
	return &App{
		Kind: KindProwlarr, Label: "Prowlarr", Group: GroupIndexers,
		Summary: "Keeps gonzbd's indexers in step with Prowlarr's, or searches through Prowlarr",
		Docs:    "https://github.com/piwi3910/gonzbd/blob/main/docs/integrations.md#prowlarr",
		Fields: []Field{
			urlF("Prowlarr address", "http://prowlarr:9696"),
			secretF("api_key", "API key", "Prowlarr, Settings, General, Security.", true),
			{Name: ProwlarrMode, Label: "Mode", Type: FieldSelect, Default: ModeSync, Options: []Option{
				{Value: ModeSync, Label: "Sync indexers"}, {Value: ModeSearch, Label: "Search through Prowlarr"}},
				Help: "Sync indexers adds, updates and switches off gonzbd's own indexers to match Prowlarr's usenet indexers. Search through Prowlarr sends the searches of the Search page to Prowlarr and leaves gonzbd's own indexers out of them."},
			{Name: ProwlarrSyncEvery, Label: "Sync every", Type: FieldSelect, Default: "60", Options: []Option{
				{Value: "15", Label: "15 minutes"}, {Value: "30", Label: "30 minutes"}, {Value: "60", Label: "1 hour"},
				{Value: "360", Label: "6 hours"}, {Value: "1440", Label: "24 hours"}},
				Help: "Only in the sync mode. A sync also runs when you save the integration and when you press Sync now."},
		},
		StatusCall: "GET /api/v1/system/status, GET /api/v1/indexer",
		Status: func(f map[string]string) (Req, bool) {
			return Req{Method: "GET", URL: joinURL(f["url"], "api/v1/system/status"), Header: hdr("X-Api-Key", f["api_key"], "Accept", "application/json")}, true
		},
		Info: func(b []byte) string {
			var s struct{ AppName, Version string }
			_ = json.Unmarshal(b, &s)
			return strings.TrimSpace(firstOf(s.AppName, "Prowlarr") + " " + s.Version)
		},
	}
}
