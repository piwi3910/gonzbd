// Package nzbgetimport is the parser that plugs NZBGet into the shared
// settings import (internal/clientimport, GONZBD-336).
//
// It reads nzbget.conf and maps
//
//   - the news servers (Server1..): host, port, encryption, user name,
//     password, connections, retention, level, group, active, optional and
//     the address family,
//   - the categories (Category1..): name, folder and whether to unpack,
//   - the complete (DestDir) and intermediate (InterDir) folders, with the
//     ${MainDir} style variables and relative paths resolved against MainDir,
//   - the download speed limit (DownloadRate) and
//   - the control login, which cannot bring its password along.
//
// Everything else that is listed is listed as unsupported: the watch folder,
// the article cache and direct-write options, the schedule (Task1..), the RSS
// feeds (Feed1..), and scripts and extensions.
//
// Settings only (AGENTS.md): the queue, the history and the partial
// downloads are not in nzbget.conf and are never read. A script, an
// extension, a schedule command and a feed are never read, imported or run:
// their keys are noticed to say they are not imported and their values are
// dropped while the file is read. ControlPassword is dropped the same way;
// only the news server passwords are kept, and the shared flow masks those.
// nzbget.conf is the only input: nothing here reaches the network or runs
// anything.
package nzbgetimport

import (
	"bytes"
	"math"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzo/internal/clientimport"
	"github.com/piwi3910/gonzo/internal/servers"
)

// Client is the id of NZBGet in the import routes.
const Client = "nzbget"

const (
	maxFile  = 2 << 20 // nzbget.conf is about 100 KiB with every comment
	maxDepth = 8       // nested ${Variable} references
	// placeholderHost is the news server of the configuration NZBGet ships;
	// it is not a real server.
	placeholderHost = "my.newsserver.com"
)

// Parser implements clientimport.Parser.
type Parser struct{}

// New returns the NZBGet parser.
func New() *Parser { return &Parser{} }

// Client implements clientimport.Parser.
func (*Parser) Client() string { return Client }

// MaxFile implements clientimport.Parser.
func (*Parser) MaxFile() int64 { return maxFile }

// conf is nzbget.conf: the values of the keys the parser may hold, by
// lower-cased key, and which keys of the kinds it never reads were present.
type conf struct {
	vals map[string]string
	// present notes a key whose value is never kept.
	scripts  bool // ScriptDir, QueueScript, PostScript, extensions ...
	control  bool // ControlUsername or ControlPassword
	feeds    map[int]bool
	tasks    map[int]bool
	catExt   map[int]bool // a category with scripts or extensions
	servers  map[int]bool
	cats     map[int]bool
	optsSeen map[string]bool
}

var (
	indexed  = regexp.MustCompile(`^(server|category|feed|task)(\d+)\.(.+)$`)
	variable = regexp.MustCompile(`\$\{([^}]+)\}|\$([A-Za-z_][A-Za-z0-9_.]*)`)
)

// scriptKey is a key whose value is a script, an extension or a command; the
// value is never held.
func scriptKey(k string) bool {
	switch k {
	case "scriptdir", "scriptorder", "queuescript", "postscript", "scriptpausequeue",
		"extensions", "extensiondir", "scriptpoll", "shelloverride":
		return true
	}
	return false
}

// unsupportedOptions are options NZBGet has that Gonzo does not take over
// because it has no equivalent, or decides itself (adaptive tuning, its own
// write pipeline). Only those present in the file are listed.
var unsupportedOptions = []string{
	"articlecache", "directwrite", "writebuffer", "articleretries", "articleinterval",
	"articletimeout", "urltimeout", "urlconnections", "retryinterval", "crccheck",
	"flushqueue", "continuepartial", "propagationdelay", "healthcheck", "parcheck",
	"parrepair", "parscan", "parbuffer", "parthreads", "unpackcleanupdisk", "unpackpausequeue",
}

