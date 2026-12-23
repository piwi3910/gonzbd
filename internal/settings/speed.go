package settings

import (
	"context"
	"fmt"
	"strconv"

	"github.com/piwi3910/gonzbd/internal/job"
)

// Speed limits (GONZBD-251, GONZBD-ADR-19). One global download limit (KeyBandwidthLimit) caps
// everything that downloads, all protocols together. Under it three groups have a limit of their own,
// and the BitTorrent upload has one:
//
//	usenet       the NZB jobs
//	direct       web files, remote files and debrid downloads
//	torrent      the BitTorrent download
//	torrent_up   the BitTorrent upload (not a download, so the global limit does not cap it)
//
// Each of the five has an alternative value besides the normal one. While the alternative speeds are
// on (a switch of its own that the schedule and the header menu flip) a set alternative value, one
// above 0, replaces the normal one. 0 is unlimited as a normal value and "no alternative" as an
// alternative one. A group limit above the global limit in force is brought down to it, and a group
// without a limit is limited by it: that is Effective.

// The targets a limit can be set for.
const (
	TargetGlobal    = "global"
	TargetUsenet    = "usenet"
	TargetDirect    = "direct"
	TargetTorrent   = "torrent"
	TargetTorrentUp = "torrent_up"
)

// Targets lists every target, the global one first.
var Targets = []string{TargetGlobal, TargetUsenet, TargetDirect, TargetTorrent, TargetTorrentUp}

// KeyAltSpeed is "true" while the alternative speeds are on.
const KeyAltSpeed = "bandwidth_alt_active"

// ValidTarget reports whether t names a limit.
func ValidTarget(t string) bool {
	for _, x := range Targets {
		if x == t {
			return true
		}
	}
	return false
}

// KindTarget is the download limit group of a source kind.
func KindTarget(k job.Kind) string {
	switch k {
	case job.KindNZB:
		return TargetUsenet
	case job.KindTorrent:
		return TargetTorrent
	default:
		return TargetDirect
	}
}

func keyTarget(t string) string {
	if t == TargetGlobal {
		return KeyBandwidthLimit
	}
	return KeyBandwidthLimit + "." + t
}

func keyAlt(t string) string { return "bandwidth_alt." + t }

func speedKeys() []string {
	keys := []string{KeyAltSpeed}
	for _, t := range Targets {
		keys = append(keys, keyTarget(t), keyAlt(t))
	}
	return keys
}

// SpeedLimits holds a limit per target in bytes per second; 0 is none.
type SpeedLimits struct {
	Global, Usenet, Direct, Torrent, TorrentUp int64
}

// Get returns the limit of a target.
func (l SpeedLimits) Get(target string) int64 {
	switch target {
	case TargetGlobal:
		return l.Global
	case TargetUsenet:
		return l.Usenet
	case TargetDirect:
		return l.Direct
	case TargetTorrent:
		return l.Torrent
	case TargetTorrentUp:
		return l.TorrentUp
	}
	return 0
}

func (l *SpeedLimits) put(target string, n int64) {
	switch target {
	case TargetGlobal:
		l.Global = n
	case TargetUsenet:
		l.Usenet = n
	case TargetDirect:
		l.Direct = n
	case TargetTorrent:
		l.Torrent = n
	case TargetTorrentUp:
		l.TorrentUp = n
	}
}

// SpeedState is what is stored: the normal and the alternative limits and whether the alternative
// speeds are on. It is read from one query, so the parts never come from different writes.
type SpeedState struct {
	Limits, Alt SpeedLimits
	AltActive   bool
}

// Effective is what applies right now.
func (s SpeedState) Effective() SpeedLimits {
	var out SpeedLimits
	for _, t := range Targets {
		n := s.Limits.Get(t)
		if a := s.Alt.Get(t); s.AltActive && a > 0 {
			n = a
		}
		out.put(t, n)
	}
	if g := out.Global; g > 0 {
		for _, t := range []string{TargetUsenet, TargetDirect, TargetTorrent} {
			if n := out.Get(t); n == 0 || n > g {
				out.put(t, g)
			}
		}
	}
	return out
}

// SpeedState reads the stored limits.
func (st *Store) SpeedState(ctx context.Context) (SpeedState, error) {
	if st.snap != nil {
		return st.readSpeedState(ctx) // a view that holds the keys already (StatusSnapshot)
	}
	v, err := st.snapshot(ctx, speedKeys()...)
	if err != nil {
		return SpeedState{}, err
	}
	return v.readSpeedState(ctx)
}

