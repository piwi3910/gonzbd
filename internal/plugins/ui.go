package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/lazyre"
)

// Plugin interface extensions (GONZBD-198, GONZBD-ADR-16).
//
// A plugin that declares the "ui" capability may add menu entries, pages and
// panels to the interface. A page or panel is an HTML file of the plugin that
// gonzbd serves under /plugin-ui/<id>/ and the interface shows in an iframe with
// sandbox="allow-scripts" and nothing else, so the page has no origin: it cannot
// read the session cookie, reach the API or touch the page around it. It talks to
// gonzbd through a postMessage bridge, and every call of the bridge ends in
// Manager.UICall, which checks the plugin's capabilities again on the server.

// Slots a panel can take.
const (
	SlotJobDetail     = "job-detail"
	SlotHistoryDetail = "history-detail"
	SlotDashboard     = "dashboard"
)

// Slots lists the places a panel can go.
var Slots = []string{SlotJobDetail, SlotHistoryDetail, SlotDashboard}

// MenuIcons is the fixed set of icons a menu entry may use.
var MenuIcons = []string{
	"puzzle", "plug", "star", "bell", "chart-column", "list", "folder", "tag", "wrench", "globe",
	"rss", "search", "calendar-clock", "activity", "zap", "shield", "link", "flag", "bookmark", "layers",
}

// Limits of the ui section.
const (
	maxMenu   = 8
	maxPages  = 16
	maxPanels = 8
	// DefaultPanelHeight and the bounds of a panel's height, in pixels.
	DefaultPanelHeight = 200
	minPanelHeight     = 80
	maxPanelHeight     = 800
	// MaxUIFileBytes bounds one file the interface serves for a plugin.
	MaxUIFileBytes = 8 << 20
)

var (
	uiIDPattern  = lazyre.New(`^[a-z0-9][a-z0-9-]{0,31}$`)
	uiDirPattern = lazyre.New(`^[A-Za-z0-9_-][A-Za-z0-9._-]*(/[A-Za-z0-9_-][A-Za-z0-9._-]*)*$`)
	uiFilePatern = lazyre.New(`^[A-Za-z0-9_-][A-Za-z0-9._-]*(/[A-Za-z0-9_-][A-Za-z0-9._-]*)*\.html$`)
)

// UIMenu is an entry of the main navigation. It opens one of the plugin's pages.
type UIMenu struct {
	ID    string `json:"id"`
	Icon  string `json:"icon"`
	Label Labels `json:"label"`
	// Page is the id of the page it opens.
	Page string `json:"page"`
}

// UIPage is a page of the plugin, at /plugins/<id>/<page> in the interface.
type UIPage struct {
	ID    string `json:"id"`
	Title Labels `json:"title"`
	// Entry is the HTML file, relative to the ui directory.
	Entry string `json:"entry"`
}

// UIPanel is a panel in a fixed slot of the interface.
type UIPanel struct {
	ID    string `json:"id"`
	Slot  string `json:"slot"`
	Title Labels `json:"title"`
	Entry string `json:"entry"`
	// Height is the panel's starting height in pixels; the panel may ask for another.
	Height int `json:"height,omitempty"`
}

// UI is the "ui" section of the manifest.
type UI struct {
	// Dir is the folder of the plugin that is served (default "ui"). It must be a
	// folder below the plugin's own: the manifest and the entry stay out of reach.
	Dir    string    `json:"dir,omitempty"`
	Menu   []UIMenu  `json:"menu,omitempty"`
	Pages  []UIPage  `json:"pages,omitempty"`
	Panels []UIPanel `json:"panels,omitempty"`
}

// Directory returns the folder that is served.
func (u *UI) Directory() string {
	if u == nil || u.Dir == "" {
		return "ui"
	}
	return u.Dir
}

