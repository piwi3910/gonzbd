package api

// The General, Network and proxy and About panes (GONZBD-154).

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/buildinfo"
	"github.com/piwi3910/gonzo/internal/config"
	"github.com/piwi3910/gonzo/internal/crossretry"
	"github.com/piwi3910/gonzo/internal/geo"
	"github.com/piwi3910/gonzo/internal/netdns"
	"github.com/piwi3910/gonzo/internal/nntp"
	"github.com/piwi3910/gonzo/internal/outbound"
	"github.com/piwi3910/gonzo/internal/schedule"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/tlsverify"
	"github.com/piwi3910/gonzo/internal/update"
)

// Runtime is what the process was started with. The Settings pages store new
// values for it, which apply at the next start; the pages compare the two to
// say so.
type Runtime struct {
	Listen         string
	BaseURL        string
	PublicURL      string
	TrustedProxies []string
	// Provisioned names the settings the environment or the config file
	// set (base_url, public_url, trusted_proxies); a stored value does not
	// replace those.
	Provisioned map[string]bool
}

func (a *API) instanceRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/settings/general", a.getGeneral)
	h("PUT /api/v1/settings/general", a.putGeneral)
	h("GET /api/v1/settings/network", a.getNetwork)
	h("PUT /api/v1/settings/network", a.putNetwork)
	h("GET /api/v1/about", a.getAbout)
	h("PUT /api/v1/settings/updates", a.putUpdates)
}

const maxInstanceName = 60

type generalDTO struct {
	// InstanceName labels this installation in the browser title.
	InstanceName string `json:"instance_name"`
	// TimeZone is the scheduler's IANA zone in force; there is no second
	// one. While UseHost is on it is the host's zone.
	TimeZone string `json:"time_zone"`
	// ChosenTimeZone is the zone chosen by hand; it applies while UseHost is
	// off and is kept while it is on.
	ChosenTimeZone string `json:"chosen_time_zone"`
	// UseHost says Gonzo follows the host's (the container's) time zone.
	UseHost bool `json:"use_host"`
	// HostTimeZone names the host's zone (TZ, else /etc/localtime).
	HostTimeZone string `json:"host_time_zone"`
	// BaseURL is the path prefix Gonzo is served under; it applies at the
	// next start.
	BaseURL string `json:"base_url"`
	// BaseURLRunning is the prefix this process serves under now.
	BaseURLRunning string `json:"base_url_running"`
	// BaseURLProvisioned says GONZO_BASE_URL or the config file sets it, so
	// it cannot be changed here.
	BaseURLProvisioned bool `json:"base_url_provisioned"`
	RestartRequired    bool `json:"restart_required"`
	// StartPausedDefault records a new download paused when its request does not say (the web app,
	// the browser extension and the native API); an explicit start_paused wins. The SABnzbd and
	// qBittorrent APIs, RSS and the watched folder are not affected.
	StartPausedDefault bool `json:"start_paused_default"`
	// AllowUnsignedPlugins lets a plugin package that is not signed by a trusted key be installed
	// or updated; off until set. Plugins installed earlier are not affected (GONZBD-342).
	AllowUnsignedPlugins bool `json:"allow_unsigned_plugins"`
	// CrossProtocolRetry is the switch for trying another protocol when a download fails for good
	// (GONZBD-318), off until turned on.
	CrossProtocolRetry crossretry.Settings `json:"cross_protocol_retry"`
}

