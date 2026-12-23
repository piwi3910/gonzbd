package api

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/piwi3910/gonzbd/internal/categories"
)

// nullableBool is a JSON boolean that tells "absent" from null and from a value:
// set is true when the key was present, v is nil for null.
type nullableBool struct {
	set bool
	v   *bool
}

func (o *nullableBool) UnmarshalJSON(b []byte) error {
	o.set = true
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		o.v = nil
		return nil
	}
	var v bool
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	o.v = &v
	return nil
}

// nullableNum is a number that may be null: the field was sent (set) and is either a value or null.
type nullableNum[T float64 | int] struct {
	set bool
	v   *T
}

func (o *nullableNum[T]) UnmarshalJSON(b []byte) error {
	o.set = true
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		o.v = nil
		return nil
	}
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	o.v = &v
	return nil
}

func (a *API) categoryOrderRoutes(h func(string, http.HandlerFunc)) {
	h("POST /api/v1/categories/reorder", a.reorderCategories)
}

// reorderCategories sets the order of the categories (drag to reorder in
// Settings). The order decides which category's match names win and where
// start_before_lower jobs stand.
func (a *API) reorderCategories(w http.ResponseWriter, r *http.Request) {
	repo := a.categoryRepo(w)
	if repo == nil {
		return
	}
	var body struct {
		Order []string `json:"order"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	if err := repo.Reorder(r.Context(), body.Order); err != nil {
		a.categoryFail(w, err)
		return
	}
	cs, err := repo.List(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Categories []categories.Category `json:"categories"`
	}{cs})
}
