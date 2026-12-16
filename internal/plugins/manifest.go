// Package plugins runs plugins (GONZBD-197, GONZBD-ADR-16): JavaScript in the
// main process through a pure-Go engine, WebAssembly through a pure-Go
// runtime, and remote HTTP services in any language. All three kinds share one
// manifest, one capability model and one host API.
//
// A plugin never runs until an admin enables it. It reaches gonzbd only through
// the host API, and every call of the host API sits behind a capability the
// manifest declares: a call without it is refused. A plugin that crashes,
// errors, panics or exceeds its limits is skipped and logged, the job goes on,
// and a plugin that keeps failing is switched off with a reason.
package plugins

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/piwi3910/gonzbd/internal/lazyre"
)

// ManifestFile is the name of the manifest in a plugin's directory.
const ManifestFile = "gonzbd-plugin.json"

// Kind says how a plugin runs.
type Kind string

// Plugin kinds.
const (
	KindJS     Kind = "js"
	KindWasm   Kind = "wasm"
	KindRemote Kind = "remote"
)

// Capability is a permission a plugin asks for in its manifest.
type Capability string

// Capabilities. A host call needs the capability that guards it.
const (
	// CapEvents lets the plugin subscribe to hooks and receive events.
	CapEvents Capability = "events"
	// CapJobRead lets it read jobs (host.job.get; for a remote plugin, GET calls of
	// the native API with its key).
	CapJobRead Capability = "job.read"
	// CapJobWrite lets it change jobs: in the reply of a hook, with
	// host.job.change, and with its key on the native API.
	CapJobWrite Capability = "job.write"
	// CapHTTP lets it call the hosts of its allow-list.
	CapHTTP Capability = "http"
	// CapKV gives it a small key-value store of its own.
	CapKV Capability = "kv"
	// CapLog lets it write to its log.
	CapLog Capability = "log"
	// CapUI lets it add menu entries, pages and panels to the interface (the "ui"
	// section of the manifest), shown in a sandboxed frame.
	CapUI Capability = "ui"
	// CapFiles lets a js or wasm plugin list and remove files in the job's own
	// staging folder at postprocess.before_publish, and nowhere else.
	CapFiles Capability = "files"
)

// Capabilities lists every capability.
var Capabilities = []Capability{CapEvents, CapJobRead, CapJobWrite, CapHTTP, CapKV, CapLog, CapUI, CapFiles}

// Hook names. The first two run in the job's own path and may change the job;
// the others are told after the fact and their reply is ignored.
const (
	// HookJobAdded runs when a job is about to start downloading, before
	// the first article is fetched.
	HookJobAdded = "job.added"
	// HookBeforePublish runs in post-processing after the stages, before the
	// output is published.
	HookBeforePublish = "postprocess.before_publish"
	// HookJobCompleted and HookJobFailed run after the job ended.
	HookJobCompleted = "job.completed"
	HookJobFailed    = "job.failed"
)

// Hooks lists every hook a plugin can subscribe to, in the order the
// documentation lists them.
var Hooks = []string{
	HookJobAdded, HookBeforePublish, HookJobCompleted, HookJobFailed,
	"queue.finished", "queue.paused", "queue.resumed", "disk.low", "server.down",
	"quota.low", "update.available", "backup.upload_failed",
}

// Synchronous reports whether the hook runs in the job's own path, where the
// plugin may change the job and the call has a time limit after which the job
// goes on unchanged.
func Synchronous(hook string) bool { return hook == HookJobAdded || hook == HookBeforePublish }

// Limits of a plugin. The manifest may lower the defaults; it may not go past
// the maximum.
type Limits struct {
	// TimeoutMS is how long one call may run.
	TimeoutMS int `json:"timeout_ms,omitempty"`
	// MemoryMB bounds the memory of one call of a JavaScript or WebAssembly plugin.
	MemoryMB int `json:"memory_mb,omitempty"`
}

// Limit defaults and maxima.
const (
	DefaultTimeoutMS = 2000
	MaxTimeoutMS     = 10000
	DefaultMemoryMB  = 32
	MaxMemoryMB      = 256
	// MinMemoryMB is what a plugin may ask for at least: a Go program built for
	// WebAssembly needs a few megabytes to start.
	MinMemoryMB = 4
)

