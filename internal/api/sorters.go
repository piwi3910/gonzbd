package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/piwi3910/gonzbd/internal/sorting"
)

// sorterRoutes registers the sorters (GONZBD-191): format strings that place and rename TV
// and movie downloads inside their category's folder.
func (a *API) sorterRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/sorters", a.sorterList)
	h("POST /api/v1/sorters", a.sorterCreate)
	h("PUT /api/v1/sorters/order", a.sorterOrder)
	h("POST /api/v1/sorters/preview", a.sorterPreview)
	h("GET /api/v1/sorters/{id}", a.sorterGet)
	h("PUT /api/v1/sorters/{id}", a.sorterUpdate)
	h("DELETE /api/v1/sorters/{id}", a.sorterDelete)
}

type sorterDTO struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Position       int      `json:"position"`
	Enabled        bool     `json:"enabled"`
	Categories     []string `json:"categories"`
	Types          []string `json:"types"`
	MinSize        int64    `json:"min_size"`
	MultipartLabel string   `json:"multipart_label"`
	Format         string   `json:"format"`
	IncludeAPI     bool     `json:"include_api"`
}

func toSorterDTO(s sorting.Sorter) sorterDTO {
	d := sorterDTO{ID: s.ID, Name: s.Name, Position: s.Position, Enabled: s.Enabled, Categories: s.Categories, Types: s.Types,
		MinSize: s.MinSize, MultipartLabel: s.MultipartLabel, Format: s.Format, IncludeAPI: s.IncludeAPI}
	if d.Categories == nil {
		d.Categories = []string{}
	}
	if d.Types == nil {
		d.Types = []string{}
	}
	return d
}

// sorterIn is the body of a create or update; an absent field keeps its value (an update) or
// takes its default (a create).
type sorterIn struct {
	Name           *string   `json:"name"`
	Enabled        *bool     `json:"enabled"`
	Categories     *[]string `json:"categories"`
	Types          *[]string `json:"types"`
	MinSize        *int64    `json:"min_size"`
	MultipartLabel *string   `json:"multipart_label"`
	Format         *string   `json:"format"`
	IncludeAPI     *bool     `json:"include_api"`
}

func (in sorterIn) apply(s sorting.Sorter) sorting.Sorter {
	if in.Name != nil {
		s.Name = *in.Name
	}
	if in.Enabled != nil {
		s.Enabled = *in.Enabled
	}
	if in.Categories != nil {
		s.Categories = *in.Categories
	}
	if in.Types != nil {
		s.Types = *in.Types
	}
	if in.MinSize != nil {
		s.MinSize = *in.MinSize
	}
	if in.MultipartLabel != nil {
		s.MultipartLabel = *in.MultipartLabel
	}
	if in.Format != nil {
		s.Format = *in.Format
	}
	if in.IncludeAPI != nil {
		s.IncludeAPI = *in.IncludeAPI
	}
	return s
}

func (a *API) sorterFail(w http.ResponseWriter, err error) {
	var fe *sorting.FieldError
	switch {
	case errors.As(err, &fe):
		writeFieldErr(w, "invalid sorter", fe.Detail, fe.Field)
	case errors.Is(err, sorting.ErrNotFound):
		writeErr(w, http.StatusNotFound, "not found", "")
	case errors.Is(err, sorting.ErrTooMany):
		writeErr(w, http.StatusConflict, "too many sorters", "The list holds at most 50 sorters.")
	default:
		a.fail(w, err)
	}
}

func (a *API) sorterRepo(w http.ResponseWriter) bool {
	if a.sorters == nil {
		writeErr(w, http.StatusNotImplemented, "sorting is not available", "")
		return false
	}
	return true
}

func (a *API) sorterList(w http.ResponseWriter, r *http.Request) {
	if !a.sorterRepo(w) {
		return
	}
	list, err := a.sorters.List(r.Context())
	if err != nil {
		a.sorterFail(w, err)
		return
	}
	out := make([]sorterDTO, len(list))
	for i, s := range list {
		out[i] = toSorterDTO(s)
	}
	writeJSON(w, http.StatusOK, struct {
		Sorters []sorterDTO `json:"sorters"`
		Types   []string    `json:"types"`
	}{out, sorting.Kinds})
}

func (a *API) sorterGet(w http.ResponseWriter, r *http.Request) {
	if !a.sorterRepo(w) {
		return
	}
	s, err := a.sorters.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.sorterFail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toSorterDTO(s))
}

