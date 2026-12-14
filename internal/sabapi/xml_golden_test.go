package sabapi

import (
	"os"
	"path/filepath"
	"testing"
)

// TestSabXMLGolden renders the JSON answers a SABnzbd 5.1.3 container gave
// (lscr.io/linuxserver/sabnzbd, the image test/compare pins) and requires the
// bytes of the XML the same container gave for the same call: framing, root
// names, list item names, boolean casing and escaping. The pairs in
// testdata/sab5-xml were captured with curl from that container, queue and
// warnings with a job and warnings present. Fails if the rendering drifts
// from SABnzbd's XmlOutputFactory.
func TestSabXMLGolden(t *testing.T) {
	// root is the key the mode names as its root for a plain value, as the
	// handlers do with xmlRoot.
	cases := []struct{ name, root string }{
		{"version", "version"}, {"auth", "auth"}, {"change_cat_false", "status"},
		{"get_cats", ""}, {"history", ""}, {"server_stats", ""}, {"pause", ""},
		{"queue_job", ""}, {"warnings_one", ""}, {"retry_error", ""}, {"addlocalfile_error", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			js, err := os.ReadFile(filepath.Join("testdata", "sab5-xml", tc.name+".json"))
			if err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(filepath.Join("testdata", "sab5-xml", tc.name+".xml"))
			if err != nil {
				t.Fatal(err)
			}
			got, err := jsonToXML(js, tc.root)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != string(want) {
				t.Fatalf("XML differs from SABnzbd's\n--- got\n%s\n--- want\n%s", got, want)
			}
		})
	}
	// The list item names SABnzbd's own addlocalfile answer shows (captured
	// with a job added and a name holding an ampersand).
	got, err := jsonToXML([]byte(`{"status":true,"nzo_ids":["abc"],"name":"Test & Co <x> \"q\""}`), "")
	if err != nil {
		t.Fatal(err)
	}
	want := "<?xml version=\"1.0\" encoding=\"UTF-8\" ?>\n<result><status>True</status>\n<nzo_ids><item>abc</item>\n</nzo_ids>\n" +
		"<name>Test &amp; Co &lt;x&gt; \"q\"</name>\n</result>\n\n"
	if string(got) != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
