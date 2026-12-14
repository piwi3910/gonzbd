package stages

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const (
	hashA = "b082fa0beaa644d3aa01045d5b8d0b36"
	hashB = "e7f1c3a95d2b4086a1c9d0f3b5e87642"
	hashC = "0f9e8d7c6b5a49382716f5e4d3c2b1a0"
)

func vintBytes(v int) []byte {
	var out []byte
	for {
		b := byte(v & 0x7f)
		v >>= 7
		if v == 0 {
			return append(out, b)
		}
		out = append(out, b|0x80)
	}
}

// rar5Volume builds the start of a RAR 5 volume: signature, main header and
// the header of one file entry.
func rar5Volume(volume bool, num int, entry string) []byte {
	block := func(hdr []byte) []byte {
		var b bytes.Buffer
		b.Write([]byte{0, 0, 0, 0}) // CRC, not checked
		b.Write(vintBytes(len(hdr)))
		b.Write(hdr)
		return b.Bytes()
	}
	var out bytes.Buffer
	out.Write(rar5Magic)
	var main bytes.Buffer
	main.Write(vintBytes(1)) // main header
	main.Write(vintBytes(0))
	af := 0
	if volume {
		af |= 1
	}
	if num > 0 {
		af |= 2
	}
	main.Write(vintBytes(af))
	if num > 0 {
		main.Write(vintBytes(num))
	}
	out.Write(block(main.Bytes()))
	var file bytes.Buffer
	file.Write(vintBytes(2))
	file.Write(vintBytes(2)) // data size present
	file.Write(vintBytes(10))
	file.Write(vintBytes(0))   // file flags
	file.Write(vintBytes(100)) // unpacked size
	file.Write(vintBytes(0))   // attributes
	file.Write(vintBytes(0))   // compression
	file.Write(vintBytes(0))   // host os
	file.Write(vintBytes(len(entry)))
	file.WriteString(entry)
	out.Write(block(file.Bytes()))
	out.Write(make([]byte, 10))
	return out.Bytes()
}

// rar4Volume builds the start of a RAR 4 volume.
func rar4Volume(flags uint16, entry string, encrypted bool) []byte {
	var out bytes.Buffer
	out.Write(rar4Magic)
	mainFlags := flags
	if encrypted {
		mainFlags |= 0x0080
	}
	out.Write([]byte{0, 0, 0x73})
	out.Write(binary.LittleEndian.AppendUint16(nil, mainFlags))
	out.Write(binary.LittleEndian.AppendUint16(nil, uint16(13)))
	out.Write(make([]byte, 6))
	if encrypted {
		out.Write(make([]byte, 40)) // the rest is ciphertext
		return out.Bytes()
	}
	n := len(entry) % 200 // test names are short
	out.Write([]byte{0, 0, 0x74})
	out.Write(binary.LittleEndian.AppendUint16(nil, uint16(0x8000)))
	out.Write(binary.LittleEndian.AppendUint16(nil, uint16(32+n)))
	out.Write(binary.LittleEndian.AppendUint32(nil, 10)) // packed size
	out.Write(binary.LittleEndian.AppendUint32(nil, 10)) // unpacked size
	out.Write(make([]byte, 1+4+4+1+1))
	out.Write(binary.LittleEndian.AppendUint16(nil, uint16(n)))
	out.Write(make([]byte, 4)) // attributes
	out.WriteString(entry)
	out.Write(make([]byte, 10))
	return out.Bytes()
}

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func names(t *testing.T, dir string) []string {
	t.Helper()
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range ents {
		out = append(out, e.Name())
	}
	sort.Strings(out)
	return out
}