func parse(file []byte) (conf, bool) {
	c := conf{vals: map[string]string{}, feeds: map[int]bool{}, tasks: map[int]bool{}, catExt: map[int]bool{},
		servers: map[int]bool{}, cats: map[int]bool{}, optsSeen: map[string]bool{}}
	recognised := false
	for _, line := range strings.Split(string(file), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k, v = strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(v)
		if k == "" {
			continue
		}
		switch k {
		case "controlusername", "controlpassword":
			c.control = true
			if k == "controlusername" {
				c.vals[k] = v
			}
			recognised = true
			continue
		case "restrictedusername", "restrictedpassword", "adduser", "addusername", "addpassword", "authorizedip":
			continue // logins and addresses: never read
		}
		if scriptKey(k) {
			c.scripts = true
			recognised = true
			continue
		}
		if m := indexed.FindStringSubmatch(k); m != nil {
			n, _ := strconv.Atoi(m[2])
			field := m[3]
			switch m[1] {
			case "server":
				c.servers[n] = true
				recognised = true
			case "category":
				c.cats[n] = true
				recognised = true
				if field == "extensions" {
					if v != "" {
						c.catExt[n] = true
					}
					continue // never held
				}
			case "feed":
				c.feeds[n] = true
				recognised = true
				continue // a feed's URL can carry credentials: never held
			case "task":
				c.tasks[n] = true
				recognised = true
				continue // a schedule's command is never held
			}
			c.vals[k] = v
			continue
		}
		switch k {
		case "maindir", "destdir", "interdir", "nzbdir", "downloadrate", "controlport", "controlip",
			"unpack", "appenddircategory", "appendcategorydir":
			recognised = true
		}
		for _, o := range unsupportedOptions {
			if k == o {
				c.optsSeen[o] = true
			}
		}
		c.vals[k] = v
	}
	return c, recognised
}

// Parse implements clientimport.Parser.
func (*Parser) Parse(file []byte) (clientimport.Mapping, error) {
	file = bytes.TrimPrefix(file, []byte("\xef\xbb\xbf"))
	if bytes.IndexByte(file, 0) >= 0 || bytes.HasPrefix(file, []byte("PK\x03\x04")) {
		return clientimport.Mapping{}, clientimport.NotRecognised("NZBGet")
	}
	c, ok := parse(file)
	if !ok {
		return clientimport.Mapping{}, clientimport.NotRecognised("NZBGet")
	}
	var m clientimport.Mapping
	add := func(it clientimport.Item) { m.Items = append(m.Items, it) }
	unsupported := func(key, name string, msg clientimport.Message) {
		add(clientimport.Item{Key: key, Kind: clientimport.KindSetting, Name: name, Status: clientimport.StatusUnsupported,
			Messages: []clientimport.Message{msg}})
	}
	notSupported := func(name string) clientimport.Message {
		return clientimport.Msg(clientimport.CodeSettingNotSupported, "name", name)
	}

	for _, n := range sortedKeys(c.servers) {
		if it, ok := c.server(n); ok {
			add(it)
		}
	}
	for _, n := range sortedKeys(c.cats) {
		if it, ok := c.category(n); ok {
			add(it)
		}
	}

	// A path with a variable that is not in the file is passed on as it is: the
	// shared validation refuses it with the folder-unusable message.
	dest, destOK := c.path("destdir")
	if !destOK {
		dest = c.vals["destdir"]
	}
	if dest != "" {
		add(clientimport.Item{Key: "folder:complete", Kind: clientimport.KindFolder, Name: "DestDir",
			Folder: &clientimport.Folder{Role: clientimport.RoleComplete, Path: dest}})
	}
	inter, interOK := c.path("interdir")
	if !interOK {
		inter = c.vals["interdir"]
	}
	if inter != "" {
		add(clientimport.Item{Key: "folder:incomplete", Kind: clientimport.KindFolder, Name: "InterDir",
			Folder: &clientimport.Folder{Role: clientimport.RoleIncomplete, Path: inter}})
	}
	if _, ok := c.vals["nzbdir"]; ok {
		unsupported("dir:nzb", "NzbDir", notSupported("NzbDir"))
	}

	if v, ok := c.vals["downloadrate"]; ok {
		// DownloadRate is KB/s of 1024 bytes in nzbget.conf, bytes/s here.
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 || n > math.MaxInt64>>11 {
			unsupported("speed", "DownloadRate", notSupported("DownloadRate"))
		} else {
			s := clientimport.Setting{ID: clientimport.SettingSpeedUsenet, Int: n << 10}
			add(clientimport.Item{Key: "speed", Kind: clientimport.KindSetting, Name: clientimport.SettingSpeedUsenet, Setting: &s})
		}
	}

	if c.control {
		user := c.vals["controlusername"]
		if user == "" {
			user = "nzbget"
		}
		unsupported("control:login", user, clientimport.Msg(clientimport.CodeNewKeyNeeded, "user", user))
	}

	for _, o := range unsupportedOptions {
		if c.optsSeen[o] {
			unsupported("option:"+o, o, notSupported(o))
		}
	}
	for _, n := range sortedKeys(c.tasks) {
		name := "Task" + strconv.Itoa(n)
		unsupported("task:"+strconv.Itoa(n), name, notSupported(name))
	}
	for _, n := range sortedKeys(c.feeds) {
		name := "Feed" + strconv.Itoa(n)
		unsupported("feed:"+strconv.Itoa(n), name, notSupported(name))
	}
	if c.scripts || len(c.catExt) > 0 {
		unsupported("scripts", "scripts", clientimport.Msg(clientimport.CodeScriptNeverRun))
	}
	return m, nil
}