// Manifest is gonzbd-plugin.json.
type Manifest struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description,omitempty"`
	Kind        Kind   `json:"kind"`
	// Entry is the file in the plugin's directory that runs (js, wasm) or the
	// URL events are posted to (remote).
	Entry string `json:"entry"`
	// Capabilities are what the plugin may do, see Capability.
	Capabilities []Capability `json:"capabilities"`
	// Hooks are the events the plugin subscribes to; they need CapEvents.
	Hooks []string `json:"hooks"`
	// Hosts is the allow-list of the plugin's HTTP calls: host names, "*.example.com"
	// for every sub-domain, optionally with ":port". Everything else is denied. A
	// private, loopback or link-local address is reachable only when a host or
	// address of that kind is listed by name (a wildcard never reaches one). A
	// remote plugin's entry host must be listed too.
	Hosts []string `json:"hosts,omitempty"`
	// MinGonzbd is the oldest gonzbd version the plugin works with.
	MinGonzbd string `json:"min_gonzbd,omitempty"`
	Limits    Limits `json:"limits,omitempty"`
	// Settings is the plugin's settings form, see SettingsSchema. gonzbd renders it
	// inside Settings and stores the values (GONZBD-198).
	Settings json.RawMessage `json:"settings,omitempty"`
	// UI adds menu entries, pages and panels to the interface; it needs CapUI.
	UI *UI `json:"ui,omitempty"`
}

var (
	idPattern      = lazyre.New(`^[a-z0-9][a-z0-9-]{1,39}$`)
	hostPattern    = lazyre.New(`^(\*\.)?[A-Za-z0-9]([A-Za-z0-9.-]*[A-Za-z0-9])?(:[0-9]{1,5})?$`)
	ipv6HostRegexp = lazyre.New(`^\[[0-9A-Fa-f:.]+\](:[0-9]{1,5})?$`)
)

// Has reports whether the plugin declared c.
func (m *Manifest) Has(c Capability) bool { return slices.Contains(m.Capabilities, c) }

// Subscribed reports whether the plugin listens to hook.
func (m *Manifest) Subscribed(hook string) bool { return slices.Contains(m.Hooks, hook) }

// Timeout returns how long one call may run.
func (m *Manifest) Timeout() int {
	if m.Limits.TimeoutMS > 0 {
		return m.Limits.TimeoutMS
	}
	return DefaultTimeoutMS
}

// MemoryMB returns the memory bound of one call.
func (m *Manifest) MemoryMB() int {
	if m.Limits.MemoryMB > 0 {
		return m.Limits.MemoryMB
	}
	return DefaultMemoryMB
}

// ParseManifest reads and checks a manifest. A manifest with an unknown field
// is refused: a typo in a capability name must not silently drop a permission.
func ParseManifest(data []byte) (Manifest, error) {
	var m Manifest
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return Manifest{}, fmt.Errorf("manifest: %w", err)
	}
	if dec.More() {
		return Manifest{}, errors.New("manifest: data after the JSON object")
	}
	return m, m.Validate()
}

