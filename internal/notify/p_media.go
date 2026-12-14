package notify

import "net/url"

// The media servers get a library refresh when a job completes: that is the
// notification they take. Plex, Emby and Jellyfin share this file.

func init() {
	register(&Provider{
		Kind: "plex", Label: "Plex library refresh", Group: GroupHome,
		Summary: "Scans the Plex library when a job completes",
		Docs:    "https://support.plex.tv/articles/201638786-plex-media-server-url-commands/",
		Events:  []string{EventJobCompleted},
		Fields: []Field{
			urlField("url", "Plex server URL", "", "http://plex.local:32400", true),
			secretField("token", "Plex token", "The X-Plex-Token of your account.", true),
			numberField("section", "Library section ID", "Optional: scan one library; blank scans all. A test scans too.", false),
		},
		Build: func(in Input) ([]Request, error) {
			path := "library/sections/all/refresh"
			if s := in.Cfg["section"]; s != "" {
				path = "library/sections/" + url.PathEscape(s) + "/refresh"
			}
			return []Request{{Method: "GET", URL: joinURL(in.Cfg["url"], path), Header: map[string]string{"X-Plex-Token": in.Cfg["token"], "Accept": "application/json"}}}, nil
		},
	})
	register(&Provider{
		Kind: "emby", Label: "Emby library refresh", Group: GroupHome,
		Summary: "Scans the Emby library when a job completes",
		Docs:    "https://dev.emby.media/reference/RestAPI/LibraryService/postLibraryRefresh.html",
		Events:  []string{EventJobCompleted},
		Fields: []Field{
			urlField("url", "Emby server URL", "", "http://emby.local:8096", true),
			secretField("api_key", "API key", "Dashboard, Advanced, API Keys. A test scans too.", true),
		},
		Build: func(in Input) ([]Request, error) {
			return []Request{{Method: "POST", URL: joinURL(in.Cfg["url"], "Library/Refresh"), Header: map[string]string{"X-Emby-Token": in.Cfg["api_key"]}}}, nil
		},
	})
	register(&Provider{
		Kind: "jellyfin", Label: "Jellyfin library refresh", Group: GroupHome,
		Summary: "Scans the Jellyfin library when a job completes",
		Docs:    "https://api.jellyfin.org/#tag/Library/operation/RefreshLibrary",
		Events:  []string{EventJobCompleted},
		Fields: []Field{
			urlField("url", "Jellyfin server URL", "", "http://jellyfin.local:8096", true),
			secretField("api_key", "API key", "Dashboard, API Keys. A test scans too.", true),
		},
		Build: func(in Input) ([]Request, error) {
			return []Request{{Method: "POST", URL: joinURL(in.Cfg["url"], "Library/Refresh"), Header: map[string]string{"Authorization": "MediaBrowser Token=\"" + in.Cfg["api_key"] + "\""}}}, nil
		},
	})
}
