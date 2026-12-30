// Package transmissionimport is the parser that plugs Transmission into the
// shared settings import (internal/clientimport, GONZBD-339).
//
// It reads settings.json (alone, or from a zip of the configuration folder)
// and maps
//
//   - the download and incomplete directories,
//   - the speed limits and the alternative speeds,
//   - the alternative speed schedule (as a scheduler rule),
//   - the ratio and idle seeding limits,
//   - the peer port and
//   - the RPC user name, which cannot bring its password along.
//
// The peer limits, the blocklist and the rest have no equivalent here and are
// listed as unsupported or left out.
//
// Settings only (AGENTS.md): the torrents/ and resume/ directories, .torrent
// and resume files are never read; an entry of a zip below them is not even
// opened. The salted rpc-password hash and the "script-*" hooks are removed
// from the parsed object before anything looks at it, so they cannot reach a
// preview, a log or the database, and no script is read or run. Transmission's
// own files are the only input: nothing here reaches the network.
package transmissionimport

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"math"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzo/internal/clientimport"
)

// Client is the id of Transmission in the import routes.
const Client = "transmission"

const (
	maxFile  = 8 << 20 // a zip with the settings and the torrent folders
	maxPart  = 1 << 20 // settings.json inside a zip
	maxEntry = 20000   // entries of a zip
)

// Parser implements clientimport.Parser.
type Parser struct{}

// New returns the Transmission parser.
func New() *Parser { return &Parser{} }

// Client implements clientimport.Parser.
func (*Parser) Client() string { return Client }

// MaxFile implements clientimport.Parser.
func (*Parser) MaxFile() int64 { return maxFile }

var bencoded = regexp.MustCompile(`^d\d+:`)

// Parse implements clientimport.Parser.
func (*Parser) Parse(file []byte) (clientimport.Mapping, error) {
	file = bytes.TrimPrefix(file, []byte("\xef\xbb\xbf"))
	var conf []byte
	torrents := false
	switch {
	case bytes.HasPrefix(file, []byte("PK\x03\x04")):
		var err error
		if conf, torrents, err = readZip(file); err != nil {
			return clientimport.Mapping{}, err
		}
	case bencoded.Match(file):
		// A .torrent or resume file: not a settings file, and nothing is read
		// from it.
		return clientimport.Mapping{Items: []clientimport.Item{torrentsItem()}}, nil
	default:
		conf = file
	}
	var m clientimport.Mapping
	ok := false
	if len(bytes.TrimSpace(conf)) > 0 {
		var err error
		if m, ok, err = mapSettings(conf); err != nil {
			return clientimport.Mapping{}, err
		}
	}
	if !ok && !torrents {
		return clientimport.Mapping{}, clientimport.NotRecognised("Transmission")
	}
	if torrents {
		m.Items = append(m.Items, torrentsItem())
	}
	return m, nil
}

func torrentsItem() clientimport.Item {
	return clientimport.Item{
		Key: "torrents", Kind: clientimport.KindSetting, Name: "torrents", Status: clientimport.StatusUnsupported,
		Messages: []clientimport.Message{clientimport.Msg(clientimport.CodeTorrentsNotImported)},
	}
}

