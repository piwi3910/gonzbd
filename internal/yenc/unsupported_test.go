package yenc

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

// TestUnsupportedInputsFailClearly: every article form the compatibility
// profile (docs/compatibility.md) lists as unsupported or invalid is rejected
// with a specific error, and no decoded bytes are appended to dst.
func TestUnsupportedInputsFailClearly(t *testing.T) {
	data := []byte("abcdefghijklmnopqrstuvwxyz0123456789")
	single := string(Encode(PartInfo{Name: "a.bin", FileSize: int64(len(data))}, data))
	multi := string(Encode(PartInfo{Name: "a.bin", Part: 2, Total: 3, FileSize: 100, Begin: 41, End: 40 + int64(len(data))}, data))
	lines := func(s string) []string { return strings.SplitAfter(s, "\r\n") }
	// dataLine is the single encoded data line of single/multi.
	dataLine := lines(single)[1]

	// flip changes the first encoded data byte to another plain character, so
	// size and line structure survive and only the CRC differs.
	flip := strings.Replace(single, dataLine, "x"+dataLine[1:], 1)
	uu := "begin 644 a.bin\r\nM86)C9&5F9VAI:FMLUUUUUUUUUUUUUUUUUUUUUUUUUUUUUUUUUUUU\r\n`\r\nend\r\n"
	mime := "MIME-Version: 1.0\r\nContent-Type: application/octet-stream; name=a.bin\r\nContent-Transfer-Encoding: base64\r\n\r\nYWJjZGVmZ2hpamtsbW5vcHFyc3R1dnd4eXo=\r\n"
	cut := lines(single)[0] + dataLine[:20] + "\r\n"
	cutMidData := single[:len(lines(single)[0])+10]

	cases := []struct {
		name    string
		body    string
		wantErr error
		wantMsg string
	}{
		// Fails if: an empty body decodes to an empty success.
		{"empty_body", "", ErrNoYEnc, ""},
		// Fails if: a non-yEnc body is passed through as data.
		{"plain_text_body", "just some text\r\nwithout any header\r\n", ErrNoYEnc, ""},
		// Fails if: UUencoded bodies start being "decoded" as yEnc data.
		{"uuencoded_body", uu, ErrNoYEnc, ""},
		// Fails if: MIME/base64 attachments start being accepted as yEnc.
		{"mime_base64_body", mime, ErrNoYEnc, ""},
		// Fails if: =ybegin is accepted when it does not start a line.
		{"ybegin_not_at_line_start", "x =ybegin line=128 size=1 name=a\r\n" + dataLine + "=yend size=1\r\n", ErrNoYEnc, ""},
		// Fails if: =ybegin without size= (the yEnc 1.0 draft form) is accepted.
		{"ybegin_without_size", "=ybegin line=128 name=a.bin\r\n" + dataLine + "=yend size=36\r\n", ErrFormat, "missing size"},
		// Fails if: a non-numeric size is treated as zero.
		{"ybegin_bad_size", strings.Replace(single, "size=36", "size=abc", 1), ErrFormat, "bad size"},
		// Fails if: a negative size is accepted.
		{"ybegin_negative_size", strings.Replace(single, "size=36", "size=-1", 1), ErrFormat, "bad size"},
		// Fails if: a multi-part article (part=) without =ypart is accepted, leaving no offset to write at.
		{"multipart_without_ypart", strings.Replace(multi, lines(multi)[1], "", 1), ErrFormat, "=ypart"},
		// Fails if: =ypart without begin= is accepted.
		{"ypart_without_begin", strings.Replace(multi, "begin=41 ", "", 1), ErrFormat, "missing begin"},
		// Fails if: =ypart without end= is accepted.
		{"ypart_without_end", strings.Replace(multi, "end=76", "", 1), ErrFormat, "missing end"},
		// Fails if: a zero-based begin offset (yEnc offsets are 1-based) is accepted.
		{"ypart_zero_begin", strings.Replace(multi, "begin=41", "begin=0", 1), ErrFormat, "bad =ypart range"},
		// Fails if: end < begin is accepted.
		{"ypart_end_before_begin", strings.Replace(multi, "end=76", "end=10", 1), ErrFormat, "bad =ypart range"},
		// Fails if: the =ypart range may disagree with the decoded size.
		{"ypart_range_size_mismatch", strings.Replace(multi, "end=76", "end=80", 1), ErrSize, "=ypart range"},
		// Fails if: a body without =yend (truncated article) is accepted.
		{"missing_yend", strings.Join(lines(single)[:2], ""), ErrFormat, "no =yend"},
		// Fails if: a body cut in the middle of the data is accepted.
		{"truncated_mid_data", cutMidData, ErrFormat, "no =yend"},
		// Fails if: a header-only article with a lying =yend size is accepted.
		{"truncated_data_with_yend", cut + "=yend size=36 crc32=00000000\r\n", ErrSize, "decoded"},
		// Fails if: =yend without size= is accepted.
		{"yend_without_size", strings.Replace(single, "size=36 ", "", 1), ErrFormat, "missing size"},
		// Fails if: =yend size is not compared with the decoded size.
		{"yend_size_mismatch", strings.Replace(single, "=yend size=36", "=yend size=37", 1), ErrSize, "=yend size"},
		// Fails if: the CRC32 check of single-part articles is skipped.
		{"crc_mismatch_single", flip, ErrCRC, "want"},
		// Fails if: the pcrc32 check of multi-part articles is skipped.
		{"crc_mismatch_multi", strings.Replace(multi, dataLine, "x"+dataLine[1:], 1), ErrCRC, "want"},
		// Fails if: an unparsable crc value is ignored (which would disable the check).
		{"crc_not_hex", strings.Replace(single, "crc32=", "crc32=zz", 1), ErrFormat, "bad crc32"},
		// Fails if: a CRC wider than 32 bits is truncated instead of rejected.
		{"crc_too_wide", strings.Replace(single, "crc32=", "crc32=1", 1), ErrFormat, "bad crc32"},
	}
	prefix := []byte("existing-bytes")
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dst := append([]byte(nil), prefix...)
			_, out, err := DecodeArticle([]byte(c.body), dst)
			if err == nil {
				t.Fatalf("accepted unsupported article, decoded %d bytes", len(out)-len(prefix))
			}
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("error %v is not %v", err, c.wantErr)
			}
			if !strings.Contains(err.Error(), c.wantMsg) {
				t.Fatalf("error %q does not mention %q", err, c.wantMsg)
			}
			if !bytes.Equal(out, prefix) {
				t.Fatalf("output %q is not the untouched dst %q: bytes leaked from a rejected article", out, prefix)
			}
		})
	}

	t.Run("controls_are_accepted", func(t *testing.T) {
		for name, body := range map[string]string{"single": single, "multi": multi} {
			_, out, err := DecodeArticle([]byte(body), nil)
			if err != nil || !bytes.Equal(out, data) {
				t.Fatalf("%s: %v %q", name, err, out)
			}
		}
	})
}
