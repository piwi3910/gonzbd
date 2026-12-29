package settings

import (
	"context"
	"fmt"
	"strconv"

	"github.com/piwi3910/gonzo/internal/job"
)

// Speed limits (GONZBD-251, GONZBD-306, GONZBD-ADR-19). One global download limit (KeyBandwidthLimit)
// caps everything that downloads, all protocols together. Under it the protocols have a limit of
// their own, and the BitTorrent upload has one:
//
//	usenet       the NZB jobs
//	direct       web files, remote files and debrid downloads together: a ceiling over the next three
//	http         web files
//	remote       remote files (FTP, SFTP, WebDAV, S3)
//	debrid       debrid downloads
//	torrent      the BitTorrent download
//	torrent_up   the BitTorrent upload (not a download, so the global limit does not cap it)
//
// A new limit of http, remote or debrid is 0, so that a stored setup keeps behaving as it did: the
// three share the direct limit. Each of the targets has an alternative value besides the normal one. While the alternative speeds are
// on (a switch of its own that the schedule and the header menu flip) a set alternative value, one
// above 0, replaces the normal one. 0 is unlimited as a normal value and "no alternative" as an
// alternative one. A limit above the one over it (the global limit; for http, remote and debrid the
// direct limit too) is brought down to it, and a target without a limit is limited by it: that is
// Effective.

// The targets a limit can be set for.
const (
	TargetGlobal    = "global"
	TargetUsenet    = "usenet"
	TargetDirect    = "direct"
	TargetHTTP      = "http"
	TargetRemote    = "remote"
	TargetDebrid    = "debrid"
	TargetTorrent   = "torrent"
	TargetTorrentUp = "torrent_up"
)

// Targets lists every target, the global one first.
var Targets = []string{TargetGlobal, TargetUsenet, TargetDirect, TargetHTTP, TargetRemote, TargetDebrid, TargetTorrent, TargetTorrentUp}

// directMembers are the targets that the direct limit is a ceiling over.
var directMembers = []string{TargetHTTP, TargetRemote, TargetDebrid}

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

// KindTarget is the limit target of a source kind: the protocol's own limit.
func KindTarget(k job.Kind) string {
	switch k {
	case job.KindNZB:
		return TargetUsenet
	case job.KindTorrent:
		return TargetTorrent
	case job.KindRemote:
		return TargetRemote
	case job.KindDebrid:
		return TargetDebrid
	default:
		return TargetHTTP
	}
}

func keyTarget(t string) string {
	if t == TargetGlobal {
		return KeyBandwidthLimit
	}
	return KeyBandwidthLimit + "." + t
}

func keyAlt(t string) string { return "bandwidth_alt." + t }

// keySource holds who set the limit of a target that is not the global one (LimitManual or LimitRule).
func keySource(t string) string { return "bandwidth_source." + t }

func speedKeys() []string {
	keys := []string{KeyAltSpeed, KeyLimitSource}
	for _, t := range Targets {
		keys = append(keys, keyTarget(t), keyAlt(t), keySource(t))
	}
	return keys
}

// SpeedLimits holds a limit per target in bytes per second; 0 is none.
type SpeedLimits struct {
	Global, Usenet, Direct, HTTP, Remote, Debrid, Torrent, TorrentUp int64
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
	case TargetHTTP:
		return l.HTTP
	case TargetRemote:
		return l.Remote
	case TargetDebrid:
		return l.Debrid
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
	case TargetHTTP:
		l.HTTP = n
	case TargetRemote:
		l.Remote = n
	case TargetDebrid:
		l.Debrid = n
	case TargetTorrent:
		l.Torrent = n
	case TargetTorrentUp:
		l.TorrentUp = n
	}
}

// The places a limit in force can come from (SpeedSource).
const (
	SourceNone   = "none"   // no limit
	SourceManual = "manual" // set through the API, the UI or the SABnzbd API
	SourceRule   = "rule"   // set by a schedule rule
	SourceAlt    = "alt"    // the alternative value, while the alternative speeds are on
)

// SpeedState is what is stored: the normal and the alternative limits, which normal limits were set
// by a schedule rule (ByRule, a bit per entry of Targets) and whether the alternative speeds are on.
// It is read from one query, so the parts never come from different writes.
type SpeedState struct {
	Limits, Alt SpeedLimits
	ByRule      uint16
	AltActive   bool
}

func (s SpeedState) byRule(t string) bool {
	for i, x := range Targets {
		if x == t {
			return s.ByRule&(1<<i) != 0
		}
	}
	return false
}

// Effective is what applies right now.
func (s SpeedState) Effective() SpeedLimits {
	l, _ := s.resolve()
	return l
}

// EffectiveSources says where each limit in force comes from: SourceAlt, SourceRule, SourceManual
// or SourceNone. A limit that was brought down to the one over it names the source of that one.
func (s SpeedState) EffectiveSources() map[string]string {
	_, src := s.resolve()
	return src
}

func (s SpeedState) resolve() (SpeedLimits, map[string]string) {
	var out SpeedLimits
	src := make(map[string]string, len(Targets))
	for _, t := range Targets {
		n, from := s.Limits.Get(t), SourceNone
		if n > 0 {
			from = SourceManual
			if s.byRule(t) {
				from = SourceRule
			}
		}
		if a := s.Alt.Get(t); s.AltActive && a > 0 {
			n, from = a, SourceAlt
		}
		out.put(t, n)
		src[t] = from
	}
	// bring t down under a ceiling: a limit above it, or none, becomes it.
	under := func(t, ceiling string) {
		if c := out.Get(ceiling); c > 0 {
			if n := out.Get(t); n == 0 || n > c {
				out.put(t, c)
				src[t] = src[ceiling]
			}
		}
	}
	for _, t := range []string{TargetUsenet, TargetDirect, TargetTorrent} {
		under(t, TargetGlobal)
	}
	for _, t := range directMembers {
		under(t, TargetDirect) // the direct limit is already under the global one
	}
	return out, src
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
	for i, t := range Targets {
		n, err := st.parseLimit(ctx, keyTarget(t))
		if err != nil {
			return SpeedState{}, err
		}
		s.Limits.put(t, n)
		key := keySource(t)
		if t == TargetGlobal {
			key = KeyLimitSource
		}
		v, _, err := st.Get(ctx, key)
		if err != nil {
			return SpeedState{}, err
		}
		if v == LimitRule {
			s.ByRule |= 1 << i
		}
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

// SetTargetLimit stores the normal limit of a target in bytes per second (0 = unlimited), as set by
// hand. The global one is set as SetBandwidthLimit sets it.
func (st *Store) SetTargetLimit(ctx context.Context, target string, n int64) error {
	return st.SetTargetLimitFrom(ctx, target, n, LimitManual)
}

// SetTargetLimitFrom is SetTargetLimit with the one that sets it: LimitManual or LimitRule.
func (st *Store) SetTargetLimitFrom(ctx context.Context, target string, n int64, source string) error {
	if !ValidTarget(target) {
		return fmt.Errorf("settings: unknown speed limit target %q", target)
	}
	if n < 0 {
		return fmt.Errorf("settings: negative bandwidth limit %d", n)
	}
	if target == TargetGlobal {
		return st.SetBandwidthLimitFrom(ctx, n, source)
	}
	if source != LimitRule {
		source = LimitManual
	}
	return st.setTx(ctx, map[string]string{keyTarget(target): strconv.FormatInt(n, 10), keySource(target): source})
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