func (a *API) general(ctx context.Context) (generalDTO, error) {
	var d generalDTO
	var err error
	if a.settings == nil {
		return d, nil
	}
	if d.InstanceName, err = a.settings.String(ctx, settings.KeyInstanceName, settings.DefaultInstanceName); err != nil {
		return d, err
	}
	if d.BaseURL, err = a.settings.String(ctx, settings.KeyBaseURL, ""); err != nil {
		return d, err
	}
	if d.StartPausedDefault, err = a.settings.StartPausedDefault(ctx); err != nil {
		return d, err
	}
	if d.AllowUnsignedPlugins, err = a.settings.AllowUnsignedPlugins(ctx); err != nil {
		return d, err
	}
	if d.CrossProtocolRetry, err = crossretry.Load(ctx, a.settings); err != nil {
		return d, err
	}
	d.BaseURLRunning, d.BaseURLProvisioned = a.runtime.BaseURL, a.runtime.Provisioned["base_url"]
	if d.BaseURLProvisioned {
		d.BaseURL = d.BaseURLRunning
	}
	d.RestartRequired = d.BaseURL != d.BaseURLRunning
	d.TimeZone = schedule.DefaultZone()
	d.ChosenTimeZone = d.TimeZone
	d.HostTimeZone = schedule.HostZone()
	if a.schedule != nil {
		st, err := a.schedule.State(ctx)
		if err != nil {
			return d, err
		}
		d.TimeZone, d.UseHost = st.Timezone, st.UseHost
		if d.ChosenTimeZone, err = a.schedule.Chosen(ctx); err != nil {
			return d, err
		}
	}
	return d, nil
}

