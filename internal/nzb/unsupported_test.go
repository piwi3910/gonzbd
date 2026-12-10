package nzb

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"strings"
	"testing"
)

const uGoodNZB = `<?xml version="1.0" encoding="UTF-8"?>
<nzb xmlns="http://www.newzbin.com/DTD/2003/nzb"><file poster="p" date="1" subject="&quot;a.bin&quot; yEnc (1/1)">
<groups><group>alt.binaries.test</group></groups><segments><segment bytes="10" number="1">id1@x</segment></segments></file></nzb>`

func ugz(t *testing.T, s string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	if _, err := w.Write([]byte(s)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func uzip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for _, name := range []string{"a.nzb", "b.nzb", "readme.txt", "sub/c.nzb"} {
		body, ok := files[name]
		if !ok {
			continue
		}
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// TestUnsupportedInputsFailClearly: every input the compatibility profile
// (docs/compatibility.md) lists as unsupported is rejected with an error and
// yields no NZB, so nothing can be queued from it.
func TestUnsupportedInputsFailClearly(t *testing.T) {
	billion := `<?xml version="1.0"?><!DOCTYPE nzb [
<!ENTITY a "aaaaaaaaaa"><!ENTITY b "&a;&a;&a;&a;&a;&a;&a;&a;&a;&a;"><!ENTITY c "&b;&b;&b;&b;&b;&b;&b;&b;&b;&b;">
<!ENTITY d "&c;&c;&c;&c;&c;&c;&c;&c;&c;&c;">]>
<nzb><file subject="s"><segments><segment bytes="1" number="1">&d;</segment></segments></file></nzb>`
	xxe := `<?xml version="1.0"?><!DOCTYPE nzb [<!ENTITY x SYSTEM "file:///etc/passwd">]>
<nzb><file subject="s"><segments><segment bytes="1" number="1">&x;</segment></segments></file></nzb>`
	hugeText := `<nzb><file subject="s"><segments><segment bytes="1" number="1">` + strings.Repeat("a", maxTextBytes+1) + `</segment></segments></file></nzb>`
	utf16 := []byte{0xff, 0xfe, '<', 0, 'n', 0, 'z', 0, 'b', 0, '>', 0}
	latin1 := "<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?><nzb><file subject=\"caf\xe9\"><segments><segment bytes=\"1\" number=\"1\">i@x</segment></segments></file></nzb>"
	badGz := ugz(t, uGoodNZB)[:20]
	badZip := uzip(t, map[string]string{"a.nzb": uGoodNZB})
	badZip = badZip[:len(badZip)/2]

	cases := []struct {
		name    string
		file    string
		data    []byte
		wantErr error  // errors.Is target, or nil
		wantMsg string // substring of the error text
	}{
		// Fails if: Open accepts an empty upload.
		{"empty_input", "x.nzb", nil, ErrUnsupported, "empty input"},
		// Fails if: a document with no <file> is accepted as a job with nothing to download.
		{"no_files", "x.nzb", []byte(`<nzb></nzb>`), ErrUnsupported, "no files with segments"},
		// Fails if: a file without segments counts as content.
		{"file_without_segments", "x.nzb", []byte(`<nzb><file subject="s"><segments></segments></file></nzb>`), ErrUnsupported, "no files with segments"},
		// Fails if: a segment with an empty message-id is kept and later fetched as "<>".
		{"segment_without_message_id", "x.nzb", []byte(`<nzb><file subject="s"><segments><segment bytes="1" number="1"> </segment></segments></file></nzb>`), ErrUnsupported, "no files with segments"},
		// Fails if: the strict XML decoder is relaxed and an unclosed document is accepted.
		{"malformed_xml_unclosed", "x.nzb", []byte(`<nzb><file subject="s"><segments><segment bytes="1" number="1">i@x</segment>`), nil, "nzb: parse"},
		// Fails if: mismatched tags are tolerated.
		{"malformed_xml_mismatched", "x.nzb", []byte(`<nzb><file></nzb></file>`), nil, "nzb: parse"},
		// Fails if: the root element is no longer checked.
		{"not_an_nzb_root", "x.nzb", []byte(`<html><body>login</body></html>`), ErrUnsupported, "not <nzb>"},
		// Fails if: plain text is treated as XML.
		{"plain_text", "x.nzb", []byte("this is not an nzb"), ErrUnsupported, "unrecognised content"},
		// Fails if: the file extension is trusted over the content.
		{"extension_does_not_make_gzip", "x.nzb.gz", []byte("this is not gzip"), ErrUnsupported, "corrupt gzip"},
		// Fails if: a custom entity is expanded (billion laughs); Go's strict decoder must keep rejecting them.
		{"dtd_entity_expansion", "x.nzb", []byte(billion), nil, "entity"},
		// Fails if: an external entity (XXE) is resolved or silently ignored.
		{"dtd_external_entity", "x.nzb", []byte(xxe), nil, "entity"},
		// Fails if: the per-element text cap (maxTextBytes) is removed.
		{"oversized_element_text", "x.nzb", []byte(hugeText), nil, "exceeds"},
		// Fails if: UTF-16 input is sniffed as XML and passed on as garbage.
		{"utf16_document", "x.nzb", utf16, ErrUnsupported, "unrecognised content"},
		// Fails if: a declared non-UTF-8 charset is passed through and mangled bytes are accepted.
		{"latin1_declared_charset", "x.nzb", []byte(latin1), nil, "nzb: parse"},
		// Fails if: a RAR upload is parsed or reported as an unspecific error.
		{"rar_container", "x.rar", []byte("Rar!\x1a\x07\x00 rest"), ErrUnsupported, "RAR archives"},
		// Fails if: a 7z upload is accepted by extension or content.
		{"7z_container", "x.7z", []byte("7z\xbc\xaf\x27\x1c\x00\x04rest-of-archive"), ErrUnsupported, "unrecognised content"},
		// Fails if: tar content is accepted.
		{"tar_container", "x.tar", append([]byte("a.nzb"), make([]byte, 600)...), ErrUnsupported, "unrecognised content"},
		// Fails if: a truncated gzip stream is accepted.
		{"truncated_gzip", "x.nzb.gz", badGz, nil, "nzb"},
		// Fails if: a gzip whose payload is not XML is accepted.
		{"gzip_of_non_xml", "x.nzb.gz", ugz(t, "plain text payload"), ErrUnsupported, "payload is not XML"},
		// Fails if: a bzip2 header with a corrupt stream is accepted.
		{"corrupt_bzip2", "x.nzb.bz2", []byte("BZh9garbage-not-bzip2-data"), nil, "nzb"},
		// Fails if: a truncated zip is accepted.
		{"corrupt_zip", "x.zip", badZip, ErrUnsupported, "corrupt zip"},
		// Fails if: a zip without any .nzb member yields an empty success.
		{"zip_without_nzb", "x.zip", uzip(t, map[string]string{"readme.txt": "hello"}), ErrUnsupported, "no .nzb files"},
		// Fails if: a bad member is skipped and only the good ones are returned.
		{"zip_with_one_bad_member", "x.zip", uzip(t, map[string]string{"a.nzb": uGoodNZB, "b.nzb": "<nzb></nzb>"}), ErrUnsupported, `zip member "b.nzb"`},
		// Fails if: an empty-but-valid zip is accepted.
		{"empty_zip", "x.zip", uzip(t, nil), ErrUnsupported, "no .nzb files"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			docs, err := Open(c.file, bytes.NewReader(c.data))
			if err == nil {
				t.Fatalf("accepted unsupported input, got %d documents", len(docs))
			}
			if docs != nil {
				t.Fatalf("returned %d documents alongside error %v", len(docs), err)
			}
			if c.wantErr != nil && !errors.Is(err, c.wantErr) {
				t.Fatalf("error %v is not %v", err, c.wantErr)
			}
			if !strings.Contains(err.Error(), c.wantMsg) {
				t.Fatalf("error %q does not mention %q", err, c.wantMsg)
			}
		})
	}

	// The positive controls keep the table honest: the same containers with
	// valid content are accepted.
	t.Run("gzip_decompression_bomb", func(t *testing.T) {
		// Fails if: a compressed NZB may expand without bound before parsing fails.
		defer func(old int64) { maxDecompressedBytes = old }(maxDecompressedBytes)
		maxDecompressedBytes = 1 << 20 // the real cap is 256 MiB; same code path
		var b bytes.Buffer
		w, _ := gzip.NewWriterLevel(&b, gzip.BestSpeed)
		_, _ = w.Write([]byte("<nzb>"))
		pad := bytes.Repeat([]byte("<!---->"), 1<<16)
		for range 4 {
			_, _ = w.Write(pad)
		}
		_, _ = w.Write([]byte("</nzb>"))
		_ = w.Close()
		got, err := Open("bomb.nzb.gz", &b)
		if !errors.Is(err, ErrTooLarge) || got != nil {
			t.Fatalf("Open = %v, %v; want ErrTooLarge and no NZB", got, err)
		}
	})
	t.Run("controls_are_accepted", func(t *testing.T) {
		for name, data := range map[string][]byte{
			"x.nzb":    []byte(uGoodNZB),
			"x.nzb.gz": ugz(t, uGoodNZB),
			"x.zip":    uzip(t, map[string]string{"a.nzb": uGoodNZB, "readme.txt": "x"}),
		} {
			docs, err := Open(name, bytes.NewReader(data))
			if err != nil || len(docs) != 1 || len(docs[0].Files) != 1 {
				t.Fatalf("%s: %v %v", name, docs, err)
			}
		}
	})
}
