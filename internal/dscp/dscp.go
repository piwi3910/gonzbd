// Package dscp marks the traffic gonzbd sends with a DSCP value per traffic
// class (GONZBD-258), so a router can queue it by class without matching ports
// or addresses. Marking is off by default; while it is off no socket option is
// set. The marking applies to the sockets gonzbd opens or accepts: a
// connection made before a change keeps the value it was made with.
package dscp

import (
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
)

// Class is a kind of traffic with its own DSCP value.
type Class string

const (
	// Usenet is every NNTP connection, including alternative endpoints.
	Usenet Class = "usenet"
	// Download is the other outbound downloads: HTTP fetches of NZBs.
	Download Class = "download"
	// API is the calls to indexers and integrations.
	API Class = "api"
	// Web is what gonzbd serves: the web UI and the API responses.
	Web Class = "web"
)

// Classes lists the traffic classes in the order the interface shows them.
var Classes = []Class{Usenet, Download, API, Web}

// Valid reports whether c is a known class.
func (c Class) Valid() bool {
	for _, k := range Classes {
		if k == c {
			return true
		}
	}
	return false
}

// Unset is the value of a class that is not marked.
const Unset = -1

// MaxValue is the largest DSCP value (6 bits).
const MaxValue = 63

// Named is a named code point.
type Named struct {
	Name  string
	Value int
}

// names are the named code points of RFC 2474 (CSn), RFC 2597 (AFxy),
// RFC 3246 (EF) and RFC 8622 (LE).
var names = []Named{
	{"CS0", 0}, {"LE", 1}, {"CS1", 8}, {"AF11", 10}, {"AF12", 12}, {"AF13", 14},
	{"CS2", 16}, {"AF21", 18}, {"AF22", 20}, {"AF23", 22},
	{"CS3", 24}, {"AF31", 26}, {"AF32", 28}, {"AF33", 30},
	{"CS4", 32}, {"AF41", 34}, {"AF42", 36}, {"AF43", 38},
	{"CS5", 40}, {"EF", 46}, {"CS6", 48}, {"CS7", 56},
}

// Names lists the named code points with their values.
func Names() []Named { return append([]Named(nil), names...) }

// Parse reads a value: a name (CS1, AF21, EF, LE; any case) or a number 0 to
// 63. The empty string means unset.
func Parse(s string) (int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Unset, nil
	}
	for _, n := range names {
		if strings.EqualFold(s, n.Name) {
			return n.Value, nil
		}
	}
	v, err := strconv.Atoi(s)
	if err != nil || v < 0 || v > MaxValue {
		return 0, fmt.Errorf("use a class name such as CS1, AF21, EF or LE, or a number from 0 to %d", MaxValue)
	}
	return v, nil
}

// Name returns the canonical text of a value: its name when it has one, else
// the number; "" for Unset.
func Name(v int) string {
	if v == Unset {
		return ""
	}
	for _, n := range names {
		if n.Value == v {
			return n.Name
		}
	}
	return strconv.Itoa(v)
}

// Config is the marking setting: Enabled is the master switch and Value the
// DSCP value per class (Unset leaves the class unmarked).
type Config struct {
	Enabled bool
	Value   map[Class]int
}

// Default is the setting of a fresh install: off, with CS1 suggested for the
// two kinds of download.
func Default() Config {
	return Config{Value: map[Class]int{Usenet: 8, Download: 8, API: Unset, Web: Unset}}
}

// value returns the value to set for k, or Unset when nothing is set.
func (c Config) value(k Class) int {
	if !c.Enabled {
		return Unset
	}
	if v, ok := c.Value[k]; ok {
		return v
	}
	return Unset
}

// Effect says whether marking took effect.
type Effect string

const (
	// EffectOff: marking is off or the class has no value.
	EffectOff Effect = "off"
	// EffectPending: on, but no connection of the class was made yet.
	EffectPending Effect = "pending"
	// EffectOK: the last socket was marked and the value read back.
	EffectOK Effect = "ok"
	// EffectRefused: the platform or container refused the socket option.
	EffectRefused Effect = "refused"
)

// Status is the state of one class.
type Status struct {
	Class  Class
	On     bool
	Value  int
	Effect Effect
	// Error is why the last attempt was refused; empty otherwise.
	Error string
	// Marked and Refused count the sockets since the setting last changed.
	Marked, Refused int64
}

type classState struct {
	mu      sync.Mutex
	effect  Effect
	err     string
	marked  int64
	refused int64
	warned  bool
}

