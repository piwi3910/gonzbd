package settings

import (
	"context"
	"fmt"
	"strconv"
)

// KeyHTTPConnsPerHost is the setting for how many connections web file downloads (GONZBD-224) open
// to one host at once, across every job.
const KeyHTTPConnsPerHost = "http_connections_per_host"

// Bounds of the connections per host, and the default.
const (
	MinHTTPConnsPerHost     = 1
	MaxHTTPConnsPerHost     = 16
	DefaultHTTPConnsPerHost = 4
)

// HTTPConnsPerHost returns how many connections a web file download may have open to one host.
func (st *Store) HTTPConnsPerHost(ctx context.Context) (int, error) {
	n, err := st.getInt(ctx, KeyHTTPConnsPerHost, DefaultHTTPConnsPerHost)
	if n < MinHTTPConnsPerHost || n > MaxHTTPConnsPerHost {
		n = DefaultHTTPConnsPerHost // a damaged value keeps the default
	}
	return n, err
}

// SetHTTPConnsPerHost stores the connections per host.
func (st *Store) SetHTTPConnsPerHost(ctx context.Context, n int) error {
	if n < MinHTTPConnsPerHost || n > MaxHTTPConnsPerHost {
		return fmt.Errorf("settings: connections per host %d is outside %d to %d", n, MinHTTPConnsPerHost, MaxHTTPConnsPerHost)
	}
	return st.Set(ctx, KeyHTTPConnsPerHost, strconv.Itoa(n))
}
