package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/debrid"
)

// Debrid accounts (GONZBD-227): the API token of a debrid service. The API shows the token masked
// and keeps the stored one when a client sends the mask back; masking is not encryption. A test
// calls the service's own "who am I" endpoint with the token.

func (a *API) debridRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/settings/debrid-accounts", a.listDebridAccounts)
	h("POST /api/v1/settings/debrid-accounts", a.createDebridAccount)
	h("POST /api/v1/settings/debrid-accounts/test", a.testDebridAccount)
	h("PUT /api/v1/settings/debrid-accounts/{id}", a.updateDebridAccount)
	h("DELETE /api/v1/settings/debrid-accounts/{id}", a.deleteDebridAccount)
}

type debridAccountDTO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Service   string `json:"service"`
	Token     string `json:"token"` // always the mask
	CreatedAt string `json:"created_at"`
}

type debridServiceDTO struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type debridAccountsResponse struct {
	Accounts []debridAccountDTO `json:"accounts"`
	Services []debridServiceDTO `json:"services"`
}

func toDebridDTO(acc debrid.Account) debridAccountDTO {
	return debridAccountDTO{ID: acc.ID, Name: acc.Name, Service: string(acc.Service), Token: debrid.Masked, CreatedAt: acc.CreatedAt.UTC().Format(time.RFC3339)}
}

func (a *API) debridStore(w http.ResponseWriter) *debrid.Accounts {
	if a.debrid == nil {
		writeErr(w, http.StatusNotImplemented, "debrid services are not available", "")
		return nil
	}
	return a.debrid.Accounts()
}

func (a *API) listDebridAccounts(w http.ResponseWriter, r *http.Request) {
	resp := debridAccountsResponse{Accounts: []debridAccountDTO{}, Services: []debridServiceDTO{}}
	for _, s := range debrid.Services {
		resp.Services = append(resp.Services, debridServiceDTO{ID: string(s), Label: s.Label()})
	}
	if a.debrid != nil {
		list, err := a.debrid.Accounts().List(r.Context())
		if err != nil {
			a.fail(w, err)
			return
		}
		for _, acc := range list {
			resp.Accounts = append(resp.Accounts, toDebridDTO(acc))
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

type debridAccountBody struct {
	Name    string `json:"name"`
	Service string `json:"service"`
	Token   string `json:"token"`
}

func (a *API) readDebridBody(w http.ResponseWriter, r *http.Request) (debridAccountBody, bool) {
	var body debridAccountBody
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return body, false
	}
	return body, true
}

func (a *API) debridFail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, debrid.ErrInvalid):
		writeFieldErr(w, "invalid debrid account", err.Error(), "token")
	case errors.Is(err, debrid.ErrExists):
		writeFieldErr(w, "name already used", "an account of that name exists", "name")
	case errors.Is(err, debrid.ErrAccountNotFound):
		writeErr(w, http.StatusNotFound, "debrid account not found", "")
	default:
		a.fail(w, err)
	}
}

func (a *API) createDebridAccount(w http.ResponseWriter, r *http.Request) {
	store := a.debridStore(w)
	if store == nil {
		return
	}
	body, ok := a.readDebridBody(w, r)
	if !ok {
		return
	}
	acc, err := store.Create(r.Context(), debrid.Account{Name: body.Name, Service: debrid.Service(body.Service), Token: body.Token})
	if err != nil {
		a.debridFail(w, err)
		return
	}
	a.note(r, "settings.debrid_account", "settings", "info", "Debrid account added", acc.Service.Label()+": "+acc.Name)
	writeJSON(w, http.StatusCreated, toDebridDTO(acc))
}

func (a *API) updateDebridAccount(w http.ResponseWriter, r *http.Request) {
	store := a.debridStore(w)
	if store == nil {
		return
	}
	body, ok := a.readDebridBody(w, r)
	if !ok {
		return
	}
	acc, err := store.Update(r.Context(), r.PathValue("id"), debrid.Account{Name: body.Name, Service: debrid.Service(body.Service), Token: body.Token})
	if err != nil {
		a.debridFail(w, err)
		return
	}
	a.probes.forget("debrid:" + acc.ID)
	a.note(r, "settings.debrid_account", "settings", "info", "Debrid account changed", acc.Service.Label()+": "+acc.Name)
	writeJSON(w, http.StatusOK, toDebridDTO(acc))
}