// Validate checks the manifest and normalises it.
func (m *Manifest) Validate() error {
	if !idPattern.MatchString(m.ID) {
		return errors.New("manifest: id must be 2 to 40 characters: lower-case letters, digits and hyphens, starting with a letter or digit")
	}
	m.Name = strings.TrimSpace(m.Name)
	if m.Name == "" || utf8.RuneCountInString(m.Name) > 80 {
		return errors.New("manifest: name must be 1 to 80 characters")
	}
	if m.Version == "" || len(m.Version) > 40 || parseVersion(m.Version) == nil {
		return errors.New("manifest: version must look like 1.2.3")
	}
	if utf8.RuneCountInString(m.Description) > 500 {
		return errors.New("manifest: description must be at most 500 characters")
	}
	switch m.Kind {
	case KindJS, KindWasm, KindRemote:
	default:
		return errors.New(`manifest: kind must be "js", "wasm" or "remote"`)
	}
	if err := m.validateEntry(); err != nil {
		return err
	}
	seen := map[Capability]bool{}
	for _, c := range m.Capabilities {
		if !slices.Contains(Capabilities, c) {
			return fmt.Errorf("manifest: unknown capability %q (known: %s)", c, capabilityList())
		}
		if seen[c] {
			return fmt.Errorf("manifest: capability %q is listed twice", c)
		}
		seen[c] = true
	}
	if len(m.Hooks) > len(Hooks) {
		return errors.New("manifest: too many hooks")
	}
	for i, h := range m.Hooks {
		if !slices.Contains(Hooks, h) {
			return fmt.Errorf("manifest: unknown hook %q (known: %s)", h, strings.Join(Hooks, ", "))
		}
		if slices.Contains(m.Hooks[:i], h) {
			return fmt.Errorf("manifest: hook %q is listed twice", h)
		}
	}
	if m.Has(CapFiles) {
		if m.Kind == KindRemote {
			return errors.New(`manifest: the "files" capability is for js and wasm plugins: a remote plugin runs elsewhere and cannot reach the job's files`)
		}
		if !m.Subscribed(HookBeforePublish) {
			return fmt.Errorf(`manifest: the "files" capability works at %s only: subscribe to that hook`, HookBeforePublish)
		}
	}
	if len(m.Hooks) > 0 && !m.Has(CapEvents) {
		return errors.New(`manifest: hooks need the "events" capability`)
	}
	if len(m.Hosts) > 32 {
		return errors.New("manifest: at most 32 hosts")
	}
	for _, h := range m.Hosts {
		if len(h) > 253 || (!hostPattern.MatchString(h) && !ipv6HostRegexp.MatchString(h)) {
			return fmt.Errorf("manifest: %q is not a host name, address or *.domain pattern, optionally with :port", h)
		}
	}
	if m.Has(CapHTTP) && len(m.Hosts) == 0 {
		return errors.New(`manifest: the "http" capability needs at least one host in "hosts"`)
	}
	if len(m.Hosts) > 0 && !m.Has(CapHTTP) && m.Kind != KindRemote {
		return errors.New(`manifest: "hosts" without the "http" capability does nothing`)
	}
	if m.MinGonzbd != "" && parseVersion(m.MinGonzbd) == nil {
		return errors.New("manifest: min_gonzbd must look like 0.3.0")
	}
	if l := m.Limits; l.TimeoutMS < 0 || l.TimeoutMS > MaxTimeoutMS || l.MemoryMB < 0 || l.MemoryMB > MaxMemoryMB ||
		(l.MemoryMB > 0 && l.MemoryMB < MinMemoryMB) {
		return fmt.Errorf("manifest: limits must be timeout_ms 1..%d and memory_mb %d..%d", MaxTimeoutMS, MinMemoryMB, MaxMemoryMB)
	}
	if len(m.Settings) > 0 {
		var obj map[string]json.RawMessage
		if len(m.Settings) > 64<<10 || json.Unmarshal(m.Settings, &obj) != nil || obj == nil {
			return errors.New("manifest: settings must be a JSON object of at most 64 KiB")
		}
		schema, err := ParseSettings(m.Settings)
		if err != nil {
			return fmt.Errorf("manifest: %w", err)
		}
		if len(schema.Fields) > 0 && !m.Has(CapKV) {
			return errors.New(`manifest: a settings form stores its values in the plugin's storage and needs the "kv" capability`)
		}
	}
	if m.UI != nil {
		if !m.Has(CapUI) {
			return errors.New(`manifest: "ui" needs the "ui" capability`)
		}
		if err := m.UI.validate(); err != nil {
			return fmt.Errorf("manifest: %w", err)
		}
	}
	if m.Has(CapUI) && m.UI == nil {
		return errors.New(`manifest: the "ui" capability needs a "ui" section`)
	}
	return nil
}

func capabilityList() string {
	s := make([]string, len(Capabilities))
	for i, c := range Capabilities {
		s[i] = string(c)
	}
	return strings.Join(s, ", ")
}

