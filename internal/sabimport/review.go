package sabimport

// The review half of the preview (GONZBD-137): a per-item status (new, a
// duplicate of something here, or changes), the reason behind every setting
// that is not imported, and suggestions for mapping SABnzbd's folders onto
// the folders gonzbd runs with.

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/servers"
)

// Item statuses of servers, categories and keys.
const (
	ItemNew       = "new"       // nothing like it here
	ItemDuplicate = "duplicate" // the same server (host, port, user) is here, or earlier in the file
	ItemSame      = "same"      // exists here and nothing differs
	ItemChanges   = "changes"   // exists here and importing would change it
)

// Path suggestion roles.
const (
	RoleComplete   = "complete"
	RoleIncomplete = "incomplete"
	RoleWatch      = "watch"
	RoleCategory   = "category"
)

// UnsupportedGroup is a kind of SABnzbd setting that is not imported, with
// how many there are and why not.
type UnsupportedGroup struct {
	Label  string `json:"label"`
	Count  int    `json:"count,omitempty"`
	Reason string `json:"reason"`
}

// PathSuggestion proposes where a SABnzbd folder maps to in gonzbd.
type PathSuggestion struct {
	// From is the folder as SABnzbd had it.
	From string `json:"from"`
	// Role is what the folder is: complete, incomplete, watch or category.
	Role string `json:"role"`
	// Name is the category, for Role category.
	Name string `json:"name,omitempty"`
	// Suggested is the folder gonzbd runs with for that role, "" when there
	// is no obvious one.
	Suggested string `json:"suggested"`
	Reason    string `json:"reason"`
}

// PathMapping maps a SABnzbd folder prefix to a folder of this installation.
type PathMapping struct {
	From string `json:"from"`
	To   string `json:"to"`
}

var priorityName = map[int]string{-1: "Low", 0: "Normal", 1: "High", 2: "Force"}

var ppName = map[int]string{
	categories.PPNone: "Download only", categories.PPRepair: "Repair only",
	categories.PPUnpack: "Repair and extract", categories.PPUnpackDelete: "Repair, extract, delete",
}

func folderName(d string) string {
	if d == "" {
		return "the complete folder"
	}
	return d
}

// review fills the status fields, the unsupported groups and the path
// suggestions of the preview.
func (b *builder) review(parsed *Parsed) {
	b.statusOfServers()
	b.statusOfCategories()
	b.statusOfKeys()
	b.unsupportedGroups(parsed.Root)
	b.pathSuggestions(parsed.Root.Child("misc"))
}

func (b *builder) statusOfServers() {
	for i := range b.p.Servers {
		sp := &b.p.Servers[i]
		sp.Status, sp.Changes = ItemNew, []string{}
		if !sp.Duplicate {
			continue
		}
		sp.Status = ItemDuplicate
		e := existingServer(b.cur.Servers, dupKey(sp.Host, sp.Port, sp.Username))
		if e == nil {
			continue // a repeat inside the file
		}
		sp.ExistingName = e.Name
		sp.Changes = serverChanges(*sp, *e)
		if len(sp.Changes) > 0 {
			sp.Status = ItemChanges
		}
	}
}

func serverChanges(sp ServerPlan, e servers.Server) []string {
	out := []string{}
	diff := func(what string, a, b any) {
		if a != b {
			out = append(out, fmt.Sprintf("%s %v to %v", what, b, a))
		}
	}
	diff("name", sp.Name, e.Name)
	diff("TLS", sp.TLS, e.TLS)
	diff("connections", sp.MaxConns, e.MaxConns)
	diff("pipeline depth", sp.PipelineDepth, e.PipelineDepth)
	diff("role", sp.Role, e.Role)
	diff("enabled", sp.Enabled, e.Enabled)
	diff("retention days", sp.RetentionDays, e.RetentionDays)
	diff("required", sp.Required, e.Required)
	diff("optional", sp.Optional, e.Optional)
	return out
}

func (b *builder) statusOfCategories() {
	cur := map[string]categories.Category{}
	for _, c := range b.cur.Categories {
		cur[strings.ToLower(c.Name)] = c
	}
	for i := range b.p.Categories {
		cp := &b.p.Categories[i]
		cp.Status, cp.Changes = ItemNew, []string{}
		e, ok := cur[strings.ToLower(cp.Name)]
		if !ok {
			continue
		}
		cp.ExistingName = e.Name
		if cp.Dir != e.Dir {
			cp.Changes = append(cp.Changes, fmt.Sprintf("folder %s to %s", folderName(e.Dir), folderName(cp.Dir)))
		}
		if cp.Priority != e.Priority {
			cp.Changes = append(cp.Changes, fmt.Sprintf("priority %s to %s", priorityName[e.Priority], priorityName[cp.Priority]))
		}
		if cp.PostProcess != e.PostProcess {
			cp.Changes = append(cp.Changes, fmt.Sprintf("post-processing %s to %s", ppName[e.PostProcess], ppName[cp.PostProcess]))
		}
		if len(cp.Aliases) > 0 && !slices.Equal(cp.Aliases, e.Aliases) {
			cp.Changes = append(cp.Changes, "aliases "+strings.Join(cp.Aliases, ", "))
		}
		cp.Status = ItemSame
		if len(cp.Changes) > 0 {
			cp.Status = ItemChanges
		}
	}
}