func (a *API) sorterCreate(w http.ResponseWriter, r *http.Request) {
	if !a.sorterRepo(w) {
		return
	}
	var in sorterIn
	if !decodeBody(w, r, &in) {
		return
	}
	s, err := a.sorters.Add(r.Context(), in.apply(sorting.Sorter{Enabled: true, MinSize: sorting.DefaultMinSize}))
	if err != nil {
		a.sorterFail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toSorterDTO(s))
}

func (a *API) sorterUpdate(w http.ResponseWriter, r *http.Request) {
	if !a.sorterRepo(w) {
		return
	}
	stored, err := a.sorters.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.sorterFail(w, err)
		return
	}
	var in sorterIn
	if !decodeBody(w, r, &in) {
		return
	}
	s, err := a.sorters.Update(r.Context(), in.apply(stored))
	if err != nil {
		a.sorterFail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toSorterDTO(s))
}

func (a *API) sorterDelete(w http.ResponseWriter, r *http.Request) {
	if !a.sorterRepo(w) {
		return
	}
	if err := a.sorters.Delete(r.Context(), r.PathValue("id")); err != nil {
		a.sorterFail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) sorterOrder(w http.ResponseWriter, r *http.Request) {
	if !a.sorterRepo(w) {
		return
	}
	var in struct {
		IDs []string `json:"ids"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if err := a.sorters.Reorder(r.Context(), in.IDs); err != nil {
		a.sorterFail(w, err)
		return
	}
	a.sorterList(w, r)
}

type sorterPreviewIn struct {
	// Name is a sample job name.
	Name string `json:"name"`
	// Category is the sample job's category; "" is the default category.
	Category string `json:"category"`
	// ViaAPI previews a job another tool added through an API.
	ViaAPI bool `json:"via_api"`
	// Format, when set, previews that format alone (a sorter being edited) instead of the saved sorters.
	Format         *string `json:"format"`
	MultipartLabel string  `json:"multipart_label"`
}

type sorterSkipDTO struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Reason string `json:"reason"` // disabled, category, type or api
}

type sorterPreviewDTO struct {
	// Kind is how the name was read: tv, date, movie or unknown.
	Kind         string `json:"kind"`
	Title        string `json:"title"`
	Season       int    `json:"season"`
	Episodes     []int  `json:"episodes"`
	Year         int    `json:"year"`
	Resolution   string `json:"resolution"`
	EpisodeTitle string `json:"episode_title"`
	SeasonPack   bool   `json:"season_pack"`
	// Matched is the sorter that takes the name, null when none does or a format was given.
	Matched *sorterSkipDTO `json:"matched"`
	// Skipped are the sorters tried before it and why each did not take the name.
	Skipped []sorterSkipDTO `json:"skipped"`
	// Path is the sorted path below the category's folder, "" when nothing sorts the name. It
	// ends in "/" when only folders are sorted and in ".ext" when the largest file is renamed.
	Path         string `json:"path"`
	RenamesFiles bool   `json:"renames_files"`
}

// sorterPreview serves POST /api/v1/sorters/preview: the path a sample job name would be
// sorted to and the sorter that took it. It writes nothing.
func (a *API) sorterPreview(w http.ResponseWriter, r *http.Request) {
	if !a.sorterRepo(w) {
		return
	}
	var in sorterPreviewIn
	if !decodeBody(w, r, &in) {
		return
	}
	if strings.TrimSpace(in.Name) == "" {
		writeFieldErr(w, "invalid name", "enter a job name to try", "name")
		return
	}
	n := sorting.NewName(in.Name)
	out := sorterPreviewDTO{Kind: n.Kind, Title: n.Title, Season: n.Season, Episodes: n.Episodes, Year: n.Year, Resolution: n.Resolution,
		EpisodeTitle: n.EpisodeTitle, SeasonPack: n.SeasonPack, Skipped: []sorterSkipDTO{}}
	if out.Episodes == nil {
		out.Episodes = []int{}
	}
	format, label := "", in.MultipartLabel
	if in.Format != nil {
		format = strings.TrimSpace(*in.Format)
	} else {
		list, err := a.sorters.List(r.Context())
		if err != nil {
			a.sorterFail(w, err)
			return
		}
		j := sorting.Job{Name: in.Name, Category: in.Category, ViaAPI: in.ViaAPI}
		for _, s := range list {
			if why := s.Applies(j, n.Kind); why != sorting.SkipNone {
				out.Skipped = append(out.Skipped, sorterSkipDTO{ID: s.ID, Name: s.Name, Reason: string(why)})
				continue
			}
			out.Matched = &sorterSkipDTO{ID: s.ID, Name: s.Name}
			format, label = s.Format, s.MultipartLabel
			break
		}
	}
	if format != "" {
		out.Path, out.RenamesFiles = sorting.PreviewPath(format, label, n)
	}
	writeJSON(w, http.StatusOK, out)
}
