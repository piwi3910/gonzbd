// Package qbitimport is the parser that plugs qBittorrent into the shared
// settings import (internal/clientimport, GONZBD-336).
//
// It reads qBittorrent.conf and categories.json (as two files of one upload,
// as one file with both joined, or as a zip that holds them) and maps
//
//   - the categories and their save paths,
//   - the default save path (the complete folder),
//   - the global and the alternative speed limits,
//   - the global share ratio and seeding time limits,
//   - the listening port and
//   - the web login's user name, which cannot bring its password along.
//
// Settings only (AGENTS.md): the torrents, their fast-resume data, a
// BT_backup folder, the RSS articles and the "autorun" hook are
// never read. An entry of a zip below BT_backup, or named .fastresume or
// .torrent, is not even opened; the web login's password hash is not read.
// qBittorrent's own files are the only input: nothing here reaches the
// network or runs anything.
package qbitimport

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"math"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzo/internal/clientimport"
)

// Client is the id of qBittorrent in the import routes.
const Client = "qbittorrent"

const (
	maxFile  = 8 << 20 // a zip with the settings and the torrent folder
	maxPart  = 1 << 20 // the settings file or the categories inside a zip
	maxEntry = 20000   // entries of a zip
)

// Parser implements clientimport.Parser.
type Parser struct{}

// New returns the qBittorrent parser.
func New() *Parser { return &Parser{} }

// Client implements clientimport.Parser.
func (*Parser) Client() string { return Client }

// MaxFile implements clientimport.Parser.
func (*Parser) MaxFile() int64 { return maxFile }

// MultiFile says the upload may carry qBittorrent.conf and categories.json
// as two "file" parts.
func (*Parser) MultiFile() bool { return true }

var bencoded = regexp.MustCompile(`^d\d+:`)

// Names of items are the setting ids (clientimport.Setting*, "alt_speed_schedule",
// "autorun", "torrents"), never English text: the web app words them.

