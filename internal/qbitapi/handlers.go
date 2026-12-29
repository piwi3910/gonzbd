package qbitapi

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"path/filepath"
	"strings"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/sabapi"
	"github.com/piwi3910/gonzo/internal/seeding"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/storage"
	"github.com/piwi3910/gonzo/internal/torrentdl"
)

func (a *API) version(w http.ResponseWriter, _ *http.Request, _ credential) {
	text(w, http.StatusOK, AppVersion)
}

func (a *API) webapiVersion(w http.ResponseWriter, _ *http.Request, _ credential) {
	text(w, http.StatusOK, WebAPIVersion)
}

// preferences is the part of app/preferences Sonarr, Radarr and Prowlarr read: where torrents are
// saved, the global seeding limits, whether queueing and DHT are on.
type preferences struct {
	SavePath                      string  `json:"save_path"`
	MaxRatioEnabled               bool    `json:"max_ratio_enabled"`
	MaxRatio                      float64 `json:"max_ratio"`
	MaxSeedingTimeEnabled         bool    `json:"max_seeding_time_enabled"`
	MaxSeedingTime                int     `json:"max_seeding_time"`
	MaxInactiveSeedingTimeEnabled bool    `json:"max_inactive_seeding_time_enabled"`
	MaxInactiveSeedingTime        int     `json:"max_inactive_seeding_time"`
	// MaxRatioAct is what qBittorrent does at a limit: 0 pauses the torrent. Gonzo stops seeding and
	// keeps the job, which is that; the clients warn about 1 (remove) and 3 (remove with files).
	MaxRatioAct     int  `json:"max_ratio_act"`
	QueueingEnabled bool `json:"queueing_enabled"`
	DHT             bool `json:"dht"`
}

// global reads the default seeding limits; a failed read is seeding on without limits.
func (a *API) global(ctx context.Context) settings.SeedingDefaults {
	if a.o.GlobalSeeding == nil {
		return settings.SeedingDefaults{Enabled: true}
	}
	g, err := a.o.GlobalSeeding(ctx)
	if err != nil {
		return settings.SeedingDefaults{Enabled: true}
	}
	return g
}

func (a *API) preferences(w http.ResponseWriter, r *http.Request, _ credential) {
	g := a.global(r.Context())
	p := preferences{
		SavePath: settings.MapPath(a.mappings(r.Context()), strings.TrimSuffix(a.complete(), "/")) + "/", MaxRatio: -1, MaxSeedingTime: -1, MaxInactiveSeedingTime: -1,
		QueueingEnabled: true, DHT: a.o.DHT == nil || a.o.DHT(r.Context()),
	}
	if g.Enabled && g.Ratio > 0 {
		p.MaxRatioEnabled, p.MaxRatio = true, g.Ratio
	}
	if g.Enabled && g.Minutes > 0 {
		p.MaxSeedingTimeEnabled, p.MaxSeedingTime = true, g.Minutes
	}
	writeJSON(w, p)
}

// infoList serves torrents/info: every torrent, or those of the category and the hashes asked for.
func (a *API) infoList(w http.ResponseWriter, r *http.Request, c credential) {
	ctx := r.Context()
	s, err := a.snapshot(ctx)
	if err != nil {
		a.internal(w, err)
		return
	}
	list := s.list
	if h := r.FormValue("hashes"); h != "" {
		list = s.pick(h)
	}
	_, byCategory := r.Form["category"]
	cat := r.FormValue("category")
	if byCategory && a.o.OnCategory != nil && cat != "" {
		a.o.OnCategory(ctx, cat)
	}
	ids := make([]string, len(list))
	for i, e := range list {
		ids[i] = e.j.ID
	}
	ids, err = a.owned(ctx, c, ids)
	if err != nil {
		a.internal(w, err)
		return
	}
	mine := map[string]bool{}
	for _, id := range ids {
		mine[id] = true
	}
	g := globalSeed{enabled: a.global(ctx).Enabled}
	out := make([]torrentInfo, 0, len(list))
	for _, e := range list {
		if !mine[e.j.ID] || (byCategory && label(e.j.Category) != cat) {
			continue
		}
		out = append(out, a.info(ctx, s, e, g))
	}
	writeJSON(w, out)
}

