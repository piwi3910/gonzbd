package sabimport

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/lazyre"
	"github.com/piwi3910/gonzbd/internal/sorting"
)

// AreaSorter marks the items of a sorter in the mapping table.
const AreaSorter = "sorter"

// SorterPlan is one SABnzbd sorter as it would be imported (GONZBD-191), read from a
// [[name]] section of [sorters] (sabnzbd/config.py, ConfigSorter: order, min_size,
// multipart_label, sort_string, sort_cats, sort_type, is_active).
type SorterPlan struct {
	Key            string   `json:"key"` // the section name; the id used in choices
	Name           string   `json:"name"`
	Format         string   `json:"format"`
	Categories     []string `json:"categories"`
	Types          []string `json:"types"`
	MinSize        int64    `json:"min_size"`
	MultipartLabel string   `json:"multipart_label"`
	Enabled        bool     `json:"enabled"`
	// NotImported lists, one line each, what of the sorter has no counterpart, with the reason.
	NotImported []string `json:"not_imported"`
	Selected    bool     `json:"selected"`
	// Status is ItemNew, or ItemDuplicate when a sorter of this name is here.
	Status       string `json:"status"`
	ExistingName string `json:"existing_name,omitempty"`
	// Importable is false for a sorter the file holds but this app cannot run; Problem says why.
	Importable bool   `json:"importable"`
	Problem    string `json:"problem,omitempty"`

	order, idx int
}

// sabSortTypes are SABnzbd's GUESSIT_SORT_TYPES: 0 all, 1 tv, 2 date, 3 movie, 4 unknown.
var sabSortTypes = map[int]string{1: intake.KindTV, 2: intake.KindDate, 3: intake.KindMovie, 4: intake.KindUnknown}

// reGuessitToken is a %GI<property> token, which reads any property guessit found.
var reGuessitToken = lazyre.New(`%G[._]?I<\w+>`)

// sorters maps the [sorters] section.
func (b *builder) sorters(sec *Section) {
	if sec == nil {
		return
	}
	var plans []SorterPlan
	for i, c := range sec.Children {
		if p, ok := b.sorter(c); ok {
			p.idx = i
			plans = append(plans, p)
		}
	}
	sort.SliceStable(plans, func(i, j int) bool {
		if plans[i].order != plans[j].order {
			return plans[i].order < plans[j].order
		}
		return plans[i].idx < plans[j].idx
	})
	have := map[string]string{}
	for _, n := range b.cur.SorterNames {
		have[strings.ToLower(n)] = n
	}
	for _, p := range plans {
		p.Status, p.Selected = ItemNew, p.Importable
		if n, ok := have[strings.ToLower(p.Name)]; ok {
			p.Status, p.Selected, p.ExistingName = ItemDuplicate, false, n
		}
		b.p.Sorters = append(b.p.Sorters, p)
	}
}

