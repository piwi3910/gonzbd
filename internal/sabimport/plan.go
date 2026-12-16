package sabimport

import (
	"context"
	"fmt"
	"math"
	"path"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/lazyre"
	"github.com/piwi3910/gonzbd/internal/servers"
)

// Status classifies one imported setting.
type Status string

// The three outcomes of mapping a SABnzbd setting.
const (
	StatusSupported   Status = "supported"   // imported as is
	StatusUnsupported Status = "unsupported" // not imported, with the reason
	StatusChanged     Status = "changed"     // imported with a change, or set another way
)

// Item areas.
const (
	AreaServer    = "server"
	AreaCategory  = "category"
	AreaAPIKey    = "apikey"
	AreaPath      = "path"
	AreaBandwidth = "bandwidth"
	AreaScript    = "script"
	AreaSection   = "section"
	AreaOther     = "other"
)

// PathMappingWarning accompanies every imported path: a path from the old
// installation is only valid here when the same location is mounted into
// this container.
const PathMappingWarning = "This path comes from the old SABnzbd installation. In a container it must be mapped to a location mounted into gonzbd (and into any app that uses the API, at the same path) before it is meaningful here."

// Item is one row of the mapping table.
type Item struct {
	Area    string `json:"area"`
	Name    string `json:"name,omitempty"` // server, category or section the setting belongs to
	Setting string `json:"setting"`        // the SABnzbd key
	Status  Status `json:"status"`
	Value   string `json:"value,omitempty"` // masked; never a password or a full key
	Target  string `json:"target,omitempty"`
	Reason  string `json:"reason,omitempty"`
}

// ServerPlan is one SABnzbd server as it would be imported.
type ServerPlan struct {
	Key           string `json:"key"` // section name in sabnzbd.ini; the id used in choices
	Name          string `json:"name"`
	Host          string `json:"host"`
	Port          int    `json:"port"`
	TLS           bool   `json:"tls"`
	Username      string `json:"username"`
	Password      string `json:"password"` // masked
	MaxConns      int    `json:"max_conns"`
	PipelineDepth int    `json:"pipeline_depth"`
	Priority      int    `json:"priority"`
	Role          string `json:"role"`
	Enabled       bool   `json:"enabled"`
	RetentionDays int    `json:"retention_days"`
	// IPVersion is the address family the server is reached over: "auto", or
	// "ipv4" when SABnzbd's global ipv6_servers switch is off (GONZBD-212).
	IPVersion       string `json:"ip_version"`
	Required        bool   `json:"required,omitempty"`
	Optional        bool   `json:"optional,omitempty"`
	Account         string `json:"account,omitempty"`
	AccountMaxConns int    `json:"account_max_conns,omitempty"`
	QuotaBytes      int64  `json:"quota_bytes,omitempty"`
	QuotaPeriod     string `json:"quota_period,omitempty"`
	QuotaResetDay   int    `json:"quota_reset_day,omitempty"`
	// Importable is false when the server cannot be used as imported
	// (Problem says why), for example an unreadable password.
	Importable bool   `json:"importable"`
	Problem    string `json:"problem,omitempty"`
	// Duplicate means host, port and username match a server that already
	// exists (DuplicateOf names it) or appears earlier in the file.
	Duplicate   bool   `json:"duplicate"`
	DuplicateOf string `json:"duplicate_of,omitempty"`
	// Selected is the default choice: importable and not a duplicate.
	Selected bool `json:"selected"`
	// Status is ItemNew, ItemDuplicate (the same host, port and user is
	// here already) or ItemChanges (it is, and importing would change it);
	// ExistingName names the server here, Changes says what would differ.
	Status       string   `json:"status"`
	ExistingName string   `json:"existing_name,omitempty"`
	Changes      []string `json:"changes"`

	srv servers.Server // carries the real password; never serialized
}

// CategoryPlan is one SABnzbd category as it would be imported.
type CategoryPlan struct {
	Name        string `json:"name"`
	Dir         string `json:"dir"`
	Priority    int    `json:"priority"`
	PostProcess int    `json:"post_process"`
	// Aliases come from SABnzbd's indexer categories field (newzbin); "*" and
	// "?" wildcards work the same there (GONZBD-187).
	Aliases  []string `json:"aliases"`
	Exists   bool     `json:"exists"` // would replace an existing category
	Selected bool     `json:"selected"`
	// Status is ItemNew, ItemSame or ItemChanges; Changes says what would
	// differ from the category here (ExistingName).
	Status       string   `json:"status"`
	ExistingName string   `json:"existing_name,omitempty"`
	Changes      []string `json:"changes"`

	order int
}

// KeyPlan is one API key.
type KeyPlan struct {
	Scope    string `json:"scope"` // main or nzb
	Value    string `json:"value"` // masked: the last 4 characters at most
	Present  bool   `json:"present"`
	Conflict bool   `json:"conflict"` // differs from the key in use
	Selected bool   `json:"selected"` // default: only when it does not conflict
	Status   string `json:"status"`   // ItemNew, ItemSame or ItemChanges

	key string
}

// PathPlan is one imported path setting. It is applied only through the path
// mapping of the apply step: a SABnzbd folder is never used as it is, it
// becomes gonzbd's incomplete or complete folder once it is mapped to a
// folder that exists and is writable here (GONZBD-153).
type PathPlan struct {
	Setting  string `json:"setting"`
	Value    string `json:"value"`
	Target   string `json:"target"`
	Current  string `json:"current,omitempty"`
	Conflict bool   `json:"conflict"`
	Warning  string `json:"warning"`
}

