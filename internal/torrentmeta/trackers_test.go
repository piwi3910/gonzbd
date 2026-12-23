package torrentmeta

import (
	"errors"
	"strings"
	"testing"
)

// TestTrackerURLs fails if a tracker address that cannot be used is accepted, or a passkey survives the
// redaction of an address, an error message or a list a client names a tracker from.
func TestTrackerURLs(t *testing.T) {
	for _, bad := range []string{"", "ftp://tr.example/announce", "http://", "tr.example/announce", "http://tr.example/a b", "ws://tr.example/", "http://tr.example:0/announce", "javascript:alert(1)", "http://tr.example/\x00"} {
		if _, err := ParseTracker(bad); !errors.Is(err, ErrTrackerInvalid) {
			t.Errorf("%q was accepted (%v)", bad, err)
		}
	}
	for _, good := range []string{"http://tr.example/announce", " https://tr.example:8443/announce?x=1 ", "udp://tr.example:6969/announce"} {
		if _, err := ParseTracker(good); err != nil {
			t.Errorf("%q refused: %v", good, err)
		}
	}
	const pk = "0123456789abcdef0123456789abcdef"
	for in, want := range map[string]string{ //nolint:gosec // a made-up passkey
		"https://tr.example/" + pk + "/announce":                                     "https://tr.example/REDACTED/announce",
		"https://tr.example/announce/" + pk:                                          "https://tr.example/announce/REDACTED",
		"https://tr.example/announce?passkey=" + pk:                                  "https://tr.example/announce?passkey=REDACTED",
		"https://user:pw@tr.example/announce":                                        "https://REDACTED@tr.example/announce",
		"udp://tr.example:6969/announce":                                             "udp://tr.example:6969/announce",
		"https://tr.example/announce?authkey=" + pk + "&torrent_pass=" + pk + "&x=1": "https://tr.example/announce?authkey=REDACTED&torrent_pass=REDACTED&x=1",
	} {
		got := Redact(in)
		if strings.Contains(got, pk) {
			t.Errorf("Redact(%q) = %q keeps the passkey", in, got)
		}
		if got != want {
			t.Errorf("Redact(%q) = %q, want %q", in, got, want)
		}
	}
	msg := RedactText(`Get "https://tr.example/`+pk+`/announce?info_hash=x": dial tcp 10.0.0.1:443: refused; also udp://other.example/`+pk, "https://tr.example/"+pk+"/announce")
	if strings.Contains(msg, pk) {
		t.Errorf("a passkey is left in %q", msg)
	}
}

// TestTrackerTiers fails if adding, editing or removing a tracker changes another tracker, loses the
// tier it is in, allows a duplicate, or names the wrong tracker from a redacted address.
func TestTrackerTiers(t *testing.T) {
	const pk = "0123456789abcdef0123456789abcdef"
	l := Tiers{{"http://a.example/announce"}, {"https://b.example/" + pk + "/announce", "udp://c.example:1/announce"}}
	l, err := l.Add("http://d.example/announce", 0)
	if err != nil || len(l[0]) != 2 || l[0][1] != "http://d.example/announce" {
		t.Fatalf("add to a tier: %v %v", l, err)
	}
	if l, err = l.Add("http://e.example/announce", 9); err != nil || len(l) != 3 {
		t.Fatalf("add as a new tier: %v %v", l, err)
	}
	if _, err = l.Add("http://a.example/announce", 0); !errors.Is(err, ErrTrackerDuplicate) {
		t.Fatalf("a duplicate: %v", err)
	}
	red := Redact("https://b.example/" + pk + "/announce")
	e, err := l.Edit(red, "https://b2.example/"+pk+"/announce")
	if err != nil || e[1][0] != "https://b2.example/"+pk+"/announce" || l[1][0] != "https://b.example/"+pk+"/announce" {
		t.Fatalf("edit by redacted address: %v %v (the original must not change)", e, err)
	}
	if _, err = l.Edit("http://nobody.example/announce", "http://x.example/announce"); !errors.Is(err, ErrTrackerNotFound) {
		t.Fatalf("edit a tracker that is not there: %v", err)
	}
	if _, err = l.Edit("http://a.example/announce", "http://e.example/announce"); !errors.Is(err, ErrTrackerDuplicate) {
		t.Fatalf("edit into a duplicate: %v", err)
	}
	r, err := l.Remove("http://e.example/announce")
	if err != nil || len(r) != 2 {
		t.Fatalf("removing the only tracker of a tier drops the tier: %v %v", r, err)
	}
	amb := Tiers{{"https://b.example/" + pk + "/announce", "https://b.example/" + strings.Repeat("f", 32) + "/announce"}}
	if _, err = amb.Remove(Redact(amb[0][0])); !errors.Is(err, ErrTrackerAmbiguous) {
		t.Fatalf("two trackers with one redacted address: %v", err)
	}
	if _, err = amb.Remove(amb[0][1]); err != nil {
		t.Fatalf("the full address resolves it: %v", err)
	}
	c, err := Clean(Tiers{{"http://a.example/announce", "http://a.example/announce"}, {}, {"udp://c.example:1/x"}})
	if err != nil || len(c) != 2 || len(c[0]) != 1 {
		t.Fatalf("clean: %v %v", c, err)
	}
	if _, err = Clean(Tiers{{"nope"}}); !errors.Is(err, ErrTrackerInvalid) {
		t.Fatalf("clean validates: %v", err)
	}
}
