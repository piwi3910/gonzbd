package integrations

import (
	"crypto/md5" //nolint:gosec // Subsonic token authentication is defined with MD5
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/piwi3910/gonzbd/internal/notify"
)

// The table of apps. Adding an app is adding an entry: its fields, the actions
// with the exact request each makes, and the read-only status call the Test
// button uses.

func urlF(label, placeholder string) Field {
	return Field{Name: "url", Label: label, Type: FieldURL, Required: true, Placeholder: placeholder}
}

func secretF(name, label, help string, required bool) Field {
	return Field{Name: name, Label: label, Type: FieldSecret, Secret: true, Required: required, Help: help}
}

var jobDone = []string{JobCompleted}

// jsonBody marshals v; a request body is always built from values, never from text.
func jsonBody(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

var errNoPath = errors.New("the job has no output folder to hand over")

// ---- *arr apps ----

// arr builds the apps of the Servarr family, which share one API shape: POST
// {prefix}/command with a command name, X-Api-Key.
func arr(kind, label, summary, docs, prefix, scanCmd, scanLabel string) *App {
	api := func(f map[string]string, path string) string { return joinURL(f["url"], prefix, path) }
	post := func(f map[string]string, body map[string]any) Req {
		return Req{Method: "POST", URL: api(f, "command"), Header: hdr("X-Api-Key", f["api_key"], "Content-Type", "application/json"), Body: jsonBody(body)}
	}
	return &App{
		Kind: kind, Label: label, Group: GroupArr, Summary: summary, Docs: docs, Paths: true,
		Fields: []Field{
			urlF(label+" address", "http://"+kind+".local:"+map[string]string{"sonarr": "8989", "radarr": "7878", "lidarr": "8686", "readarr": "8787"}[kind]),
			secretF("api_key", "API key", "Settings, General, Security.", true),
		},
		Actions: []Action{
			{Key: "rescan", Label: scanLabel, Help: "Hands the finished job's folder to " + label + " to import.", Triggers: jobDone,
				Call: "POST " + prefix + "/command {name: " + scanCmd + ", path}",
				Build: func(in Input) ([]Req, error) {
					if in.Path == "" {
						return nil, errNoPath
					}
					return []Req{post(in.Fields, map[string]any{"name": scanCmd, "path": in.Path})}, nil
				}},
			{Key: "refresh", Label: "Refresh monitored downloads", Help: "Makes " + label + " ask gonzbd about its downloads now instead of at its next check.",
				Triggers: []string{JobCompleted, JobFailed, QueueDone},
				Call:     "POST " + prefix + "/command {name: RefreshMonitoredDownloads}",
				Build: func(in Input) ([]Req, error) {
					return []Req{post(in.Fields, map[string]any{"name": "RefreshMonitoredDownloads"})}, nil
				}},
		},
		StatusCall: "GET " + prefix + "/system/status",
		Status: func(f map[string]string) (Req, bool) {
			return Req{Method: "GET", URL: api(f, "system/status"), Header: hdr("X-Api-Key", f["api_key"], "Accept", "application/json")}, true
		},
		Info: func(b []byte) string {
			var s struct{ AppName, InstanceName, Version string }
			_ = json.Unmarshal(b, &s)
			return strings.TrimSpace(firstOf(s.AppName, s.InstanceName, label) + " " + s.Version)
		},
	}
}

func firstOf(s ...string) string {
	for _, v := range s {
		if v != "" {
			return v
		}
	}
	return ""
}

// ---- media servers ----

// mediaServer builds Jellyfin and Emby, whose APIs share their library calls.
func mediaServer(kind, label, docs, prefix, tokenHeader, tokenFmt string) *App {
	p := func(f map[string]string, path string) string { return joinURL(f["url"], prefix+path) }
	auth := func(f map[string]string) map[string]string {
		h := hdr(tokenHeader, fmt.Sprintf(tokenFmt, f["api_key"]), "Accept", "application/json")
		return h
	}
	return &App{
		Kind: kind, Label: label, Group: GroupMedia, Docs: docs, Paths: true,
		Summary: "Adds new files to the " + label + " library",
		Fields: []Field{
			urlF(label+" address", "http://"+kind+".local:8096"),
			secretF("api_key", "API key", "Dashboard, API Keys.", true),
		},
		Actions: []Action{
			{Key: "updated", Label: "Add the new files", Help: "Tells " + label + " the job's folder has new media; only that folder is scanned.", Triggers: jobDone,
				Call: "POST /" + prefix + "Library/Media/Updated {Updates: [{Path, UpdateType: Created}]}",
				Build: func(in Input) ([]Req, error) {
					if in.Path == "" {
						return nil, errNoPath
					}
					h := auth(in.Fields)
					h["Content-Type"] = "application/json"
					return []Req{{Method: "POST", URL: p(in.Fields, "Library/Media/Updated"), Header: h,
						Body: jsonBody(map[string]any{"Updates": []map[string]string{{"Path": in.Path, "UpdateType": "Created"}}})}}, nil
				}},
			{Key: "refresh", Label: "Scan every library", Help: "Starts a scan of all libraries, the way Scan All Libraries does.", Triggers: jobDone,
				Call: "POST /" + prefix + "Library/Refresh",
				Build: func(in Input) ([]Req, error) {
					return []Req{{Method: "POST", URL: p(in.Fields, "Library/Refresh"), Header: auth(in.Fields)}}, nil
				}},
		},
		StatusCall: "GET /" + prefix + "System/Info",
		Status: func(f map[string]string) (Req, bool) {
			return Req{Method: "GET", URL: p(f, "System/Info"), Header: auth(f)}, true
		},
		Info: func(b []byte) string {
			var s struct{ ServerName, Version string }
			_ = json.Unmarshal(b, &s)
			return strings.TrimSpace(firstOf(s.ServerName, label) + " " + s.Version)
		},
	}
}

func plex() *App {
	h := func(f map[string]string) map[string]string {
		return hdr("X-Plex-Token", f["token"], "Accept", "application/json")
	}
	return &App{
		Kind: "plex", Label: "Plex", Group: GroupMedia, Paths: true,
		Summary: "Scans the Plex library for new files",
		Docs:    "https://developer.plex.tv/pms/#tag/Library",
		Fields: []Field{
			urlF("Plex address", "http://plex.local:32400"),
			secretF("token", "Plex token", "The X-Plex-Token of your account.", true),
			{Name: "section", Label: "Library section ID", Type: FieldText, Help: "Optional: scan one library; blank scans all. A section is needed to scan only the job's folder."},
		},
		Actions: []Action{{
			Key: "refresh", Label: "Scan the library", Help: "Scans the library, or only the job's folder when a section ID is set.", Triggers: jobDone,
			Call: "POST /library/sections/{section}/refresh[?path=], or POST /library/sections/refresh without a section",
			Build: func(in Input) ([]Req, error) {
				// Plex's API documentation lists both as POST ("Refresh Section"
				// takes the optional path, "Refresh all sections" takes none).
				if in.Fields["section"] == "" {
					return []Req{{Method: "POST", URL: joinURL(in.Fields["url"], "library/sections/refresh"), Header: h(in.Fields)}}, nil
				}
				u := joinURL(in.Fields["url"], "library/sections", url.PathEscape(in.Fields["section"]), "refresh")
				if in.Path != "" {
					u = withQuery(u, "path", in.Path)
				}
				return []Req{{Method: "POST", URL: u, Header: h(in.Fields)}}, nil
			},
		}},
		StatusCall: "GET /library/sections",
		Status: func(f map[string]string) (Req, bool) {
			return Req{Method: "GET", URL: joinURL(f["url"], "library/sections"), Header: h(f)}, true
		},
		Info: func(b []byte) string {
			var s struct {
				MediaContainer struct{ Size int }
			}
			if json.Unmarshal(b, &s) != nil {
				return ""
			}
			return fmt.Sprintf("Plex, %d libraries", s.MediaContainer.Size)
		},
	}
}

func kodi() *App {
	call := func(f map[string]string, method string, params any) Req {
		h := hdr("Content-Type", "application/json")
		if u := f["username"]; u != "" {
			h["Authorization"] = "Basic " + basic(u, f["password"])
		}
		b := map[string]any{"jsonrpc": "2.0", "id": 1, "method": method}
		if params != nil {
			b["params"] = params
		}
		return Req{Method: "POST", URL: joinURL(f["url"], "jsonrpc"), Header: h, Body: jsonBody(b)}
	}
	return &App{
		Kind: "kodi", Label: "Kodi", Group: GroupMedia, Paths: true,
		Summary: "Updates the Kodi video library",
		Docs:    "https://kodi.wiki/view/JSON-RPC_API/v12#VideoLibrary.Scan",
		Fields: []Field{
			urlF("Kodi web server address", "http://kodi.local:8080"),
			{Name: "username", Label: "Username", Type: FieldText, Help: "Settings, Services, Control: allow remote control over HTTP."},
			secretF("password", "Password", "", false),
		},
		Actions: []Action{{
			Key: "scan", Label: "Update the video library", Help: "Scans for new video; only the job's folder when it is one of Kodi's sources.", Triggers: jobDone,
			Call: "POST /jsonrpc VideoLibrary.Scan {directory, showdialogs: false}",
			Build: func(in Input) ([]Req, error) {
				p := map[string]any{"showdialogs": false}
				if in.Path != "" {
					p["directory"] = strings.TrimRight(in.Path, "/") + "/"
				}
				return []Req{call(in.Fields, "VideoLibrary.Scan", p)}, nil
			},
		}},
		StatusCall: "POST /jsonrpc JSONRPC.Ping",
		Status:     func(f map[string]string) (Req, bool) { return call(f, "JSONRPC.Ping", nil), true },
		Info:       func([]byte) string { return "Kodi answered" },
		Verify: func(body []byte) error {
			var r struct{ Error *struct{ Message string } }
			if json.Unmarshal(body, &r) == nil && r.Error != nil {
				return errors.New("Kodi answered with an error: " + r.Error.Message)
			}
			return nil
		},
	}
}

func homeAssistant() *App {
	event := func(in Input) []byte {
		m := in.Msg
		return notify.RenderPayload(notify.Webhook{}, m, in.Job)
	}
	return &App{
		Kind: "homeassistant", Label: "Home Assistant", Group: GroupHome,
		Summary: "Triggers an automation with the job's details",
		Docs:    "https://www.home-assistant.io/docs/automation/trigger/#webhook-trigger",
		Fields: []Field{
			urlF("Home Assistant address", "http://homeassistant.local:8123"),
			secretF("webhook_id", "Webhook ID", "The ID of an automation's webhook trigger; it acts as the password of that URL.", false),
			secretF("token", "Long-lived access token", "Profile, Security. Needed to fire events and to check the connection.", false),
		},
		Actions: []Action{
			{Key: "webhook", Label: "Trigger a webhook", Help: "POSTs the event and job details to the automation's webhook trigger.", Triggers: append([]string{}, Triggers...), Needs: []string{"webhook_id"},
				Call: "POST /api/webhook/{webhook_id}",
				Build: func(in Input) ([]Req, error) {
					return []Req{{Method: "POST", URL: joinURL(in.Fields["url"], "api/webhook", url.PathEscape(in.Fields["webhook_id"])),
						Header: hdr("Content-Type", "application/json"), Body: event(in)}}, nil
				}},
			{Key: "event", Label: "Fire an event", Help: "Fires gonzbd_<trigger> (for example gonzbd_job_completed) on the event bus with the job's details as event data.",
				Triggers: append([]string{}, Triggers...), Needs: []string{"token"},
				Call: "POST /api/events/gonzbd_{trigger}",
				Build: func(in Input) ([]Req, error) {
					return []Req{{Method: "POST", URL: joinURL(in.Fields["url"], "api/events", "gonzbd_"+strings.ReplaceAll(in.Trigger, ".", "_")),
						Header: hdr("Authorization", "Bearer "+in.Fields["token"], "Content-Type", "application/json"), Body: event(in)}}, nil
				}},
		},
		StatusCall: "GET /api/ (with a token)",
		Status: func(f map[string]string) (Req, bool) {
			if f["token"] == "" {
				return Req{}, false
			}
			return Req{Method: "GET", URL: joinURL(f["url"], "api") + "/", Header: hdr("Authorization", "Bearer "+f["token"], "Accept", "application/json")}, true
		},
		Info: func(b []byte) string {
			var s struct{ Message string }
			_ = json.Unmarshal(b, &s)
			return firstOf(s.Message, "Home Assistant answered")
		},
	}
}

// ---- library scanners for books, comics and music ----

func libraryIDField(label, help, ph string) Field {
	return Field{Name: "library_id", Label: label, Type: FieldText, Required: true, Help: help, Placeholder: ph}
}

func audiobookshelf() *App {
	auth := func(f map[string]string) map[string]string {
		return hdr("Authorization", "Bearer "+f["api_key"], "Accept", "application/json")
	}
	return &App{
		Kind: "audiobookshelf", Label: "Audiobookshelf", Group: GroupMedia,
		Summary: "Scans an Audiobookshelf library for new audiobooks and podcasts",
		Docs:    "https://api.audiobookshelf.org/#scan-a-library",
		Fields: []Field{
			urlF("Audiobookshelf address", "http://audiobookshelf.local:13378"),
			secretF("api_key", "API token", "Settings, API Keys (an admin user's token).", true),
			libraryIDField("Library ID", "The ID in the library's address: /library/<id>.", "a1b2c3d4-..."),
		},
		Actions: []Action{{
			Key: "scan", Label: "Scan the library", Help: "Starts a scan of the library; Audiobookshelf has no scan of a single folder.", Triggers: jobDone,
			Call: "POST /api/libraries/{library_id}/scan",
			Build: func(in Input) ([]Req, error) {
				return []Req{{Method: "POST", URL: joinURL(in.Fields["url"], "api/libraries", url.PathEscape(in.Fields["library_id"]), "scan"), Header: auth(in.Fields)}}, nil
			},
		}},
		StatusCall: "GET /api/libraries",
		Status: func(f map[string]string) (Req, bool) {
			return Req{Method: "GET", URL: joinURL(f["url"], "api/libraries"), Header: auth(f)}, true
		},
		Info: func(b []byte) string {
			var s struct{ Libraries []json.RawMessage }
			if json.Unmarshal(b, &s) != nil {
				return ""
			}
			return fmt.Sprintf("Audiobookshelf, %d libraries", len(s.Libraries))
		},
	}
}

func komga() *App {
	auth := func(f map[string]string) map[string]string {
		return hdr("X-API-Key", f["api_key"], "Accept", "application/json")
	}
	return &App{
		Kind: "komga", Label: "Komga", Group: GroupMedia,
		Summary: "Scans a Komga library for new comics and books",
		Docs:    "https://komga.org/docs/guides/scan-analysis-refresh/",
		Fields: []Field{
			urlF("Komga address", "http://komga.local:25600"),
			secretF("api_key", "API key", "Account settings, API keys.", true),
			libraryIDField("Library ID", "The ID in the library's address: /libraries/<id>.", "0ABC123DEF456"),
		},
		Actions: []Action{{
			Key: "scan", Label: "Scan the library", Help: "Starts a scan of the library; Komga has no scan of a single folder.", Triggers: jobDone,
			Call: "POST /api/v1/libraries/{library_id}/scan",
			Build: func(in Input) ([]Req, error) {
				return []Req{{Method: "POST", URL: joinURL(in.Fields["url"], "api/v1/libraries", url.PathEscape(in.Fields["library_id"]), "scan"), Header: auth(in.Fields)}}, nil
			},
		}},
		StatusCall: "GET /api/v2/users/me",
		Status: func(f map[string]string) (Req, bool) {
			return Req{Method: "GET", URL: joinURL(f["url"], "api/v2/users/me"), Header: auth(f)}, true
		},
		Info: func(b []byte) string {
			var s struct{ Email string }
			_ = json.Unmarshal(b, &s)
			return strings.TrimSpace("Komga, signed in as " + s.Email)
		},
	}
}

func kavita() *App {
	return &App{
		Kind: "kavita", Label: "Kavita", Group: GroupMedia, Paths: true,
		Summary: "Scans the finished download's folder in Kavita",
		Docs:    "https://wiki.kavitareader.com/guides/api",
		Fields: []Field{
			urlF("Kavita address", "http://kavita.local:5000"),
			secretF("api_key", "API key", "User settings, Account, API key; it must belong to an admin.", true),
		},
		Actions: []Action{{
			Key: "scan", Label: "Scan the finished download", Help: "Kavita scans the series that owns the folder, or the library when none does. Folders outside every library are ignored.", Triggers: jobDone,
			Call: "POST /api/Library/scan-folder {apiKey, folderPath}",
			Build: func(in Input) ([]Req, error) {
				if in.Path == "" {
					return nil, errNoPath
				}
				return []Req{{Method: "POST", URL: joinURL(in.Fields["url"], "api/Library/scan-folder"), Header: hdr("Content-Type", "application/json"),
					Body: jsonBody(map[string]any{"apiKey": in.Fields["api_key"], "folderPath": in.Path, "abortOnNoSeriesMatch": false})}}, nil
			},
		}},
		StatusCall: "GET /api/Plugin/version?apiKey=",
		Status: func(f map[string]string) (Req, bool) {
			return Req{Method: "GET", URL: withQuery(joinURL(f["url"], "api/Plugin/version"), "apiKey", f["api_key"]), Header: hdr("Accept", "application/json")}, true
		},
		Info: func(b []byte) string {
			return strings.TrimSpace("Kavita " + strings.Trim(strings.TrimSpace(string(b)), `"`))
		},
	}
}

// newSalt makes the random salt of a Subsonic token; a test replaces it.
var newSalt = func() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func navidrome() *App {
	// Subsonic token authentication: t = md5(password + salt), sent with the salt.
	call := func(f map[string]string, method string) Req {
		salt := newSalt()
		sum := md5.Sum([]byte(f["password"] + salt)) //nolint:gosec // the Subsonic API defines the token as an MD5
		u := withQuery(joinURL(f["url"], "rest", method), "u", f["username"], "t", hex.EncodeToString(sum[:]), "s", salt, "v", "1.16.1", "c", "gonzbd", "f", "json")
		return Req{Method: "GET", URL: u, Header: hdr("Accept", "application/json")}
	}
	type answer struct {
		R struct {
			Status        string
			ServerVersion string
			Type          string
			Error         struct {
				Code    int
				Message string
			}
		} `json:"subsonic-response"`
	}
	return &App{
		Kind: "navidrome", Label: "Navidrome", Group: GroupMedia,
		Summary: "Scans the Navidrome music library for new files",
		Docs:    "https://opensubsonic.netlify.app/docs/endpoints/startscan/",
		Fields: []Field{
			urlF("Navidrome address", "http://navidrome.local:4533"),
			{Name: "username", Label: "Username", Type: FieldText, Required: true},
			secretF("password", "Password", "Sent as a salted token, never as text.", true),
		},
		Actions: []Action{{
			Key: "scan", Label: "Scan the library", Help: "Starts a scan of the music library (Subsonic startScan); Navidrome has no scan of a single folder.", Triggers: jobDone,
			Call: "GET /rest/startScan?u&t&s&v&c&f=json",
			Build: func(in Input) ([]Req, error) {
				return []Req{call(in.Fields, "startScan")}, nil
			},
		}},
		StatusCall: "GET /rest/ping?u&t&s&v&c&f=json",
		Status:     func(f map[string]string) (Req, bool) { return call(f, "ping"), true },
		Info: func(b []byte) string {
			var a answer
			_ = json.Unmarshal(b, &a)
			return strings.TrimSpace(firstOf(a.R.Type, "Navidrome") + " " + a.R.ServerVersion)
		},
		// The Subsonic API answers 200 with status "failed" for a wrong password.
		Verify: func(b []byte) error {
			var a answer
			if json.Unmarshal(b, &a) == nil && a.R.Status == "failed" {
				return errors.New("Navidrome answered with an error: " + firstOf(a.R.Error.Message, "failed"))
			}
			return nil
		},
	}
}

func autoscan() *App {
	auth := func(f map[string]string) map[string]string {
		h := hdr("Accept", "*/*")
		if u := f["username"]; u != "" {
			h["Authorization"] = "Basic " + basic(u, f["password"])
		}
		return h
	}
	return &App{
		Kind: "autoscan", Label: "Autoscan", Group: GroupMedia, Paths: true,
		Summary: "Has Autoscan scan the finished download's folder in your media servers",
		Docs:    "https://github.com/Cloudbox/autoscan#manual",
		Fields: []Field{
			urlF("Autoscan address", "http://autoscan.local:3030"),
			{Name: "username", Label: "Username", Type: FieldText, Help: "Only when Autoscan's authentication is set."},
			secretF("password", "Password", "", false),
		},
		Actions: []Action{{
			Key: "scan", Label: "Scan the finished download", Help: "Sends the job's folder to Autoscan's manual trigger; Autoscan hands it to its targets.", Triggers: jobDone,
			Call: "POST /triggers/manual?dir={path}",
			Build: func(in Input) ([]Req, error) {
				if in.Path == "" {
					return nil, errNoPath
				}
				return []Req{{Method: "POST", URL: withQuery(joinURL(in.Fields["url"], "triggers/manual"), "dir", in.Path), Header: auth(in.Fields)}}, nil
			},
		}},
		// Autoscan has no status call; HEAD on the manual trigger answers 200 and changes nothing.
		StatusCall: "HEAD /triggers/manual",
		Status: func(f map[string]string) (Req, bool) {
			return Req{Method: "HEAD", URL: joinURL(f["url"], "triggers/manual"), Header: auth(f)}, true
		},
		Info: func([]byte) string { return "Autoscan answered" },
	}
}

// apps is the table, in the order of the groups.
var apps = []*App{
	arr("sonarr", "Sonarr", "Imports finished downloads of shows", "https://sonarr.tv/docs/api/", "api/v3", "DownloadedEpisodesScan", "Scan the finished download"),
	arr("radarr", "Radarr", "Imports finished downloads of movies", "https://radarr.video/docs/api/", "api/v3", "DownloadedMoviesScan", "Scan the finished download"),
	arr("lidarr", "Lidarr", "Imports finished downloads of music", "https://lidarr.audio/docs/api/", "api/v1", "DownloadedAlbumsScan", "Scan the finished download"),
	arr("readarr", "Readarr", "Imports finished downloads of books (a retired project)", "https://readarr.com/docs/api/", "api/v1", "DownloadedBooksScan", "Scan the finished download"),
	plex(),
	mediaServer("jellyfin", "Jellyfin", "https://api.jellyfin.org/#tag/Library", "", "Authorization", `MediaBrowser Token="%s"`),
	mediaServer("emby", "Emby", "https://dev.emby.media/reference/RestAPI/LibraryService.html", "emby/", "X-Emby-Token", "%s"),
	kodi(),
	audiobookshelf(),
	komga(),
	kavita(),
	navidrome(),
	autoscan(),
	homeAssistant(),
	mqttApp(),
	prowlarrApp(),
}

func basic(user, pass string) string {
	return base64.StdEncoding.EncodeToString([]byte(user + ":" + pass))
}