// BandwidthPlan is the imported speed limit.
type BandwidthPlan struct {
	Raw            string `json:"raw"`
	Percent        int    `json:"percent"`
	BytesPerSecond int64  `json:"bytes_per_second"`
	Current        int64  `json:"current"`
	Conflict       bool   `json:"conflict"`
	Selected       bool   `json:"selected"`
}

// HistoryArchivePlan is SABnzbd's disable_archive switch: with it set a
// delete removes history rows for good, which gonzbd's history_keep_deleted
// off does the same.
type HistoryArchivePlan struct {
	Raw         string `json:"raw"`
	KeepDeleted bool   `json:"keep_deleted"`
	Current     bool   `json:"current"`
}

// FailHopelessPlan is SABnzbd's fail_hopeless_jobs switch (misc, on by
// default), which gonzbd has under the same meaning.
type FailHopelessPlan struct {
	Raw     string `json:"raw"`
	Enabled bool   `json:"enabled"`
	Current bool   `json:"current"`
}

// Conflict is something the user should look at before applying.
type Conflict struct {
	Kind    string `json:"kind"` // server_duplicate, api_key, path, category_dir, category_name, bandwidth
	Subject string `json:"subject"`
	Detail  string `json:"detail"`
}

// Counts totals the mapping table.
type Counts struct {
	Supported   int `json:"supported"`
	Unsupported int `json:"unsupported"`
	Changed     int `json:"changed"`
}

// Preview is what an import would do. It is safe to return to a client: it
// holds no password and no complete API key.
type Preview struct {
	Token     string `json:"token,omitempty"`
	ExpiresAt string `json:"expires_at,omitempty"`

	Servers    []ServerPlan   `json:"servers"`
	Categories []CategoryPlan `json:"categories"`
	APIKeys    []KeyPlan      `json:"api_keys"`
	Feeds      []FeedPlan     `json:"feeds"`
	Sorters    []SorterPlan   `json:"sorters"`
	Paths      []PathPlan     `json:"paths"`
	Bandwidth  *BandwidthPlan `json:"bandwidth,omitempty"`
	// HistoryArchive is set when the file carries disable_archive.
	HistoryArchive *HistoryArchivePlan `json:"history_archive,omitempty"`
	// FailHopeless is set when the file carries fail_hopeless_jobs.
	FailHopeless *FailHopelessPlan `json:"fail_hopeless,omitempty"`

	// UnsupportedGroups sums what is not imported, each kind with its
	// reason; PathSuggestions proposes folder mappings (GONZBD-137).
	UnsupportedGroups []UnsupportedGroup `json:"unsupported_groups"`
	PathSuggestions   []PathSuggestion   `json:"path_suggestions"`

	Items     []Item     `json:"items"`
	Conflicts []Conflict `json:"conflicts"`
	Warnings  []string   `json:"warnings"`
	Counts    Counts     `json:"counts"`
}

// State is the current gonzbd configuration the import is compared with.
// Loading it must not change anything.
type State struct {
	Servers        []servers.Server
	Categories     []categories.Category
	MainKey        string // "" = none stored yet
	NZBKey         string
	BandwidthLimit int64
	// KeepDeleted is gonzbd's history_keep_deleted now.
	KeepDeleted bool
	// FailHopeless is gonzbd's fail_hopeless_jobs now.
	FailHopeless bool
	// FeedURLs maps the address of every RSS feed here to its name.
	FeedURLs map[string]string
	// SorterNames are the names of the sorters here (GONZBD-191).
	SorterNames   []string
	CompleteDir   string
	IncompleteDir string
}

type builder struct {
	p   *Preview
	cur State
	// ipv6 is SABnzbd's global ipv6_servers switch: nil when the file does
	// not set it (SABnzbd's default is on), else its value.
	ipv6 *bool
}

func (b *builder) item(area, name, setting string, st Status, value, target, reason string) {
	b.p.Items = append(b.p.Items, Item{Area: area, Name: name, Setting: setting, Status: st, Value: value, Target: target, Reason: reason})
	switch st {
	case StatusSupported:
		b.p.Counts.Supported++
	case StatusUnsupported:
		b.p.Counts.Unsupported++
	case StatusChanged:
		b.p.Counts.Changed++
	}
}

func (b *builder) conflict(kind, subject, detail string) {
	b.p.Conflicts = append(b.p.Conflicts, Conflict{Kind: kind, Subject: subject, Detail: detail})
}

