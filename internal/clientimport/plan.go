package clientimport

import (
	"errors"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzo/internal/servers"
	"github.com/piwi3910/gonzo/internal/storage"
)

// Roles of a folder item.
const (
	RoleIncomplete = "incomplete"
	RoleComplete   = "complete"
)

// plan turns a parser's mapping into the held preview: every item validated,
// marked supported, unsupported or changed, with its conflict and the
// default selection. It writes nothing. An item of a kind the engine does not
// apply is made unsupported here, whatever the parser said.
func plan(m Mapping, cur state, foldersOK bool) *held {
	h := &held{same: map[string]bool{}}
	seen := map[string]bool{}
	for i, it := range m.Items {
		it.Messages = append([]Message(nil), it.Messages...)
		if it.Key == "" {
			it.Key = it.Kind + ":" + it.Name
		}
		for seen[it.Key] {
			it.Key += "#" + strconv.Itoa(i)
		}
		seen[it.Key] = true
		pi := PreviewItem{Key: it.Key, Kind: it.Kind, Name: it.Name, Status: it.Status, Details: map[string]any{}}
		if pi.Status == "" {
			pi.Status = StatusSupported
		}
		if pi.Status != StatusSupported && pi.Status != StatusUnsupported {
			pi.Status = StatusUnsupported
		}
		switch {
		case !allowedKind(it.Kind):
			// Queue, history, partial downloads, torrents, scripts: not
			// settings, never applied.
			pi.Status = StatusUnsupported
			it.Messages = append(it.Messages, Msg("import.not_settings", "kind", it.Kind))
		case pi.Status == StatusUnsupported:
		default:
			switch it.Kind {
			case KindServer:
				planServer(&it, &pi, h, cur)
			case KindCategory:
				planCategory(&it, &pi, h, cur)
			case KindAPIKey:
				planKey(&it, &pi, h, cur)
			case KindFolder:
				planFolder(&it, &pi, h, cur, foldersOK)
			case KindSetting:
				planSetting(&it, &pi, h, cur)
			case KindSchedule:
				planSchedule(&it, &pi, h, cur)
			}
		}
		if pi.Status == StatusUnsupported {
			// Whatever it carried is not kept.
			it.Server, it.Category, it.APIKey, it.Folder, it.Setting, it.Schedule = nil, nil, nil, nil, nil, nil
			pi.Details = nil
		}
		pi.Selected = pi.Status == StatusSupported && !h.same[it.Key]
		pi.Messages = it.Messages
		if pi.Messages == nil {
			pi.Messages = []Message{}
		}
		h.items = append(h.items, it)
		h.view = append(h.view, pi)
	}
	return h
}

func invalid(it *Item, pi *PreviewItem, kind, field string) {
	pi.Status = StatusUnsupported
	it.Messages = append(it.Messages, Msg("import.item_invalid", "kind", kind, "field", field))
}

func planServer(it *Item, pi *PreviewItem, h *held, cur state) {
	if it.Server == nil {
		invalid(it, pi, it.Kind, "server")
		return
	}
	s, err := it.Server.Normalized()
	if err != nil {
		var ve *servers.ValidationError
		field := "server"
		if errors.As(err, &ve) {
			field = ve.Field
		}
		invalid(it, pi, it.Kind, field)
		return
	}
	s.ID = ""
	it.Server = &s
	if it.Name == "" {
		it.Name, pi.Name = s.Name, s.Name
	}
	pi.Details["host"], pi.Details["port"], pi.Details["tls"] = s.Host, s.Port, s.TLS
	pi.Details["username"], pi.Details["has_password"] = s.Username, s.Password != ""
	pi.Details["max_conns"], pi.Details["priority"], pi.Details["role"] = s.MaxConns, s.Priority, s.Role
	pi.Details["enabled"] = s.Enabled
	pi.Details["has_proxy"] = s.Proxy != ""
	key := dupKey(s.Host, s.Port, s.Username)
	for _, ex := range cur.servers {
		if dupKey(ex.Host, ex.Port, ex.Username) != key {
			continue
		}
		diff := serverDiff(ex, s)
		if len(diff) == 0 {
			h.same[it.Key] = true
			it.Messages = append(it.Messages, Msg("import.same_as_existing", "kind", KindServer, "existing", ex.Name))
			return
		}
		pi.Status = StatusChanged
		pi.Conflict = &Message{Code: "import.server_differs", Params: map[string]any{"existing": ex.Name, "fields": diff}}
		return
	}
}

// serverDiff names the settings an import would change on ex; never values.
func serverDiff(ex, s servers.Server) []string {
	var d []string
	add := func(diff bool, name string) {
		if diff {
			d = append(d, name)
		}
	}
	add(ex.TLS != s.TLS, "tls")
	add(s.Password != "" && ex.Password != s.Password, "password")
	add(ex.MaxConns != s.MaxConns, "max_conns")
	add(ex.Priority != s.Priority, "priority")
	add(ex.Role != s.Role, "role")
	add(ex.Enabled != s.Enabled, "enabled")
	add(ex.RetentionDays != s.RetentionDays, "retention_days")
	return d
}

