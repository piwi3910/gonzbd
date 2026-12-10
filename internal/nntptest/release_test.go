package nntptest

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"maps"
	"strings"
	"testing"
)

func testSpec() ReleaseSpec {
	return ReleaseSpec{
		Name:        "My.Release",
		ArticleSize: 3000,
		Files:       []FileSpec{{Name: "a.bin", Size: 10000}, {Name: "b & c.bin", Size: 2500}},
	}
}

// TestReleaseDeterministic fails if a seed stops reproducing the same bytes,
// or if different seeds stop producing different content.
func TestReleaseDeterministic(t *testing.T) {
	a, b := GenerateRelease(7, testSpec()), GenerateRelease(7, testSpec())
	if !bytes.Equal(a.NZB, b.NZB) || !maps.EqualFunc(a.Articles, b.Articles, bytes.Equal) {
		t.Fatal("same seed produced different articles or NZB")
	}
	for i := range a.Files {
		if !bytes.Equal(a.Files[i].Data, b.Files[i].Data) {
			t.Fatalf("file %d differs for the same seed", i)
		}
	}
	c := GenerateRelease(8, testSpec())
	if bytes.Equal(a.Files[0].Data, c.Files[0].Data) || bytes.Equal(a.NZB, c.NZB) {
		t.Fatal("different seeds produced identical content")
	}
}

// TestReleaseNZB fails if the NZB stops being valid XML or stops listing every
// file and every segment with the right numbering and sizes.
func TestReleaseNZB(t *testing.T) {
	rel := GenerateRelease(3, testSpec())
	var doc struct {
		Files []struct {
			Subject  string `xml:"subject,attr"`
			Segments []struct {
				Bytes  int    `xml:"bytes,attr"`
				Number int    `xml:"number,attr"`
				ID     string `xml:",chardata"`
			} `xml:"segments>segment"`
		} `xml:"file"`
	}
	if err := xml.Unmarshal(rel.NZB, &doc); err != nil {
		t.Fatalf("NZB is not valid XML: %v", err)
	}
	if len(doc.Files) != 2 {
		t.Fatalf("%d files in NZB", len(doc.Files))
	}
	wantSegs := []int{4, 1}
	total := 0
	for i, f := range doc.Files {
		name := rel.Files[i].Name
		if !strings.Contains(f.Subject, `"`+name+`"`) || !strings.Contains(f.Subject, fmt.Sprintf("(1/%d)", wantSegs[i])) {
			t.Errorf("subject %q lacks quoted name or part count", f.Subject)
		}
		if len(f.Segments) != wantSegs[i] {
			t.Fatalf("file %d: %d segments, want %d", i, len(f.Segments), wantSegs[i])
		}
		for j, s := range f.Segments {
			body, ok := rel.Articles[s.ID]
			if !ok || s.Number != j+1 || s.Bytes != len(body) {
				t.Errorf("segment %d of file %d inconsistent with its article", j+1, i)
			}
			total++
		}
	}
	if total != len(rel.Articles) {
		t.Fatalf("NZB lists %d segments but release has %d articles", total, len(rel.Articles))
	}
}

// TestReleaseArticlesAreWireSafe fails if an article stops being CRLF-terminated
// or contains an undoubled leading dot (which would end the body early).
func TestReleaseArticlesAreWireSafe(t *testing.T) {
	rel := GenerateRelease(5, ReleaseSpec{Name: "x", ArticleSize: 50000, Files: []FileSpec{{Name: "f", Size: 200000}}})
	for id, body := range rel.Articles {
		if !bytes.HasSuffix(body, []byte("\r\n")) {
			t.Fatalf("%s not CRLF-terminated", id)
		}
		for _, l := range bytes.Split(bytes.TrimSuffix(body, []byte("\r\n")), []byte("\r\n")) {
			if bytes.Equal(l, []byte(".")) {
				t.Fatalf("%s contains a bare dot line", id)
			}
		}
	}
}

// TestGenerateReleaseUsesGivenData fails if FileSpec.Data is ignored (real
// PAR2 or archive bytes would be replaced by random data).
func TestGenerateReleaseUsesGivenData(t *testing.T) {
	data := []byte("PAR2\x00PKT given content, not random")
	rel := GenerateRelease(1, ReleaseSpec{Name: "d", Files: []FileSpec{{Name: "x.par2", Data: data}, {Name: "r.bin", Size: 10}}})
	if string(rel.Files[0].Data) != string(data) || len(rel.Files[1].Data) != 10 {
		t.Fatalf("files %q / %d bytes", rel.Files[0].Data, len(rel.Files[1].Data))
	}
}