// Plan maps a parsed sabnzbd.ini onto gonzbd's model and compares it with
// the current state. It reads nothing from the file system: script and
// directory settings are only listed, never opened.
func Plan(_ context.Context, parsed *Parsed, cur State) Preview {
	b := &builder{p: &Preview{
		Servers: []ServerPlan{}, Categories: []CategoryPlan{}, APIKeys: []KeyPlan{}, Feeds: []FeedPlan{}, Sorters: []SorterPlan{}, Paths: []PathPlan{},
		Items: []Item{}, Conflicts: []Conflict{}, Warnings: []string{},
		UnsupportedGroups: []UnsupportedGroup{}, PathSuggestions: []PathSuggestion{},
	}, cur: cur}
	b.p.Warnings = append(b.p.Warnings, parsed.Warnings...)
	if enc, ok := parsed.Root.Get("__encoding__"); ok && !strings.EqualFold(strings.ReplaceAll(enc, "-", ""), "utf8") {
		b.p.Warnings = append(b.p.Warnings, fmt.Sprintf("the file declares the encoding %q; only UTF-8 is read reliably, so non-ASCII values may be wrong", enc))
	}
	misc := parsed.Root.Child("misc")
	if v, ok := misc.Get("ipv6_servers"); ok && strings.TrimSpace(v) != "" {
		on := boolOr(strings.TrimSpace(v), true)
		b.ipv6 = &on
	}
	b.servers(parsed.Root.Child("servers"))
	b.categories(parsed.Root.Child("categories"), misc)
	b.keys(misc)
	b.paths(misc)
	b.bandwidth(misc)
	b.historyArchive(misc)
	b.failHopeless(misc)
	b.feeds(parsed.Root.Child("rss"), misc)
	b.sorters(parsed.Root.Child("sorters"))
	b.unsupportedMisc(misc)
	b.unsupportedSections(parsed.Root)
	b.dirCollisions()
	b.review(parsed)
	return *b.p
}

// ---- servers ----

func (b *builder) servers(sec *Section) {
	if sec == nil {
		return
	}
	type key struct{ host, user string }
	seen := map[string]string{} // host|port|user -> name of first
	var plans []*ServerPlan
	for _, c := range sec.Children {
		sp := b.server(c)
		plans = append(plans, sp)
		if sp.Host == "" {
			continue
		}
		id := dupKey(sp.Host, sp.Port, sp.Username)
		switch {
		case existingServer(b.cur.Servers, id) != nil:
			e := existingServer(b.cur.Servers, id)
			sp.Duplicate, sp.DuplicateOf = true, e.Name
			b.conflict("server_duplicate", sp.Name, fmt.Sprintf("%s:%d (user %q) is already configured as %q; importing it would overwrite that server", sp.Host, sp.Port, sp.Username, e.Name))
		case seen[id] != "":
			sp.Duplicate, sp.DuplicateOf = true, seen[id]
			b.conflict("server_duplicate", sp.Name, fmt.Sprintf("%s:%d (user %q) appears twice in the file; the first entry %q wins", sp.Host, sp.Port, sp.Username, seen[id]))
		default:
			seen[id] = sp.Name
		}
	}
	// Entries on one provider account share its connection allowance.
	groups := map[key][]*ServerPlan{}
	for _, sp := range plans {
		if sp.Username != "" && sp.Host != "" {
			k := key{sp.Host, sp.Username}
			groups[k] = append(groups[k], sp)
		}
	}
	for k, g := range groups {
		if len(g) < 2 {
			continue
		}
		most := 0
		for _, sp := range g {
			most = max(most, sp.MaxConns)
		}
		for _, sp := range g {
			sp.Account, sp.AccountMaxConns = k.user+"@"+k.host, most
			sp.srv.Account, sp.srv.AccountMaxConns = sp.Account, most
			b.item(AreaServer, sp.Name, "host+username", StatusChanged, "", "account "+sp.Account,
				fmt.Sprintf("%d entries use the same host and username; they share one account with a connection allowance of %d", len(g), most))
		}
	}
	for _, sp := range plans {
		if _, err := sp.srv.Normalized(); err != nil && sp.Importable {
			sp.Importable, sp.Problem = false, err.Error()
		}
		sp.Selected = sp.Importable && !sp.Duplicate
		b.p.Servers = append(b.p.Servers, *sp)
	}
}

func dupKey(host string, port int, user string) string {
	return strings.ToLower(host) + "|" + strconv.Itoa(port) + "|" + user
}

func existingServer(list []servers.Server, id string) *servers.Server {
	for i := range list {
		if dupKey(list[i].Host, list[i].Port, list[i].Username) == id {
			return &list[i]
		}
	}
	return nil
}

