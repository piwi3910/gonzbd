package sabapi

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/job"
)

// ---- change_cat ----

// changeCat serves mode=change_cat: value is one or more nzo ids, value2 the
// category and the optional value3 an explicit priority. As SABnzbd does, the
// job takes the category's destination, post-processing level and default
// priority; an unknown category is the default one. gonzbd has no
// per-category scripts, so there is no script to apply. It answers
// {"status": true} when a job changed.
func (a *API) changeCat(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var want []string
	for _, id := range splitIDs(r.FormValue("value")) {
		want = append(want, jobID(id))
	}
	ids, err := a.ownedIDs(ctx, want)
	if err != nil {
		a.fail(w, err)
		return
	}
	cat, err := a.categoryOrDefault(ctx, r.FormValue("value2"))
	if err != nil {
		a.fail(w, err)
		return
	}
	label := cat.Name
	if label == categories.Default {
		label = ""
	}
	dir := cat.Dir
	if a.o.CategoryDir != nil {
		if dir, err = a.o.CategoryDir(cat.Dir); err != nil {
			writeErr(w, "category has an unusable destination: "+err.Error())
			return
		}
	}
	prio := cat.Priority
	if v := strings.TrimSpace(r.FormValue("value3")); v != "" {
		if p := atoi(v, prioDefault); p != prioDefault {
			prio = p
		}
	}
	changed := 0
	for _, id := range ids {
		j, err := a.o.Jobs.Get(ctx, id)
		if errors.Is(err, job.ErrNotFound) {
			continue
		}
		if err != nil {
			a.fail(w, err)
			return
		}
		if !inQueue(j.State) {
			continue
		}
		pp := cat.PostProcess
		if err := a.o.Jobs.Update(ctx, id, job.Update{Category: &label, OutputDir: &dir, PostProcess: &pp}); err != nil {
			a.fail(w, err)
			return
		}
		if err := a.setJobPriority(ctx, id, prio); err != nil && !errors.Is(err, job.ErrInvalidTransition) {
			a.fail(w, err)
			return
		}
		changed++
	}
	xmlRoot(w, "status")
	writeJSON(w, reply{"status": changed > 0})
}

// categoryOrDefault finds a category by name (any case); an empty or unknown
// name is the default category.
func (a *API) categoryOrDefault(ctx context.Context, name string) (categories.Category, error) {
	cats, err := a.o.Categories.List(ctx)
	if err != nil {
		return categories.Category{}, err
	}
	name = strings.TrimSpace(name)
	var def categories.Category
	for _, c := range cats {
		if c.Name == categories.Default {
			def = c
		}
		if name != "" && strings.EqualFold(c.Name, name) {
			return c, nil
		}
	}
	if def.Name == "" {
		def = categories.Category{Name: categories.Default, PostProcess: job.DefaultPostProcess}
	}
	return def, nil
}

// ---- server_stats ----

const dayFmt = "2006-01-02"

// serverStats serves mode=server_stats from the daily rollups: bytes per
// server for today, this week (from Monday), this month and in all, the
// bytes per day, and the articles tried and delivered per day.
func (a *API) serverStats(w http.ResponseWriter, r *http.Request) {
	if a.o.Store == nil {
		writeErr(w, "not implemented")
		return
	}
	now := time.Now()
	today := now.Format(dayFmt)
	weekStart := now.AddDate(0, 0, -((int(now.Weekday()) + 6) % 7)).Format(dayFmt)
	monthStart := now.Format("2006-01") + "-01"
	rows, err := a.o.Store.Read().QueryContext(r.Context(),
		`SELECT day, server_id, name, bytes, articles, missing FROM stats_day_server ORDER BY day`)
	if err != nil {
		a.fail(w, err)
		return
	}
	defer func() { _ = rows.Close() }()
	type acc struct {
		name                    string
		total, month, week, day int64
		daily, tried, delivered map[string]int64
	}
	by := map[string]*acc{}
	var order []string
	var sum acc
	for rows.Next() {
		var day, id, name string
		var bytes, ok, missing int64
		if err := rows.Scan(&day, &id, &name, &bytes, &ok, &missing); err != nil {
			a.fail(w, err)
			return
		}
		s := by[id]
		if s == nil {
			s = &acc{name: name, daily: map[string]int64{}, tried: map[string]int64{}, delivered: map[string]int64{}}
			by[id] = s
			order = append(order, id)
		}
		if name != "" {
			s.name = name
		}
		for _, t := range []*acc{s, &sum} {
			t.total += bytes
			if day >= monthStart {
				t.month += bytes
			}
			if day >= weekStart {
				t.week += bytes
			}
			if day == today {
				t.day += bytes
			}
		}
		s.daily[day] += bytes
		s.tried[day] += ok + missing
		s.delivered[day] += ok
	}
	if err := rows.Err(); err != nil {
		a.fail(w, err)
		return
	}
	servers := reply{}
	sort.SliceStable(order, func(i, j int) bool { return by[order[i]].name < by[order[j]].name })
	for _, id := range order {
		s := by[id]
		key := s.name
		if key == "" {
			key = id
		} else if _, dup := servers[key]; dup {
			key += " (" + id + ")"
		}
		servers[key] = reply{
			"total": s.total, "month": s.month, "week": s.week, "day": s.day,
			"daily": s.daily, "articles_tried": s.tried, "articles_success": s.delivered,
		}
	}
	writeJSON(w, reply{"total": sum.total, "month": sum.month, "week": sum.week, "day": sum.day, "servers": servers})
}

