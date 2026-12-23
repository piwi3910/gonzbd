package settings

import (
	"context"
	"fmt"
	"strconv"

	"github.com/piwi3910/gonzbd/internal/job"
)

// Bandwidth limits per protocol (GONZBD-223). The global limit (KeyBandwidthLimit) is the limit of the
// Usenet downloads, the only downloads there are today, and stays exactly what it was: the limit of
// protocol nzb is that value. The downloaders of the other source kinds find their own limit here
// (bytes per second, 0 = unlimited, the default). The web file downloads (http, GONZBD-224) apply
// theirs, together with the global limit; the other kinds have no downloader yet.

// keyProtocolLimit is the key of a protocol's limit other than nzb.
func keyProtocolLimit(kind job.Kind) string { return KeyBandwidthLimit + "." + string(kind) }

// ProtocolBandwidthLimit returns the limit of the downloads of kind in bytes per second; 0 means
// unlimited. For nzb it is the global limit.
func (st *Store) ProtocolBandwidthLimit(ctx context.Context, kind job.Kind) (int64, error) {
	if !kind.Valid() {
		return 0, fmt.Errorf("settings: unknown protocol %q", string(kind))
	}
	if kind.Usenet() {
		return st.BandwidthLimit(ctx)
	}
	v, ok, err := st.Get(ctx, keyProtocolLimit(kind))
	if err != nil || !ok {
		return 0, err
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("settings: bad %s %q", keyProtocolLimit(kind), v)
	}
	return n, nil
}

// SetProtocolBandwidthLimit stores the limit of the downloads of kind in bytes per second (0 =
// unlimited). For nzb it sets the global limit, as SetBandwidthLimit does.
func (st *Store) SetProtocolBandwidthLimit(ctx context.Context, kind job.Kind, n int64) error {
	if !kind.Valid() {
		return fmt.Errorf("settings: unknown protocol %q", string(kind))
	}
	if n < 0 {
		return fmt.Errorf("settings: negative bandwidth limit %d", n)
	}
	if kind.Usenet() {
		return st.SetBandwidthLimit(ctx, n)
	}
	return st.Set(ctx, keyProtocolLimit(kind), strconv.FormatInt(n, 10))
}

// ProtocolBandwidthLimits returns the limit of every protocol.
func (st *Store) ProtocolBandwidthLimits(ctx context.Context) (map[job.Kind]int64, error) {
	out := make(map[job.Kind]int64, len(job.AllKinds))
	for _, k := range job.AllKinds {
		n, err := st.ProtocolBandwidthLimit(ctx, k)
		if err != nil {
			return nil, err
		}
		out[k] = n
	}
	return out, nil
}