func (u *UI) validate() error {
	if u.Dir != "" && (!uiDirPattern.MatchString(u.Dir) || len(u.Dir) > 100 || slices.Contains(strings.Split(u.Dir, "/"), "..")) {
		return errors.New("ui: dir must be a folder inside the plugin's folder")
	}
	if len(u.Menu) > maxMenu || len(u.Pages) > maxPages || len(u.Panels) > maxPanels {
		return fmt.Errorf("ui: at most %d menu entries, %d pages and %d panels", maxMenu, maxPages, maxPanels)
	}
	pages := map[string]bool{}
	for _, p := range u.Pages {
		if !uiIDPattern.MatchString(p.ID) || pages[p.ID] {
			return fmt.Errorf("ui: page id %q must be unique, lower-case letters, digits and hyphens", p.ID)
		}
		pages[p.ID] = true
		if err := p.Title.check("page "+p.ID+" title", 80, true); err != nil {
			return fmt.Errorf("ui: %w", err)
		}
		if err := checkUIEntry("page "+p.ID, p.Entry); err != nil {
			return err
		}
	}
	menus := map[string]bool{}
	for _, m := range u.Menu {
		if !uiIDPattern.MatchString(m.ID) || menus[m.ID] {
			return fmt.Errorf("ui: menu id %q must be unique, lower-case letters, digits and hyphens", m.ID)
		}
		menus[m.ID] = true
		if !slices.Contains(MenuIcons, m.Icon) {
			return fmt.Errorf("ui: menu %s: icon %q is not one of %s", m.ID, m.Icon, strings.Join(MenuIcons, ", "))
		}
		if err := m.Label.check("menu "+m.ID+" label", 40, true); err != nil {
			return fmt.Errorf("ui: %w", err)
		}
		if !pages[m.Page] {
			return fmt.Errorf("ui: menu %s opens page %q, which is not declared", m.ID, m.Page)
		}
	}
	panels := map[string]bool{}
	for _, p := range u.Panels {
		if !uiIDPattern.MatchString(p.ID) || panels[p.ID] {
			return fmt.Errorf("ui: panel id %q must be unique, lower-case letters, digits and hyphens", p.ID)
		}
		panels[p.ID] = true
		if !slices.Contains(Slots, p.Slot) {
			return fmt.Errorf("ui: panel %s: slot must be %s", p.ID, strings.Join(Slots, ", "))
		}
		if err := p.Title.check("panel "+p.ID+" title", 80, true); err != nil {
			return fmt.Errorf("ui: %w", err)
		}
		if err := checkUIEntry("panel "+p.ID, p.Entry); err != nil {
			return err
		}
		if p.Height != 0 && (p.Height < minPanelHeight || p.Height > maxPanelHeight) {
			return fmt.Errorf("ui: panel %s: height must be %d to %d", p.ID, minPanelHeight, maxPanelHeight)
		}
	}
	return nil
}

func checkUIEntry(what, entry string) error {
	if len(entry) > 100 || !uiFilePatern.MatchString(entry) || slices.Contains(strings.Split(entry, "/"), "..") {
		return fmt.Errorf("ui: %s: entry must be an .html file inside the ui folder", what)
	}
	return nil
}

// Page returns the page with the id.
func (u *UI) Page(id string) (UIPage, bool) {
	if u == nil {
		return UIPage{}, false
	}
	for _, p := range u.Pages {
		if p.ID == id {
			return p, true
		}
	}
	return UIPage{}, false
}

// ---- serving ----

// UIPath is where the interface serves a plugin's files from.
const UIPath = "/plugin-ui/"

// UICSP is the Content-Security-Policy of everything under UIPath. Scripts and styles come from
// the plugin's own files, nothing is fetched from a page, and only gonzbd's own page frames it.
// The trailing sandbox directive makes a page that is opened on its own (not in the
// interface's iframe) as unprivileged as one that is.
const UICSP = "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'none'; frame-ancestors 'self'; sandbox allow-scripts"

var uiTypes = map[string]string{
	".html": "text/html; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".mjs": "text/javascript; charset=utf-8",
	".css": "text/css; charset=utf-8", ".json": "application/json", ".txt": "text/plain; charset=utf-8",
	".svg": "image/svg+xml", ".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".gif": "image/gif",
	".webp": "image/webp", ".ico": "image/x-icon", ".woff2": "font/woff2", ".map": "application/json",
}

func uiHeaders(h http.Header) {
	h.Set("Content-Security-Policy", UICSP)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=(), clipboard-read=(), clipboard-write=()")
	h.Set("Cache-Control", "no-cache")
	h.Set("X-Frame-Options", "SAMEORIGIN")
}

// UIHandler serves the files of the plugins that are switched on and declare the "ui"
// capability, from the folder their manifest names. base is the URL prefix gonzbd is
// served under ("" for none).
//
// The path is the only input: the session cookie is not read (the Cookie header is
// removed before anything looks at the request) and none is set, so what a plugin's page
// gets does not depend on who asks. A path is cleaned, a ".." segment, a backslash or a
// hidden file is refused, a symbolic link must stay inside the folder, and only regular
// files of a known type are served.
func (m *Manager) UIHandler(base string) http.Handler {
	prefix := strings.TrimSuffix(base, "/") + UIPath
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Del("Cookie")
		uiHeaders(w.Header())
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		rest, ok := strings.CutPrefix(r.URL.Path, prefix)
		if !ok {
			http.NotFound(w, r)
			return
		}
		id, file, _ := strings.Cut(rest, "/")
		p := m.uiPlugin(id)
		if p == nil {
			http.NotFound(w, r)
			return
		}
		full, err := uiFile(p, file)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		f, err := os.Open(full) //nolint:gosec // resolved and confined by uiFile
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer func() { _ = f.Close() }()
		st, err := f.Stat()
		if err != nil || !st.Mode().IsRegular() || st.Size() > MaxUIFileBytes {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", uiTypes[strings.ToLower(filepath.Ext(full))])
		http.ServeContent(w, r, "", st.ModTime(), f)
	})
}