// readSpeedState reads the limits through Get, so a snapshot that holds their keys answers them
// from its one query.
func (st *Store) readSpeedState(ctx context.Context) (SpeedState, error) {
	var s SpeedState
	for _, t := range Targets {
		n, err := st.parseLimit(ctx, keyTarget(t))
		if err != nil {
			return SpeedState{}, err
		}
		s.Limits.put(t, n)
		if n, err = st.parseLimit(ctx, keyAlt(t)); err != nil {
			return SpeedState{}, err
		}
		s.Alt.put(t, n)
	}
	on, err := st.getBool(ctx, KeyAltSpeed)
	if err != nil {
		return SpeedState{}, err
	}
	s.AltActive = on
	return s, nil
}

func (st *Store) parseLimit(ctx context.Context, key string) (int64, error) {
	v, ok, err := st.Get(ctx, key)
	if err != nil || !ok {
		return 0, err
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("settings: bad %s %q", key, v)
	}
	return n, nil
}

// EffectiveSpeedLimits is SpeedState().Effective().
func (st *Store) EffectiveSpeedLimits(ctx context.Context) (SpeedLimits, error) {
	s, err := st.SpeedState(ctx)
	return s.Effective(), err
}

// TargetLimit returns the stored normal limit of a target.
func (st *Store) TargetLimit(ctx context.Context, target string) (int64, error) {
	if !ValidTarget(target) {
		return 0, fmt.Errorf("settings: unknown speed limit target %q", target)
	}
	return st.parseLimit(ctx, keyTarget(target))
}

// SetTargetLimit stores the normal limit of a target in bytes per second (0 = unlimited). The global
// one is set as SetBandwidthLimit sets it.
func (st *Store) SetTargetLimit(ctx context.Context, target string, n int64) error {
	if !ValidTarget(target) {
		return fmt.Errorf("settings: unknown speed limit target %q", target)
	}
	if n < 0 {
		return fmt.Errorf("settings: negative bandwidth limit %d", n)
	}
	if target == TargetGlobal {
		return st.SetBandwidthLimit(ctx, n)
	}
	return st.Set(ctx, keyTarget(target), strconv.FormatInt(n, 10))
}

// AltLimit returns the stored alternative limit of a target, 0 when there is none.
func (st *Store) AltLimit(ctx context.Context, target string) (int64, error) {
	if !ValidTarget(target) {
		return 0, fmt.Errorf("settings: unknown speed limit target %q", target)
	}
	return st.parseLimit(ctx, keyAlt(target))
}

// SetAltLimit stores the alternative limit of a target; 0 clears it.
func (st *Store) SetAltLimit(ctx context.Context, target string, n int64) error {
	if !ValidTarget(target) {
		return fmt.Errorf("settings: unknown speed limit target %q", target)
	}
	if n < 0 {
		return fmt.Errorf("settings: negative bandwidth limit %d", n)
	}
	return st.Set(ctx, keyAlt(target), strconv.FormatInt(n, 10))
}

// AltSpeed reports whether the alternative speeds are on.
func (st *Store) AltSpeed(ctx context.Context) (bool, error) { return st.getBool(ctx, KeyAltSpeed) }

// SetAltSpeed switches the alternative speeds on or off.
func (st *Store) SetAltSpeed(ctx context.Context, on bool) error {
	return st.Set(ctx, KeyAltSpeed, strconv.FormatBool(on))
}

// ProtocolBandwidthLimit returns the stored limit of the group a source kind belongs to.
func (st *Store) ProtocolBandwidthLimit(ctx context.Context, kind job.Kind) (int64, error) {
	if !kind.Valid() {
		return 0, fmt.Errorf("settings: unknown protocol %q", string(kind))
	}
	return st.TargetLimit(ctx, KindTarget(kind))
}

// SetProtocolBandwidthLimit stores the limit of the group a source kind belongs to.
func (st *Store) SetProtocolBandwidthLimit(ctx context.Context, kind job.Kind, n int64) error {
	if !kind.Valid() {
		return fmt.Errorf("settings: unknown protocol %q", string(kind))
	}
	return st.SetTargetLimit(ctx, KindTarget(kind), n)
}
