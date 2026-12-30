package api

// HTTPS from a Let's Encrypt certificate, Settings -> Network (GONZBD-350).

import (
	"context"
	"net/http"

	"github.com/piwi3910/gonzo/internal/acmetls"
	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/settings"
)

func (a *API) acmeRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/settings/network/acme", a.getACME)
	h("PUT /api/v1/settings/network/acme", a.putACME)
}

// acmeDTO is the setting and where getting the certificate stands. It never holds a key: those stay in
// files under the state directory.
type acmeDTO struct {
	Enabled         bool     `json:"enabled"`
	Domains         []string `json:"domains"`
	Email           string   `json:"email"`
	Directory       string   `json:"directory"`
	AcceptTerms     bool     `json:"accept_terms"`
	HTTPSListen     string   `json:"https_listen"`
	ChallengeListen string   `json:"challenge_listen"`
	// Challenge is http-01 (the default) or dns-01 (GONZBD-351); the DNS fields apply to dns-01 only.
	Challenge       string `json:"challenge"`
	DNSProvider     string `json:"dns_provider"`
	DNSZone         string `json:"dns_zone"`
	DNSServer       string `json:"dns_server"`
	DNSKeyName      string `json:"dns_key_name"`
	DNSKeyAlgorithm string `json:"dns_key_algorithm"`
	// DNSSecret is the provider credential, never its value: acmeMasked when one is stored, empty when not.
	DNSSecret string `json:"dns_secret"`
	// DirectoryURL is the ACME directory the setting resolves to.
	DirectoryURL string `json:"directory_url"`
	// Status is the state of the certificate; code and params, never a sentence.
	Status acmetls.Status `json:"status"`
}

// acmeMasked is what the API shows for a stored DNS credential, and what a client sends back to keep it.
const acmeMasked = "********"

func (a *API) acmeConfig(ctx context.Context) (acmetls.Config, error) {
	if a.settings == nil {
		return acmetls.Config{}.Normalize(), nil
	}
	raw, err := a.settings.String(ctx, settings.KeyACME, "")
	if err != nil {
		return acmetls.Config{}.Normalize(), err
	}
	c, err := acmetls.Unmarshal(raw)
	if err != nil {
		return acmetls.Config{}.Normalize(), nil // an unreadable value is treated as never saved
	}
	if c.DNSSecret, err = a.settings.String(ctx, settings.KeyACMEDNSSecret, ""); err != nil {
		return acmetls.Config{}.Normalize(), err
	}
	return c, nil
}

func (a *API) acmeView(c acmetls.Config) acmeDTO {
	d := acmeDTO{
		Enabled: c.Enabled, Domains: c.Domains, Email: c.Email, Directory: c.Directory, AcceptTerms: c.AcceptTerms,
		HTTPSListen: c.HTTPSListen, ChallengeListen: c.ChallengeListen, DirectoryURL: c.DirectoryURL(),
		Challenge: c.Challenge, DNSProvider: c.DNSProvider, DNSZone: c.DNSZone, DNSServer: c.DNSServer,
		DNSKeyName: c.DNSKeyName, DNSKeyAlgorithm: c.DNSKeyAlgorithm,
		Status: acmetls.Status{State: "off", Domains: []string{}},
	}
	if c.DNSSecret != "" {
		d.DNSSecret = acmeMasked
	}
	if d.Domains == nil {
		d.Domains = []string{}
	}
	if a.acme != nil {
		d.Status = a.acme.Status()
	}
	return d
}

func (a *API) getACME(w http.ResponseWriter, r *http.Request) {
	c, err := a.acmeConfig(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a.acmeView(c))
}

func (a *API) putACME(w http.ResponseWriter, r *http.Request) {
	if a.settings == nil || a.acme == nil {
		writeErr(w, http.StatusNotImplemented, "HTTPS certificates are not available", "")
		return
	}
	var body struct {
		Enabled         *bool     `json:"enabled"`
		Domains         *[]string `json:"domains"`
		Email           *string   `json:"email"`
		Directory       *string   `json:"directory"`
		AcceptTerms     *bool     `json:"accept_terms"`
		HTTPSListen     *string   `json:"https_listen"`
		ChallengeListen *string   `json:"challenge_listen"`
		Challenge       *string   `json:"challenge"`
		DNSProvider     *string   `json:"dns_provider"`
		DNSZone         *string   `json:"dns_zone"`
		DNSServer       *string   `json:"dns_server"`
		DNSKeyName      *string   `json:"dns_key_name"`
		DNSKeyAlgorithm *string   `json:"dns_key_algorithm"`
		// DNSSecret: absent or the mask keeps the stored credential, empty removes it.
		DNSSecret *string `json:"dns_secret"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	ctx := r.Context()
	c, err := a.acmeConfig(ctx)
	if err != nil {
		a.fail(w, err)
		return
	}
	if body.Enabled != nil {
		c.Enabled = *body.Enabled
	}
	if body.Domains != nil {
		c.Domains = *body.Domains
	}
	if body.Email != nil {
		c.Email = *body.Email
	}
	if body.Directory != nil {
		c.Directory = *body.Directory
	}
	if body.AcceptTerms != nil {
		c.AcceptTerms = *body.AcceptTerms
	}
	if body.HTTPSListen != nil {
		c.HTTPSListen = *body.HTTPSListen
	}
	if body.ChallengeListen != nil {
		c.ChallengeListen = *body.ChallengeListen
	}
	for _, f := range []struct {
		in  *string
		out *string
	}{
		{body.Challenge, &c.Challenge}, {body.DNSProvider, &c.DNSProvider}, {body.DNSZone, &c.DNSZone},
		{body.DNSServer, &c.DNSServer}, {body.DNSKeyName, &c.DNSKeyName}, {body.DNSKeyAlgorithm, &c.DNSKeyAlgorithm},
	} {
		if f.in != nil {
			*f.out = *f.in
		}
	}
	if body.DNSSecret != nil && *body.DNSSecret != acmeMasked {
		c.DNSSecret = *body.DNSSecret
	}
	c = c.Normalize()
	if fe := c.Validate(); fe != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: fe.Msg, Detail: fe.Detail, Field: fe.Field, Reason: fe.Code})
		return
	}
	if err := a.settings.Set(ctx, settings.KeyACME, acmetls.Marshal(c)); err != nil {
		a.fail(w, err)
		return
	}
	if err := a.settings.Set(ctx, settings.KeyACMEDNSSecret, c.DNSSecret); err != nil {
		a.fail(w, err)
		return
	}
	a.acme.Apply(c) // starts or stops the listeners and the renewal at once
	a.note(r, "settings.network.acme", activity.SourceSettings, activity.LevelInfo, "HTTPS certificate settings changed", "")
	writeJSON(w, http.StatusOK, a.acmeView(c))
}
