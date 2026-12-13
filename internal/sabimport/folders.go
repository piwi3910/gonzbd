package sabimport

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/piwi3910/gonzbd/internal/storage"
)

// dirs are the complete and incomplete folders as they are running now.
func (im *Importer) dirs() (complete, incomplete string) {
	if im.o.Folders != nil {
		return im.o.Folders.Complete(), im.o.Folders.Incomplete()
	}
	return im.o.CompleteDir, im.o.IncompleteDir
}

// reloadFolders puts the live folders back to what is stored (or to the
// environment's values when nothing is), after a rollback.
func (im *Importer) reloadFolders(ctx context.Context) {
	if im.o.Folders == nil {
		return
	}
	s, ok, err := storage.Load(ctx, im.o.Store.Read())
	if err != nil {
		im.o.Logger.Warn("reload of the storage folders after a sabnzbd rollback failed", "err", err)
		return
	}
	if !ok {
		s = im.o.Folders.Defaults()
	}
	im.o.Folders.Set(s)
}

// planFolders turns the path mapping into new incomplete and complete folders
// (GONZBD-153): SABnzbd's download_dir and complete_dir, run through the same
// mapping the category folders use, become gonzbd's folders. It returns the
// new settings, nil when no folder changes, and an item per folder the file
// names: updated, unchanged, or skipped with the reason. A mapped folder must
// be an absolute path that exists and is writable, and the two must stay
// separate folders; one that is not is skipped and the rest of the import is
// not held up. Nothing is written here.
func (im *Importer) planFolders(pv Preview, pm []PathMapping) (*storage.Settings, []AppliedItem) {
	items := []AppliedItem{}
	if im.o.Folders == nil {
		return nil, items
	}
	next := im.o.Folders.Get()
	changed := false
	for _, role := range []string{RoleIncomplete, RoleComplete} {
		var from string
		for _, s := range pv.PathSuggestions {
			if s.Role == role {
				from = s.From
			}
		}
		if from == "" {
			continue
		}
		mapped, ok := mapDir(from, pm)
		if !ok {
			items = append(items, AppliedItem{Name: role, Action: "skipped", Reason: "no path mapping covers " + from})
			continue
		}
		cur := next.IncompleteDir
		if role == RoleComplete {
			cur = next.CompleteDir
		}
		if filepath.Clean(mapped) == filepath.Clean(cur) {
			items = append(items, AppliedItem{Name: role, Action: "unchanged", Reason: "already " + cur})
			continue
		}
		if err := storage.ValidateFolderPath(mapped); err != nil {
			items = append(items, AppliedItem{Name: role, Action: "skipped", Reason: mapped + ": " + err.Error()})
			continue
		}
		if err := storage.ValidateDir(mapped, storage.ValidateOptions{MustExist: true}); err != nil {
			items = append(items, AppliedItem{Name: role, Action: "skipped", Reason: err.Error()})
			continue
		}
		cand := next
		if role == RoleComplete {
			cand.CompleteDir = filepath.Clean(mapped)
		} else {
			cand.IncompleteDir = filepath.Clean(mapped)
		}
		if storage.Nested(cand.IncompleteDir, cand.CompleteDir) {
			items = append(items, AppliedItem{Name: role, Action: "skipped", Reason: "the incomplete and the complete folder must be separate folders, neither inside the other"})
			continue
		}
		next = cand
		changed = true
		reason := "new jobs use it; running jobs keep their folder"
		if role == RoleComplete {
			reason = "finished jobs are published here from now on"
		}
		items = append(items, AppliedItem{Name: role, Action: "updated", Reason: fmt.Sprintf("%s; was %s", reason, cur)})
	}
	if !changed {
		return nil, items
	}
	next.PrevIncomplete = storage.Remember(next.PrevIncomplete, im.o.Folders.Incomplete(), next.IncompleteDir)
	return &next, items
}