func (b *builder) server(c *Section) *ServerPlan {
	get := func(k string) string { v, _ := c.Get(k); return strings.TrimSpace(v) }
	has := func(k string) bool { _, ok := c.Get(k); return ok }
	host := strings.ToLower(get("host"))
	name := get("displayname")
	if name == "" {
		name = get("name")
	}
	if name == "" {
		name = c.Name
	}
	sp := &ServerPlan{Key: c.Name, Name: name, Host: host, Importable: true, Password: ""}
	s := &sp.srv
	s.Name, s.Host = name, host
	if host == "" {
		sp.Importable, sp.Problem = false, "the server has no host name"
		b.item(AreaServer, name, "host", StatusUnsupported, "", "", sp.Problem)
		return sp
	}
	b.item(AreaServer, name, "host", StatusSupported, host, "host", "")
	if has("displayname") {
		b.item(AreaServer, name, "displayname", StatusSupported, name, "name", "")
	}
	s.Port = intOr(get("port"), 119)
	sp.Port = s.Port
	b.item(AreaServer, name, "port", StatusSupported, strconv.Itoa(s.Port), "port", "")
	s.TLS = boolOr(get("ssl"), false)
	sp.TLS = s.TLS
	b.item(AreaServer, name, "ssl", StatusSupported, strconv.FormatBool(s.TLS), "tls", "")
	s.Username = get("username")
	sp.Username = s.Username
	b.item(AreaServer, name, "username", StatusSupported, s.Username, "username", "")
	b.serverPassword(sp, get("password"))
	conns := intOr(get("connections"), 1)
	s.Enabled = boolOr(get("enable"), true)
	if conns < 1 {
		conns = 1
		s.Enabled = false
		b.item(AreaServer, name, "connections", StatusChanged, "0", "max_conns", "SABnzbd had 0 connections (server unusable); imported disabled with 1 connection")
	} else {
		b.item(AreaServer, name, "connections", StatusSupported, strconv.Itoa(conns), "max_conns", "a ceiling, not a target; adaptive tuning decides actual use")
	}
	s.MaxConns, sp.MaxConns = conns, conns
	sp.Enabled = s.Enabled
	b.item(AreaServer, name, "enable", StatusSupported, strconv.FormatBool(s.Enabled), "enabled", "")
	s.PipelineDepth = min(max(intOr(get("pipelining_requests"), 1), 1), 20)
	sp.PipelineDepth = s.PipelineDepth
	if has("pipelining_requests") {
		b.item(AreaServer, name, "pipelining_requests", StatusSupported, strconv.Itoa(s.PipelineDepth), "pipeline_depth", "")
	}
	s.Priority = max(intOr(get("priority"), 0), 0)
	s.Role = servers.RolePrimary
	reason := ""
	if s.Priority > 0 {
		s.Role = servers.RoleFallback
		reason = "SABnzbd only asks lower-priority servers for articles higher ones lack, which is gonzbd's fallback role"
	}
	sp.Priority, sp.Role = s.Priority, s.Role
	b.item(AreaServer, name, "priority", StatusSupported, strconv.Itoa(s.Priority), "priority, role "+s.Role, reason)
	s.RetentionDays = max(intOr(get("retention"), 0), 0)
	sp.RetentionDays = s.RetentionDays
	b.item(AreaServer, name, "retention", StatusSupported, strconv.Itoa(s.RetentionDays), "retention_days", "")
	b.serverIPVersion(sp)
	b.serverQuota(sp, get("quota"), get("expire_date"))
	b.serverUnsupported(name, c)
	s.QuotaBytes, s.QuotaPeriod, s.QuotaResetDay = sp.QuotaBytes, sp.QuotaPeriod, sp.QuotaResetDay
	b.serverFlags(sp, get("required"), get("optional"))
	return sp
}

// serverIPVersion maps SABnzbd's global ipv6_servers switch to the address
// family of the server. SABnzbd resolves a server's host over any family
// (IPv4 and IPv6, the fastest wins) while the switch is on, its default, and
// over IPv4 only when it is off. gonzbd sets the family per server: automatic,
// or IPv4 only for every imported server when the switch was off.
func (b *builder) serverIPVersion(sp *ServerPlan) {
	sp.srv.IPVersion, sp.IPVersion = servers.IPAuto, servers.IPAuto
	if b.ipv6 == nil {
		return
	}
	if *b.ipv6 {
		b.item(AreaServer, sp.Name, "ipv6_servers", StatusSupported, "1", "ip_version auto", "SABnzbd tries IPv6 and IPv4; gonzbd's automatic choice does the same")
		return
	}
	sp.srv.IPVersion, sp.IPVersion = servers.IPv4, servers.IPv4
	b.item(AreaServer, sp.Name, "ipv6_servers", StatusChanged, "0", "ip_version ipv4",
		"SABnzbd's IPv6 switch is global and was off, so its servers used IPv4 only; the address family is a setting of each server in gonzbd, set to IPv4 here")
}

// serverFlags maps SABnzbd's required and optional switches. SABnzbd lets both
// be set; a server that must be reachable cannot also be skipped, so required
// wins and the optional switch is reported as dropped.
func (b *builder) serverFlags(sp *ServerPlan, required, optional string) {
	req, opt := boolOr(required, false), boolOr(optional, false)
	if req {
		sp.srv.Required, sp.Required = true, true
		b.item(AreaServer, sp.Name, "required", StatusSupported, "true", "required", "downloads pause while this server is unreachable")
	}
	if opt && req {
		b.item(AreaServer, sp.Name, "optional", StatusChanged, "true", "", "a required server cannot also be optional; imported as required")
		return
	}
	if opt {
		sp.srv.Optional, sp.Optional = true, true
		b.item(AreaServer, sp.Name, "optional", StatusSupported, "true", "optional", "skipped for a back-off period after repeated connection failures")
	}
}

func (b *builder) serverPassword(sp *ServerPlan, raw string) {
	pw, err := decodePassword(raw)
	switch {
	case err != nil:
		sp.Importable = false
		sp.Problem = "the password is stored in a format that cannot be read: " + err.Error()
		b.item(AreaServer, sp.Name, "password", StatusUnsupported, "", "", sp.Problem+"; re-enter it after importing")
	case pw == "":
		if sp.Username != "" {
			b.p.Warnings = append(b.p.Warnings, fmt.Sprintf("server %q has a username but no password", sp.Name))
		}
	default:
		sp.srv.Password = pw
		sp.Password = "********"
		reason := ""
		if strings.HasPrefix(raw, encodedPrefix) {
			reason = "decoded from SABnzbd's !!!encoded!!! form"
		}
		b.item(AreaServer, sp.Name, "password", StatusSupported, "********", "password", reason)
	}
}