func (a *API) deleteDebridAccount(w http.ResponseWriter, r *http.Request) {
	store := a.debridStore(w)
	if store == nil {
		return
	}
	acc, err := store.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.debridFail(w, err)
		return
	}
	if _, err := store.Delete(r.Context(), acc.ID); err != nil {
		a.fail(w, err)
		return
	}
	a.probes.forget("debrid:" + acc.ID)
	a.note(r, "settings.debrid_account", "settings", "info", "Debrid account removed", acc.Service.Label()+": "+acc.Name)
	w.WriteHeader(http.StatusNoContent)
}

type debridTestBody struct {
	ID      string `json:"id"`
	Service string `json:"service"`
	Token   string `json:"token"`
}

type debridTestResponse struct {
	OK       bool    `json:"ok"`
	Username string  `json:"username,omitempty"`
	Premium  bool    `json:"premium"`
	Expires  *string `json:"expires_at,omitempty"`
	Error    string  `json:"error,omitempty"`
}

// testDebridAccount checks a token: the one of a stored account (id; a token of the mask or none uses
// the stored one) or a service and token from a form that is not saved yet. A refused token or a
// service that is down is an answer with ok false, not an error of this call.
func (a *API) testDebridAccount(w http.ResponseWriter, r *http.Request) {
	store := a.debridStore(w)
	if store == nil {
		return
	}
	var body debridTestBody
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	acc := debrid.Account{Name: "test", Service: debrid.Service(body.Service), Token: body.Token}
	// The result is remembered for the stored account only when it is the stored token that was tried.
	storedToken := false
	if body.ID != "" {
		stored, err := store.Get(r.Context(), body.ID)
		if err != nil {
			a.debridFail(w, err)
			return
		}
		if acc.Service == "" {
			acc.Service = stored.Service
		}
		if acc.Token == "" || acc.Token == debrid.Masked {
			acc.Token = stored.Token
			storedToken = acc.Service == stored.Service
		}
	}
	acc, err := acc.Check()
	if err != nil {
		a.debridFail(w, err)
		return
	}
	cl, err := a.debrid.For(acc)
	if err != nil {
		a.debridFail(w, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	info, err := cl.Verify(ctx)
	if storedToken && (err == nil || errors.Is(err, debrid.ErrAuth)) {
		// A service that is down says nothing about the token, so only an answer is remembered.
		a.probes.record("debrid:"+body.ID, err == nil)
	}
	if err != nil {
		msg := err.Error()
		if errors.Is(err, debrid.ErrAuth) {
			msg = acc.Service.Label() + " refused the API token"
		}
		writeJSON(w, http.StatusOK, debridTestResponse{Error: msg})
		return
	}
	resp := debridTestResponse{OK: true, Username: info.Username, Premium: info.Premium}
	if !info.Expires.IsZero() {
		e := info.Expires.UTC().Format(time.RFC3339)
		resp.Expires = &e
	}
	writeJSON(w, http.StatusOK, resp)
}

// checkDebridRoute validates the value of a category's debrid_account: empty, "none" or the id of an
// account.
func (a *API) checkDebridRoute(ctx context.Context, id string) error {
	if id == "" || id == categories.DebridNone {
		return nil
	}
	if a.debrid == nil {
		return errors.New("no debrid accounts are available")
	}
	if _, err := a.debrid.Accounts().Get(ctx, id); err != nil {
		return errors.New("no such debrid account")
	}
	return nil
}

// checkTorboxAccount accepts "" (the category picks one) or the id of a TorBox account: only TorBox has
// a Usenet downloader (GONZBD-296).
func (a *API) checkTorboxAccount(ctx context.Context, id string) error {
	if id == "" {
		return nil
	}
	if a.debrid == nil {
		return errors.New("no debrid accounts are available")
	}
	acc, err := a.debrid.Accounts().Get(ctx, id)
	if err != nil {
		return errors.New("no such debrid account")
	}
	if acc.Service != debrid.TorBox {
		return errors.New("only a TorBox account has a Usenet downloader")
	}
	return nil
}
