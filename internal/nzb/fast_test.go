package nzb

import (
	"bytes"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// sameAsParse fails when the fast path accepts a document and the streaming
// parser reads it differently, or rejects it.
func sameAsParse(t testing.TB, data []byte) (fast bool) {
	t.Helper()
	got, ok := parseFast(data)
	if !ok {
		return false
	}
	want, err := Parse(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("fast path accepted a document Parse rejects (%v):\n%s", err, data)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("fast path and Parse disagree on:\n%s\nfast: %+v\nparse: %+v", data, got, want)
	}
	return true
}

func TestFastMatchesParse(t *testing.T) {
	show, err := os.ReadFile("testdata/show.nzb")
	if err != nil {
		t.Fatal(err)
	}
	seg := `<segment bytes="10" number="1">a@b</segment>`
	wrap := func(inner string) []byte {
		return []byte(`<?xml version="1.0" encoding="UTF-8"?><nzb xmlns="http://www.newzbin.com/DTD/2003/nzb">` + inner + `</nzb>`)
	}
	file := func(attrs, body string) string {
		return `<file ` + attrs + `><groups><group>alt.a</group></groups><segments>` + body + `</segments></file>`
	}
	cases := map[string][]byte{
		"fixture":     show,
		"plain":       wrap(file(`poster="p" date="1" subject="&quot;x.bin&quot; yEnc (1/1)"`, seg)),
		"entities":    wrap(file(`poster="a&amp;b" date="1" subject="&#34;x&#x2e;bin&#34; &lt;&gt; &apos;"`, seg)),
		"single":      wrap(file(`poster='p' subject='"x.bin" (1/1)'`, seg)),
		"selfclosing": wrap(file(`poster="p" subject="x.bin"`, seg+`<segment bytes="1" number="2"/>`)),
		"blanks":      wrap("\n  " + file(`poster="p"  subject = "x.bin" `, "\n"+seg+"\n") + "\n"),
		"meta":        wrap(`<head><meta type="Password">s&amp;cret</meta><META type="x"> y </META></head>` + file(`subject="x.bin"`, seg)),
		"upper":       []byte(`<NZB><FILE subject="x.bin"><SEGMENTS><SEGMENT bytes="1" number="1">&lt;id@x&gt;</SEGMENT></SEGMENTS></FILE></NZB>`),
		"doctype":     []byte("<?xml version=\"1.0\"?>\n<!DOCTYPE nzb PUBLIC \"-//newzBin//DTD NZB 1.1//EN\" \"http://www.newzbin.com/DTD/nzb/nzb-1.1.dtd\">\n<nzb>" + file(`subject="x.bin"`, seg) + "</nzb>"),
		"unicode":     wrap(file("subject=\"é中.bin\"", seg)),
		"dupattr":     wrap(file(`subject="a" subject="b"`, seg)),
		"mixed":       wrap(`text<file subject="x.bin"><segments>pre` + seg + `post</segments></file>tail`),
		"empty":       wrap(``),
		"dupsegment":  wrap(file(`subject="x.bin"`, seg+seg+`<segment bytes="5" number="0">z@b</segment>`)),
	}
	fast := 0
	for name, data := range cases {
		if sameAsParse(t, data) {
			fast++
		} else {
			t.Logf("%s: left to Parse", name)
		}
	}
	if fast < 8 {
		t.Errorf("only %d of %d documents took the fast path", fast, len(cases))
	}
}

// TestFastLeavesToParse lists inputs the scanner must not accept on its own:
// either Parse rejects them or they need encoding/xml's reading.
func TestFastLeavesToParse(t *testing.T) {
	good := `<file subject="x.bin"><segments><segment bytes="1" number="1">a@b</segment></segments></file>`
	for name, doc := range map[string]string{
		"comment":         `<nzb><!-- c -->` + good + `</nzb>`,
		"cdata":           `<nzb><file subject="x.bin"><segments><segment bytes="1" number="1"><![CDATA[a@b]]></segment></segments></file></nzb>`,
		"pi":              `<nzb><?x y?>` + good + `</nzb>`,
		"namespaced":      `<n:nzb xmlns:n="u">` + good + `</n:nzb>`,
		"mismatch":        `<nzb>` + good + `</NZB>`,
		"unclosed":        `<nzb>` + good,
		"unknown entity":  `<nzb><file subject="&nbsp;"><segments><segment bytes="1" number="1">a@b</segment></segments></file></nzb>`,
		"bare ampersand":  `<nzb><file subject="a & b"><segments><segment bytes="1" number="1">a@b</segment></segments></file></nzb>`,
		"lt in attribute": `<nzb><file subject="a < b"><segments><segment bytes="1" number="1">a@b</segment></segments></file></nzb>`,
		"unquoted":        `<nzb><file subject=x>` + `</file></nzb>`,
		"trailing":        `<nzb>` + good + `</nzb>junk`,
		"second root":     `<nzb>` + good + `</nzb><nzb>` + good + `</nzb>`,
		"cr":              "<nzb>\r\n" + good + `</nzb>`,
		"control":         "<nzb>" + good + "\x01</nzb>",
		"bom":             "\xef\xbb\xbf<nzb>" + good + `</nzb>`,
		"bad utf8":        "<nzb><file subject=\"\xff\"><segments><segment bytes=\"1\" number=\"1\">a@b</segment></segments></file></nzb>",
		"wrong root":      `<other>` + good + `</other>`,
		"version 2":       `<?xml version="2.0"?><nzb>` + good + `</nzb>`,
		"cdata end":       `<nzb>]]>` + good + `</nzb>`,
		"no space attrs":  `<nzb><file subject="x.bin"poster="p"><segments><segment bytes="1" number="1">a@b</segment></segments></file></nzb>`,
	} {
		if _, ok := parseFast([]byte(doc)); ok && !strings.Contains(name, "comment") {
			if _, err := Parse(strings.NewReader(doc)); err != nil {
				t.Errorf("%s: fast path accepted a document Parse rejects: %v", name, err)
			}
		}
	}
	// The ones that must never be taken by the scanner.
	for name, doc := range map[string]string{
		"comment": `<nzb><!-- c -->` + good + `</nzb>`, "cdata": `<nzb><![CDATA[x]]>` + good + `</nzb>`,
		"namespaced": `<n:nzb xmlns:n="u">` + good + `</n:nzb>`, "mismatch": `<nzb>` + good + `</NZB>`,
		"unclosed": `<nzb>` + good, "bare ampersand": `<nzb><file subject="a & b"></file></nzb>`,
		"trailing": `<nzb>` + good + `</nzb>junk`, "cr": "<nzb>\r\n" + good + `</nzb>`,
		"bom": "\xef\xbb\xbf<nzb>" + good + `</nzb>`, "version 2": `<?xml version="2.0"?><nzb>` + good + `</nzb>`,
	} {
		if _, ok := parseFast([]byte(doc)); ok {
			t.Errorf("%s: the fast path took a document it must leave to Parse", name)
		}
	}
}

// TestParseBytesErrorsMatchParse: an invalid document gives the error Parse gives.
func TestParseBytesErrorsMatchParse(t *testing.T) {
	for _, doc := range []string{``, `<nzb></nzb>`, `<x/>`, `<nzb><file></file></nzb>`, `<nzb>`, `junk`} {
		_, e1 := ParseBytes([]byte(doc))
		_, e2 := Parse(strings.NewReader(doc))
		if fmt.Sprint(e1) != fmt.Sprint(e2) {
			t.Errorf("%q: ParseBytes error %v, Parse error %v", doc, e1, e2)
		}
	}
}

func FuzzFastMatchesParse(f *testing.F) {
	show, _ := os.ReadFile("testdata/show.nzb")
	f.Add(show)
	f.Add([]byte(`<nzb><file subject="a&amp;b" poster='p'><segments><segment bytes="1" number="1">a@b</segment></segments></file></nzb>`))
	f.Add([]byte("<?xml version=\"1.0\"?><!DOCTYPE nzb PUBLIC \"x\" \"y\"><nzb><head><meta type=\"a\">b</meta></head><file subject=\"x\"><segments><segment number=\"2\">c</segment><segment number=\"1\">d</segment></segments></file></nzb>"))
	f.Fuzz(func(t *testing.T, data []byte) { sameAsParse(t, data) })
}

func benchDoc(files int) []byte {
	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8"?><!DOCTYPE nzb PUBLIC "-//newzBin//DTD NZB 1.1//EN" "http://www.newzbin.com/DTD/nzb/nzb-1.1.dtd">` + "\n" + `<nzb xmlns="http://www.newzbin.com/DTD/2003/nzb"><head><meta type="name">bench</meta></head>` + "\n")
	for i := range files {
		fmt.Fprintf(&sb, `<file poster="p@example.com" date="1700000000" subject="[%d/%d] - &quot;file%05d.bin&quot; yEnc (1/1)"><groups><group>alt.binaries.test</group></groups><segments><segment bytes="131072" number="1">id%05d@bench.example</segment></segments></file>`+"\n", i+1, files, i, i)
	}
	sb.WriteString(`</nzb>`)
	return []byte(sb.String())
}

func BenchmarkParse2000Files(b *testing.B) {
	doc := benchDoc(2000)
	b.Run("stream", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := Parse(bytes.NewReader(doc)); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("bytes", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := ParseBytes(doc); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func TestBenchDocTakesFastPath(t *testing.T) {
	if !sameAsParse(t, benchDoc(50)) {
		t.Fatal("the typical indexer document did not take the fast path")
	}
}

// TestFirstQuotedMatchesRegexp: the hand-written scan picks what the regexp
// it replaced picked.
func TestFirstQuotedMatchesRegexp(t *testing.T) {
	re := regexp.MustCompile(`"([^"]*)"`)
	for _, s := range []string{``, `a`, `"`, `""`, `"a"`, `x "a b" y`, `"" "b"`, `" " "b"`, `"a`, `"a" "b"`, `""""x"`, `"  " yEnc "n.bin" (1/2)`, `a"b"c"d"`, `""x""`, `"\t" "\n" "z"`} {
		want := ""
		for _, m := range re.FindAllStringSubmatch(s, -1) {
			if strings.TrimSpace(m[1]) != "" {
				want = m[1]
				break
			}
		}
		if got := firstQuoted(s); got != want {
			t.Errorf("firstQuoted(%q) = %q, want %q", s, got, want)
		}
	}
}
