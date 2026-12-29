package api

import (
	"encoding/json"
	"net/http"
	"sort"

	"github.com/piwi3910/gonzo/internal/audit"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/tlsverify"
)

// Reasons of a refused certificate verification change (GONZBD-345).
const (
	reasonTLSConfirm      = "unverified_tls_needs_confirmation"
	reasonTLSUnknownClass = "unknown_tls_class"
)

// verifyTLS is the live switch as the API shows it: a flag per class, and the classes that are off.
func (a *API) verifyTLS() (map[string]bool, []string) {
	cur := a.tlsPolicy.Setting()
	out := map[string]bool{}
	for _, c := range tlsverify.Classes {
		out[string(c)] = cur[c]
	}
	off := []string{}
	for _, c := range cur.Off() {
		off = append(off, string(c))
	}
	return out, off
}

// checkVerifyTLS validates a change of the switch and returns the whole new state. A class that is not
// one of the three is refused (debrid, the update check, plugin installs and backup destinations have no
// class, so no request can name them), and turning one off needs confirm_unverified_tls.
func (a *API) checkVerifyTLS(w http.ResponseWriter, in map[string]bool, confirm bool) (tlsverify.Setting, bool) {
	next := a.tlsPolicy.Setting()
	cur := a.tlsPolicy.Setting()
	var turnedOff []string
	for name, v := range in {
		c := tlsverify.Class(name)
		if !c.Valid() {
			writeJSON(w, http.StatusBadRequest, errorBody{Error: "unknown class of calls", Detail: "verify_tls takes indexers, webhooks and remote; debrid, the update check, plugin installs and backup destinations always verify",
				Field: "verify_tls", Reason: reasonTLSUnknownClass, Params: map[string]string{"class": name}})
			return nil, false
		}
		if !v && cur[c] {
			turnedOff = append(turnedOff, name)
		}
		next[c] = v
	}
	if len(turnedOff) > 0 && !confirm {
		sort.Strings(turnedOff)
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "switching certificate verification off needs confirmation",
			Detail: "send confirm_unverified_tls: true to switch verification off; that call then accepts any certificate",
			Field:  "confirm_unverified_tls", Reason: reasonTLSConfirm, Params: map[string]string{"classes": joinCSV(turnedOff)}})
		return nil, false
	}
	return next, true
}

func joinCSV(s []string) string {
	out := ""
	for i, v := range s {
		if i > 0 {
			out += ","
		}
		out += v
	}
	return out
}

// saveVerifyTLS audits the change, stores it and applies it at once. The audit entry comes first: when it
// cannot be written the change is refused. A request that changes nothing writes nothing.
func (a *API) saveVerifyTLS(r *http.Request, next tlsverify.Setting) error {
	cur := a.tlsPolicy.Setting()
	changed := false
	for _, c := range tlsverify.Classes {
		if cur[c] != next[c] {
			changed = true
		}
	}
	if !changed {
		return nil
	}
	ctx := r.Context()
	if a.audit != nil {
		who, _ := actor(r)
		now, off := map[string]any{}, []string{}
		for _, c := range tlsverify.Classes {
			now[string(c)] = next[c]
		}
		for _, c := range next.Off() {
			off = append(off, string(c))
		}
		params := map[string]any{"verify_tls": now, "off": off}
		detail, _ := json.Marshal(params)
		if err := a.audit.Append(ctx, audit.Entry{Actor: who, Action: "settings.verify_tls", TargetType: "settings", TargetID: "verify_tls", Detail: string(detail), Params: params}); err != nil {
			return err
		}
	}
	b, _ := json.Marshal(next)
	if err := a.settings.Set(ctx, settings.KeyVerifyTLS, string(b)); err != nil {
		return err
	}
	a.tlsPolicy.Set(next)
	return nil
}