// one finds the torrent named by the hash parameter; it answers 404 itself when there is none.
func (a *API) one(w http.ResponseWriter, r *http.Request, c credential) (*snapshot, entry, bool) {
	s, err := a.snapshot(r.Context())
	if err != nil {
		a.internal(w, err)
		return nil, entry{}, false
	}
	e, ok := s.byHash[strings.ToLower(strings.TrimSpace(r.FormValue("hash")))]
	if ok {
		var ids []string
		if ids, err = a.owned(r.Context(), c, []string{e.j.ID}); err != nil {
			a.internal(w, err)
			return nil, entry{}, false
		}
		ok = len(ids) == 1
	}
	if !ok {
		text(w, http.StatusNotFound, "Not Found")
		return nil, entry{}, false
	}
	return s, e, true
}

// properties serves torrents/properties: the save path and the seeding time, the two fields the
// clients read.
func (a *API) properties(w http.ResponseWriter, r *http.Request, c credential) {
	s, e, ok := a.one(w, r, c)
	if !ok {
		return
	}
	i := a.info(r.Context(), s, e, globalSeed{enabled: a.global(r.Context()).Enabled})
	writeJSON(w, map[string]any{"save_path": i.SavePath, "seeding_time": i.SeedingTime})
}

// torrentFile is one element of torrents/files.
type torrentFile struct {
	Index    int     `json:"index"`
	Name     string  `json:"name"`
	Size     int64   `json:"size"`
	Progress float64 `json:"progress"`
	Priority int     `json:"priority"`
	IsSeed   bool    `json:"is_seed"`
}

// files serves torrents/files: the files of the torrent, named relative to the save path (the folder
// of the job, then the path in the torrent).
func (a *API) files(w http.ResponseWriter, r *http.Request, c credential) {
	_, e, ok := a.one(w, r, c)
	if !ok {
		return
	}
	fs, err := a.o.Store.Files(r.Context(), e.j.ID)
	if err != nil {
		a.internal(w, err)
		return
	}
	cfg, err := a.o.Store.Settings(r.Context(), e.j.ID)
	if err != nil {
		a.internal(w, err)
		return
	}
	prog := 0.0
	if e.j.State == job.Completed {
		prog = 1
	}
	out := make([]torrentFile, 0, len(fs))
	for _, f := range fs {
		prio := qbitPriority(torrentdl.PriorityOf(cfg.Selected, cfg.Priorities, f.Index))
		p := prog
		if prio == 0 {
			p = 0
		}
		out = append(out, torrentFile{Index: f.Index, Name: path.Join(e.j.Name, f.Path), Size: f.Size, Progress: p, Priority: prio, IsSeed: p == 1})
	}
	writeJSON(w, out)
}

// categoryInfo is one value of torrents/categories.
type categoryInfo struct {
	Name     string `json:"name"`
	SavePath string `json:"savePath"`
}

func (a *API) categoriesList(w http.ResponseWriter, r *http.Request, _ credential) {
	cs, err := a.o.Categories.List(r.Context())
	if err != nil {
		a.internal(w, err)
		return
	}
	out := map[string]categoryInfo{}
	maps := a.mappings(r.Context())
	for _, c := range cs {
		if c.Name == categories.Default {
			continue
		}
		if a.o.CategoryAllowed != nil && !a.o.CategoryAllowed(r.Context(), c.Name) {
			continue
		}
		out[c.Name] = categoryInfo{Name: c.Name, SavePath: settings.MapPath(maps, a.categoryPath(c))}
	}
	writeJSON(w, out)
}

// categoryPath is where a category's torrents are published.
func (a *API) categoryPath(c categories.Category) string {
	if filepath.IsAbs(c.Dir) {
		return c.Dir
	}
	return filepath.Join(a.complete(), c.Dir)
}

func (a *API) tagsList(w http.ResponseWriter, r *http.Request, _ credential) {
	tags, err := a.o.Store.AllTags(r.Context())
	if err != nil {
		a.internal(w, err)
		return
	}
	writeJSON(w, tags)
}

// createCategory serves torrents/createCategory: a new Gonzo category that publishes into a folder of
// the same name below the completed folder. savePath is ignored: Gonzo decides where output goes.
func (a *API) createCategory(w http.ResponseWriter, r *http.Request, _ credential) {
	name := strings.TrimSpace(r.FormValue("category"))
	if name == "" || name == categories.Default || name != r.FormValue("category") {
		text(w, http.StatusBadRequest, "Category name is invalid")
		return
	}
	if _, err := a.category(r.Context(), name); err == nil {
		text(w, http.StatusConflict, "Category already exists")
		return
	}
	err := a.o.Categories.Put(r.Context(), categories.Category{Name: name, Dir: name, PostProcess: categories.PPUnpackDelete})
	switch {
	case errors.Is(err, categories.ErrInvalid):
		text(w, http.StatusBadRequest, "Category name is invalid")
	case err != nil:
		a.internal(w, err)
	default:
		text(w, http.StatusOK, "")
	}
}

