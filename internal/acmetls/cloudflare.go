package acmetls

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// CloudflareAPI is the base URL of the Cloudflare API.
const CloudflareAPI = "https://api.cloudflare.com/client/v4"

// Cloudflare edits a zone through the Cloudflare API with a token that may edit DNS in that zone
// (permission Zone > DNS > Edit; Zone > Zone > Read is only needed when the zone is not named).
type Cloudflare struct {
	token string
	zone  string
	// API is the base URL; tests point it at a fake.
	API string
	hc  *http.Client
	sc  scrubber

	mu    sync.Mutex
	zones map[string]string // zone name -> id
}

// NewCloudflare returns a provider using token. zone names the zone (such as example.com); empty
// finds it from the record name. hc nil is a client with a timeout.
func NewCloudflare(token, zone string, hc *http.Client) *Cloudflare {
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	return &Cloudflare{token: token, zone: zone, API: CloudflareAPI, hc: hc, sc: scrubber{token}, zones: map[string]string{}}
}

// Name implements DNSProvider.
func (*Cloudflare) Name() string { return ProviderCloudflare }

type cfEnvelope struct {
	Success bool `json:"success"`
	Errors  []struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"errors"`
	Result json.RawMessage `json:"result"`
}

// call does one request and returns the result part of the answer.
func (c *Cloudflare) call(ctx context.Context, op, method, path string, body any) (json.RawMessage, error) {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimSuffix(c.API, "/")+path, rd)
	if err != nil {
		return nil, c.sc.perr(ProviderCloudflare, op, "", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.hc.Do(req)
	if err != nil {
		// a transport error quotes the URL, never the header, but is scrubbed all the same
		return nil, c.sc.perr(ProviderCloudflare, op, "", err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var env cfEnvelope
	jerr := json.Unmarshal(b, &env)
	status := fmt.Sprint(resp.StatusCode)
	if resp.StatusCode/100 != 2 || jerr == nil && !env.Success {
		var msg []string
		for _, e := range env.Errors {
			msg = append(msg, fmt.Sprintf("%d %s", e.Code, e.Message))
		}
		if len(msg) == 0 {
			msg = []string{"no details"}
		}
		return nil, c.sc.perr(ProviderCloudflare, op, status, fmt.Errorf("%s", strings.Join(msg, "; ")))
	}
	if jerr != nil {
		return nil, c.sc.perr(ProviderCloudflare, op, status, fmt.Errorf("unreadable answer"))
	}
	return env.Result, nil
}

// zoneID finds the zone that holds fqdn: the named one, or the longest parent that is a zone.
func (c *Cloudflare) zoneID(ctx context.Context, fqdn string) (string, error) {
	cands := []string{c.zone}
	if c.zone == "" {
		cands = nil
		labels := strings.Split(fqdn, ".")
		for i := 0; i+2 <= len(labels); i++ {
			cands = append(cands, strings.Join(labels[i:], "."))
		}
	}
	for _, name := range cands {
		c.mu.Lock()
		id, ok := c.zones[name]
		c.mu.Unlock()
		if ok {
			return id, nil
		}
		raw, err := c.call(ctx, "zone", http.MethodGet, "/zones?name="+url.QueryEscape(name), nil)
		if err != nil {
			return "", err
		}
		var zs []struct {
			ID string `json:"id"`
		}
		if json.Unmarshal(raw, &zs) == nil && len(zs) > 0 {
			c.mu.Lock()
			c.zones[name] = zs[0].ID
			c.mu.Unlock()
			return zs[0].ID, nil
		}
	}
	return "", c.sc.perr(ProviderCloudflare, "zone", "", fmt.Errorf("no zone found for %s that this token can see", fqdn))
}

// AddTXT implements DNSProvider.
func (c *Cloudflare) AddTXT(ctx context.Context, fqdn, value string) (string, error) {
	zid, err := c.zoneID(ctx, fqdn)
	if err != nil {
		return "", err
	}
	raw, err := c.call(ctx, "add", http.MethodPost, "/zones/"+zid+"/dns_records",
		map[string]any{"type": "TXT", "name": fqdn, "content": value, "ttl": 120})
	if err != nil {
		return "", err
	}
	var rec struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(raw, &rec) != nil || rec.ID == "" {
		return "", c.sc.perr(ProviderCloudflare, "add", "", fmt.Errorf("the record has no id in the answer"))
	}
	return zid + "/" + rec.ID, nil
}

// RemoveTXT implements DNSProvider.
func (c *Cloudflare) RemoveTXT(ctx context.Context, _, _, handle string) error {
	if handle == "" {
		return nil
	}
	_, err := c.call(ctx, "remove", http.MethodDelete, "/zones/"+strings.Replace(handle, "/", "/dns_records/", 1), nil)
	var pe *ProviderError
	if errors.As(err, &pe) && pe.Status == "404" {
		return nil
	}
	return err
}
