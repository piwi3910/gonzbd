// Package jdimport is the parser that plugs JDownloader into the shared
// settings import (internal/clientimport, GONZBD-336).
//
// It reads the JSON files of JDownloader's cfg folder (as several parts of one
// upload, as one file with them joined, or as a zip of the folder) and maps
//
//   - the default download folder (GeneralSettings), as the complete folder,
//   - the download speed limit, as the limit of the http protocol, and
//   - the maximum simultaneous downloads, as the number of http jobs that
//     download at once (GONZBD-307), brought inside the range allowed here.
//
// JDownloader stores its accounts and its Usenet servers encrypted with a key
// of its own. They are never decrypted: a file that holds them (".ejs", or an
// account or server list in a JSON file) is listed as unsupported with a code,
// and the user types the accounts and servers here. The same goes for the
// package-name rules (packagizer), which have no equivalent.
//
// Settings only (AGENTS.md): the download list and the link grabber list
// (downloadList*.zip, linkcollector*.zip), the history and anything else of
// JDownloader are never opened; a name that shows one is listed as unsupported
// and its bytes are not read. Nothing here runs a script or reaches the
// network.
package jdimport

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"math"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/piwi3910/gonzo/internal/clientimport"
	"github.com/piwi3910/gonzo/internal/settings"
)

// Client is the id of JDownloader in the import routes.
const Client = "jdownloader"

const (
	maxFile  = 8 << 20 // a zip of the cfg folder, lists included
	maxPart  = 1 << 20 // one settings file inside a zip
	maxEntry = 20000   // entries of a zip
)

// Keys and file names below were checked against JDownloader's source,
// org.jdownloader.settings.GeneralSettings (DefaultDownloadFolder,
// MaxSimultaneDownloads, DownloadSpeedLimit, DownloadSpeedLimitEnabled,
// DownloadSpeedLimitRememberedEnabled): the JSON key is the lower-cased getter
// name without get/is, and the file is cfg/<interface name>.json.

// Names of the unsupported items, never English text: the web app words them.
const (
	itemAccounts     = "accounts"
	itemUsenet       = "usenet_servers"
	itemPackageRules = "package_name_rules"
	itemDownloadList = "download_list"
	itemLinkgrabber  = "linkgrabber_list"
)

// Parser implements clientimport.Parser.
type Parser struct{}

// New returns the JDownloader parser.
func New() *Parser { return &Parser{} }

// Client implements clientimport.Parser.
func (*Parser) Client() string { return Client }

// MaxFile implements clientimport.Parser.
func (*Parser) MaxFile() int64 { return maxFile }

// MultiFile says the upload may carry several cfg files as several "file"
// parts.
func (*Parser) MultiFile() bool { return true }

// found is what the files hold, before it is mapped.
type found struct {
	general bool
	obj     map[string]json.RawMessage // GeneralSettings, lower-cased keys
	// unsupported names, in the order they were met, once each.
	names []string
	seen  map[string]bool
}

func (f *found) mark(name string) {
	if f.seen == nil {
		f.seen = map[string]bool{}
	}
	if !f.seen[name] {
		f.seen[name] = true
		f.names = append(f.names, name)
	}
}

// Parse implements clientimport.Parser.
func (*Parser) Parse(file []byte) (clientimport.Mapping, error) {
	file = bytes.TrimPrefix(file, []byte("\xef\xbb\xbf"))
	var f found
	var err error
	if bytes.HasPrefix(file, []byte("PK\x03\x04")) {
		err = readZip(file, &f)
	} else {
		err = readJSON(file, &f)
	}
	if err != nil {
		return clientimport.Mapping{}, err
	}
	if !f.general && len(f.names) == 0 {
		return clientimport.Mapping{}, clientimport.NotRecognised("JDownloader")
	}
	return mapFound(&f), nil
}