// ids resolves the hashes parameter to the job ids the credential may change.
func (a *API) ids(w http.ResponseWriter, r *http.Request, c credential) ([]entry, bool) {
	s, err := a.snapshot(r.Context())
	if err != nil {
		a.internal(w, err)
		return nil, false
	}
	list := s.pick(r.FormValue("hashes"))
	ids := make([]string, len(list))
	for i, e := range list {
		ids[i] = e.j.ID
	}
	if ids, err = a.owned(r.Context(), c, ids); err != nil {
		a.internal(w, err)
		return nil, false
	}
	mine := map[string]bool{}
	for _, id := range ids {
		mine[id] = true
	}
	var out []entry
	for _, e := range list {
		if mine[e.j.ID] {
			out = append(out, e)
		}
	}
	return out, true
}

// setCategory serves torrents/setCategory. The category must exist (409 as qBittorrent answers); an
// empty one is the default category. Only the label and the destination of later steps change: files
// that were published stay where they are.
func (a *API) setCategory(w http.ResponseWriter, r *http.Request, c credential) {
	list, ok := a.ids(w, r, c)
	if !ok {
		return
	}
	cat, err := a.category(r.Context(), r.FormValue("category"))
	if errors.Is(err, errNoCategory) {
		text(w, http.StatusConflict, "Category name does not exist")
		return
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	if a.o.CategoryAllowed != nil && !a.o.CategoryAllowed(r.Context(), cat.Name) {
		text(w, http.StatusForbidden, "Forbidden")
		return
	}
	dir := cat.Dir
	if a.o.CategoryDir != nil {
		if dir, err = a.o.CategoryDir(cat.Dir); err != nil {
			text(w, http.StatusConflict, "Category has an unusable destination")
			return
		}
	}
	ids := make([]string, len(list))
	for i, e := range list {
		ids[i] = e.j.ID
	}
	if len(ids) > 0 {
		if _, err := a.o.Jobs.Bulk(r.Context(), ids, job.BulkOp{Action: job.BulkCategory, Category: label(cat.Name), OutputDir: dir}); err != nil {
			a.internal(w, err)
			return
		}
	}
	text(w, http.StatusOK, "")
}

// terminal says the job is over: it is in the history, not the queue.
func terminal(s job.State) bool {
	return s == job.Completed || s == job.Failed || s == job.Cancelled
}

// deleteTorrents serves torrents/delete, with the semantics of the SABnzbd API's history and queue
// delete. A job in the pipeline is cancelled (with deleteFiles its incomplete files go). A finished
// job goes to the history archive (or is removed, when the archive is off) and with deleteFiles=true
// its published output and its own folders go: only files of that job, below the completed and incomplete
// folders, never the library a client imported into. A torrent that still seeds stops first; its seeding
// copy is removed with deleteFiles and stays without it, as qBittorrent leaves data it was not asked to
// delete.
func (a *API) deleteTorrents(w http.ResponseWriter, r *http.Request, c credential) {
	list, ok := a.ids(w, r, c)
	if !ok {
		return
	}
	delFiles := strings.EqualFold(r.FormValue("deleteFiles"), "true")
	ctx := r.Context()
	for _, e := range list {
		if err := a.remove(ctx, e, delFiles); err != nil {
			if errors.Is(err, storage.ErrUnsafePath) {
				a.log.Warn("qbitapi: refused to delete files", "err", err)
				text(w, http.StatusConflict, "Refusing to delete a path outside the completed folders")
				return
			}
			a.internal(w, err)
			return
		}
	}
	text(w, http.StatusOK, "")
}

func (a *API) remove(ctx context.Context, e entry, delFiles bool) error {
	id := e.j.ID
	if e.row.Seed != nil && a.o.Seeding != nil && (e.row.Seed.State == job.SeedSeeding || delFiles) {
		if err := a.o.Seeding.Stop(ctx, id, delFiles); err != nil && !errors.Is(err, seeding.ErrNotSeeding) {
			return err
		}
	}
	if !terminal(e.j.State) {
		if a.o.Control != nil {
			if err := a.o.Control.Cancel(ctx, id, delFiles); err != nil {
				return err
			}
		}
		if cur, err := a.o.Jobs.Get(ctx, id); err == nil && cur.State != job.Cancelled {
			return a.o.Jobs.Transition(ctx, id, job.Cancelled, "removed by the qBittorrent API")
		}
		return nil
	}
	if delFiles {
		if e.row.OutputPath != "" {
			if err := storage.RemoveOutput(a.outputRoots(ctx), e.row.OutputPath); err != nil {
				return err
			}
		}
		for _, root := range a.incompleteRoots() {
			if err := storage.RemoveJobDir(root, id); err != nil {
				return fmt.Errorf("remove incomplete files: %w", err)
			}
		}
	}
	if a.o.KeepDeleted == nil || a.o.KeepDeleted(ctx) {
		_, err := a.o.Jobs.Bulk(ctx, []string{id}, job.BulkOp{Action: job.BulkArchive})
		return err
	}
	return a.o.Store.Delete(ctx, id)
}

// outputRoots are the folders published output may lie in: the completed folder and the category
// folders.
func (a *API) outputRoots(ctx context.Context) []string {
	roots := []string{a.complete()}
	if cs, err := a.o.Categories.List(ctx); err == nil {
		for _, c := range cs {
			switch {
			case c.Dir == "":
			case filepath.IsAbs(c.Dir):
				roots = append(roots, c.Dir)
			case a.complete() != "":
				roots = append(roots, filepath.Join(a.complete(), c.Dir))
			}
		}
	}
	return roots
}

// pause serves torrents/pause and torrents/stop: a job in the pipeline is paused; a torrent that seeds
// stops seeding (its seeding copy stays), and then stays stopped.
func (a *API) pause(w http.ResponseWriter, r *http.Request, c credential) {
	list, ok := a.ids(w, r, c)
	if !ok {
		return
	}
	for _, e := range list {
		var err error
		switch {
		case e.j.State == job.Completed:
			if e.row.Seed != nil && e.row.Seed.State == job.SeedSeeding && a.o.Seeding != nil {
				err = a.o.Seeding.Stop(r.Context(), e.j.ID, false)
			}
		case !terminal(e.j.State) && e.j.State != job.Paused:
			err = a.o.Jobs.Pause(r.Context(), e.j.ID)
		}
		if err != nil && !errors.Is(err, job.ErrInvalidTransition) && !errors.Is(err, seeding.ErrNotSeeding) {
			a.internal(w, err)
			return
		}
	}
	text(w, http.StatusOK, "")
}

// resume serves torrents/resume and torrents/start: a paused job continues. A torrent that stopped
// seeding does not start again: its seeding ended.
func (a *API) resume(w http.ResponseWriter, r *http.Request, c credential) {
	list, ok := a.ids(w, r, c)
	if !ok {
		return
	}
	for _, e := range list {
		if e.j.State != job.Paused {
			continue
		}
		if err := a.o.Jobs.Resume(r.Context(), e.j.ID); err != nil && !errors.Is(err, job.ErrInvalidTransition) {
			a.internal(w, err)
			return
		}
	}
	text(w, http.StatusOK, "")
}

func (a *API) addTags(w http.ResponseWriter, r *http.Request, c credential) {
	a.changeTags(w, r, c, true)
}

func (a *API) removeTags(w http.ResponseWriter, r *http.Request, c credential) {
	a.changeTags(w, r, c, false)
}

func (a *API) changeTags(w http.ResponseWriter, r *http.Request, c credential, add bool) {
	list, ok := a.ids(w, r, c)
	if !ok {
		return
	}
	ids := make([]string, len(list))
	for i, e := range list {
		ids[i] = e.j.ID
	}
	tags := splitTags(r.FormValue("tags"))
	var err error
	if add {
		err = a.o.Store.AddTags(r.Context(), ids, tags)
	} else {
		err = a.o.Store.RemoveTags(r.Context(), ids, tags)
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	text(w, http.StatusOK, "")
}

// setShareLimits serves torrents/setShareLimits. The limits of a torrent are those of its category,
// else the global ones (Settings, Downloads); Gonzo keeps none per torrent, so the values are accepted
// and not stored.
func (a *API) setShareLimits(w http.ResponseWriter, r *http.Request, c credential) {
	if _, ok := a.ids(w, r, c); ok {
		text(w, http.StatusOK, "")
	}
}

// topPrio serves torrents/topPrio: the job goes to the front of the queue.
func (a *API) topPrio(w http.ResponseWriter, r *http.Request, c credential) {
	list, ok := a.ids(w, r, c)
	if !ok {
		return
	}
	var ids []string
	for _, e := range list {
		if !terminal(e.j.State) && e.j.State != job.Paused {
			ids = append(ids, e.j.ID)
		}
	}
	if len(ids) > 0 {
		if _, err := a.o.Jobs.Bulk(r.Context(), ids, job.BulkOp{Action: job.BulkMoveTop}); err != nil {
			a.internal(w, err)
			return
		}
	}
	text(w, http.StatusOK, "")
}

// setForceStart serves torrents/setForceStart. Gonzo has no forced start of a single torrent (the
// engine starts queued jobs by its own order and limits); a paused job is resumed, which is what a
// client that asks for a forced start wants.
func (a *API) setForceStart(w http.ResponseWriter, r *http.Request, c credential) {
	if strings.EqualFold(r.FormValue("value"), "true") {
		a.resume(w, r, c)
		return
	}
	if _, ok := a.ids(w, r, c); ok {
		text(w, http.StatusOK, "")
	}
}

// add serves torrents/add: the torrent files of the "torrents" field and the magnet links and
// addresses of the "urls" field (one per line). It answers "Ok." when at least one was recorded, or was
// there already, and "Fails." otherwise. savepath, contentLayout, firstLastPiecePrio and the share
// limits are accepted and ignored: Gonzo decides where output goes and when seeding ends.
func (a *API) add(w http.ResponseWriter, r *http.Request, c credential) {
	ctx := r.Context()
	cat := strings.TrimSpace(r.FormValue("category"))
	if cat != "" && a.o.CategoryAllowed != nil && !a.o.CategoryAllowed(ctx, cat) {
		text(w, http.StatusForbidden, "Forbidden")
		return
	}
	if cat != "" && a.o.OnCategory != nil {
		a.o.OnCategory(ctx, cat)
	}
	base := Submission{
		Category: cat, Paused: truthy(r.FormValue("stopped")) || truthy(r.FormValue("paused")),
		Sequential: truthy(r.FormValue("sequentialDownload")), Client: clientOf(r),
	}
	var subs []Submission
	for _, u := range strings.Split(r.FormValue("urls"), "\n") {
		if u = strings.TrimSpace(u); u != "" {
			s := base
			s.URL = u
			subs = append(subs, s)
		}
	}
	if r.MultipartForm != nil {
		for _, fh := range r.MultipartForm.File["torrents"] {
			f, err := fh.Open()
			if err != nil {
				text(w, http.StatusBadRequest, "Bad Request")
				return
			}
			b, err := io.ReadAll(io.LimitReader(f, maxTorrentFile+1))
			_ = f.Close()
			if err != nil || len(b) > maxTorrentFile {
				text(w, http.StatusBadRequest, "Bad Request")
				return
			}
			s := base
			s.Torrent, s.Filename = b, fh.Filename
			subs = append(subs, s)
		}
	}
	if len(subs) == 0 {
		text(w, http.StatusBadRequest, "Bad Request")
		return
	}
	added := 0
	for _, s := range subs {
		ids, err := a.o.Submitter.Submit(ctx, s)
		var re *RejectedError
		var off *job.ProtocolDisabledError
		switch {
		case errors.As(err, &re) && re.Duplicate:
			added++ // the torrent is there already
			continue
		case errors.As(err, &re):
			a.log.Info("qbitapi: torrent refused", "reason", re.Msg)
			continue
		case errors.As(err, &off): // GONZBD-308: the usual failure ("Fails."), with the reason in the log
			a.log.Info("qbitapi: torrent refused", "reason", string(job.ReasonProtocolDisabled), "protocol", string(off.Protocol))
			continue
		case err != nil:
			a.log.Error("qbitapi: submit", "err", err)
			continue
		}
		added++
		if c.keyID != "" {
			if err := a.o.Keys.RecordJobs(ctx, c.keyID, ids); err != nil {
				a.log.Warn("qbitapi: recording the key of added jobs", "err", err)
			}
		}
	}
	if added == 0 {
		text(w, http.StatusOK, "Fails.")
		return
	}
	text(w, http.StatusOK, "Ok.")
}

// maxTorrentFile bounds one uploaded .torrent file (torrentmeta.MaxTorrentFile is the real limit).
const maxTorrentFile = 8 << 20

func truthy(s string) bool { return strings.EqualFold(s, "true") || s == "1" }

func clientOf(r *http.Request) string { return sabapi.ClientName(r.UserAgent()) }