// Marker holds the setting and marks sockets. Use New; a nil *Marker marks
// nothing.
type Marker struct {
	cfg atomic.Pointer[Config]
	log *slog.Logger
	st  map[Class]*classState
}

// New returns a Marker that is off. log receives one warning per class when
// the platform refuses the marking; nil discards them.
func New(log *slog.Logger) *Marker {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	m := &Marker{log: log, st: map[Class]*classState{}}
	for _, c := range Classes {
		m.st[c] = &classState{effect: EffectOff}
	}
	d := Default()
	m.cfg.Store(&d)
	return m
}

// Set replaces the setting; it applies to sockets made after the call.
func (m *Marker) Set(c Config) {
	if m == nil {
		return
	}
	cp := Config{Enabled: c.Enabled, Value: make(map[Class]int, len(Classes))}
	for _, k := range Classes {
		v, ok := c.Value[k]
		if !ok {
			v = Unset
		}
		cp.Value[k] = v
	}
	m.cfg.Store(&cp)
	for _, k := range Classes {
		s := m.st[k]
		s.mu.Lock()
		s.effect, s.err, s.marked, s.refused, s.warned = EffectOff, "", 0, 0, false
		if cp.value(k) != Unset {
			s.effect = EffectPending
		}
		s.mu.Unlock()
	}
}

// Config returns the setting in force.
func (m *Marker) Config() Config {
	if m == nil {
		return Default()
	}
	return *m.cfg.Load()
}

// Statuses reports every class.
func (m *Marker) Statuses() []Status {
	out := make([]Status, 0, len(Classes))
	cfg := m.Config()
	for _, k := range Classes {
		v := cfg.value(k)
		st := Status{Class: k, On: v != Unset, Value: v, Effect: EffectOff}
		if m != nil {
			s := m.st[k]
			s.mu.Lock()
			if st.On {
				st.Effect = s.effect
			}
			st.Error, st.Marked, st.Refused = s.err, s.marked, s.refused
			s.mu.Unlock()
		}
		out = append(out, st)
	}
	return out
}

// ControlFunc is the shape of net.Dialer.Control.
type ControlFunc = func(network, address string, c syscall.RawConn) error

// Control returns a net.Dialer Control hook that marks the socket of class k
// before it connects. It never fails the dial: a refused option is logged
// once per class and the connection goes on unmarked.
func (m *Marker) Control(k Class) ControlFunc {
	return func(network, address string, rc syscall.RawConn) error {
		v := m.Config().value(k)
		if v == Unset {
			return nil // off: no socket option is touched
		}
		m.record(k, v, markRaw(rc, v, isIPv6Addr(network, address)))
		return nil
	}
}

// Mark marks an accepted connection with the value of class k. Connections
// that cannot be marked are left alone.
func (m *Marker) Mark(k Class, c net.Conn) {
	v := m.Config().value(k)
	if v == Unset {
		return
	}
	sc, ok := c.(syscall.Conn)
	if !ok {
		return
	}
	rc, err := sc.SyscallConn()
	if err != nil {
		m.record(k, v, err)
		return
	}
	v6 := true
	if ta, ok := c.LocalAddr().(*net.TCPAddr); ok {
		if a, ok := netip.AddrFromSlice(ta.IP); ok {
			v6 = !a.Unmap().Is4()
		}
	}
	m.record(k, v, markRaw(rc, v, v6))
}

// record notes the outcome of one marking.
func (m *Marker) record(k Class, v int, err error) {
	if m == nil {
		return
	}
	s := m.st[k]
	s.mu.Lock()
	defer s.mu.Unlock()
	if err == nil {
		s.marked++
		s.effect, s.err = EffectOK, ""
		return
	}
	s.refused++
	s.effect, s.err = EffectRefused, err.Error()
	if !s.warned {
		s.warned = true
		m.log.Warn("the system refused DSCP marking; this traffic goes out unmarked",
			"class", string(k), "dscp", Name(v), "err", err)
	}
}

// isIPv6Addr tells which socket option applies: IP_TOS for an IPv4 address,
// IPV6_TCLASS for an IPv6 one.
func isIPv6Addr(network, address string) bool {
	if host, _, err := net.SplitHostPort(address); err == nil {
		if a, err := netip.ParseAddr(host); err == nil {
			return !a.Unmap().Is4()
		}
	}
	return strings.HasSuffix(network, "6")
}