func (b *builder) serverQuota(sp *ServerPlan, quota, expire string) {
	if quota == "" || quota == "0" {
		return
	}
	n, ok := parseBytes(quota)
	if !ok || n <= 0 {
		b.item(AreaServer, sp.Name, "quota", StatusUnsupported, quota, "", "the quota value is not understood; set it after importing")
		return
	}
	sp.QuotaBytes, sp.QuotaPeriod, sp.QuotaResetDay = n, servers.PeriodMonthly, 1
	b.item(AreaServer, sp.Name, "quota", StatusChanged, quota, "quota_bytes, monthly from day 1",
		"SABnzbd's server quota is not tied to a calendar period; it is imported as a monthly quota resetting on day 1, adjust if your provider resets on another day")
	if expire != "" {
		b.item(AreaServer, sp.Name, "expire_date", StatusUnsupported, expire, "", "gonzbd does not track subscription expiry")
	}
}

func (b *builder) serverUnsupported(name string, c *Section) {
	get := func(k string) string { v, _ := c.Get(k); return strings.TrimSpace(v) }
	if _, ok := c.Get("ssl_verify"); ok {
		b.item(AreaServer, name, "ssl_verify", StatusUnsupported, get("ssl_verify"), "", "certificate verification level is not imported; gonzbd applies its own TLS verification")
	}
	if v := get("ssl_ciphers"); v != "" && v != "," {
		b.item(AreaServer, name, "ssl_ciphers", StatusUnsupported, v, "", "custom cipher lists are not supported")
	}
	if _, ok := c.Get("timeout"); ok {
		b.item(AreaServer, name, "timeout", StatusUnsupported, get("timeout"), "", "connection timeouts are managed by gonzbd")
	}
}

// ---- categories ----

func (b *builder) categories(sec, misc *Section) {
	if sec == nil {
		return
	}
	sabComplete, _ := misc.Get("complete_dir")
	existing := map[string]bool{}
	for _, c := range b.cur.Categories {
		existing[strings.ToLower(c.Name)] = true
	}
	for idx, c := range sec.Children {
		get := func(k string) string { v, _ := c.Get(k); return strings.TrimSpace(v) }
		name := c.Name
		cp := CategoryPlan{Name: name, PostProcess: categories.PPUnpackDelete, order: intOr(get("order"), idx)}
		if name == "" || strings.ContainsAny(name, "/\\\x00") || len(name) > 100 {
			b.item(AreaCategory, name, "name", StatusUnsupported, name, "", "the category name is empty or contains a path separator")
			continue
		}
		b.item(AreaCategory, name, "name", StatusSupported, name, "name", "")
		cp.PostProcess = b.categoryPP(name, get("pp"))
		cp.Priority = b.categoryPriority(name, get("priority"))
		cp.Dir = b.categoryDir(name, get("dir"), sabComplete)
		if s := get("script"); s != "" && !strings.EqualFold(s, "default") && !strings.EqualFold(s, "none") {
			b.item(AreaScript, name, "script", StatusUnsupported, s, "", "category scripts are never imported, copied or run")
		}
		cp.Aliases = []string{}
		if v := get("newzbin"); v != "" && v != "," {
			var dropped bool
			if cp.Aliases, dropped = importAliases(v); len(cp.Aliases) == 0 {
				b.item(AreaCategory, name, "newzbin", StatusUnsupported, v, "", "none of the indexer categories can be used as an alias")
			} else if dropped {
				b.item(AreaCategory, name, "newzbin", StatusChanged, v, "aliases", "imported as aliases; entries that are too long or hold odd characters were left out")
			} else {
				b.item(AreaCategory, name, "newzbin", StatusSupported, v, "aliases", "SABnzbd's indexer categories become aliases of the category")
			}
		}
		cp.Exists = existing[strings.ToLower(name)]
		if cp.Exists {
			b.conflict("category_name", name, "a category with this name exists and would be replaced")
		}
		cp.Selected = true
		b.p.Categories = append(b.p.Categories, cp)
	}
}

// importAliases reads SABnzbd's comma-separated indexer categories (the
// newzbin field of a category) as aliases; dropped says an entry was left out
// because it is not a usable alias.
func importAliases(raw string) (out []string, dropped bool) {
	seen := map[string]bool{}
	out = []string{}
	for _, a := range strings.Split(raw, ",") {
		if a = strings.TrimSpace(a); a == "" {
			continue
		}
		if len(a) > 100 || strings.ContainsRune(a, 0) || len(out) >= 50 {
			dropped = true
			continue
		}
		if k := strings.ToLower(a); !seen[k] {
			seen[k] = true
			out = append(out, a)
		}
	}
	return out, dropped
}