func (b *builder) statusOfKeys() {
	for i := range b.p.APIKeys {
		kp := &b.p.APIKeys[i]
		switch {
		case !kp.Present:
			kp.Status = ItemNew
		case kp.Conflict:
			kp.Status = ItemChanges
		default:
			kp.Status = ItemSame
		}
	}
}

// unsupportedGroups sums the unsupported items into the groups the review
// shows, each with its reason, and adds what is never migrated by design.
func (b *builder) unsupportedGroups(root *Section) {
	var groups []UnsupportedGroup
	idx := map[string]int{}
	add := func(label string, n int, reason string) {
		if i, ok := idx[label]; ok {
			groups[i].Count += n
			return
		}
		idx[label] = len(groups)
		groups = append(groups, UnsupportedGroup{Label: label, Count: n, Reason: reason})
	}
	scripts := 0
	for _, it := range b.p.Items {
		if it.Status == StatusUnsupported && it.Area == AreaScript {
			scripts++
		}
	}
	if scripts > 0 {
		add("Post-processing scripts", scripts, "Never run; use 3rd-party integrations instead")
	}
	feedGaps := 0
	for _, it := range b.p.Items {
		if it.Status == StatusUnsupported && it.Area == AreaFeed {
			feedGaps++
		}
	}
	if feedGaps > 0 {
		add("RSS feed settings", feedGaps, "Filters and options with no counterpart; the Details list says why for each")
	}
	sorterGaps := 0
	for _, it := range b.p.Items {
		if it.Status == StatusUnsupported && it.Area == AreaSorter {
			sorterGaps++
		}
	}
	if sorterGaps > 0 {
		add("Sorting rules", sorterGaps, "Sorters with an absolute or %GI<property> format, or no format, are not imported; the Details list says why for each")
	}
	if s := root.Child("indexers"); s != nil && (len(s.Children) > 0 || len(s.Keys) > 0) {
		add("Indexers", max(len(s.Children), 1), "Out of scope: use an indexer manager")
	}
	for _, n := range []string{"apprise", "ncenter", "growl", "pushover", "pushbullet", "prowl", "ntfosh"} {
		if s := root.Child(n); s != nil && (len(s.Children) > 0 || len(s.Keys) > 0) {
			add("Notification services", 1, "Set up notifications and 3rd-party integrations in gonzbd instead")
		}
	}
	other := 0
	for _, it := range b.p.Items {
		if it.Status != StatusUnsupported || it.Area == AreaScript {
			continue
		}
		if it.Area == AreaSection && (it.Name == "rss" || it.Name == "sorters" || it.Name == "indexers") {
			continue
		}
		if it.Area == AreaSection && strings.Contains(it.Reason, "notification services") {
			continue
		}
		other++
	}
	if other > 0 {
		add("Other settings", other, "No gonzbd equivalent; the Details list says why for each")
	}
	if misc := root.Child("misc"); misc != nil {
		for _, k := range []string{"language", "web_dir", "web_color", "skin"} {
			if _, ok := misc.Get(k); ok {
				add("Skin and language", 0, "Not applicable")
				break
			}
		}
	}
	add("Queue and history", 0, "Never migrated, by design")
	b.p.UnsupportedGroups = groups
}

// pathSuggestions lists the SABnzbd folders that have no counterpart yet and
// proposes the folder gonzbd runs with where there is an obvious one.
func (b *builder) pathSuggestions(misc *Section) {
	out := []PathSuggestion{}
	seen := map[string]bool{}
	add := func(s PathSuggestion) {
		k := s.Role + "|" + s.Name + "|" + s.From
		if s.From == "" || seen[k] {
			return
		}
		seen[k] = true
		out = append(out, s)
	}
	if misc != nil {
		get := func(k string) string { v, _ := misc.Get(k); return strings.TrimSpace(v) }
		if v := get("download_dir"); v != "" && v != "," {
			add(PathSuggestion{From: v, Role: RoleIncomplete, Suggested: b.cur.IncompleteDir, Reason: "gonzbd keeps partial downloads here"})
		}
		if v := get("complete_dir"); v != "" && v != "," {
			add(PathSuggestion{From: v, Role: RoleComplete, Suggested: b.cur.CompleteDir, Reason: "gonzbd publishes finished jobs here"})
		}
		if v := get("dirscan_dir"); v != "" && v != "," {
			add(PathSuggestion{From: v, Role: RoleWatch, Reason: "Choose the watched folder in Settings, or leave it unmapped"})
		}
	}
	for _, c := range b.p.Categories {
		if isAbs(c.Dir) {
			add(PathSuggestion{From: c.Dir, Role: RoleCategory, Name: c.Name, Reason: "an absolute category folder from the old installation"})
		}
	}
	b.p.PathSuggestions = out
}

// mapDir applies the longest matching mapping to dir; ok is false when none
// matches. Prefixes match whole path segments.
func mapDir(dir string, m []PathMapping) (string, bool) {
	best, bestLen := "", -1
	norm := func(p string) string { return strings.TrimRight(strings.ReplaceAll(p, "\\", "/"), "/") }
	d := norm(dir)
	for _, pm := range m {
		from := norm(pm.From)
		if from == "" || pm.To == "" {
			continue
		}
		if d == from || strings.HasPrefix(d, from+"/") {
			if len(from) > bestLen {
				best, bestLen = norm(pm.To)+strings.TrimPrefix(d, from), len(from)
			}
		}
	}
	if bestLen < 0 {
		return dir, false
	}
	return path.Clean(best), true
}
