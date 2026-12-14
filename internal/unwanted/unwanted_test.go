package unwanted

import "testing"

// TestUnwantedExtensions: GONZBD-176. A block list refuses the listed
// extensions, wildcards included; an allow list refuses everything else;
// PAR2 files and, with an allow list, archive volumes are not judged in an
// NZB's file list but their content is judged after extraction; bad lists are
// refused with the field named.
// Fails if matching is case sensitive, a wildcard does not match, an allow
// list refuses the volumes of the archives it is about, or a list that would
// refuse every file is accepted.
func TestUnwantedExtensions(t *testing.T) {
	block := Rules{Mode: ModeBlock, Extensions: Clean([]string{".EXE", "*.scr", " r?? ", "exe"}), Action: ActionPause}
	if got := block.Extensions; len(got) != 3 || got[0] != "exe" || got[1] != "scr" || got[2] != "r??" {
		t.Fatalf("Clean = %q", got)
	}
	for name, want := range map[string]bool{
		"setup.exe": true, "SETUP.EXE": true, "a/b/run.Scr": true, "movie.r00": true, "movie.r100": false,
		"movie.mkv": false, "exe": false, "noext": false, "dir.exe/readme.txt": false, `win\path\x.exe`: true,
	} {
		if got := block.Unwanted(name); got != want {
			t.Errorf("block %q = %v, want %v", name, got, want)
		}
	}

	allow := Rules{Mode: ModeAllow, Extensions: []string{"mkv", "nfo", "sr*"}, Action: ActionFail}
	for name, want := range map[string]bool{
		"movie.mkv": false, "movie.NFO": false, "movie.srt": false, "movie.exe": true, "README": true, "a.b.txt": true,
	} {
		if got := allow.Unwanted(name); got != want {
			t.Errorf("allow %q = %v, want %v", name, got, want)
		}
	}

	// In the NZB's file list the carriers are not judged by an allow list.
	list := []string{"movie.part01.rar", "movie.part02.rar", "movie.r00", "movie.001", "movie.zip", "movie.vol01+02.par2", "movie.nfo"}
	if n, bad := allow.FirstInNZB(list); bad {
		t.Errorf("allow list refused %q in the NZB's file list", n)
	}
	if n, bad := allow.FirstInNZB(append(list, "setup.exe")); !bad || n != "setup.exe" {
		t.Errorf("allow list missed setup.exe: %q %v", n, bad)
	}
	// After extraction the same names are judged as they are.
	if _, bad := allow.First(list[:1]); !bad {
		t.Error("an extracted .rar is not on the allow list")
	}
	// A block list judges what it names, par2 never.
	rar := Rules{Mode: ModeBlock, Extensions: []string{"rar", "par2"}, Action: ActionPause}
	if n, bad := rar.FirstInNZB([]string{"a.par2", "b.rar"}); !bad || n != "b.rar" {
		t.Errorf("block rar: %q %v", n, bad)
	}
	if (Rules{Mode: ModeOff, Extensions: []string{"exe"}}).Unwanted("a.exe") || (Rules{Mode: ModeBlock}).Unwanted("a.exe") {
		t.Error("an off or empty list refused a file")
	}

	for _, tc := range []struct {
		r     Rules
		field string
	}{
		{Rules{Mode: "x", Action: ActionPause}, "unwanted_mode"},
		{Rules{Mode: ModeBlock, Action: "ignore"}, "unwanted_action"},
		{Rules{Mode: ModeAllow, Action: ActionPause}, "unwanted_extensions"},
		{Rules{Mode: ModeBlock, Extensions: []string{"a/b"}, Action: ActionPause}, "unwanted_extensions"},
		{Rules{Mode: ModeBlock, Extensions: []string{"[x"}, Action: ActionPause}, "unwanted_extensions"},
		{Rules{Mode: ModeBlock, Extensions: []string{"  "}, Action: ActionPause}, "unwanted_extensions"},
	} {
		if f, _ := tc.r.Validate(); f != tc.field {
			t.Errorf("Validate(%+v) field = %q, want %q", tc.r, f, tc.field)
		}
	}
	if f, msg := block.Validate(); f != "" {
		t.Errorf("a good list is refused: %s %s", f, msg)
	}
}