func sortedKeys(m map[int]bool) []int {
	out := make([]int, 0, len(m))
	for n := range m {
		out = append(out, n)
	}
	sort.Ints(out)
	return out
}

func isYes(v string, def bool) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "yes", "true", "1", "on":
		return true
	case "no", "false", "0", "off":
		return false
	}
	return def
}

func atoi(v string, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return def
	}
	return n
}

// server maps ServerN. ok is false for the placeholder server of the shipped
// configuration and for an entry without a host.
func (c conf) server(n int) (clientimport.Item, bool) {
	get := func(f string) string { return c.vals["server"+strconv.Itoa(n)+"."+f] }
	host := get("host")
	if host == "" || strings.EqualFold(host, placeholderHost) {
		return clientimport.Item{}, false
	}
	tls := isYes(get("encryption"), false)
	port := 119
	if tls {
		port = 563
	}
	port = atoi(get("port"), port)
	name := get("name")
	if name == "" {
		name = host
	}
	conns := atoi(get("connections"), 1)
	enabled := isYes(get("active"), true)
	if conns < 1 {
		conns, enabled = 1, false
	}
	level := max(atoi(get("level"), 0), 0)
	s := servers.Server{
		Name: name, Host: host, Port: port, TLS: tls, Username: get("username"), Password: get("password"),
		MaxConns: conns, Priority: level, Role: servers.RolePrimary, Enabled: enabled,
		RetentionDays: max(atoi(get("retention"), 0), 0), Optional: isYes(get("optional"), false),
	}
	if level > 0 {
		s.Role = servers.RoleFallback
	}
	// NZBGet's group joins the servers of one provider at a level: an article
	// one of them lacks is not asked of the rest.
	if g := atoi(get("group"), 0); g > 0 {
		s.ProviderGroup = "nzbget-" + strconv.Itoa(g)
	}
	switch strings.ToLower(get("ipversion")) {
	case "ipv4":
		s.IPVersion = servers.IPv4
	case "ipv6":
		s.IPVersion = servers.IPv6
	}
	it := clientimport.Item{Key: "server:" + strconv.Itoa(n), Kind: clientimport.KindServer, Name: name, Server: &s}
	if isYes(get("joingroup"), false) {
		it.Messages = append(it.Messages, clientimport.Msg(clientimport.CodeSettingNotSupported, "name", "JoinGroup"))
	}
	if get("cipher") != "" {
		it.Messages = append(it.Messages, clientimport.Msg(clientimport.CodeSettingNotSupported, "name", "Cipher"))
	}
	return it, true
}