// cleanCategoryDir reports a category folder a client defined as one inside
// the complete folder: relative, with no climbing out.
func cleanCategoryDir(dir string) (string, bool) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return "", true
	}
	slashed := strings.ReplaceAll(dir, `\`, "/")
	if strings.HasPrefix(slashed, "/") || filepath.IsAbs(dir) || (len(slashed) > 1 && slashed[1] == ':') {
		return "", false
	}
	c := path.Clean(slashed)
	if c == ".." || strings.HasPrefix(c, "../") || strings.ContainsRune(c, 0) {
		return "", false
	}
	if c == "." {
		return "", true
	}
	return c, true
}

func planCategory(it *Item, pi *PreviewItem, h *held, cur state) {
	if it.Category == nil || strings.TrimSpace(it.Category.Name) == "" || strings.ContainsAny(it.Category.Name, "/\\\x00") {
		invalid(it, pi, it.Kind, "name")
		return
	}
	c := *it.Category
	c.Name = strings.TrimSpace(c.Name)
	dir, ok := cleanCategoryDir(c.Dir)
	if !ok {
		it.Messages = append(it.Messages, Msg("import.category_dir_dropped", "name", c.Name))
	}
	c.Dir = dir
	it.Category = &c
	if it.Name == "" {
		it.Name, pi.Name = c.Name, c.Name
	}
	pi.Details["dir"], pi.Details["priority"], pi.Details["post_process"] = c.Dir, c.Priority, c.PostProcess
	ex, found := cur.categories[strings.ToLower(c.Name)]
	if !found {
		return
	}
	var diff []string
	if ex.Dir != c.Dir {
		diff = append(diff, "dir")
	}
	if ex.Priority != c.Priority && !c.DirOnly {
		diff = append(diff, "priority")
	}
	if ex.PostProcess != c.PostProcess && !c.DirOnly {
		diff = append(diff, "post_process")
	}
	if len(diff) == 0 {
		h.same[it.Key] = true
		it.Messages = append(it.Messages, Msg("import.same_as_existing", "kind", KindCategory, "existing", ex.Name))
		return
	}
	pi.Status = StatusChanged
	pi.Conflict = &Message{Code: "import.category_differs", Params: map[string]any{"existing": ex.Name, "fields": diff}}
}

func planKey(it *Item, pi *PreviewItem, h *held, cur state) {
	k := it.APIKey
	if k == nil || (k.Scope != "main" && k.Scope != "nzb") || strings.TrimSpace(k.Value) == "" || len(k.Value) > 256 || strings.ContainsAny(k.Value, " \t\r\n\x00") {
		invalid(it, pi, it.Kind, "key")
		return
	}
	if it.Name == "" {
		it.Name, pi.Name = k.Scope+" API key", k.Scope+" API key"
	}
	pi.Details["scope"], pi.Details["value"] = k.Scope, MaskKey(k.Value)
	have, found := cur.keys[k.Scope]
	switch {
	case !found || have == "":
	case have == k.Value:
		h.same[it.Key] = true
		it.Messages = append(it.Messages, Msg("import.same_as_existing", "kind", KindAPIKey, "existing", k.Scope))
	default:
		pi.Status = StatusChanged
		pi.Conflict = &Message{Code: "import.key_differs", Params: map[string]any{"scope": k.Scope}}
	}
}

func planFolder(it *Item, pi *PreviewItem, h *held, cur state, foldersOK bool) {
	f := it.Folder
	if f == nil || (f.Role != RoleIncomplete && f.Role != RoleComplete) {
		invalid(it, pi, it.Kind, "role")
		return
	}
	if it.Name == "" {
		it.Name, pi.Name = f.Role+" folder", f.Role+" folder"
	}
	if !foldersOK {
		pi.Status = StatusUnsupported
		it.Messages = append(it.Messages, Msg("import.folders_unavailable", "role", f.Role))
		return
	}
	pi.Details["role"], pi.Details["path"] = f.Role, f.Path
	if err := storage.ValidateFolderPath(f.Path); err != nil {
		pi.Status = StatusUnsupported
		it.Messages = append(it.Messages, Msg("import.folder_unusable", "role", f.Role, "path", f.Path))
		return
	}
	if err := storage.ValidateDir(f.Path, storage.ValidateOptions{MustExist: true}); err != nil {
		pi.Status = StatusUnsupported
		it.Messages = append(it.Messages, Msg("import.folder_unusable", "role", f.Role, "path", f.Path))
		return
	}
	now := cur.incomplete
	if f.Role == RoleComplete {
		now = cur.complete
	}
	if filepath.Clean(f.Path) == filepath.Clean(now) {
		h.same[it.Key] = true
		it.Messages = append(it.Messages, Msg("import.same_as_existing", "kind", KindFolder, "existing", now))
		return
	}
	pi.Status = StatusChanged
	pi.Conflict = &Message{Code: "import.folder_differs", Params: map[string]any{"role": f.Role, "current": now}}
}
