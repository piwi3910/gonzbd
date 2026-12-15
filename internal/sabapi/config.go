package sabapi

import (
	"net/http"
	"strconv"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/owner"
	"github.com/piwi3910/gonzbd/internal/settings"
)

// getConfig answers mode=get_config with the fields Sonarr and Radarr read
// (SabnzbdConfig): misc for the completed folder, sorting switches and
// history retention, and the categories.
func (a *API) getConfig(w http.ResponseWriter, r *http.Request) {
	in, err := a.integration(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	mapped := func(p string) string { return settings.MapPath(in.Mappings, p) }
	cats, err := a.o.Categories.List(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	out := make([]reply, 0, len(cats))
	for i, c := range cats {
		prio := c.Priority
		if c.Name == "*" {
			prio = prioDefault
		}
		out = append(out, reply{
			"name": c.Name, "order": i, "pp": strconv.Itoa(c.PostProcess),
			"script": "None", "dir": mapped(c.Dir), "newzbin": "", "priority": prio,
		})
	}
	writeJSON(w, reply{"config": reply{
		"misc": reply{
			"complete_dir":  mapped(a.complete()),
			"download_dir":  mapped(a.incomplete()),
			"pre_check":     false,
			"tv_categories": []string{}, "enable_tv_sorting": false,
			"movie_categories": []string{}, "enable_movie_sorting": false,
			"date_categories": []string{}, "enable_date_sorting": false,
			// Completed jobs stay in history until the arrs remove them.
			"history_retention": "", "history_retention_option": "all", "history_retention_number": 0,
		},
		"categories": out,
		"servers":    []any{},
		"sorters":    []any{},
	}})
}

// getCats answers mode=get_cats with the category names.
func (a *API) getCats(w http.ResponseWriter, r *http.Request) {
	cats, err := a.o.Categories.List(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	names := make([]string, 0, len(cats))
	for _, c := range cats {
		if _, scoped := owner.Scope(r.Context()); scoped && a.o.CategoryAllowed != nil {
			label := c.Name
			if label == categories.Default {
				label = ""
			}
			if !a.o.CategoryAllowed(r.Context(), label) {
				continue
			}
		}
		names = append(names, c.Name)
	}
	writeJSON(w, reply{"categories": names})
}

// fullStatus answers mode=fullstatus; clients read "completedir" from it.
func (a *API) fullStatus(w http.ResponseWriter, r *http.Request) {
	paused, err := a.o.Settings.DownloadsPaused(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	in, err := a.integration(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, reply{"status": reply{
		"completedir": settings.MapPath(in.Mappings, a.complete()), "downloaddir": settings.MapPath(in.Mappings, a.incomplete()),
		"paused": paused, "version": a.o.Version,
	}})
}