func (m *Manifest) validateEntry() error {
	if m.Kind == KindRemote {
		u, err := url.Parse(m.Entry)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
			return errors.New("manifest: a remote plugin's entry must be an http:// or https:// URL without credentials")
		}
		if len(m.Entry) > 2048 {
			return errors.New("manifest: entry is too long")
		}
		if !m.hostListed(u.Host) {
			return fmt.Errorf("manifest: the entry host %s must be listed in hosts", u.Host)
		}
		return nil
	}
	if m.Entry == "" || len(m.Entry) > 200 || filepath.IsAbs(m.Entry) || strings.ContainsAny(m.Entry, "\\\x00") ||
		slices.Contains(strings.Split(m.Entry, "/"), "..") {
		return errors.New("manifest: entry must be a file inside the plugin's directory")
	}
	ext := filepath.Ext(m.Entry)
	if (m.Kind == KindJS && ext != ".js") || (m.Kind == KindWasm && ext != ".wasm") {
		return fmt.Errorf("manifest: a %s plugin's entry must end in %s", m.Kind, map[Kind]string{KindJS: ".js", KindWasm: ".wasm"}[m.Kind])
	}
	return nil
}

// hostListed reports whether host (with or without port) matches an entry of
// the allow-list.
func (m *Manifest) hostListed(host string) bool { return matchHost(m.Hosts, host) != "" }

// matchHost returns the allow-list entry that host (name or address, with an
// optional port) matches, or "".
func matchHost(list []string, hostport string) string {
	host, port := splitHostPort(hostport)
	host = strings.ToLower(host)
	for _, e := range list {
		eh, ep := splitHostPort(e)
		eh = strings.ToLower(eh)
		if ep != "" && ep != port {
			continue
		}
		if eh == host || (strings.HasPrefix(eh, "*.") && strings.HasSuffix(host, eh[1:]) && len(host) > len(eh)-1) {
			return e
		}
	}
	return ""
}

func splitHostPort(s string) (host, port string) {
	if strings.HasPrefix(s, "[") {
		if i := strings.LastIndex(s, "]"); i > 0 {
			host = s[1:i]
			if rest := s[i+1:]; strings.HasPrefix(rest, ":") {
				port = rest[1:]
			}
			return host, port
		}
	}
	if i := strings.LastIndex(s, ":"); i >= 0 && !strings.Contains(s[:i], ":") {
		return s[:i], s[i+1:]
	}
	return s, ""
}

// parseVersion returns the numeric parts of a version such as "1.2.3" or
// "v1.2.3-rc1"; nil when it has none.
func parseVersion(v string) []int {
	v = strings.TrimPrefix(v, "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	if len(parts) == 0 || len(parts) > 4 {
		return nil
	}
	out := make([]int, len(parts))
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return nil
		}
		out[i] = n
	}
	return out
}

// VersionAtLeast reports whether have is at least want. A have that is not a
// release number ("dev") satisfies any want.
func VersionAtLeast(have, want string) bool {
	h, w := parseVersion(have), parseVersion(want)
	if h == nil || w == nil {
		return true
	}
	for i := range max(len(h), len(w)) {
		var a, b int
		if i < len(h) {
			a = h[i]
		}
		if i < len(w) {
			b = w[i]
		}
		if a != b {
			return a > b
		}
	}
	return true
}

// LoadManifest reads the manifest of the plugin in dir; the directory's name
// must be the plugin's id.
func LoadManifest(dir string) (Manifest, error) {
	data, err := readLimited(filepath.Join(dir, ManifestFile), 128<<10)
	if err != nil {
		return Manifest{}, fmt.Errorf("manifest: %w", err)
	}
	m, err := ParseManifest(data)
	if err != nil {
		return Manifest{}, err
	}
	if filepath.Base(dir) != m.ID {
		return Manifest{}, fmt.Errorf("manifest: the directory is named %q but the id is %q", filepath.Base(dir), m.ID)
	}
	return m, nil
}

func readLimited(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path) //nolint:gosec // a file in a plugin directory the admin put there
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	if st.Size() > limit {
		return nil, fmt.Errorf("larger than %d bytes", limit)
	}
	buf := make([]byte, st.Size())
	n, err := f.ReadAt(buf, 0)
	if err != nil && n != len(buf) {
		return nil, err
	}
	return buf[:n], nil
}

// entryPath returns the absolute path of a js or wasm entry, refusing a
// symbolic link that leaves the plugin's directory.
func entryPath(dir string, m Manifest) (string, error) {
	p := filepath.Join(dir, filepath.FromSlash(m.Entry))
	real, err := filepath.EvalSymlinks(p)
	if err != nil {
		return "", err
	}
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	if rel, err := filepath.Rel(root, real); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", errors.New("the entry file is outside the plugin's directory")
	}
	return real, nil
}
