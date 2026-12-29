package plugins

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/piwi3910/gonzo/internal/netdns"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/piwi3910/gonzo/internal/notify"
)

// Remote plugins are HTTP services in any language. Gonzo POSTs each event as
// JSON to the manifest's entry URL, signed like a custom webhook:
//
//	X-Gonzo-Signature: sha256=<hex HMAC-SHA256 of the body with the signing secret>
//	X-Gonzo-Event:     the hook
//	X-Gonzo-Delivery:  the event id
//	X-Gonzo-Plugin:    the plugin id
//
// A synchronous hook waits for the reply at most the plugin's time limit; the
// reply is the JSON body of a 2xx answer ({"change":{...}} or empty for no
// change). Asynchronous events are not waited on for a reply. A plugin that is
// down, slow or answers with an error is skipped and counts a failure.
//
// A remote plugin calls Gonzo with its own key on the native API (see keys.go);
// it has no host.* functions of its own, because its process is its own.
type remoteInstance struct {
	p      *plugin
	m      *Manager
	client *http.Client
	target string
}

func loadRemote(_ context.Context, m *Manager, p *plugin) (Instance, error) {
	u, err := url.Parse(p.manifest.Entry)
	if err != nil {
		return nil, err
	}
	var proxy func(*http.Request) (*url.URL, error)
	if m.o.Proxy != nil {
		proxy = m.o.Proxy.Func(nil)
	}
	return &remoteInstance{
		p: p, m: m, target: u.String(),
		client: &http.Client{
			Transport: &http.Transport{Proxy: proxy, DialContext: netdns.Dial(&net.Dialer{Timeout: 30 * time.Second}), DisableKeepAlives: true, TLSHandshakeTimeout: 10 * time.Second, ResponseHeaderTimeout: MaxFetchTimeout},
			// The entry is fixed: a redirect would send the event somewhere nobody declared.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

func (*remoteInstance) Close() error { return nil }

func (r *remoteInstance) Handle(ctx context.Context, _ *Host, ev Event) (*Reply, error) {
	// A remote plugin has no settings.get: its form's values travel with the event, secrets
	// left out (the plugin is its own process; a secret is for Gonzo's own calls).
	if len(r.p.manifest.Schema().Fields) > 0 {
		if v, err := r.m.settingsView(ctx, r.p, false); err == nil && len(v.Values) > 0 {
			ev.Settings = v.Values
		}
	}
	secret, ok, err := r.m.repo.signingSecret(ctx, r.p.manifest.ID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("the plugin has no signing secret: make its key first")
	}
	body, _ := json.Marshal(ev)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.target, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "gonzo-plugin")
	req.Header.Set(notify.SignatureHeader, notify.Sign(secret, body))
	req.Header.Set("X-Gonzo-Event", ev.Type)
	req.Header.Set("X-Gonzo-Delivery", ev.ID)
	req.Header.Set("X-Gonzo-Plugin", r.p.manifest.ID)
	resp, err := r.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, &LimitError{What: "time", Detail: "the plugin did not answer within its time limit"}
		}
		return nil, fmt.Errorf("the request failed: %s", scrub(unwrapURLError(err)))
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxReplyBytes+1))
	if err != nil {
		if ctx.Err() != nil {
			return nil, &LimitError{What: "time", Detail: "the plugin did not answer within its time limit"}
		}
		return nil, fmt.Errorf("reading the answer failed: %s", scrub(unwrapURLError(err)))
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("the plugin answered %d", resp.StatusCode)
	}
	if !ev.Reply {
		return nil, nil
	}
	return decodeReply(data)
}