func (b *builder) sorter(c *Section) (SorterPlan, bool) {
	get := func(k string) string { v, _ := c.Get(k); return strings.TrimSpace(v) }
	p := SorterPlan{Key: c.Name, Name: c.Name, Format: get("sort_string"), MultipartLabel: c.Values["multipart_label"].Str,
		Categories: []string{}, Types: []string{}, NotImported: []string{}, Importable: true}
	note := func(setting, reason string) {
		p.NotImported = append(p.NotImported, setting+": "+reason)
	}
	refuse := func(setting, value, reason string) {
		p.Importable, p.Problem = false, reason
		b.item(AreaSorter, c.Name, setting, StatusUnsupported, value, "", reason)
	}
	p.Enabled = boolOr(get("is_active"), false)
	p.order = intOr(get("order"), 0)

	switch f := p.Format; {
	case f == "":
		refuse("sort_string", "", "the sorter has no format")
	case strings.HasPrefix(f, "/") || strings.HasPrefix(f, `\`) || (len(f) > 1 && f[1] == ':'):
		refuse("sort_string", f, "an absolute format can lead outside the complete folder; sorted paths stay inside the category's folder here")
	case reGuessitToken.MatchString(f):
		refuse("sort_string", f, "the %GI<property> tokens read any property SABnzbd's name parser finds; they have no counterpart here")
	case len(f) > sorting.MaxFormatLength:
		refuse("sort_string", "", "the format is too long")
	default:
		b.item(AreaSorter, c.Name, "sort_string", StatusSupported, f, "sorter format", "")
	}
	if len(p.MultipartLabel) > sorting.MaxLabelLength || strings.ContainsAny(p.MultipartLabel, "/\\") {
		note("multipart_label", "the label is not usable here and is left empty")
		p.MultipartLabel = ""
	}
	// min_size is "50M"; -1 renames files of every size, which is 0 here.
	p.MinSize = sorting.DefaultMinSize
	if v, ok := c.Values["min_size"]; ok {
		s := strings.TrimSpace(v.Str)
		if n, ok := sabSize(s); ok {
			p.MinSize = n
		} else if s == "-1" || s == "0" {
			p.MinSize = 0
		} else if s != "" {
			note("min_size", fmt.Sprintf("%q cannot be read; the default of 50 MB is used", s))
		}
	}
	p.Categories = listOf(c.Values["sort_cats"], false)
	if len(p.Categories) == 0 {
		// SABnzbd never applies a sorter without categories; here that list means every category.
		p.Enabled = false
		note("sort_cats", "the sorter has no categories, so it never applied in SABnzbd; it is switched off here, because no category means every category")
		b.item(AreaSorter, c.Name, "sort_cats", StatusChanged, "", "switched off", "no category means every category here, so the sorter is imported switched off")
	} else {
		b.item(AreaSorter, c.Name, "sort_cats", StatusSupported, strings.Join(p.Categories, ", "), "categories", "")
	}
	for _, t := range listOf(c.Values["sort_type"], false) {
		n, err := strconv.Atoi(t)
		if err != nil {
			note("sort_type", fmt.Sprintf("the type %q is unknown", t))
			continue
		}
		if n == 0 {
			p.Types = nil // "all" wins over the others
			break
		}
		if k, ok := sabSortTypes[n]; ok {
			p.Types = append(p.Types, k)
		} else {
			note("sort_type", fmt.Sprintf("the type %d is unknown", n))
		}
	}
	if p.Types == nil {
		p.Types = []string{}
	}
	b.item(AreaSorter, c.Name, "sort_type", StatusSupported, strings.Join(p.Types, ", "), "types", "")
	note("jobs from other apps", "SABnzbd sorted every job; here a sorter leaves jobs added through an API alone unless you tick \"Also sort jobs added through the API\" on it")
	b.item(AreaSorter, c.Name, "api jobs", StatusChanged, "sorts every job", "skips jobs added through an API",
		"turn on \"Also sort jobs added through the API\" on the sorter to sort those too")
	if p.Importable {
		s := sorting.Sorter{Name: p.Name, Format: p.Format, Categories: p.Categories, Types: p.Types, MinSize: p.MinSize, MultipartLabel: p.MultipartLabel}
		if fe := s.Validate(); fe != nil {
			refuse(fe.Field, p.Format, fe.Detail)
		}
	}
	return p, true
}

// applySorters stores the selected sorters after the ones here, in the order of the file, and
// returns their ids for a rollback.
func applySorters(ctx context.Context, tx *sql.Tx, plans []SorterPlan, sel map[string]bool, res *ApplyResult) ([]string, error) {
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM sorters`).Scan(&count); err != nil {
		return nil, err
	}
	var next int
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(position), -1) + 1 FROM sorters`).Scan(&next); err != nil {
		return nil, err
	}
	have := map[string]bool{}
	rows, err := tx.QueryContext(ctx, `SELECT name FROM sorters`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			_ = rows.Close()
			return nil, err
		}
		have[strings.ToLower(n)] = true
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	var ids []string
	for _, p := range plans {
		switch {
		case !sel[p.Key]:
			res.Sorters = append(res.Sorters, AppliedItem{Name: p.Name, Action: "skipped", Reason: "not selected"})
			continue
		case !p.Importable:
			res.Sorters = append(res.Sorters, AppliedItem{Name: p.Name, Action: "skipped", Reason: p.Problem})
			continue
		case have[strings.ToLower(p.Name)]:
			res.Sorters = append(res.Sorters, AppliedItem{Name: p.Name, Action: "skipped", Reason: "a sorter with this name is already here"})
			continue
		case count >= sorting.MaxSorters:
			res.Sorters = append(res.Sorters, AppliedItem{Name: p.Name, Action: "skipped", Reason: "the list holds at most 50 sorters"})
			continue
		}
		s := sorting.Sorter{Name: p.Name, Enabled: p.Enabled, Categories: p.Categories, Types: p.Types, MinSize: p.MinSize,
			MultipartLabel: p.MultipartLabel, Format: p.Format}
		id, err := sorting.Insert(ctx, tx, s, next)
		if err != nil {
			return nil, err
		}
		next++
		count++
		have[strings.ToLower(p.Name)] = true
		ids = append(ids, id)
		reason := "Jobs added through an API are not sorted unless you tick Also sort jobs added through the API"
		if !p.Enabled {
			reason = "Imported switched off. " + reason
		}
		res.Sorters = append(res.Sorters, AppliedItem{Name: p.Name, Action: "created", Reason: reason})
	}
	return ids, nil
}

// dropSorters removes sorters an import created.
func dropSorters(ctx context.Context, tx *sql.Tx, ids []string) error {
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, `DELETE FROM sorters WHERE id = ?`, id); err != nil {
			return err
		}
	}
	return nil
}