// uiPlugin returns the plugin of id when its files may be served: it is switched on and
// declares the ui capability and a ui section.
func (m *Manager) uiPlugin(id string) *plugin {
	if !idPattern.MatchString(id) {
		return nil
	}
	p := m.get(id)
	if p == nil || p.loadErr != "" || p.manifest.UI == nil || !p.manifest.Has(CapUI) {
		return nil
	}
	p.mu.Lock()
	running := p.inst != nil
	p.mu.Unlock()
	if !running {
		return nil
	}
	return p
}

// errUIPath is why a path is not served; the caller answers 404 for every reason, so the
// response does not tell a probe which files exist.
var errUIPath = errors.New("not a file of the plugin's ui folder")

// uiFile resolves the request path file to a file inside the plugin's ui folder.
func uiFile(p *plugin, file string) (string, error) {
	if strings.ContainsAny(file, "\\\x00") {
		return "", errUIPath
	}
	if file == "" || strings.HasSuffix(file, "/") {
		file += "index.html"
	}
	for _, seg := range strings.Split(file, "/") {
		if seg == "" || seg == "." || seg == ".." || strings.HasPrefix(seg, ".") {
			return "", errUIPath
		}
	}
	if path.Clean(file) != file {
		return "", errUIPath
	}
	if _, known := uiTypes[strings.ToLower(filepath.Ext(file))]; !known {
		return "", errUIPath
	}
	root, err := filepath.EvalSymlinks(filepath.Join(p.dir, filepath.FromSlash(p.manifest.UI.Directory())))
	if err != nil {
		return "", errUIPath
	}
	plugRoot, err := filepath.EvalSymlinks(p.dir)
	if err != nil || !within(plugRoot, root) || root == plugRoot {
		return "", errUIPath
	}
	real, err := filepath.EvalSymlinks(filepath.Join(root, filepath.FromSlash(file)))
	if err != nil || !within(root, real) {
		return "", errUIPath
	}
	return real, nil
}

// within reports whether p is root or below it.
func within(root, p string) bool {
	rel, err := filepath.Rel(root, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// ---- the bridge ----

// uiOps are the host operations a page or panel may reach through the bridge. Each is
// guarded by the capability in ops, as for any plugin. The settings (which can hold
// secrets) and the plugin's own logging of refusals are not among them.
var uiOps = map[string]bool{
	"log": true, "job.get": true, "job.change": true, "http.fetch": true,
	"kv.get": true, "kv.set": true, "kv.delete": true, "kv.list": true, "plugin.info": true,
}

// uiWriteOps are the operations of the bridge that change something: a job, the plugin's
// storage, or a request to a host. The others only read (or log). The API lets a caller whose
// role only reads run the second kind and refuses it the first.
var uiWriteOps = map[string]bool{"job.change": true, "kv.set": true, "kv.delete": true, "http.fetch": true}

// UIOpWrites reports whether an operation of the bridge changes something. An operation that is
// none of the bridge's counts as a write, so a name added later is guarded until it is classified.
func UIOpWrites(op string) bool { return uiWriteOps[op] || !uiOps[op] }

// Errors of UICall besides *HostError.
var (
	// ErrNoUI means the plugin is not switched on or has no ui capability.
	ErrNoUI = errors.New("plugins: the plugin has no interface")
)

// UICall runs a host operation for a page or panel of the plugin. The interface has already
// checked the signed-in user; this checks the plugin: it must be switched on, declare "ui", and
// hold the capability that guards the operation.
func (m *Manager) UICall(ctx context.Context, id, op string, args json.RawMessage) (json.RawMessage, error) {
	p := m.uiPlugin(id)
	if p == nil {
		return nil, ErrNoUI
	}
	if !uiOps[op] {
		return nil, herr(CodeBadRequest, "%q is not an operation of the bridge", op)
	}
	h := &Host{m: m, p: p, hook: "ui"}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(p.manifest.Timeout())*time.Millisecond+MaxFetchTimeout)
	defer cancel()
	out, err := h.Call(ctx, op, args)
	if err != nil {
		return nil, err
	}
	return out, nil
}