func (b *builder) categoryPP(name, raw string) int {
	if raw == "" {
		return categories.PPUnpackDelete
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 || n > 3 {
		switch strings.ToUpper(raw) { // legacy letters
		case "D":
			n = 3
		case "U":
			n = 2
		case "R":
			n = 1
		default:
			b.item(AreaCategory, name, "pp", StatusChanged, raw, "post_process", "not understood; the default (repair, unpack, delete) is used")
			return categories.PPUnpackDelete
		}
		b.item(AreaCategory, name, "pp", StatusChanged, raw, "post_process", "legacy letter converted to "+strconv.Itoa(n))
		return n
	}
	b.item(AreaCategory, name, "pp", StatusSupported, raw, "post_process", "")
	return n
}

func (b *builder) categoryPriority(name, raw string) int {
	if raw == "" {
		return 0
	}
	n, err := strconv.Atoi(raw)
	switch {
	case err != nil:
		b.item(AreaCategory, name, "priority", StatusChanged, raw, "priority", "not understood; normal priority is used")
		return 0
	case n == -100:
		return 0 // SABnzbd's "use the default"
	case n >= -1 && n <= 2:
		b.item(AreaCategory, name, "priority", StatusSupported, raw, "priority", "")
		return n
	default:
		b.item(AreaCategory, name, "priority", StatusChanged, raw, "priority", "gonzbd has no paused-on-add priority; normal priority is used")
		return 0
	}
}

var winDrive = lazyre.New(`^[A-Za-z]:[\\/]`)

func (b *builder) categoryDir(name, raw, sabComplete string) string {
	dir := strings.TrimSpace(raw)
	if dir == "" || dir == "," {
		return ""
	}
	star := strings.HasSuffix(dir, "*")
	dir = strings.TrimRight(strings.TrimSuffix(dir, "*"), " ")
	if dir == "" {
		return ""
	}
	for _, seg := range strings.FieldsFunc(dir, func(r rune) bool { return r == '/' || r == '\\' }) {
		if seg == ".." {
			b.item(AreaCategory, name, "dir", StatusUnsupported, raw, "", "the folder climbs out of the destination ('..') and is refused; the category is imported without a folder")
			return ""
		}
	}
	reason := ""
	if star {
		reason = "SABnzbd's trailing * (no job sub-folder) is dropped; "
	}
	abs := strings.HasPrefix(dir, "/") || winDrive.MatchString(dir)
	if abs {
		base := strings.TrimRight(strings.TrimSpace(sabComplete), "/")
		if base != "" && strings.HasPrefix(dir, base+"/") {
			rel := strings.TrimPrefix(dir, base+"/")
			b.item(AreaPath, name, "dir", StatusChanged, raw, "category dir "+rel, reason+"made relative to the complete directory")
			return rel
		}
		b.item(AreaPath, name, "dir", StatusChanged, raw, "category dir", reason+PathMappingWarning)
		return dir
	}
	st := StatusSupported
	if star {
		st = StatusChanged
	}
	b.item(AreaCategory, name, "dir", st, raw, "category dir", strings.TrimSuffix(reason, "; "))
	return dir
}

// dirCollisions reports categories that would end up in the same folder.
func (b *builder) dirCollisions() {
	owner := map[string]string{}
	replaced := map[string]bool{}
	for _, c := range b.p.Categories {
		replaced[strings.ToLower(c.Name)] = true
	}
	add := func(name, dir string) {
		if dir == "" {
			return
		}
		k := strings.ToLower(path.Clean(strings.ReplaceAll(dir, "\\", "/")))
		if o, ok := owner[k]; ok && !strings.EqualFold(o, name) {
			b.conflict("category_dir", name, fmt.Sprintf("uses the same folder %q as category %q", dir, o))
			return
		}
		owner[k] = name
	}
	for _, c := range b.cur.Categories {
		if !replaced[strings.ToLower(c.Name)] {
			add(c.Name, c.Dir)
		}
	}
	for _, c := range b.p.Categories {
		add(c.Name, c.Dir)
	}
}

// ---- keys, paths, bandwidth ----

func (b *builder) keys(misc *Section) {
	for _, k := range []struct{ setting, scope, cur string }{
		{"api_key", string(apikeys.ScopeMain), b.cur.MainKey},
		{"nzb_key", string(apikeys.ScopeNZB), b.cur.NZBKey},
	} {
		v, ok := misc.Get(k.setting)
		v = strings.TrimSpace(v)
		if !ok || v == "" {
			continue
		}
		kp := KeyPlan{Scope: k.scope, Value: maskKey(v), key: v, Present: k.cur != ""}
		kp.Conflict = kp.Present && k.cur != v
		kp.Selected = !kp.Conflict
		if n := len(v); n < 8 || n > 128 || strings.ContainsFunc(v, func(r rune) bool { return r <= ' ' || r > '~' }) {
			b.item(AreaAPIKey, k.scope, k.setting, StatusUnsupported, kp.Value, "", "the key is not 8 to 128 printable characters and cannot be used")
			continue
		}
		reason := "main scope: full API access"
		if k.scope == string(apikeys.ScopeNZB) {
			reason = "NZB-only scope: can only add NZBs"
		}
		if kp.Conflict {
			b.conflict("api_key", k.scope, "the "+k.scope+" API key in use differs from the imported one; it is replaced only if you choose to")
			reason += "; differs from the key in use, replaced only on request"
		}
		b.item(AreaAPIKey, k.scope, k.setting, StatusSupported, kp.Value, k.scope+" API key", reason)
		b.p.APIKeys = append(b.p.APIKeys, kp)
	}
}

func (b *builder) paths(misc *Section) {
	for _, p := range []struct{ setting, target, cur string }{
		{"complete_dir", "GONZBD_COMPLETE_DIR", b.cur.CompleteDir},
		{"download_dir", "GONZBD_INCOMPLETE_DIR", b.cur.IncompleteDir},
	} {
		v, _ := misc.Get(p.setting)
		v = strings.TrimSpace(v)
		if v == "" || v == "," {
			continue
		}
		pp := PathPlan{Setting: p.setting, Value: v, Target: p.target, Current: p.cur, Warning: PathMappingWarning}
		if p.cur != "" && path.Clean(v) != path.Clean(p.cur) {
			pp.Conflict = true
			b.conflict("path", p.setting, fmt.Sprintf("SABnzbd used %q but gonzbd runs with %q", v, p.cur))
		}
		b.item(AreaPath, "", p.setting, StatusChanged, v, p.target,
			"applied only when mapped: under Map paths choose the folder here that replaces it; it becomes the "+folderRole(p.setting)+" folder (new jobs use it, running jobs keep theirs). Without a mapping "+p.target+" stays as it is. "+PathMappingWarning)
		b.p.Paths = append(b.p.Paths, pp)
	}
	if v, ok := misc.Get("propagation_delay"); ok && intOr(strings.TrimSpace(v), 0) > 0 {
		b.item(AreaOther, "", "propagation_delay", StatusChanged, strings.TrimSpace(v), "propagation_delay_minutes",
			"not applied: set the same number of minutes under Settings, Downloads, Hold back very new posts")
	}
	if v, ok := misc.Get("direct_unpack"); ok {
		b.item(AreaOther, "", "direct_unpack", StatusChanged, v, "GONZBD_DIRECT_UNPACK", "not applied: set GONZBD_DIRECT_UNPACK="+strconv.FormatBool(boolOr(v, false)))
	}
}

func (b *builder) bandwidth(misc *Section) {
	raw, _ := misc.Get("bandwidth_max")
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "," || raw == "0" {
		return
	}
	n, ok := parseBytes(raw)
	if !ok || n <= 0 {
		b.item(AreaBandwidth, "", "bandwidth_max", StatusUnsupported, raw, "", "the value is not understood; set the limit in gonzbd after importing")
		return
	}
	pv, _ := misc.Get("bandwidth_perc")
	perc := min(max(intOr(strings.TrimSpace(pv), 100), 1), 100)
	limit := n * int64(perc) / 100
	bp := &BandwidthPlan{Raw: raw, Percent: perc, BytesPerSecond: limit, Current: b.cur.BandwidthLimit, Selected: true}
	if b.cur.BandwidthLimit > 0 && b.cur.BandwidthLimit != limit {
		bp.Conflict, bp.Selected = true, false
		b.conflict("bandwidth", "bandwidth_limit", fmt.Sprintf("a limit of %d bytes/s is set; the import would change it to %d", b.cur.BandwidthLimit, limit))
	}
	st, reason := StatusSupported, "bytes per second"
	if perc < 100 {
		st, reason = StatusChanged, fmt.Sprintf("SABnzbd limits to %d%% of bandwidth_max; the product %d B/s is imported", perc, limit)
	}
	b.item(AreaBandwidth, "", "bandwidth_max", st, raw, "bandwidth_limit", reason)
	b.p.Bandwidth = bp
}

// historyArchive maps SABnzbd's disable_archive (misc, boolean, off by
// default) to history_keep_deleted, its inverse.
func (b *builder) historyArchive(misc *Section) {
	raw, ok := misc.Get("disable_archive")
	raw = strings.TrimSpace(raw)
	if !ok || raw == "" {
		return
	}
	keep := !boolOr(raw, false)
	b.p.HistoryArchive = &HistoryArchivePlan{Raw: raw, KeepDeleted: keep, Current: b.cur.KeepDeleted}
	st, reason := StatusChanged, "SABnzbd's switch is the opposite of this one: disable_archive on means deleted jobs are removed for good"
	if keep == b.cur.KeepDeleted {
		st, reason = StatusSupported, "already the same here"
	}
	b.item(AreaOther, "", "disable_archive", st, raw, "history_keep_deleted", reason)
}

// failHopeless maps SABnzbd's fail_hopeless_jobs (misc, boolean, on by
// default) to gonzbd's setting of the same name.
func (b *builder) failHopeless(misc *Section) {
	raw, ok := misc.Get("fail_hopeless_jobs")
	raw = strings.TrimSpace(raw)
	if !ok || raw == "" {
		return
	}
	on := boolOr(raw, true)
	b.p.FailHopeless = &FailHopelessPlan{Raw: raw, Enabled: on, Current: b.cur.FailHopeless}
	st, reason := StatusChanged, "stops a job early when its missing articles exceed what PAR2 can repair"
	if on == b.cur.FailHopeless {
		st, reason = StatusSupported, "already the same here"
	}
	b.item(AreaOther, "", "fail_hopeless_jobs", st, raw, "fail_hopeless_jobs", reason)
}

// ---- unsupported settings (listed, never read) ----

var unsupportedMisc = []struct{ key, why string }{
	{"script_dir", "the scripts folder is never read, copied or run"},
	{"pre_script", "pre-queue scripts are never imported or run"},
	{"queue_complete", "end-of-queue actions and scripts are not supported"},
	{"dirscan_dir", "watched-folder import is not supported"},
	{"nzb_backup_dir", "NZB backups are not migrated"},
	{"admin_dir", "SABnzbd's admin folder (queue state, history) is never migrated"},
	{"password_file", "password lists are not imported"},
	{"username", "the SABnzbd web login is not imported; gonzbd has its own login"},
	{"password", "the SABnzbd web login is not imported; gonzbd has its own login"},
	{"email_server", "email notification is not supported"},
	{"email_pwd", "email notification is not supported"},
	{"email_endjob", "email notification is not supported"},
	{"quota_size", "the global download quota is not supported (per-server quotas are imported)"},
	{"permissions", "file permission masks are not imported"},
	{"enable_https", "gonzbd's listener is configured with GONZBD_LISTEN"},
	{"https_port", "gonzbd's listener is configured with GONZBD_LISTEN"},
	{"port", "gonzbd's listener is configured with GONZBD_LISTEN; point apps that use the API at gonzbd's address"},
}

var scriptKeys = map[string]bool{"script_dir": true, "pre_script": true, "queue_complete": true}

func (b *builder) unsupportedMisc(misc *Section) {
	if misc == nil {
		return
	}
	known := map[string]bool{"api_key": true, "nzb_key": true, "complete_dir": true, "download_dir": true,
		"bandwidth_max": true, "bandwidth_perc": true, "direct_unpack": true, "propagation_delay": true, "host": true}
	for _, u := range unsupportedMisc {
		v, ok := misc.Get(u.key)
		known[u.key] = true
		v = strings.TrimSpace(v)
		if !ok || v == "" || v == "," || strings.EqualFold(v, "none") || v == "0" {
			continue
		}
		area := AreaOther
		if scriptKeys[u.key] {
			area = AreaScript
		}
		if strings.Contains(u.key, "pwd") || u.key == "password" {
			v = "********"
		}
		b.item(area, "", u.key, StatusUnsupported, v, "", u.why)
	}
	// Other script-like settings are listed by name, values are never opened.
	for _, k := range misc.Keys {
		if !known[k] && strings.Contains(k, "script") {
			b.item(AreaScript, "", k, StatusUnsupported, "", "", "scripts are never imported, copied or run")
			known[k] = true
		}
	}
	other := 0
	for _, k := range misc.Keys {
		if !known[k] {
			other++
		}
	}
	if other > 0 {
		b.p.Warnings = append(b.p.Warnings, fmt.Sprintf("%d other [misc] settings are not mapped and are ignored", other))
	}
}

func (b *builder) unsupportedSections(root *Section) {
	why := map[string]string{
		"indexers":   "indexer definitions are not supported",
		"apprise":    "notification services are not supported",
		"ncenter":    "notification services are not supported",
		"growl":      "notification services are not supported",
		"pushover":   "notification services are not supported",
		"pushbullet": "notification services are not supported",
		"prowl":      "notification services are not supported",
		"nscript":    "notification scripts are never imported or run",
		"ntfosh":     "notification services are not supported",
		"logging":    "logging is configured with GONZBD_LOG_LEVEL",
		"scheduling": "scheduling is not supported",
	}
	for _, c := range root.Children {
		if r, ok := why[c.Name]; ok && (len(c.Children) > 0 || len(c.Keys) > 0) {
			area := AreaSection
			if c.Name == "nscript" {
				area = AreaScript
			}
			b.item(area, c.Name, "["+c.Name+"]", StatusUnsupported, "", "", r)
		}
	}
}

// ---- value helpers ----

func intOr(s string, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return def
	}
	return n
}

