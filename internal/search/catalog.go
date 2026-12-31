package search

// The static part of the search: the actions of the command palette and the
// panes of the Settings screen with the things that live in them.

type action struct {
	id, title, hint, icon, keywords string
}

var actions = []action{
	{"pause_all", "Pause all downloads", "P", "pause", "pause stop downloads"},
	{"resume_all", "Resume all downloads", "P", "play", "resume start downloads"},
	{"pause_postprocessing", "Pause post-processing", "", "wrench", "pause post processing unpack repair"},
	{"pause_1h", "Pause for 1 hour", "", "timer", "pause hour timed"},
	{"add_nzb", "Add download", "N", "plus", "add download upload file url link magnet torrent nzb metalink new"},
	{"toggle_theme", "Switch light or dark theme", "T", "sun", "theme dark light appearance"},
	{"shortcuts", "Keyboard shortcuts", "?", "keyboard", "help keys"},
	{"customize", "Customize dashboard", "", "layers", "cards widgets layout"},
}

func searchActions(q string) []Result {
	var out []Result
	for _, a := range actions {
		if sc, ok := best(a.title, a.keywords, q); ok {
			out = append(out, Result{Kind: KindAction, ID: "action:" + a.id, Title: a.title, Hint: a.hint, Icon: a.icon, Score: sc})
		}
	}
	return out
}

// setting is something a settings pane holds; Pane is the pane id of the
// Settings screen (#/settings/<pane>) and PaneLabel its name.
type setting struct {
	title, pane, paneLabel, icon, keywords string
}

// settingRows names the row of its pane that a setting opens, by title:
// #/settings/<pane>/<row>.
var settingRows = map[string]string{"Path mapping": "path-mapping"}

var settingsCatalog = []setting{
	{"General", "general", "General", "settings", "language time zone base url"},
	{"Speed units", "general", "General", "gauge", "bits bytes mbit mbps kib mib per second"},
	{"Downloads", "downloads", "Downloads", "download", "speed limit bandwidth connections pause cancel"},
	{"Speed limit", "downloads", "Downloads", "gauge", "bandwidth throttle cap"},
	{"Storage and categories", "storage", "Storage and categories", "hard-drive", "folders directories incomplete complete disk space"},
	{"Download folders", "storage", "Storage and categories", "folder-open", "incomplete complete directory path"},
	{"Categories", "storage", "Storage and categories", "tags", "category policies priority"},
	{"Post-processing", "pp", "Post-processing", "wrench", "verify repair extract par2 unpack direct unpack sample"},
	{"API access", "integrations", "API access", "plug", "api clients connect full key nzb key"},
	{"Path mapping", "integrations", "API access", "folder-open", "remote path"},
	{"Notifications", "notifications", "Notifications", "bell", "alerts email channels telegram discord"},
	{"3rd-party integrations", "webhooks", "3rd-party integrations", "plug-zap", "webhooks plex jellyfin emby kodi audiobookshelf komga kavita navidrome autoscan home assistant custom webhook queue paused resumed http calls triggers actions history delivery log secrets"},
	{"Phone and desktop app", "app", "Phone and desktop app", "smartphone", "web push mobile install qr"},
	{"Quiet hours", "app", "Phone and desktop app", "moon", "push silence night"},
	{"Metrics", "metrics", "Metrics", "activity", "prometheus grafana dashboard endpoint"},
	{"Watched folder", "watch", "Watched folder", "folder-input", "watch directory nzb blackhole"},
	{"RSS feeds", "rss", "RSS feeds", "rss", "feed filter rules accept reject require indexer"},
	{"Sorting", "sorting", "Sorting", "folder-tree", "sorter rename format tv movie season episode series naming"},
	{"Users", "users", "Users", "users", "accounts passwords admin"},
	{"Password and sign-in", "users", "Users", "key", "password login sign in passkey session"},
	{"API keys", "integrations", "API access", "key-round", "api key nzb key regenerate"},
	{"Network and proxy", "network", "Network and proxy", "globe", "proxy tls ipv6 interface"},
	{"Backup and import", "backup", "Backup and import", "archive", "backup restore export database"},
	{"Import from SABnzbd", "backup", "Backup and import", "file-up", "sabnzbd ini migrate nzbget qbittorrent transmission jdownloader"},
	{"Appearance", "appearance", "Appearance", "palette", "theme density dark light compact"},
	{"About and updates", "about", "About and updates", "info", "version build update license"},
}

func searchSettings(q string) []Result {
	var out []Result
	for _, s := range settingsCatalog {
		if sc, ok := best(s.title, s.keywords, q); ok {
			href := "#/settings/" + s.pane
			if row := settingRows[s.title]; row != "" {
				href += "/" + row
			}
			out = append(out, Result{
				Kind: KindSetting, ID: "setting:" + s.pane + ":" + s.title, Title: s.title, Hint: s.paneLabel, Icon: s.icon,
				Href: href, Score: sc,
			})
		}
	}
	return out
}