// readZip takes settings.json out of a zip and notes whether it also holds
// torrents or resume data; those entries are never opened.
func readZip(file []byte) (conf []byte, torrents bool, err error) {
	zr, err := zip.NewReader(bytes.NewReader(file), int64(len(file)))
	if err != nil {
		return nil, false, clientimport.NotRecognised("Transmission")
	}
	if len(zr.File) > maxEntry {
		return nil, false, clientimport.NewProblem(422, "import.too_many_items", "the archive holds too many files", map[string]any{"limit": maxEntry})
	}
	for _, f := range zr.File {
		name := strings.ToLower(strings.ReplaceAll(f.Name, `\`, "/"))
		base := path.Base(name)
		switch {
		case strings.Contains("/"+name, "/torrents/"), strings.Contains("/"+name, "/resume/"),
			strings.HasSuffix(base, ".torrent"), strings.HasSuffix(base, ".resume"), strings.HasSuffix(base, ".magnet"):
			torrents = true
		case base == "settings.json" && conf == nil:
			conf, err = readEntry(f)
			if err != nil {
				return nil, false, err
			}
		}
	}
	return conf, torrents, nil
}

func readEntry(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, clientimport.NotRecognised("Transmission")
	}
	defer func() { _ = rc.Close() }()
	b, err := io.ReadAll(io.LimitReader(rc, maxPart+1))
	if err != nil || len(b) > maxPart {
		return nil, clientimport.NewProblem(400, "import.upload_unreadable", "a file in the archive is too large", map[string]any{"limit": "1 MiB"})
	}
	return bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")), nil
}

// known are keys only Transmission's settings.json has; one of them makes
// the file recognisable.
var known = []string{
	"download-dir", "incomplete-dir", "peer-port", "rpc-port", "rpc-username", "rpc-whitelist",
	"alt-speed-enabled", "alt-speed-time-enabled", "speed-limit-down-enabled", "ratio-limit-enabled",
	"idle-seeding-limit-enabled", "peer-limit-global", "dht-enabled", "pex-enabled",
}

type conf map[string]json.RawMessage

// canonical renames the keys to the kebab-case spelling the rest of this file
// reads. Transmission 4.1 can save settings.json in snake_case (the default of
// Transmission 5, TR_SAVE_VERSION_FORMAT=5), and there the two ratio keys got
// new names too (ratio-limit became seed_ratio_limit, ratio-limit-enabled
// became seed_ratio_limited): libtransmission/api-compat.cc.
func (c conf) canonical() conf {
	out := make(conf, len(c))
	for k, v := range c {
		k = strings.ReplaceAll(k, "_", "-")
		switch k {
		case "seed-ratio-limit":
			k = "ratio-limit"
		case "seed-ratio-limited":
			k = "ratio-limit-enabled"
		}
		out[k] = v
	}
	return out
}

func (c conf) has(k string) bool { _, ok := c[k]; return ok }

func (c conf) str(k string) string {
	var s string
	if json.Unmarshal(c[k], &s) != nil {
		return ""
	}
	return strings.TrimSpace(s)
}

func (c conf) boolean(k string) bool {
	var b bool
	return json.Unmarshal(c[k], &b) == nil && b
}

// num reads a JSON number; ok is false when the key is absent or not a number.
func (c conf) num(k string) (float64, bool) {
	var f float64
	if json.Unmarshal(c[k], &f) != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

// mapSettings maps settings.json; ok is false when it is not Transmission's.
func mapSettings(b []byte) (clientimport.Mapping, bool, error) {
	var m clientimport.Mapping
	var c conf
	if err := json.Unmarshal(b, &c); err != nil || c == nil {
		return m, false, nil
	}
	c = c.canonical()
	recognised := false
	for _, k := range known {
		if c.has(k) {
			recognised = true
			break
		}
	}
	if !recognised {
		return m, false, nil
	}
	// What must not be held: the salted password hash and the hooks' program
	// names. They are dropped here, so nothing below can read them.
	sawPassword := c.has("rpc-password")
	scriptOn := false
	for k := range c {
		if strings.HasPrefix(k, "script-") {
			if strings.HasSuffix(k, "-enabled") && c.boolean(k) {
				scriptOn = true
			}
			delete(c, k)
		}
	}
	delete(c, "rpc-password")

	add := func(it clientimport.Item) { m.Items = append(m.Items, it) }
	setting := func(id string, s clientimport.Setting) {
		s.ID = id
		add(clientimport.Item{Key: id, Kind: clientimport.KindSetting, Name: id, Setting: &s})
	}
	unsupported := func(key, name string) {
		add(clientimport.Item{
			Key: key, Kind: clientimport.KindSetting, Name: name, Status: clientimport.StatusUnsupported,
			Messages: []clientimport.Message{clientimport.Msg(clientimport.CodeSettingNotSupported, "name", name)},
		})
	}

	// Folders: the download directory is the complete folder; the incomplete
	// one only counts while Transmission uses it.
	if d := c.str("download-dir"); d != "" {
		add(clientimport.Item{Key: "folder:complete", Kind: clientimport.KindFolder, Name: "download-dir",
			Folder: &clientimport.Folder{Role: clientimport.RoleComplete, Path: d}})
	}
	if d := c.str("incomplete-dir"); d != "" && c.boolean("incomplete-dir-enabled") {
		add(clientimport.Item{Key: "folder:incomplete", Kind: clientimport.KindFolder, Name: "incomplete-dir",
			Folder: &clientimport.Folder{Role: clientimport.RoleIncomplete, Path: d}})
	}

	// Speeds are kB/s in settings.json (1000 bytes, as Transmission counts
	// them) and bytes/s here. A limit that is switched off is "no limit": it
	// is left out, so what is set here stays.
	speed := func(id, key, name string, enabled func() bool) {
		if !c.has(key) || !enabled() {
			return
		}
		f, ok := c.num(key)
		if !ok || f < 0 || f > float64(math.MaxInt64>>11) {
			unsupported(id, name)
			return
		}
		setting(id, clientimport.Setting{Int: int64(f * 1000)})
	}
	speed(clientimport.SettingSpeedTorrent, "speed-limit-down", "speed-limit-down", func() bool { return c.boolean("speed-limit-down-enabled") })
	speed(clientimport.SettingSpeedTorrentUp, "speed-limit-up", "speed-limit-up", func() bool { return c.boolean("speed-limit-up-enabled") })
	always := func() bool { return true }
	speed(clientimport.SettingAltSpeedTorrent, "alt-speed-down", "alt-speed-down", always)
	speed(clientimport.SettingAltSpeedTorrentUp, "alt-speed-up", "alt-speed-up", always)
	if c.boolean("alt-speed-time-enabled") {
		add(altSchedule(c))
	}

	if c.boolean("ratio-limit-enabled") {
		if f, ok := c.num("ratio-limit"); ok && f >= 0 {
			setting(clientimport.SettingSeedRatio, clientimport.Setting{Float: f})
		} else {
			unsupported(clientimport.SettingSeedRatio, "ratio-limit")
		}
	}
	if c.boolean("idle-seeding-limit-enabled") {
		if f, ok := c.num("idle-seeding-limit"); ok && f >= 0 && f <= math.MaxInt32 {
			setting(clientimport.SettingSeedMinutes, clientimport.Setting{Int: int64(f)})
		} else {
			unsupported(clientimport.SettingSeedMinutes, "idle-seeding-limit")
		}
	}

	switch {
	case c.boolean("peer-port-random-on-start"):
		unsupported(clientimport.SettingTorrentPort, "peer-port-random-on-start") // the port in the file is not the one used
	case c.has("peer-port"):
		if f, ok := c.num("peer-port"); ok && f == math.Trunc(f) && f >= 0 && f <= 65535 {
			setting(clientimport.SettingTorrentPort, clientimport.Setting{Int: int64(f)})
		} else {
			unsupported(clientimport.SettingTorrentPort, "peer-port")
		}
	}
	for _, k := range []string{"peer-limit-global", "peer-limit-per-torrent"} {
		if c.has(k) {
			unsupported(k, k)
		}
	}

	// The RPC login: the password hash is never read; a new API key is needed.
	user := c.str("rpc-username")
	if user != "" || sawPassword || c.boolean("rpc-authentication-required") {
		if user == "" {
			user = "transmission"
		}
		add(clientimport.Item{
			Key: "rpc:login", Kind: clientimport.KindSetting, Name: user, Status: clientimport.StatusUnsupported,
			Messages: []clientimport.Message{clientimport.Msg(clientimport.CodeNewKeyNeeded, "user", user)},
		})
	}
	if scriptOn {
		add(clientimport.Item{
			Key: "script", Kind: clientimport.KindSetting, Name: "script", Status: clientimport.StatusUnsupported,
			Messages: []clientimport.Message{clientimport.Msg(clientimport.CodeScriptNeverRun)},
		})
	}
	return m, true, nil
}

// altSchedule maps the alternative speed schedule. Transmission keeps the
// days as a bit mask (Sunday 1, Monday 2, ... Saturday 64) and the times as
// minutes after midnight, in the host's time zone.
func altSchedule(c conf) clientimport.Item {
	it := clientimport.Item{Key: "alt_speed_schedule", Kind: clientimport.KindSchedule, Name: "alt_speed_schedule"}
	bad := func() clientimport.Item {
		it.Status = clientimport.StatusUnsupported
		it.Messages = []clientimport.Message{clientimport.Msg(clientimport.CodeSettingNotSupported, "name", "alt_speed_schedule")}
		return it
	}
	begin, ok1 := c.num("alt-speed-time-begin")
	end, ok2 := c.num("alt-speed-time-end")
	mask := 127 // Transmission's default: every day
	if f, ok := c.num("alt-speed-time-day"); ok {
		mask = int(f)
	}
	if !ok1 || !ok2 || begin != math.Trunc(begin) || end != math.Trunc(end) || begin < 0 || begin > 1439 || end < 0 || end > 1439 || begin == end {
		return bad()
	}
	// Bit 0 is Sunday; the scheduler lists Monday first.
	for i, d := range []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"} {
		if mask&(1<<i) != 0 {
			it.Schedule = ensure(it.Schedule)
			it.Schedule.Days = append(it.Schedule.Days, d)
		}
	}
	if it.Schedule == nil {
		return bad()
	}
	it.Schedule.From, it.Schedule.Until = clock(int(begin)), clock(int(end))
	return it
}

func ensure(s *clientimport.Schedule) *clientimport.Schedule {
	if s == nil {
		return &clientimport.Schedule{}
	}
	return s
}

func clock(min int) string {
	return pad(min/60) + ":" + pad(min%60)
}

func pad(n int) string {
	s := strconv.Itoa(n)
	if len(s) < 2 {
		return "0" + s
	}
	return s
}