func eq(t *testing.T, got, want []string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

func TestObfuscated(t *testing.T) {
	for name, want := range map[string]bool{
		hashA:                    true,
		hashA + ".mkv":           true,
		hashA + ".rar":           true,
		"Xk3jD9sLq0aPz7Vb2N":     true,
		"The.Movie.2020.1080p":   false,
		"Show.S01E01.720p-GRP":   false,
		"Show S01E01.mkv":        false,
		"movie.mkv":              false,
		"abc123":                 false,
		"README":                 false,
		"Supercalifragilistic":   false,
		"a1b2c3d4e5f6a7b8":       true,
		"b082fa0beaa6.44d3aa0":   false,
		"Show.S01E01.part01.rar": false,
	} {
		if got := Obfuscated(name); got != want {
			t.Errorf("Obfuscated(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestDeobfuscateFromRarHeaders(t *testing.T) {
	t.Run("RAR 5 volumes are named from the first entry", func(t *testing.T) {
		dir := t.TempDir()
		write(t, filepath.Join(dir, hashA), rar5Volume(true, 0, "Show.S01E01.1080p-GRP.mkv"))
		write(t, filepath.Join(dir, hashB), rar5Volume(true, 2, "Show.S01E01.1080p-GRP.mkv"))
		write(t, filepath.Join(dir, hashC), rar5Volume(true, 1, "Show.S01E01.1080p-GRP.mkv"))
		write(t, filepath.Join(dir, "Show.nfo"), []byte("info"))
		var log bytes.Buffer
		n, err := Deobfuscate(dir, nil, "Some Job", &log)
		if err != nil || n != 3 {
			t.Fatalf("renamed %d, %v\n%s", n, err, log.String())
		}
		eq(t, names(t, dir), []string{
			"Show.S01E01.1080p-GRP.part01.rar", "Show.S01E01.1080p-GRP.part02.rar", "Show.S01E01.1080p-GRP.part03.rar", "Show.nfo",
		})
		// The number in the header decides the order, not the old names.
		b, _ := os.ReadFile(filepath.Join(dir, "Show.S01E01.1080p-GRP.part02.rar")) //nolint:gosec // a test file
		if info, _ := parseRAR(b); info.number != 1 {
			t.Fatalf("volume 2 holds number %d", info.number)
		}
		for _, want := range []string{hashA, "Show.S01E01.1080p-GRP.part01.rar"} {
			if !strings.Contains(log.String(), want) {
				t.Errorf("the log does not mention %q:\n%s", want, log.String())
			}
		}
		// The renamed set is found by the archive discovery.
		if f, _ := Discover(dir, true); len(f.First) != 1 || len(f.Orphans) != 0 {
			t.Fatalf("discovery found %+v", f)
		}
	})
	t.Run("a single archive", func(t *testing.T) {
		dir := t.TempDir()
		write(t, filepath.Join(dir, hashA+".bin"), rar5Volume(false, 0, `folder\Movie.2020.mkv`))
		if n, err := Deobfuscate(dir, nil, "Job", &bytes.Buffer{}); err != nil || n != 1 {
			t.Fatal(n, err)
		}
		eq(t, names(t, dir), []string{"Movie.2020.rar"})
	})
	t.Run("RAR 4 volumes follow the subject counters", func(t *testing.T) {
		dir := t.TempDir()
		write(t, filepath.Join(dir, hashA), rar4Volume(0x0001|0x0010|0x0100, "Movie.2020.avi", false))
		write(t, filepath.Join(dir, hashB), rar4Volume(0x0001|0x0010, "Movie.2020.avi", false))
		hints := map[string]Hint{
			hashA: {Subject: `[1/2] - "` + hashA + `" yEnc (1/3)`},
			hashB: {Subject: `[2/2] - "` + hashB + `" yEnc (1/3)`},
		}
		if n, err := Deobfuscate(dir, hints, "Job", &bytes.Buffer{}); err != nil || n != 2 {
			t.Fatal(n, err)
		}
		eq(t, names(t, dir), []string{"Movie.2020.part01.rar", "Movie.2020.part02.rar"})
	})
	t.Run("a set whose order is unknown is left alone", func(t *testing.T) {
		dir := t.TempDir()
		write(t, filepath.Join(dir, hashA), rar4Volume(0x0001|0x0010|0x0100, "Movie.2020.avi", false))
		write(t, filepath.Join(dir, hashB), rar4Volume(0x0001|0x0010, "Movie.2020.avi", false))
		var log bytes.Buffer
		if n, _ := Deobfuscate(dir, nil, "Job", &log); n != 0 {
			t.Fatalf("renamed %d\n%s", n, log.String())
		}
		if !strings.Contains(log.String(), "order") {
			t.Fatalf("the log does not say why:\n%s", log.String())
		}
	})
	t.Run("encrypted headers fall back to the job name", func(t *testing.T) {
		dir := t.TempDir()
		write(t, filepath.Join(dir, hashA), rar4Volume(0, "", true))
		if n, err := Deobfuscate(dir, nil, "My Job", &bytes.Buffer{}); err != nil || n != 1 {
			t.Fatal(n, err)
		}
		eq(t, names(t, dir), []string{"My Job.rar"})
	})
}

func TestDeobfuscateFromSubject(t *testing.T) {
	dir := t.TempDir()
	mkv := append([]byte("\x1a\x45\xdf\xa3"), make([]byte, 100)...)
	write(t, filepath.Join(dir, hashA), mkv)
	write(t, filepath.Join(dir, hashB), []byte("plain data with no signature"))
	write(t, filepath.Join(dir, "Real.Name.mkv"), mkv)
	hints := map[string]Hint{
		hashA:           {Subject: `My.Show.S01E01.720p-GRP [01/05] - "` + hashA + `" yEnc (1/50)`},
		hashB:           {Subject: `Another.Release.2021 [02/05] - "` + hashB + `" yEnc (1/50)`},
		"Real.Name.mkv": {Subject: `Other.Name [03/05] - "Real.Name.mkv" yEnc (1/50)`},
	}
	var log bytes.Buffer
	n, err := Deobfuscate(dir, hints, "Job", &log)
	if err != nil || n != 2 {
		t.Fatalf("renamed %d, %v\n%s", n, err, log.String())
	}
	// A file that already has a meaningful name keeps it.
	eq(t, names(t, dir), []string{"Another.Release.2021", "My.Show.S01E01.720p-GRP.mkv", "Real.Name.mkv"})
	if !strings.Contains(log.String(), "NZB subject") {
		t.Fatalf("the log does not name the source:\n%s", log.String())
	}
}

func TestSubjectName(t *testing.T) {
	for subject, want := range map[string]string{
		`My.Show.S01E01-GRP [01/50] - "x.mkv" yEnc (1/90)`: "My.Show.S01E01-GRP",
		`[01/50] - "` + hashA + `" yEnc (1/90)`:            "",
		`"` + hashA + `" yEnc (1/90)`:                      "",
		`"` + hashA + `.rar" yEnc (1/90)`:                  "",
	} {
		if got, _ := subjectName(subject); got != want {
			t.Errorf("subjectName(%q) = %q, want %q", subject, got, want)
		}
	}
}

func TestExtensionFromSignature(t *testing.T) {
	pad := func(b []byte, n int) []byte { return append(b, make([]byte, n)...) }
	ts := make([]byte, 400)
	ts[0], ts[188], ts[376] = 0x47, 0x47, 0x47
	iso := make([]byte, 0x8010)
	copy(iso[0x8001:], "CD001")
	for _, tc := range []struct {
		name string
		head []byte
		want string
	}{
		{"rar4", rar4Magic, ".rar"},
		{"rar5", rar5Magic, ".rar"},
		{"zip", pad([]byte("PK\x03\x04"), 20), ".zip"},
		{"7z", pad([]byte("7z\xbc\xaf\x27\x1c"), 20), ".7z"},
		{"matroska", pad([]byte("\x1a\x45\xdf\xa3"), 60), ".mkv"},
		{"webm", pad([]byte("\x1a\x45\xdf\xa3webm"), 60), ".webm"},
		{"mp4", append([]byte("\x00\x00\x00\x20ftypisom"), make([]byte, 20)...), ".mp4"},
		{"mov", append([]byte("\x00\x00\x00\x14ftypqt  "), make([]byte, 20)...), ".mov"},
		{"avi", append([]byte("RIFF\x00\x00\x00\x00AVI LIST"), make([]byte, 20)...), ".avi"},
		{"wmv", pad([]byte("\x30\x26\xb2\x75\x8e\x66\xcf\x11"), 20), ".wmv"},
		{"mpeg ps", pad([]byte("\x00\x00\x01\xba"), 20), ".mpg"},
		{"mpeg ts", ts, ".ts"},
		{"mp3", pad([]byte("ID3\x04"), 20), ".mp3"},
		{"flac", pad([]byte("fLaC"), 20), ".flac"},
		{"jpeg", pad([]byte("\xff\xd8\xff\xe0"), 20), ".jpg"},
		{"png", pad([]byte("\x89PNG\r\n\x1a\n"), 20), ".png"},
		{"par2", pad([]byte("PAR2\x00PKT"), 20), ".par2"},
		{"iso", iso, ".iso"},
		{"srt", []byte("1\r\n00:00:01,000 --> 00:00:02,000\r\nHello"), ".srt"},
		{"unknown", []byte("plain text, nothing to see here"), ""},
		{"empty", nil, ""},
	} {
		if got := ExtensionFromSignature(tc.head); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestRenameLargestToJobName(t *testing.T) {
	mk := func(t *testing.T, files map[string]int) string {
		root := t.TempDir()
		for name, size := range files {
			write(t, filepath.Join(root, name), make([]byte, size))
		}
		return root
	}
	t.Run("the largest obfuscated media file and its subtitles", func(t *testing.T) {
		root := mk(t, map[string]int{
			hashA + ".mkv":             100000,
			hashA + ".srt":             50,
			hashA + ".en.srt":          50,
			hashB + ".srt":             50, // not this file's subtitle
			"Sample/" + hashB + ".mkv": 900,
			"info.nfo":                 10,
		})
		var log bytes.Buffer
		n, err := RenameLargestToJobName(root, "Great.Movie.2020.1080p-GRP", nil, &log)
		if err != nil || n != 3 {
			t.Fatalf("renamed %d, %v\n%s", n, err, log.String())
		}
		eq(t, names(t, root), []string{
			"Great.Movie.2020.1080p-GRP.en.srt", "Great.Movie.2020.1080p-GRP.mkv", "Great.Movie.2020.1080p-GRP.srt",
			"Sample", "e7f1c3a95d2b4086a1c9d0f3b5e87642.srt", "info.nfo",
		})
		if !strings.Contains(log.String(), "Great.Movie.2020.1080p-GRP.mkv") {
			t.Fatalf("the log lacks the rename:\n%s", log.String())
		}
	})
	t.Run("a file without an extension gets it from its signature", func(t *testing.T) {
		root := t.TempDir()
		write(t, filepath.Join(root, hashA), append([]byte("\x1a\x45\xdf\xa3"), make([]byte, 5000)...))
		if n, _ := RenameLargestToJobName(root, "Job", nil, &bytes.Buffer{}); n != 1 {
			t.Fatal(n)
		}
		eq(t, names(t, root), []string{"Job.mkv"})
	})
	t.Run("a meaningful name is kept", func(t *testing.T) {
		root := mk(t, map[string]int{"Show.S01E01.mkv": 100000})
		if n, _ := RenameLargestToJobName(root, "Other.Name", nil, &bytes.Buffer{}); n != 0 {
			t.Fatal(n)
		}
		eq(t, names(t, root), []string{"Show.S01E01.mkv"})
	})
	t.Run("the exception list skips an extension", func(t *testing.T) {
		root := mk(t, map[string]int{hashA + ".avi": 100000, hashA + ".srt": 10})
		if n, _ := RenameLargestToJobName(root, "Job", []string{".avi"}, &bytes.Buffer{}); n != 0 {
			t.Fatal(n)
		}
		eq(t, names(t, root), []string{hashA + ".avi", hashA + ".srt"})
	})
	t.Run("several similar media files are left alone", func(t *testing.T) {
		root := mk(t, map[string]int{hashA + ".mkv": 100000, hashB + ".mkv": 90000})
		if n, _ := RenameLargestToJobName(root, "Job", nil, &bytes.Buffer{}); n != 0 {
			t.Fatal(n)
		}
	})
	t.Run("an existing name is never replaced", func(t *testing.T) {
		root := mk(t, map[string]int{hashA + ".mkv": 100000, "Job.mkv": 10})
		if n, _ := RenameLargestToJobName(root, "Job", nil, &bytes.Buffer{}); n != 0 {
			t.Fatal(n)
		}
		eq(t, names(t, root), []string{"Job.mkv", hashA + ".mkv"})
	})
}

func TestDeobfuscateStaysInJob(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "job")
	other := filepath.Join(base, "other")
	mkv := append([]byte("\x1a\x45\xdf\xa3"), make([]byte, 100)...)
	write(t, filepath.Join(dir, hashA), mkv)
	write(t, filepath.Join(other, hashB), mkv)
	write(t, filepath.Join(dir, "sub", hashC), mkv) // a folder of the job is not renamed either
	if err := os.Symlink(filepath.Join(other, hashB), filepath.Join(dir, hashB)); err != nil {
		t.Skip("no symlinks:", err)
	}
	hints := map[string]Hint{
		hashA: {Subject: `../../../other/Evil [1/1] - "` + hashA + `" yEnc (1/1)`},
		hashB: {Subject: `Linked.Release.2020 [1/1] - "` + hashB + `" yEnc (1/1)`},
	}
	var log bytes.Buffer
	if _, err := Deobfuscate(dir, hints, "Job", &log); err != nil {
		t.Fatal(err)
	}
	eq(t, names(t, other), []string{hashB})
	eq(t, names(t, base), []string{"job", "other"})
	got := names(t, dir)
	// The symlink is left as it is; the regular file only got its extension:
	// a subject that holds a path is not a name.
	eq(t, got, []string{hashA + ".mkv", hashB, "sub"})
	eq(t, names(t, filepath.Join(dir, "sub")), []string{hashC})
	for _, line := range strings.Split(strings.TrimSpace(log.String()), "\n") {
		if strings.Contains(line, "other") && strings.Contains(line, "renamed") {
			t.Fatalf("the log shows a rename outside the job: %s", line)
		}
	}
}