func (a *API) getGeneral(w http.ResponseWriter, r *http.Request) {
	d, err := a.general(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func validInstanceName(s string) bool {
	if utf8.RuneCountInString(s) > maxInstanceName {
		return false
	}
	return !strings.ContainsFunc(s, unicode.IsControl)
}

func (a *API) putGeneral(w http.ResponseWriter, r *http.Request) {
	if a.settings == nil {
		writeErr(w, http.StatusNotImplemented, "settings are not available", "")
		return
	}
	var body struct {
		InstanceName  *string `json:"instance_name"`
		TimeZone      *string `json:"time_zone"`
		UseHost       *bool   `json:"use_host"`
		BaseURL       *string `json:"base_url"`
		StartPaused   *bool   `json:"start_paused_default"`
		AllowUnsigned *bool   `json:"allow_unsigned_plugins"`
		// CrossRetry changes the fields it names and keeps the others.
		CrossRetry *struct {
			Enabled     *bool     `json:"enabled"`
			From        *[]string `json:"from"`
			To          *[]string `json:"to"`
			MaxAttempts *int      `json:"max_attempts"`
			CompatJobs  *bool     `json:"compat_jobs"`
		} `json:"cross_protocol_retry"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	ctx := r.Context()
	var name, base string
	if body.InstanceName != nil {
		name = strings.TrimSpace(*body.InstanceName)
		if !validInstanceName(name) {
			writeFieldErr(w, "invalid instance name", "use up to 60 characters without control characters", "instance_name")
			return
		}
	}
	if body.BaseURL != nil {
		base = strings.TrimSpace(*body.BaseURL)
		if a.runtime.Provisioned["base_url"] {
			writeFieldErr(w, "the base URL is set outside the app", "GONZO_BASE_URL or the config file sets it; change it there", "base_url")
			return
		}
		if err := config.ValidateBaseURL(base); err != nil {
			writeFieldErr(w, "invalid base URL", err.Error(), "base_url")
			return
		}
	}
	var cross crossretry.Settings
	if body.CrossRetry != nil {
		var err error
		if cross, err = crossretry.Load(ctx, a.settings); err != nil {
			a.fail(w, err)
			return
		}
		c := body.CrossRetry
		if c.Enabled != nil {
			cross.Enabled = *c.Enabled
		}
		if c.From != nil {
			cross.From = *c.From
		}
		if c.To != nil {
			cross.To = *c.To
		}
		if c.MaxAttempts != nil {
			cross.MaxAttempts = *c.MaxAttempts
		}
		if c.CompatJobs != nil {
			cross.CompatJobs = *c.CompatJobs
		}
		if err := cross.Validate(); err != nil {
			var fe *crossretry.FieldError
			if errors.As(err, &fe) {
				writeFieldErr(w, "invalid cross-protocol retry", fe.Detail, "cross_protocol_retry."+fe.Field)
				return
			}
			a.fail(w, err)
			return
		}
	}
	var cfg schedule.Config
	if (body.TimeZone != nil || body.UseHost != nil) && a.schedule == nil {
		writeErr(w, http.StatusNotImplemented, "the time zone belongs to the scheduler, which is not available", "")
		return
	}
	if body.TimeZone != nil {
		tz := strings.TrimSpace(*body.TimeZone)
		if _, err := schedule.LoadLocation(tz); err != nil || tz == "" {
			writeFieldErr(w, "invalid time zone", "use an IANA zone name such as Europe/Brussels", "time_zone")
			return
		}
		st, err := a.schedule.State(ctx)
		if err != nil {
			a.fail(w, err)
			return
		}
		cfg = st.Config
		cfg.Timezone = tz
	}
	if body.InstanceName != nil {
		if name == "" {
			name = settings.DefaultInstanceName
		}
		if err := a.settings.Set(ctx, settings.KeyInstanceName, name); err != nil {
			a.fail(w, err)
			return
		}
	}
	if body.BaseURL != nil {
		if err := a.settings.Set(ctx, settings.KeyBaseURL, base); err != nil {
			a.fail(w, err)
			return
		}
	}
	if body.StartPaused != nil {
		if err := a.settings.Set(ctx, settings.KeyStartPausedDefault, strconv.FormatBool(*body.StartPaused)); err != nil {
			a.fail(w, err)
			return
		}
	}
	if body.AllowUnsigned != nil {
		was, err := a.settings.AllowUnsignedPlugins(ctx)
		if err != nil {
			a.fail(w, err)
			return
		}
		if err := a.settings.Set(ctx, settings.KeyAllowUnsignedPlugins, strconv.FormatBool(*body.AllowUnsigned)); err != nil {
			a.fail(w, err)
			return
		}
		if was != *body.AllowUnsigned {
			a.auditParams(r, "plugin.allow_unsigned", "settings", "allow_unsigned_plugins", map[string]any{"allowed": *body.AllowUnsigned})
		}
	}
	if body.CrossRetry != nil {
		if err := crossretry.Save(ctx, a.settings, cross); err != nil {
			a.fail(w, err)
			return
		}
	}
	if body.UseHost != nil {
		if _, err := a.schedule.SetUseHost(ctx, *body.UseHost); err != nil {
			a.fail(w, err)
			return
		}
	}
	if body.TimeZone != nil {
		if _, err := a.schedule.Set(ctx, cfg); err != nil {
			a.fail(w, err)
			return
		}
	}
	a.note(r, "settings.general", activity.SourceSettings, activity.LevelInfo, "General settings changed", "")
	a.getGeneral(w, r)
}

type networkDTO struct {
	// TrustedProxies are the proxies whose forwarded headers are believed.
	TrustedProxies []string `json:"trusted_proxies"`
	// PublicURL is the address users reach Gonzo at.
	PublicURL string `json:"public_url"`
	// OutboundProxy is the proxy NZB URL fetches, webhooks and the update
	// check go through, with any password masked; empty means none.
	OutboundProxy string `json:"outbound_proxy"`
	// NewsProxy is the SOCKS5 proxy news server connections go through unless
	// a server has its own, with any password masked; empty means none.
	NewsProxy string `json:"news_proxy"`
	// DNSServers are the DNS servers news servers, indexers, debrid and web downloads, webhooks and
	// the update check look names up at, "ip" or "ip:port", at most 4; empty means the system
	// resolver. The torrent client bound to an interface or SOCKS5 proxy never uses them.
	DNSServers []string `json:"dns_servers"`
	// DNSStatus is the last outcome per DNS server: code is empty when it answered, else
	// dns_timeout, dns_unreachable or dns_servfail.
	DNSStatus []netdns.Status `json:"dns_status"`
	// IPv6 is how outbound connections treat IPv6: enabled (default), prefer_ipv4 (IPv4 addresses
	// first, IPv6 after) or disabled (no tcp6, udp6 or IPv6 address). The torrent client follows
	// /settings/torrent-network and the listener is unaffected.
	IPv6 string `json:"ipv6"`
	// VerifyTLS says per class of outbound calls whether certificates are verified (GONZBD-345):
	// indexers, webhooks, remote (remote sources). All true by default. Debrid, the update check, plugin
	// installs and backup destinations always verify and have no entry. UnverifiedTLS lists the classes
	// that are off, empty while everything verifies; a client keeps a warning visible while it is not.
	VerifyTLS     map[string]bool `json:"verify_tls"`
	UnverifiedTLS []string        `json:"unverified_tls"`
	// Listen is the address the server listens on; it is set with
	// GONZO_LISTEN and cannot be changed here.
	Listen string `json:"listen"`
	// Running holds the trusted proxies and public URL this process uses.
	Running struct {
		TrustedProxies []string `json:"trusted_proxies"`
		PublicURL      string   `json:"public_url"`
	} `json:"running"`
	// Provisioned names the settings the environment or the config file set
	// (trusted_proxies, public_url); they cannot be changed here.
	Provisioned     []string `json:"provisioned"`
	RestartRequired bool     `json:"restart_required"`
}

func (a *API) network(ctx context.Context) (networkDTO, error) {
	d := networkDTO{TrustedProxies: []string{}, Provisioned: []string{}, Listen: a.runtime.Listen, DNSServers: []string{}, DNSStatus: []netdns.Status{}, IPv6: string(netdns.IPv6Enabled)}
	d.VerifyTLS, d.UnverifiedTLS = a.verifyTLS()
	d.Running.TrustedProxies = append([]string{}, a.runtime.TrustedProxies...)
	d.Running.PublicURL = a.runtime.PublicURL
	if a.settings == nil {
		return d, nil
	}
	var err error
	if d.PublicURL, err = a.settings.String(ctx, settings.KeyPublicURL, ""); err != nil {
		return d, err
	}
	raw, err := a.settings.String(ctx, settings.KeyTrustedProxies, "")
	if err != nil {
		return d, err
	}
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &d.TrustedProxies)
	}
	p, err := a.settings.String(ctx, settings.KeyOutboundProxy, "")
	if err != nil {
		return d, err
	}
	d.OutboundProxy = outbound.Masked(p)
	np, err := a.settings.String(ctx, settings.KeyNewsProxy, "")
	if err != nil {
		return d, err
	}
	d.NewsProxy = outbound.Masked(np)
	if raw, err := a.settings.String(ctx, settings.KeyDNSServers, ""); err != nil {
		return d, err
	} else if raw != "" {
		_ = json.Unmarshal([]byte(raw), &d.DNSServers)
	}
	if a.dns != nil {
		d.DNSStatus = a.dns.Status()
	}
	if raw, err := a.settings.String(ctx, settings.KeyIPv6Mode, ""); err != nil {
		return d, err
	} else if m, err := netdns.ParseIPv6Mode(raw); err == nil {
		d.IPv6 = string(m)
	}
	for _, k := range []string{"trusted_proxies", "public_url"} {
		if a.runtime.Provisioned[k] {
			d.Provisioned = append(d.Provisioned, k)
		}
	}
	if a.runtime.Provisioned["public_url"] {
		d.PublicURL = d.Running.PublicURL
	}
	if a.runtime.Provisioned["trusted_proxies"] {
		d.TrustedProxies = d.Running.TrustedProxies
	}
	d.RestartRequired = d.PublicURL != d.Running.PublicURL || !slices.Equal(d.TrustedProxies, d.Running.TrustedProxies)
	return d, nil
}

func (a *API) getNetwork(w http.ResponseWriter, r *http.Request) {
	d, err := a.network(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (a *API) putNetwork(w http.ResponseWriter, r *http.Request) {
	if a.settings == nil {
		writeErr(w, http.StatusNotImplemented, "settings are not available", "")
		return
	}
	var body struct {
		TrustedProxies *[]string `json:"trusted_proxies"`
		PublicURL      *string   `json:"public_url"`
		OutboundProxy  *string   `json:"outbound_proxy"`
		NewsProxy      *string   `json:"news_proxy"`
		DNSServers     *[]string `json:"dns_servers"`
		IPv6           *string   `json:"ipv6"`
		// VerifyTLS switches certificate verification per class (GONZBD-345); a class left out stays.
		// Turning one off needs ConfirmUnverifiedTLS in the same request.
		VerifyTLS            *map[string]bool `json:"verify_tls"`
		ConfirmUnverifiedTLS bool             `json:"confirm_unverified_tls"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	ctx := r.Context()
	var tlsNext tlsverify.Setting
	if body.VerifyTLS != nil {
		var ok bool
		if tlsNext, ok = a.checkVerifyTLS(w, *body.VerifyTLS, body.ConfirmUnverifiedTLS); !ok {
			return
		}
	}
	var proxies []string
	var public, out, news string
	var dnsList []string
	var ipv6 netdns.IPv6Mode
	if body.IPv6 != nil {
		var err error
		if ipv6, err = netdns.ParseIPv6Mode(*body.IPv6); err != nil {
			writeFieldErr(w, "invalid IPv6 mode", err.Error(), "ipv6")
			return
		}
	}
	if body.DNSServers != nil {
		var err error
		if dnsList, err = netdns.Normalize(*body.DNSServers); err != nil {
			writeFieldErr(w, "invalid DNS server", err.Error(), "dns_servers")
			return
		}
	}
	if body.TrustedProxies != nil {
		if a.runtime.Provisioned["trusted_proxies"] {
			writeFieldErr(w, "the trusted proxies are set outside the app", "GONZO_TRUSTED_PROXIES or the config file sets them; change them there", "trusted_proxies")
			return
		}
		var err error
		if proxies, err = config.NormalizeProxies(*body.TrustedProxies); err != nil {
			writeFieldErr(w, "invalid trusted proxy", err.Error(), "trusted_proxies")
			return
		}
	}
	if body.PublicURL != nil {
		if a.runtime.Provisioned["public_url"] {
			writeFieldErr(w, "the public URL is set outside the app", "GONZO_PUBLIC_URL or the config file sets it; change it there", "public_url")
			return
		}
		public = strings.TrimSpace(*body.PublicURL)
		if err := config.ValidatePublicURL(public); err != nil {
			writeFieldErr(w, "invalid public URL", err.Error(), "public_url")
			return
		}
	}
	if body.OutboundProxy != nil {
		stored, err := a.settings.String(ctx, settings.KeyOutboundProxy, "")
		if err != nil {
			a.fail(w, err)
			return
		}
		out = outbound.KeepPassword(strings.TrimSpace(*body.OutboundProxy), stored)
		if _, err := outbound.Parse(out); err != nil {
			writeFieldErr(w, "invalid proxy", err.Error(), "outbound_proxy")
			return
		}
	}
	if body.NewsProxy != nil {
		stored, err := a.settings.String(ctx, settings.KeyNewsProxy, "")
		if err != nil {
			a.fail(w, err)
			return
		}
		news = outbound.KeepPassword(strings.TrimSpace(*body.NewsProxy), stored)
		if _, err := nntp.ParseProxy(news); err != nil {
			writeFieldErr(w, "invalid proxy", err.Error(), "news_proxy")
			return
		}
	}
	if body.TrustedProxies != nil {
		b, _ := json.Marshal(proxies)
		if err := a.settings.Set(ctx, settings.KeyTrustedProxies, string(b)); err != nil {
			a.fail(w, err)
			return
		}
	}
	if body.PublicURL != nil {
		if err := a.settings.Set(ctx, settings.KeyPublicURL, public); err != nil {
			a.fail(w, err)
			return
		}
	}
	if body.OutboundProxy != nil {
		if err := a.settings.Set(ctx, settings.KeyOutboundProxy, out); err != nil {
			a.fail(w, err)
			return
		}
		if a.proxy != nil {
			_ = a.proxy.Set(out)
		}
	}
	if body.NewsProxy != nil {
		if err := a.settings.Set(ctx, settings.KeyNewsProxy, news); err != nil {
			a.fail(w, err)
			return
		}
		if a.newsProxy != nil {
			_ = a.newsProxy.Set(news)
		}
		if a.onNewsProxy != nil {
			if err := a.onNewsProxy(context.WithoutCancel(ctx)); err != nil {
				a.fail(w, err)
				return
			}
		}
	}
	if body.DNSServers != nil {
		b, _ := json.Marshal(dnsList)
		if err := a.settings.Set(ctx, settings.KeyDNSServers, string(b)); err != nil {
			a.fail(w, err)
			return
		}
		if a.dns != nil {
			_ = a.dns.Set(dnsList)
		}
	}
	if body.IPv6 != nil {
		if err := a.settings.Set(ctx, settings.KeyIPv6Mode, string(ipv6)); err != nil {
			a.fail(w, err)
			return
		}
		if a.dns != nil {
			a.dns.SetIPv6(ipv6)
		}
	}
	onlyTLS := body.VerifyTLS != nil && body.TrustedProxies == nil && body.PublicURL == nil && body.OutboundProxy == nil && body.NewsProxy == nil && body.DNSServers == nil && body.IPv6 == nil
	if body.VerifyTLS != nil {
		if err := a.saveVerifyTLS(r, tlsNext); err != nil {
			a.fail(w, err)
			return
		}
	}
	if !onlyTLS { // a change of the switch alone is recorded once, by its audit entry
		a.note(r, "settings.network", activity.SourceSettings, activity.LevelInfo, "Network settings changed", "")
	}
	a.getNetwork(w, r)
}

type aboutDTO struct {
	buildinfo.Info
	Licences []buildinfo.Licence `json:"licences"`
	Updates  update.Status       `json:"updates"`
	Geo      geoDTO              `json:"geo"`
}

// geoDTO says whether the bundled IP-to-country database is loaded, and names
// its source and licence: the attribution CC BY 4.0 asks for.
type geoDTO struct {
	Available bool   `json:"available"`
	Source    string `json:"source"`
	SourceURL string `json:"source_url"`
	Licence   string `json:"licence"`
	// Built is the month of the DB-IP release (YYYY-MM); empty when unavailable.
	Built string `json:"built,omitempty"`
}

// geoCredit is the credit line for the data DB-IP publishes under CC BY 4.0.
func geoCredit(d *geo.DB) geoDTO {
	g := geoDTO{Available: d.Available(), Source: "DB-IP", SourceURL: "https://db-ip.com", Licence: "CC BY 4.0"}
	if g.Available {
		g.Built = d.Built().UTC().Format("2006-01")
	}
	return g
}

func (a *API) updateStatus(ctx context.Context) (update.Status, error) {
	if a.updates != nil {
		return a.updates.Status(ctx)
	}
	var st update.Status
	if a.settings != nil {
		on, err := a.settings.UpdateCheckEnabled(ctx)
		st.Enabled = on
		return st, err
	}
	return st, nil
}

func (a *API) getAbout(w http.ResponseWriter, r *http.Request) {
	st, err := a.updateStatus(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, aboutDTO{Info: buildinfo.Get(), Licences: buildinfo.Licences(), Updates: st, Geo: geoCredit(a.geo)})
}

func (a *API) putUpdates(w http.ResponseWriter, r *http.Request) {
	if a.settings == nil {
		writeErr(w, http.StatusNotImplemented, "settings are not available", "")
		return
	}
	var body struct {
		Enabled *bool `json:"enabled"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	if body.Enabled == nil {
		writeFieldErr(w, "missing field", "enabled is required", "enabled")
		return
	}
	v := "false"
	if *body.Enabled {
		v = "true"
	}
	if err := a.settings.Set(r.Context(), settings.KeyUpdateCheck, v); err != nil {
		a.fail(w, err)
		return
	}
	if *body.Enabled && a.updates != nil {
		a.updates.Kick()
	}
	title := "Update check turned off"
	if *body.Enabled {
		title = "Update check turned on"
	}
	a.note(r, "settings.updates", activity.SourceSettings, activity.LevelInfo, title, "")
	st, err := a.updateStatus(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}