// category maps CategoryN. Unpack (the option of the category, else the global
// one, which is on by default) decides the post-processing level: verify,
// repair and unpack, and delete the archives after publishing; off keeps the
// verify and repair. A category with no name is not imported.
func (c conf) category(n int) (clientimport.Item, bool) {
	get := func(f string) string { return c.vals["category"+strconv.Itoa(n)+"."+f] }
	name := get("name")
	if name == "" {
		return clientimport.Item{}, false
	}
	unpack := isYes(c.vals["unpack"], true)
	if v := get("unpack"); v != "" {
		unpack = isYes(v, unpack)
	}
	pp := 1
	if unpack {
		pp = 3
	}
	dir, dropped := "", false
	if d, ok := c.pathOf(get("destdir")); !ok {
		dropped = true
	} else {
		dir = d
		if dest, ok := c.path("destdir"); ok && dest != "" {
			dir = under(d, dest)
		}
	}
	it := clientimport.Item{
		Key: "category:" + name, Kind: clientimport.KindCategory, Name: name,
		Category: &clientimport.Category{Name: name, Dir: dir, PostProcess: pp},
	}
	if dropped {
		it.Messages = append(it.Messages, clientimport.Msg("import.category_dir_dropped", "name", name))
	}
	if get("aliases") != "" {
		it.Messages = append(it.Messages, clientimport.Msg(clientimport.CodeSettingNotSupported, "name", "Aliases"))
	}
	if c.catExt[n] {
		it.Messages = append(it.Messages, clientimport.Msg(clientimport.CodeScriptNeverRun))
	}
	return it, true
}

// under turns p into a path relative to base when it lies inside it; a path
// outside is returned as it is, and the shared flow drops it with a message.
func under(p, base string) string {
	pc, bc := path.Clean(slash(p)), strings.TrimRight(path.Clean(slash(base)), "/")
	if strings.EqualFold(pc, bc) {
		return ""
	}
	if len(pc) > len(bc)+1 && strings.EqualFold(pc[:len(bc)+1], bc+"/") {
		return pc[len(bc)+1:]
	}
	return p
}

func slash(p string) string { return strings.ReplaceAll(p, `\`, "/") }

// path returns the resolved value of a directory option. ok is false when it
// refers to a variable that is not in the file.
func (c conf) path(key string) (string, bool) {
	v, has := c.vals[key]
	if !has {
		return "", true
	}
	return c.pathOf(v)
}

// pathOf resolves ${Variable} and $Variable references, which name other
// options of the file (never the environment), and then a relative path
// against MainDir.
func (c conf) pathOf(v string) (string, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", true
	}
	v, ok := c.expand(v, 0)
	if !ok || v == "" {
		return "", false
	}
	if absolute(v) {
		return v, true
	}
	if v[0] == '~' {
		return v, true // the shared validation refuses it: no home folder is guessed
	}
	main, ok := c.vals["maindir"]
	if !ok || strings.TrimSpace(main) == "" {
		return v, true
	}
	main, ok = c.expand(strings.TrimSpace(main), 0)
	if !ok || !absolute(main) {
		return v, true
	}
	sep := "/"
	if strings.Contains(main, `\`) && !strings.Contains(main, "/") {
		sep = `\`
	}
	return strings.TrimRight(main, `/\`) + sep + strings.TrimLeft(v, `/\`), true
}

func absolute(p string) bool {
	if p == "" {
		return false
	}
	if p[0] == '/' || p[0] == '\\' {
		return true
	}
	return len(p) > 2 && p[1] == ':' && (p[2] == '\\' || p[2] == '/')
}

func (c conf) expand(v string, depth int) (string, bool) {
	if depth > maxDepth {
		return "", false
	}
	ok := true
	out := variable.ReplaceAllStringFunc(v, func(ref string) string {
		name := strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(ref, "$"), "{"), "}")
		val, found := c.vals[strings.ToLower(name)]
		if !found {
			ok = false
			return ""
		}
		r, good := c.expand(val, depth+1)
		if !good {
			ok = false
		}
		return r
	})
	return out, ok
}