// ---- warnings ----

// keyValue is the part of Settings that stores a value by key
// (*settings.Store); the point the client cleared the warnings at is kept in it.
type keyValue interface {
	Get(ctx context.Context, key string) (string, bool, error)
	Set(ctx context.Context, key, value string) error
}

const (
	keyWarningsCleared = "sab_warnings_cleared_id"
	maxWarnings        = 20 // SABnzbd keeps the last 20
)

// warnings serves mode=warnings: the warnings and errors of the activity log
// the client has not cleared, oldest first, as {text, type, time}. With
// name=clear it forgets them for this API only; the activity log itself is
// untouched.
func (a *API) warnings(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	kv, haveKV := a.o.Settings.(keyValue)
	if a.o.Store == nil || !haveKV {
		writeErr(w, "not implemented")
		return
	}
	if strings.EqualFold(r.FormValue("name"), "clear") {
		var latest sql.NullInt64
		if err := a.o.Store.Read().QueryRowContext(ctx, `SELECT MAX(id) FROM activity WHERE level IN ('warn', 'error')`).Scan(&latest); err != nil {
			a.fail(w, err)
			return
		}
		if err := kv.Set(ctx, keyWarningsCleared, strconv.FormatInt(latest.Int64, 10)); err != nil {
			a.fail(w, err)
			return
		}
		writeJSON(w, reply{"warnings": []reply{}})
		return
	}
	var after int64
	if v, ok, err := kv.Get(ctx, keyWarningsCleared); err != nil {
		a.fail(w, err)
		return
	} else if ok {
		after, _ = strconv.ParseInt(v, 10, 64)
	}
	rows, err := a.o.Store.Read().QueryContext(ctx,
		`SELECT at, level, title, detail, source FROM activity WHERE level IN ('warn', 'error') AND id > ? ORDER BY id DESC LIMIT ?`, after, maxWarnings)
	if err != nil {
		a.fail(w, err)
		return
	}
	defer func() { _ = rows.Close() }()
	newestFirst := []reply{}
	for rows.Next() {
		var at, level, title, detail, source string
		if err := rows.Scan(&at, &level, &title, &detail, &source); err != nil {
			a.fail(w, err)
			return
		}
		t, _ := time.Parse(time.RFC3339Nano, at)
		text := title
		if detail != "" {
			text += ": " + detail
		}
		typ := "WARNING"
		if level == "error" {
			typ = "ERROR"
		}
		newestFirst = append(newestFirst, reply{"text": text, "type": typ, "time": t.Unix(), "origin": source})
	}
	if err := rows.Err(); err != nil {
		a.fail(w, err)
		return
	}
	out := make([]reply, 0, len(newestFirst))
	for i := len(newestFirst) - 1; i >= 0; i-- {
		out = append(out, newestFirst[i])
	}
	writeJSON(w, reply{"warnings": out})
}

// ---- addlocalfile ----

// allowedRoots are the folders addlocalfile may read from: the watched,
// incomplete and complete folders and the extra folders of the API access
// settings.
func (a *API) allowedRoots(ctx context.Context) []string {
	var roots []string
	if a.o.WatchDir != nil {
		roots = append(roots, a.o.WatchDir(ctx))
	}
	roots = append(roots, a.complete())
	roots = append(roots, a.incompleteRoots()...)
	if in, err := a.integration(ctx); err == nil {
		roots = append(roots, in.LocalFolders...)
	}
	return roots
}

// readLocalNZB reads the NZB file an addlocalfile request names, after
// checking that it is a regular .nzb or .nzb.gz file lying, once every
// symbolic link is resolved, inside an allowed folder.
func (a *API) readLocalNZB(ctx context.Context, name string) ([]byte, string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, "", errors.New("no file name given")
	}
	if strings.ContainsRune(name, 0) || !filepath.IsAbs(name) {
		return nil, "", errors.New("the file path must be absolute")
	}
	for _, part := range strings.Split(filepath.ToSlash(name), "/") {
		if part == ".." {
			return nil, "", errors.New("the file path cannot contain parent-folder parts")
		}
	}
	lower := strings.ToLower(name)
	if !strings.HasSuffix(lower, ".nzb") && !strings.HasSuffix(lower, ".nzb.gz") {
		return nil, "", errors.New("only .nzb files can be added")
	}
	real, err := filepath.EvalSymlinks(filepath.Clean(name))
	if err != nil {
		return nil, "", errors.New("file not found")
	}
	inside := false
	for _, root := range a.allowedRoots(ctx) {
		if root == "" {
			continue
		}
		rr, err := filepath.EvalSymlinks(filepath.Clean(root))
		if err != nil {
			continue
		}
		if rel, err := filepath.Rel(rr, real); err == nil && filepath.IsLocal(rel) {
			inside = true
			break
		}
	}
	if !inside {
		return nil, "", errors.New("the file is not in a folder the API may read from")
	}
	f, err := os.Open(real) //nolint:gosec // resolved and checked against the allowed folders above
	if err != nil {
		return nil, "", errors.New("cannot read file")
	}
	defer func() { _ = f.Close() }()
	if st, err := f.Stat(); err != nil || !st.Mode().IsRegular() {
		return nil, "", errors.New("not a regular file")
	}
	b, err := io.ReadAll(io.LimitReader(f, maxNZBUpload+1))
	if err != nil {
		return nil, "", errors.New("cannot read file")
	}
	if len(b) > maxNZBUpload {
		return nil, "", errors.New("NZB too large")
	}
	return b, filepath.Base(name), nil
}