// Parse implements clientimport.Parser.
func (*Parser) Parse(file []byte) (clientimport.Mapping, error) {
	file = bytes.TrimPrefix(file, []byte("\xef\xbb\xbf"))
	var conf, cats []byte
	torrents := false
	switch {
	case bytes.HasPrefix(file, []byte("PK\x03\x04")):
		var err error
		if conf, cats, torrents, err = readZip(file); err != nil {
			return clientimport.Mapping{}, err
		}
	case bencoded.Match(file):
		// Fast-resume data or a .torrent file: not a settings file, and
		// nothing is read from it.
		return clientimport.Mapping{Items: []clientimport.Item{torrentsItem()}}, nil
	default:
		conf, cats = splitText(file)
	}
	m, ok, err := mapSettings(conf, cats)
	if err != nil {
		return clientimport.Mapping{}, err
	}
	if !ok && !torrents {
		return clientimport.Mapping{}, clientimport.NotRecognised("qBittorrent")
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

// splitText separates qBittorrent.conf from categories.json when they were
// joined: the JSON starts at a line that begins with a brace, which no line of
// the configuration does.
func splitText(file []byte) (conf, cats []byte) {
	if bytes.HasPrefix(bytes.TrimSpace(file), []byte("{")) {
		i := bytes.Index(file, []byte("{"))
		return nil, file[i:]
	}
	if i := bytes.Index(file, []byte("\n{")); i >= 0 {
		return file[:i], file[i+1:]
	}
	return file, nil
}

// readZip takes the two settings files out of a zip and notes whether it also
// holds torrents; those entries are never opened.
func readZip(file []byte) (conf, cats []byte, torrents bool, err error) {
	zr, err := zip.NewReader(bytes.NewReader(file), int64(len(file)))
	if err != nil {
		return nil, nil, false, clientimport.NotRecognised("qBittorrent")
	}
	if len(zr.File) > maxEntry {
		return nil, nil, false, clientimport.NewProblem(422, "import.too_many_items", "the archive holds too many files", map[string]any{"limit": maxEntry})
	}
	for _, f := range zr.File {
		name := strings.ToLower(strings.ReplaceAll(f.Name, `\`, "/"))
		base := path.Base(name)
		switch {
		case strings.Contains("/"+name, "/bt_backup/"), strings.HasSuffix(base, ".fastresume"), strings.HasSuffix(base, ".torrent"):
			torrents = true
		case base == "qbittorrent.conf" && conf == nil:
			conf, err = readEntry(f)
		case base == "categories.json" && cats == nil:
			cats, err = readEntry(f)
		}
		if err != nil {
			return nil, nil, false, err
		}
	}
	return conf, cats, torrents, nil
}

func readEntry(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, clientimport.NotRecognised("qBittorrent")
	}
	defer func() { _ = rc.Close() }()
	b, err := io.ReadAll(io.LimitReader(rc, maxPart+1))
	if err != nil || len(b) > maxPart {
		return nil, clientimport.NewProblem(400, "import.upload_unreadable", "a file in the archive is too large", map[string]any{"limit": "1 MiB"})
	}
	return bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")), nil
}

// ini is the configuration: the values of every section by lower-cased key.
// Qt writes keys such as Session\Port with their backslash.
type ini struct {
	sections map[string]bool
	vals     map[string]string
	// webui is set when a web login key was seen, whether or not it was kept.
	webui bool
}

func parseINI(b []byte) ini {
	out := ini{sections: map[string]bool{}, vals: map[string]string{}}
	section := ""
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == ';' || line[0] == '#' {
			continue
		}
		if line[0] == '[' && line[len(line)-1] == ']' {
			section = strings.ToLower(line[1 : len(line)-1])
			out.sections[section] = true
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.ToLower(strings.TrimSpace(k))
		if section == "autorun" && !strings.HasPrefix(k, `autorun\`) {
			k = `autorun\` + k // the section's own "enabled" and "program"
		}
		if strings.HasPrefix(k, `webui\`) {
			out.webui = true
		}
		if secretKey(k) {
			continue // never read, never kept
		}
		if _, dup := out.vals[k]; !dup {
			out.vals[k] = unwrap(strings.TrimSpace(v))
		}
	}
	return out
}

// secretKey is a key whose value the parser must not hold: the web login's
// password and the external program of the autorun hook.
func secretKey(k string) bool {
	return strings.Contains(k, "password") || (strings.HasPrefix(k, `autorun\`) && !strings.HasSuffix(k, "enabled"))
}

// unwrap removes the quotes and the Qt wrapper of a value.
func unwrap(v string) string {
	if len(v) >= 2 && v[0] == '"' && v[len(v)-1] == '"' {
		v = v[1 : len(v)-1]
	}
	if strings.HasPrefix(v, "@ByteArray(") && strings.HasSuffix(v, ")") {
		v = v[len("@ByteArray(") : len(v)-1]
	}
	if strings.HasPrefix(v, "@Invalid(") {
		return ""
	}
	return strings.ReplaceAll(v, `\\`, `\`)
}

func (c ini) get(keys ...string) (string, bool) {
	for _, k := range keys {
		if v, ok := c.vals[k]; ok {
			return v, true
		}
	}
	return "", false
}

func isTrue(v string) bool { return strings.EqualFold(v, "true") || v == "1" }

type categoryFile map[string]string // name to save path

// parseCategories reads categories.json: an object of category names to
// {"save_path": ..., "download_path": ...}. Anything else is not it.
func parseCategories(b []byte) (categoryFile, bool) {
	var raw map[string]map[string]any
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, false
	}
	out := categoryFile{}
	for name, o := range raw {
		for k := range o {
			if k != "save_path" && k != "download_path" {
				return nil, false
			}
		}
		sp, _ := o["save_path"].(string)
		out[name] = sp
	}
	return out, true
}

// mapSettings maps the two files; ok is false when neither is qBittorrent's.
func mapSettings(confB, catsB []byte) (clientimport.Mapping, bool, error) {
	var m clientimport.Mapping
	var cfg ini
	haveConf := false
	if len(bytes.TrimSpace(confB)) > 0 {
		cfg = parseINI(confB)
		for _, s := range []string{"bittorrent", "preferences", "application", "legalnotice", "meta", "core", "rss", "network", "addtorrentparams"} {
			if cfg.sections[s] {
				haveConf = true
			}
		}
		if !haveConf {
			return m, false, nil
		}
	} else {
		cfg = ini{sections: map[string]bool{}, vals: map[string]string{}}
	}
	var cats categoryFile
	haveCats := false
	if len(bytes.TrimSpace(catsB)) > 0 {
		var ok bool
		if cats, ok = parseCategories(catsB); !ok {
			return m, false, nil
		}
		haveCats = true
	}
	if !haveConf && !haveCats {
		return m, false, nil
	}

	defPath, _ := cfg.get(`session\defaultsavepath`, `downloads\savepath`)
	defPath = strings.TrimSpace(defPath)
	names := make([]string, 0, len(cats))
	for n := range cats {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		m.Items = append(m.Items, clientimport.Item{
			Key: "category:" + n, Kind: clientimport.KindCategory, Name: n,
			Category: &clientimport.Category{Name: n, Dir: categoryDir(cats[n], defPath), DirOnly: true},
		})
	}
	if defPath != "" {
		m.Items = append(m.Items, clientimport.Item{
			Key: "folder:complete", Kind: clientimport.KindFolder, Name: "default_save_path",
			Folder: &clientimport.Folder{Role: clientimport.RoleComplete, Path: defPath},
		})
	}

	setting := func(key, name string, s clientimport.Setting) {
		m.Items = append(m.Items, clientimport.Item{Key: key, Kind: clientimport.KindSetting, Name: name, Setting: &s})
	}
	unsupported := func(key, name string) {
		m.Items = append(m.Items, clientimport.Item{
			Key: key, Kind: clientimport.KindSetting, Name: name, Status: clientimport.StatusUnsupported,
			Messages: []clientimport.Message{clientimport.Msg(clientimport.CodeSettingNotSupported, "name", name)},
		})
	}
	// Speed limits are KiB/s in qBittorrent.conf and bytes/s here.
	speed := func(id, name string, keys ...string) {
		v, ok := cfg.get(keys...)
		if !ok {
			return
		}
		n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		if err != nil || n < 0 || n > math.MaxInt64>>11 {
			unsupported(id, name)
			return
		}
		setting(id, name, clientimport.Setting{ID: id, Int: n << 10})
	}
	speed(clientimport.SettingSpeedTorrent, clientimport.SettingSpeedTorrent, `session\globaldlspeedlimit`, `connection\globaldllimit`)
	speed(clientimport.SettingSpeedTorrentUp, clientimport.SettingSpeedTorrentUp, `session\globalupspeedlimit`, `connection\globaluplimit`)
	speed(clientimport.SettingAltSpeedTorrent, clientimport.SettingAltSpeedTorrent, `session\alternativeglobaldlspeedlimit`, `connection\globaldllimitalt`)
	speed(clientimport.SettingAltSpeedTorrentUp, clientimport.SettingAltSpeedTorrentUp, `session\alternativeglobalupspeedlimit`, `connection\globaluplimitalt`)

	if v, ok := cfg.get(`session\globalmaxratio`, `bittorrent\maxratio`); ok {
		f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		switch {
		case err != nil || math.IsNaN(f) || math.IsInf(f, 0):
			unsupported(clientimport.SettingSeedRatio, clientimport.SettingSeedRatio)
		default:
			if f < 0 {
				f = 0 // -1 is "no limit"
			}
			setting(clientimport.SettingSeedRatio, clientimport.SettingSeedRatio, clientimport.Setting{ID: clientimport.SettingSeedRatio, Float: f})
		}
	}
	if v, ok := cfg.get(`session\globalmaxseedingminutes`, `bittorrent\maxseedingtime`); ok {
		n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		if err != nil {
			unsupported(clientimport.SettingSeedMinutes, clientimport.SettingSeedMinutes)
		} else {
			setting(clientimport.SettingSeedMinutes, clientimport.SettingSeedMinutes, clientimport.Setting{ID: clientimport.SettingSeedMinutes, Int: max(n, 0)})
		}
	}
	if v, ok := cfg.get(`session\port`, `connection\portrangemin`); ok {
		n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 32)
		if err != nil {
			unsupported(clientimport.SettingTorrentPort, clientimport.SettingTorrentPort)
		} else {
			setting(clientimport.SettingTorrentPort, clientimport.SettingTorrentPort, clientimport.Setting{ID: clientimport.SettingTorrentPort, Int: n})
		}
	}

	// The web login: the password hash is never read; a new API key is needed.
	user, _ := cfg.get(`webui\username`)
	if cfg.webui {
		if strings.TrimSpace(user) == "" {
			user = "admin"
		}
		m.Items = append(m.Items, clientimport.Item{
			Key: "webui:login", Kind: clientimport.KindSetting, Name: user, Status: clientimport.StatusUnsupported,
			Messages: []clientimport.Message{clientimport.Msg(clientimport.CodeNewKeyNeeded, "user", user)},
		})
	}
	if v, ok := cfg.get(`scheduler\enabled`); ok && isTrue(v) {
		unsupported("alt_speed_schedule", "alt_speed_schedule")
	}
	if autorunOn(cfg) {
		m.Items = append(m.Items, clientimport.Item{
			Key: "autorun", Kind: clientimport.KindSetting, Name: "autorun", Status: clientimport.StatusUnsupported,
			Messages: []clientimport.Message{clientimport.Msg(clientimport.CodeScriptNeverRun)},
		})
	}
	// Torrents and their resume data are not in the settings file; a copy of
	// qBittorrent-data.conf has them in these sections. Not read.
	if cfg.sections["resume"] || cfg.sections["torrents"] || cfg.sections["torrentsv2"] {
		m.Items = append(m.Items, torrentsItem())
	}
	return m, true, nil
}

// categoryDir turns a category's save path into a folder relative to the
// default save path (which becomes the complete folder here). A path outside
// it, or with a climb, is left as it is, and the shared plan drops it with a
// message.
func categoryDir(save, def string) string {
	save = strings.TrimSpace(save)
	if save == "" {
		return ""
	}
	s := strings.ReplaceAll(save, `\`, "/")
	d := strings.TrimRight(strings.ReplaceAll(def, `\`, "/"), "/")
	if d != "" {
		if strings.EqualFold(path.Clean(s), path.Clean(d)) {
			return ""
		}
		if rest, ok := cutPrefixFold(path.Clean(s), d+"/"); ok {
			return rest
		}
	}
	return save
}

func cutPrefixFold(s, prefix string) (string, bool) {
	if len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix) {
		return s[len(prefix):], true
	}
	return "", false
}

// autorunOn reports whether any "autorun" hook is switched on.
func autorunOn(c ini) bool {
	for k, v := range c.vals {
		if strings.HasPrefix(k, `autorun\`) && strings.HasSuffix(k, "enabled") && isTrue(v) {
			return true
		}
	}
	return false
}
