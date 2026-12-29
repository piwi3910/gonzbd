package clientimport

import (
	"strconv"
	"strings"

	"github.com/piwi3910/gonzo/internal/servers"
)

// Kinds of setting an import may take. An Item of any other kind is never
// applied: the queue, partial downloads, history, torrents and scripts are
// not settings (AGENTS.md), and the engine refuses them whatever a parser
// says.
const (
	KindServer   = "server"
	KindCategory = "category"
	KindAPIKey   = "api_key"
	KindFolder   = "folder"
	// KindSetting is one of the few named settings of the torrent client:
	// speed limits, seeding limits and the listening port (see Setting).
	KindSetting = "setting"
	// KindSchedule is one scheduler rule that switches the alternative speeds
	// on for a window (see Schedule). No other rule action is importable.
	KindSchedule = "schedule"
)

// Status of an item in a preview.
type Status string

// The three states an item is marked with.
const (
	// StatusSupported is a setting Gonzo can take.
	StatusSupported Status = "supported"
	// StatusUnsupported is a setting Gonzo does not import; the item says why.
	StatusUnsupported Status = "unsupported"
	// StatusChanged is a supported setting that differs from the one in use
	// here; importing it changes that one, so it carries a conflict and is
	// not applied unless asked for.
	StatusChanged Status = "changed"
)

// Message is text for the user as a code and parameters; the web app renders
// it in the user's language. Parameters never hold a secret.
type Message struct {
	Code   string         `json:"code"`
	Params map[string]any `json:"params,omitempty"`
}

// Msg returns a Message.
func Msg(code string, kv ...any) Message {
	m := Message{Code: code}
	for i := 0; i+1 < len(kv); i += 2 {
		if m.Params == nil {
			m.Params = map[string]any{}
		}
		k, _ := kv[i].(string)
		m.Params[k] = kv[i+1]
	}
	return m
}

// Category is a category as a client defines it. Dir is relative to the
// complete folder; an absolute or climbing one is dropped with a message.
type Category struct {
	Name        string
	Dir         string
	Priority    int
	PostProcess int
	// DirOnly marks a client whose categories are only a folder (a torrent
	// client's): an existing category keeps its priority and post-processing,
	// and only the folder is compared and changed.
	DirOnly bool
}

// IDs of the settings an import may set (Setting.ID). Speeds are bytes per
// second, the ratio is uploaded/size, the time is minutes after the publish;
// 0 is no limit.
const (
	// SettingSpeedUsenet is the download limit of the Usenet target (NZBGet's
	// DownloadRate).
	SettingSpeedUsenet = "speed.usenet"
	// SettingSpeedHTTP is the download limit of the http protocol target (the
	// speed limit of JDownloader, which downloads over HTTP).
	SettingSpeedHTTP = "speed.http"
	// SettingActiveJobsHTTP is how many http jobs download at once (the
	// per-protocol cap of GONZBD-307); 0 is no cap.
	SettingActiveJobsHTTP    = "active_jobs.http"
	SettingSpeedTorrent      = "speed.torrent"
	SettingSpeedTorrentUp    = "speed.torrent_up"
	SettingAltSpeedTorrent   = "alt_speed.torrent"
	SettingAltSpeedTorrentUp = "alt_speed.torrent_up"
	SettingSeedRatio         = "seed.ratio"
	SettingSeedMinutes       = "seed.minutes"
	SettingTorrentPort       = "torrent.port"
)

// Setting is one named setting with its value: Int for speeds, minutes and
// the port, Float for the ratio.
type Setting struct {
	ID    string
	Int   int64
	Float float64
}

// Schedule is a window in which the alternative speeds are on: the scheduler
// rule an import adds. Days are mon..sun, From and Until are HH:MM in the
// schedule's time zone (an Until at or before From runs overnight).
type Schedule struct {
	Days  []string
	From  string
	Until string
}

// APIKey is a key of one scope ("main" or "nzb"; scopes stay separate).
type APIKey struct {
	Scope string
	Value string //nolint:gosec // held in memory until applied; never returned or logged
}

// Folder is the complete or incomplete folder of the other client. It is only
// applied when it exists here and is writable.
type Folder struct {
	Role string // "incomplete" or "complete"
	Path string
}

// Item is one setting a Parser found. Exactly the field that matches Kind is
// set. Key is unique in the Mapping and is what the apply request names.
type Item struct {
	Key  string
	Kind string
	Name string
	// Status is StatusSupported (the zero value) or StatusUnsupported, in
	// which case Messages say why. The engine adds StatusChanged.
	Status   Status
	Server   *servers.Server
	Category *Category
	APIKey   *APIKey
	Folder   *Folder
	Setting  *Setting
	Schedule *Schedule
	Messages []Message
}

// Mapping is what a Parser found in a file.
type Mapping struct {
	Items []Item
}

// Parser is what a client needs to plug into the import flow: read the
// client's settings file (in memory) and map it. It reads settings only, and
// leaves anything else it meets (queue, history, torrents, scripts) as
// unsupported items or does not list it.
type Parser interface {
	// Client is the id in the routes: lower case letters, digits and "-".
	Client() string
	// MaxFile is the largest accepted file in bytes.
	MaxFile() int64
	// Parse maps file. A file that is not this client's is NotRecognised.
	Parse(file []byte) (Mapping, error)
}

// allowedKind reports whether kind is a setting the engine applies.
func allowedKind(kind string) bool {
	switch kind {
	case KindServer, KindCategory, KindAPIKey, KindFolder, KindSetting, KindSchedule:
		return true
	}
	return false
}

// MaskKey shows at most the last four characters of a secret, never all of a
// short one.
func MaskKey(k string) string {
	if len(k) < 12 {
		return "********"
	}
	return "…" + k[len(k)-4:]
}

func dupKey(host string, port int, user string) string {
	return strings.ToLower(host) + "|" + strconv.Itoa(port) + "|" + user
}
