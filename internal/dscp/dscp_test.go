package dscp

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"syscall"
	"testing"
)

// fakeConn is a syscall.RawConn that counts how often a socket option could
// have been touched, and runs the callback on a descriptor that does not exist
// so every setsockopt on it fails.
type fakeConn struct{ calls int }

func (f *fakeConn) Control(fn func(fd uintptr)) error { f.calls++; fn(^uintptr(0)); return nil }
func (f *fakeConn) Read(func(uintptr) bool) error     { return errors.New("unused") }
func (f *fakeConn) Write(func(uintptr) bool) error    { return errors.New("unused") }

var _ syscall.RawConn = (*fakeConn)(nil)

func on(m *Marker, v map[Class]int) {
	c := Config{Enabled: true, Value: map[Class]int{}}
	for _, k := range Classes {
		c.Value[k] = Unset
	}
	for k, x := range v {
		c.Value[k] = x
	}
	m.Set(c)
}

// TestDSCPOffSetsNothing fails if any socket is touched while marking is off,
// which is the default, or while it is on but the class has no value.
func TestDSCPOffSetsNothing(t *testing.T) {
	m := New(nil)
	f := &fakeConn{}
	for _, k := range Classes {
		if err := m.Control(k)("tcp4", "127.0.0.1:119", f); err != nil {
			t.Fatal(err)
		}
	}
	if f.calls != 0 {
		t.Fatalf("a fresh install touched the socket %d times, want 0", f.calls)
	}
	// Switched off after being on, with values still stored.
	c := Default()
	c.Enabled = true
	m.Set(c)
	c.Enabled = false
	m.Set(c)
	_ = m.Control(Usenet)("tcp4", "127.0.0.1:119", f)
	// On, but the class has no value.
	on(m, map[Class]int{Usenet: 8})
	_ = m.Control(Web)("tcp4", "127.0.0.1:119", f)
	if f.calls != 0 {
		t.Fatalf("marking off touched the socket %d times, want 0", f.calls)
	}
	for _, s := range New(nil).Statuses() {
		if s.On || s.Effect != EffectOff {
			t.Fatalf("a fresh marker reports %+v, want every class off", s)
		}
	}
	var nilMarker *Marker
	if err := nilMarker.Control(Usenet)("tcp4", "127.0.0.1:1", f); err != nil || f.calls != 0 {
		t.Fatalf("a nil marker touched the socket (%d calls, err %v)", f.calls, err)
	}
}

// TestDSCPRefusedIsWarning fails if a refused socket option fails the dial,
// if the refusal is logged more than once per class, if it is not logged at
// warning level, or if the status does not say the marking did not take effect.
func TestDSCPRefusedIsWarning(t *testing.T) {
	var buf bytes.Buffer
	m := New(slog.New(slog.NewTextHandler(&buf, nil)))
	on(m, map[Class]int{Usenet: 8, Web: 46})
	f := &fakeConn{}
	for range 5 {
		if err := m.Control(Usenet)("tcp4", "127.0.0.1:119", f); err != nil {
			t.Fatalf("a refused option failed the dial: %v", err)
		}
	}
	_ = m.Control(Web)("tcp6", "[::1]:8080", f)
	if n := strings.Count(buf.String(), "level=WARN"); n != 2 {
		t.Fatalf("%d warnings for 5+1 refusals in two classes, want one per class:\n%s", n, buf.String())
	}
	for _, s := range m.Statuses() {
		switch s.Class {
		case Usenet:
			if !s.On || s.Effect != EffectRefused || s.Error == "" || s.Refused != 5 || s.Marked != 0 {
				t.Fatalf("usenet status = %+v, want refused 5 times with an error", s)
			}
		case Web:
			if s.Effect != EffectRefused || s.Refused != 1 {
				t.Fatalf("web status = %+v", s)
			}
		case Download, API:
			if s.On || s.Effect != EffectOff {
				t.Fatalf("%s status = %+v, want off", s.Class, s)
			}
		}
	}
	// A changed setting warns again if the system still refuses.
	on(m, map[Class]int{Usenet: 10})
	_ = m.Control(Usenet)("tcp4", "127.0.0.1:119", f)
	if n := strings.Count(buf.String(), "level=WARN"); n != 3 {
		t.Fatalf("%d warnings after a changed setting, want 3", n)
	}
}

// TestDSCPValues fails if a name or number is not read to the value it
// stands for, if a value out of range is accepted, or if a setting does not
// survive being stored.
func TestDSCPValues(t *testing.T) {
	for in, want := range map[string]int{
		"CS0": 0, "cs1": 8, "AF11": 10, "af43": 38, "EF": 46, "LE": 1, "CS7": 56, "63": 63, "0": 0, "18": 18, " AF21 ": 18, "": Unset,
	} {
		if got, err := Parse(in); err != nil || got != want {
			t.Errorf("Parse(%q) = %d, %v, want %d", in, got, err, want)
		}
	}
	for _, bad := range []string{"64", "-1", "CS8", "AF14", "x", "1.5"} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("Parse(%q) accepted", bad)
		}
	}
	if Name(8) != "CS1" || Name(46) != "EF" || Name(63) != "63" || Name(Unset) != "" {
		t.Errorf("names: %q %q %q %q", Name(8), Name(46), Name(63), Name(Unset))
	}
	d := Default()
	if d.Enabled || d.Value[Usenet] != 8 || d.Value[Download] != 8 || d.Value[API] != Unset || d.Value[Web] != Unset {
		t.Fatalf("default = %+v, want off with CS1 for the two downloads", d)
	}
	in := Config{Enabled: true, Value: map[Class]int{Usenet: 8, Download: 10, API: 46, Web: Unset}}
	out, err := Unmarshal(Marshal(in))
	if err != nil || out.Enabled != in.Enabled {
		t.Fatalf("round trip: %+v, %v", out, err)
	}
	for _, k := range Classes {
		if out.Value[k] != in.Value[k] {
			t.Errorf("class %s = %d after a round trip, want %d", k, out.Value[k], in.Value[k])
		}
	}
	if c, err := Unmarshal(""); err != nil || c.Enabled {
		t.Fatalf("an empty stored value = %+v, %v, want the default (off)", c, err)
	}
	if _, err := Unmarshal("{"); err == nil {
		t.Fatal("a broken stored value was accepted")
	}
}
