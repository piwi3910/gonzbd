package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/owner"
)

func (a *API) categoryRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/categories", a.listCategories)
	h("GET /api/v1/categories/{name}", a.getCategory)
	h("PUT /api/v1/categories/{name}", a.putCategory)
	h("DELETE /api/v1/categories/{name}", a.deleteCategory)
}

// repo returns the category repository, or answers 501 when there is none.
func (a *API) categoryRepo(w http.ResponseWriter) *categories.Repo {
	r := a.intake.Categories()
	if r == nil {
		writeErr(w, http.StatusNotImplemented, "categories are not available", "")
	}
	return r
}

func (a *API) listCategories(w http.ResponseWriter, r *http.Request) {
	repo := a.categoryRepo(w)
	if repo == nil {
		return
	}
	cs, err := repo.List(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	if _, scoped := owner.Scope(r.Context()); scoped {
		// A user sees the categories it may add to, by name: the folders and the rest are the admin's.
		var mine []categories.Category
		for _, c := range cs {
			label := c.Name
			if label == categories.Default {
				label = ""
			}
			if a.intake.CheckCategory(r.Context(), label) == nil {
				mine = append(mine, categories.Category{Name: c.Name, PostProcess: c.PostProcess, MatchPatterns: []string{}, Aliases: []string{}})
			}
		}
		cs = mine
		if cs == nil {
			cs = []categories.Category{}
		}
	}
	writeJSON(w, http.StatusOK, struct {
		Categories []categories.Category `json:"categories"`
	}{cs})
}

func (a *API) getCategory(w http.ResponseWriter, r *http.Request) {
	repo := a.categoryRepo(w)
	if repo == nil {
		return
	}
	c, err := repo.Get(r.Context(), r.PathValue("name"))
	if err != nil {
		a.categoryFail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// categoryFail maps category errors to responses.
func (a *API) categoryFail(w http.ResponseWriter, err error) {
	var in *intake.InputError
	switch {
	case errors.Is(err, categories.ErrNotFound):
		writeErr(w, http.StatusNotFound, "category not found", "")
	case errors.Is(err, categories.ErrInvalid):
		writeErr(w, http.StatusBadRequest, "invalid category", err.Error())
	case errors.As(err, &in):
		field := ""
		if in.Title == "invalid destination" {
			field = "dir"
		}
		writeFieldErr(w, in.Title, in.Detail, field)
	default:
		a.fail(w, err)
	}
}

// putCategory creates or replaces the category named in the path.
func (a *API) putCategory(w http.ResponseWriter, r *http.Request) {
	repo := a.categoryRepo(w)
	if repo == nil {
		return
	}
	var body struct {
		Dir              string               `json:"dir"`
		Priority         int                  `json:"priority"`
		PostProcess      *int                 `json:"post_process"`
		SpeedCap         *int64               `json:"speed_cap"`
		DirectUnpack     nullableBool         `json:"direct_unpack"`
		Deobfuscate      nullableBool         `json:"deobfuscate"`
		RemoveSamples    nullableBool         `json:"remove_samples"`
		HardLink         nullableBool         `json:"hardlink"`
		MatchPatterns    *[]string            `json:"match_patterns"`
		Aliases          *[]string            `json:"aliases"`
		StartBeforeLower *bool                `json:"start_before_lower"`
		EncryptedAction  *string              `json:"encrypted_action"`
		DuplicateAction  *string              `json:"duplicate_action"`
		DebridAccount    *string              `json:"debrid_account"`
		TorboxUsenet     *string              `json:"torbox_usenet"`
		TorboxAccount    *string              `json:"torbox_account"`
		DebridRoutes     *[]string            `json:"debrid_routes"`
		DebridUnknown    *[]string            `json:"debrid_unknown_routes"`
		DebridAccounts   *[]string            `json:"debrid_accounts"`
		SeedRatio        nullableNum[float64] `json:"seed_ratio"`
		SeedMinutes      nullableNum[int]     `json:"seed_minutes"`
		CrossRetryOff    *bool                `json:"cross_retry_off"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	// A field the body leaves out keeps the stored value of an existing
	// category (the new fields) or takes the default (a new one).
	c := categories.Category{Name: r.PathValue("name"), Dir: body.Dir, Priority: body.Priority, PostProcess: categories.PPUnpackDelete}
	if old, err := repo.Get(r.Context(), c.Name); err == nil {
		c.SpeedCap, c.DirectUnpack, c.MatchPatterns, c.StartBeforeLower = old.SpeedCap, old.DirectUnpack, old.MatchPatterns, old.StartBeforeLower
		c.Deobfuscate, c.RemoveSamples, c.HardLink = old.Deobfuscate, old.RemoveSamples, old.HardLink
		c.EncryptedAction, c.DuplicateAction, c.DebridAccount, c.DebridAccounts = old.EncryptedAction, old.DuplicateAction, old.DebridAccount, old.DebridAccounts
		c.Aliases = old.Aliases
		c.TorboxUsenet, c.TorboxAccount = old.TorboxUsenet, old.TorboxAccount
		c.DebridRoutes, c.DebridUnknownRoutes = old.DebridRoutes, old.DebridUnknownRoutes
		c.SeedRatio, c.SeedMinutes = old.SeedRatio, old.SeedMinutes
		c.CrossRetryOff = old.CrossRetryOff
	}
	if body.CrossRetryOff != nil {
		c.CrossRetryOff = *body.CrossRetryOff
	}
	if body.SeedRatio.set {
		c.SeedRatio = body.SeedRatio.v
	}
	if body.SeedMinutes.set {
		c.SeedMinutes = body.SeedMinutes.v
	}
	if body.PostProcess != nil {
		c.PostProcess = *body.PostProcess
	}
	if body.SpeedCap != nil {
		c.SpeedCap = *body.SpeedCap
	}
	if body.DirectUnpack.set {
		c.DirectUnpack = body.DirectUnpack.v
	}
	if body.Deobfuscate.set {
		c.Deobfuscate = body.Deobfuscate.v
	}
	if body.RemoveSamples.set {
		c.RemoveSamples = body.RemoveSamples.v
	}
	if body.HardLink.set {
		c.HardLink = body.HardLink.v
	}
	if body.MatchPatterns != nil {
		c.MatchPatterns = *body.MatchPatterns
	}
	if body.Aliases != nil {
		c.Aliases = *body.Aliases
	}
	if body.StartBeforeLower != nil {
		c.StartBeforeLower = *body.StartBeforeLower
	}
	if body.EncryptedAction != nil {
		c.EncryptedAction = *body.EncryptedAction
	}
	if body.DuplicateAction != nil {
		c.DuplicateAction = *body.DuplicateAction
	}
	// debrid_accounts (GONZBD-295) is the group in priority order and wins over debrid_account, which
	// older clients send: it names one account, "" or "none".
	switch {
	case body.DebridAccounts != nil:
		c.DebridAccounts = *body.DebridAccounts
		if len(c.DebridAccounts) == 0 && body.DebridAccount == nil {
			c.DebridAccount = ""
		}
		for _, id := range c.DebridAccounts {
			if err := a.checkDebridRoute(r.Context(), id); err != nil {
				writeFieldErr(w, "unknown debrid account", err.Error(), "debrid_accounts")
				return
			}
		}
		if body.DebridAccount != nil && len(c.DebridAccounts) == 0 {
			c.DebridAccount = *body.DebridAccount
		}
	case body.DebridAccount != nil:
		c.DebridAccount, c.DebridAccounts = *body.DebridAccount, nil
		if err := a.checkDebridRoute(r.Context(), c.DebridAccount); err != nil {
			writeFieldErr(w, "unknown debrid account", err.Error(), "debrid_account")
			return
		}
	}
	if body.TorboxUsenet != nil {
		c.TorboxUsenet = *body.TorboxUsenet
	}
	if body.TorboxAccount != nil {
		c.TorboxAccount = *body.TorboxAccount
		if err := a.checkTorboxAccount(r.Context(), c.TorboxAccount); err != nil {
			writeFieldErr(w, "unknown TorBox account", err.Error(), "torbox_account")
			return
		}
	}
	if body.DebridRoutes != nil {
		c.DebridRoutes = *body.DebridRoutes
	}
	if body.DebridUnknown != nil {
		c.DebridUnknownRoutes = *body.DebridUnknown
	}
	if err := a.intake.ValidateCategory(c); err != nil {
		a.categoryFail(w, err)
		return
	}
	if body.HardLink.set && c.HardLink != nil && *c.HardLink {
		if err := a.hardLinkRefusal(c.Dir); err != nil {
			writeFieldErr(w, "hard links are not possible", err.Error(), "hardlink")
			return
		}
	}
	if err := repo.Put(r.Context(), c); err != nil {
		a.categoryFail(w, err)
		return
	}
	got, err := repo.Get(r.Context(), c.Name)
	if err != nil {
		a.categoryFail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

// deleteCategory removes a category. While queued or active jobs use it the
// call is refused (409) unless ?reassign=<other category> names where they
// go; "*" is the default category.
func (a *API) deleteCategory(w http.ResponseWriter, r *http.Request) {
	repo := a.categoryRepo(w)
	if repo == nil {
		return
	}
	ctx := r.Context()
	c, err := repo.Get(ctx, r.PathValue("name"))
	if err != nil {
		a.categoryFail(w, err)
		return
	}
	if c.Name == categories.Default {
		writeErr(w, http.StatusBadRequest, "invalid category", "the default category cannot be deleted")
		return
	}
	inUse, err := a.jobs.Count(ctx, job.ListFilter{States: job.QueueStates, Category: c.Name})
	if err != nil {
		a.fail(w, err)
		return
	}
	moved := 0
	if to := r.URL.Query().Get("reassign"); to != "" {
		target, err := repo.Get(ctx, to)
		if err != nil {
			if errors.Is(err, categories.ErrNotFound) {
				writeErr(w, http.StatusBadRequest, "invalid reassign", "category "+strconv.Quote(to)+" does not exist")
				return
			}
			a.categoryFail(w, err)
			return
		}
		if target.Name == c.Name {
			writeErr(w, http.StatusBadRequest, "invalid reassign", "cannot reassign a category to itself")
			return
		}
		dir, err := a.intake.CategoryDir(target.Dir)
		if err != nil {
			a.categoryFail(w, &intake.InputError{Title: "invalid reassign", Detail: err.Error()})
			return
		}
		label := target.Name
		if label == categories.Default {
			label = ""
		}
		if moved, err = a.jobs.ReassignCategory(ctx, c.Name, label, dir, target.PostProcess); err != nil {
			a.fail(w, err)
			return
		}
	} else if inUse > 0 {
		writeErr(w, http.StatusConflict, "category in use",
			strconv.Itoa(inUse)+" queued or active jobs use it; retry with ?reassign=<other category> to move them first")
		return
	}
	if err := repo.Delete(ctx, c.Name); err != nil {
		a.categoryFail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Deleted    string `json:"deleted"`
		Reassigned int    `json:"reassigned"`
	}{c.Name, moved})
}
