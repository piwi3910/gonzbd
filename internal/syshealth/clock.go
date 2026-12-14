package syshealth

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/servers"
)

// ClockSources are where the clock is compared with.
type ClockSources struct {
	// Servers lists the news servers; the first enabled one that answers DATE
	// is the reference.
	Servers func(ctx context.Context) ([]servers.Server, error)
	// URL is an https address whose Date header is the fallback reference,
	// reached through the outbound proxy by Client. "" leaves it out.
	URL    func(ctx context.Context) string
	Client func() *http.Client
	Now    func() time.Time
}

// Compare returns the offset of this machine's clock from a reference
// (positive: this machine is ahead) and the reference's name. A news server's
// DATE has one second of resolution; half of the round trip is taken off.
func (c ClockSources) Compare(ctx context.Context) (time.Duration, string, error) {
	now := c.Now
	if now == nil {
		now = time.Now
	}
	var firstErr error
	if c.Servers != nil {
		list, err := c.Servers(ctx)
		if err != nil {
			firstErr = err
		}
		for _, s := range list {
			if !s.Enabled {
				continue
			}
			off, err := nntpClock(ctx, s, now)
			if err == nil {
				return off, "the news server " + s.Name, nil
			}
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	if c.URL != nil && c.Client != nil {
		if raw := c.URL(ctx); raw != "" {
			off, host, err := httpClock(ctx, c.Client(), raw, now)
			if err == nil {
				return off, host, nil
			}
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	if firstErr == nil {
		firstErr = errors.New("no news server or web address to ask")
	}
	return 0, "", firstErr
}

func nntpClock(ctx context.Context, s servers.Server, now func() time.Time) (time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	conn, err := nntp.Dial(ctx, nntp.Config{Host: s.Host, Port: s.Port, TLS: s.TLS, Username: s.Username, Password: s.Password,
		IPVersion: s.IPNumber(), Proxy: s.EffectiveProxy, DialTimeout: 6 * time.Second, IOTimeout: 6 * time.Second})
	if err != nil {
		return 0, err
	}
	defer func() { _ = conn.Close() }()
	t0 := now()
	ref, err := conn.Date(ctx)
	t1 := now()
	if err != nil {
		return 0, err
	}
	// The reply was made about half a round trip before it arrived; the
	// second the server cuts off is half a second on average.
	local := t0.Add(t1.Sub(t0) / 2)
	return local.Sub(ref.Add(500 * time.Millisecond)).Round(time.Second), nil
}

func httpClock(ctx context.Context, client *http.Client, raw string, now func() time.Time) (time.Duration, string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return 0, "", errors.New("the test file address cannot be used")
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, raw, nil)
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("User-Agent", "gonzbd-healthcheck")
	t0 := now()
	resp, err := client.Do(req)
	t1 := now()
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return 0, "", err
	}
	_ = resp.Body.Close()
	ref, err := http.ParseTime(resp.Header.Get("Date"))
	if err != nil {
		return 0, "", errors.New(u.Hostname() + " did not send a Date header")
	}
	local := t0.Add(t1.Sub(t0) / 2)
	return local.Sub(ref.Add(500 * time.Millisecond)).Round(time.Second), u.Hostname(), nil
}