// classify says what a file name is, from its lower-cased base name; "" is a
// name of no interest.
func classify(name string) string {
	name = strings.ToLower(strings.ReplaceAll(name, `\`, "/"))
	base := path.Base(name)
	switch {
	case strings.HasPrefix(base, "downloadlist"):
		return itemDownloadList
	case strings.HasPrefix(base, "linkcollector"):
		return itemLinkgrabber
	case strings.HasSuffix(base, ".ejs"):
		// JDownloader's encrypted storage: accounts, Usenet servers, logins.
		if strings.Contains(base, "usenet") {
			return itemUsenet
		}
		return itemAccounts
	case strings.Contains(base, "usenet") && strings.Contains(base, "server"):
		return itemUsenet
	case strings.Contains(base, "accountsettings") || strings.HasPrefix(base, "accounts"):
		return itemAccounts
	case strings.Contains(base, "packagizer") || strings.Contains(base, "packagenamerule"):
		return itemPackageRules
	case base == "org.jdownloader.settings.generalsettings.json":
		return "general"
	}
	return ""
}

// readZip takes the settings out of a zip of the cfg folder. An entry that is
// not GeneralSettings is classified by its name and never opened.
func readZip(file []byte, f *found) error {
	zr, err := zip.NewReader(bytes.NewReader(file), int64(len(file)))
	if err != nil {
		return clientimport.NotRecognised("JDownloader")
	}
	if len(zr.File) > maxEntry {
		return clientimport.NewProblem(422, "import.too_many_items", "the archive holds too many files", map[string]any{"limit": maxEntry})
	}
	for _, e := range zr.File {
		if e.FileInfo().IsDir() {
			continue
		}
		switch c := classify(e.Name); c {
		case "":
		case "general":
			if f.general {
				continue
			}
			b, err := readEntry(e)
			if err != nil {
				return err
			}
			if err := readJSON(b, f); err != nil {
				return err
			}
		default:
			f.mark(c)
		}
	}
	return nil
}

func readEntry(e *zip.File) ([]byte, error) {
	rc, err := e.Open()
	if err != nil {
		return nil, clientimport.NotRecognised("JDownloader")
	}
	defer func() { _ = rc.Close() }()
	b, err := io.ReadAll(io.LimitReader(rc, maxPart+1))
	if err != nil || len(b) > maxPart {
		return nil, clientimport.NewProblem(400, "import.upload_unreadable", "a file in the archive is too large", map[string]any{"limit": "1 MiB"})
	}
	return bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")), nil
}

// defaultSpeedLimit is JDownloader's own default of DownloadSpeedLimit (50 KiB/s).
const defaultSpeedLimit = 50 * 1024

// generalKeys are the keys that tell GeneralSettings from another cfg file.
var generalKeys = []string{"defaultdownloadfolder", "maxsimultanedownloads", "downloadspeedlimit", "downloadspeedlimitenabled"}

// readJSON reads the JSON values of file one after the other (several cfg
// files joined). A value that is not text (an encrypted file) is never read
// and is listed as unsupported.
func readJSON(file []byte, f *found) error {
	dec := json.NewDecoder(bytes.NewReader(file))
	for {
		var raw json.RawMessage
		err := dec.Decode(&raw)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			rest := file[min(int(dec.InputOffset()), len(file)):]
			if !utf8.Valid(rest) || bytes.IndexByte(rest, 0) >= 0 {
				f.mark(itemAccounts) // binary: the encrypted storage, never decrypted
				return nil
			}
			if f.general || len(f.names) > 0 {
				return nil // a file we do not know after the ones we do
			}
			return clientimport.NotRecognised("JDownloader")
		}
		var obj map[string]json.RawMessage
		if json.Unmarshal(raw, &obj) != nil {
			continue
		}
		lc := make(map[string]json.RawMessage, len(obj))
		for k, v := range obj {
			lc[strings.ToLower(k)] = v
		}
		switch {
		case hasAny(lc, generalKeys...):
			if !f.general {
				f.general, f.obj = true, lc
			}
		case hasAny(lc, "usenetservers", "usenetserverlist"):
			f.mark(itemUsenet)
		case hasAny(lc, "accounts", "accountlist", "premiumaccounts"):
			f.mark(itemAccounts)
		case hasAny(lc, "packagenamerules", "packagizerrules"):
			f.mark(itemPackageRules)
		}
	}
}

func hasAny(m map[string]json.RawMessage, keys ...string) bool {
	for _, k := range keys {
		if _, ok := m[k]; ok {
			return true
		}
	}
	return false
}

func num(m map[string]json.RawMessage, keys ...string) (float64, bool) {
	for _, k := range keys {
		raw, ok := m[k]
		if !ok {
			continue
		}
		var n float64
		if json.Unmarshal(raw, &n) != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return 0, false
		}
		return n, true
	}
	return 0, false
}

func boolean(m map[string]json.RawMessage, keys ...string) (v, ok bool) {
	for _, k := range keys {
		if raw, found := m[k]; found && json.Unmarshal(raw, &v) == nil {
			return v, true
		}
	}
	return false, false
}

func mapFound(f *found) clientimport.Mapping {
	var m clientimport.Mapping
	unsupported := func(key, name string, msg clientimport.Message) {
		m.Items = append(m.Items, clientimport.Item{
			Key: key, Kind: clientimport.KindSetting, Name: name, Status: clientimport.StatusUnsupported,
			Messages: []clientimport.Message{msg},
		})
	}
	if f.general {
		if raw, ok := f.obj["defaultdownloadfolder"]; ok {
			var p string
			if json.Unmarshal(raw, &p) == nil && strings.TrimSpace(p) != "" {
				m.Items = append(m.Items, clientimport.Item{
					Key: "folder:complete", Kind: clientimport.KindFolder, Name: "default_download_folder",
					Folder: &clientimport.Folder{Role: clientimport.RoleComplete, Path: strings.TrimSpace(p)},
				})
			}
		}
		// The limit is bytes per second (GeneralSettings.getDownloadSpeedLimit:
		// "Download Speed limit in bytes", default 50 KiB/s). JDownloader
		// applies it only while DownloadSpeedLimitEnabled is true (default
		// false), and forgets the switch at a restart unless
		// DownloadSpeedLimitRememberedEnabled (default true) is on. Anything
		// else is no limit, whatever value the file keeps.
		limit, haveLimit := num(f.obj, "downloadspeedlimit")
		on, haveOn := boolean(f.obj, "downloadspeedlimitenabled")
		if haveLimit || haveOn {
			if !haveLimit {
				limit = defaultSpeedLimit
			}
			if remembered, ok := boolean(f.obj, "downloadspeedlimitrememberedenabled"); ok && !remembered {
				on = false
			}
			switch {
			case limit < 0 || limit > 1<<50:
				unsupported(clientimport.SettingSpeedHTTP, clientimport.SettingSpeedHTTP,
					clientimport.Msg(clientimport.CodeSettingNotSupported, "name", clientimport.SettingSpeedHTTP))
			default:
				v := int64(limit)
				if !on {
					v = 0
				}
				m.Items = append(m.Items, clientimport.Item{
					Key: clientimport.SettingSpeedHTTP, Kind: clientimport.KindSetting, Name: clientimport.SettingSpeedHTTP,
					Setting: &clientimport.Setting{ID: clientimport.SettingSpeedHTTP, Int: v},
				})
			}
		}
		if n, ok := num(f.obj, "maxsimultanedownloads"); ok {
			id := clientimport.SettingActiveJobsHTTP
			if n < 0 || n > 1<<20 {
				unsupported(id, id, clientimport.Msg(clientimport.CodeSettingNotSupported, "name", id))
			} else {
				v := int64(n)
				it := clientimport.Item{Key: id, Kind: clientimport.KindSetting, Name: id}
				switch {
				case v < settings.MinActiveJobs:
					v = 0 // no cap
				case v > settings.MaxActiveJobs:
					it.Messages = append(it.Messages, clientimport.Msg(clientimport.CodeValueClamped, "name", id, "from", v, "to", settings.MaxActiveJobs))
					v = settings.MaxActiveJobs
				}
				it.Setting = &clientimport.Setting{ID: id, Int: v}
				m.Items = append(m.Items, it)
			}
		}
	}
	for _, name := range f.names {
		switch name {
		case itemAccounts, itemUsenet:
			unsupported(name, name, clientimport.Msg(clientimport.CodeEncryptedNotImported))
		case itemPackageRules:
			unsupported(name, name, clientimport.Msg(clientimport.CodeSettingNotSupported, "name", name))
		case itemDownloadList:
			unsupported(name, name, clientimport.Msg(clientimport.CodeQueueNotImported))
		case itemLinkgrabber:
			unsupported(name, name, clientimport.Msg(clientimport.CodeQueueNotImported))
		}
	}
	return m
}