func boolOr(s string, def bool) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	}
	return def
}

// parseBytes reads SABnzbd's size notation: a number with an optional K, M,
// G, T or P suffix (powers of 1024) and an optional trailing B.
func parseBytes(s string) (int64, bool) {
	s = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s), " ", ""))
	s = strings.TrimSuffix(s, "B")
	if s == "" {
		return 0, false
	}
	mult := 1.0
	if i := strings.IndexByte("KMGTP", s[len(s)-1]); i >= 0 {
		mult = math.Pow(1024, float64(i+1))
		s = s[:len(s)-1]
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || f < 0 || math.IsNaN(f) || math.IsInf(f, 0) || f*mult > math.MaxInt64/2 {
		return 0, false
	}
	return int64(f * mult), true
}

const encodedPrefix = "!!!encoded!!!"

// decodePassword reverses SABnzbd's password storage: plain text, or the
// "!!!encoded!!!" prefix followed by two hex digits per character (a space
// pads values below 16). Anything else with the prefix is unreadable.
func decodePassword(raw string) (string, error) {
	if !strings.HasPrefix(raw, encodedPrefix) {
		return raw, nil
	}
	body := raw[len(encodedPrefix):]
	if len(body)%2 != 0 {
		return "", fmt.Errorf("a %s value with an odd number of hex digits", encodedPrefix)
	}
	out := make([]rune, 0, len(body)/2)
	for i := 0; i < len(body); i += 2 {
		n, err := strconv.ParseUint(strings.TrimSpace(body[i:i+2]), 16, 8)
		if err != nil {
			return "", fmt.Errorf("a %s value that is not valid hexadecimal", encodedPrefix)
		}
		out = append(out, rune(n))
	}
	return string(out), nil
}

// maskKey shows at most the last four characters of a secret.
func maskKey(k string) string {
	if len(k) < 12 {
		return "********"
	}
	return "…" + k[len(k)-4:]
}

// folderRole names the folder a SABnzbd directory setting maps to.
func folderRole(setting string) string {
	if setting == "download_dir" {
		return RoleIncomplete
	}
	return RoleComplete
}
