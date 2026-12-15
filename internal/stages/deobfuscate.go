package stages

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/lazyre"
	"github.com/piwi3910/gonzbd/internal/storage"
)

// Hint is what the NZB says about one downloaded file.
type Hint struct {
	// Subject is the subject of the file's post.
	Subject string
}

var (
	reQuoted  = lazyre.New(`"[^"]*"`)
	reCounter = lazyre.New(`[\[(]\s*\d+\s*/\s*\d+\s*[\])]`)
	reOrder   = lazyre.New(`\[\s*(\d+)\s*/\s*\d+\s*\]`)
	reYenc    = lazyre.New(`(?i)\byenc\b`)
)

// subjectName returns the release name a post's subject carries outside the
// quoted file name ("My.Show.S01E01-GRP [01/50] - "<hash>" yEnc (1/90)"),
// split into stem and extension (the extension is "" unless the subject's
// text ends in a known one). Empty when the subject has nothing usable.
func subjectName(subject string) (stem, ext string) {
	s := reQuoted.ReplaceAllString(subject, " ")
	s = reCounter.ReplaceAllString(s, " ")
	s = reYenc.ReplaceAllString(s, " ")
	s = strings.Join(strings.Fields(s), " ")
	s = strings.Trim(s, " -_.:|")
	if len(s) < 8 || len(s) > 180 || strings.ContainsAny(s, `/\\`) {
		return "", ""
	}
	letters := 0
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
			letters++
		}
	}
	if letters < 4 {
		return "", ""
	}
	stem, ext = splitExt(s)
	if ext != "" && !knownExt(ext) {
		stem, ext = s, ""
	}
	if Obfuscated(stem) {
		return "", ""
	}
	stem = storage.SafeName(stem, "")
	if stem == "" {
		return "", ""
	}
	return stem, ext
}

// subjectOrder is the [n/m] counter of a subject, 0 when it has none.
func subjectOrder(subject string) int {
	m := reOrder.FindStringSubmatch(reQuoted.ReplaceAllString(subject, " "))
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

// NeedsDeobfuscation reports whether dir holds a file Deobfuscate would look
// at: one with an obfuscated name. It lists the directory and reads nothing.
func NeedsDeobfuscation(dir string) bool {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range ents {
		if candidate(e) {
			return true
		}
	}
	return false
}

func candidate(e fs.DirEntry) bool {
	n := e.Name()
	return e.Type().IsRegular() && !strings.HasPrefix(n, ".") && !IsPar2File(n) && Obfuscated(n)
}

type namedRAR struct {
	name  string
	info  rarInfo
	order int
}

// Deobfuscate renames the files of dir, the job's own folder, whose names
// look obfuscated, for a release without PAR2 data (PAR2 restores names
// itself). A name is taken from the first entry of the RAR headers, from the
// NZB subject (hints, keyed by the file's name in dir) or, for archives whose
// headers are encrypted, from jobName; the extension is restored from the
// file's signature. Archive volumes are renamed as one set so that the set is
// found and extracted: this needs their order, which comes from the RAR 5
// volume numbers or from the "[n/m]" counter of the subjects, and a set whose
// order is unknown is left alone. Every rename is written to log. Nothing
// outside dir is touched: only regular files directly in it are renamed and
// no file is replaced. It returns the number of files renamed.
func Deobfuscate(dir string, hints map[string]Hint, jobName string, log io.Writer) (int, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}
	taken := map[string]bool{}
	for _, e := range ents {
		taken[strings.ToLower(e.Name())] = true
	}
	n := 0
	mv := func(from, to, why string) bool {
		if to == "" || to != filepath.Base(to) || to == "." || to == ".." || len(to) > 250 || strings.ContainsAny(to, "/\\\x00") {
			return false
		}
		if taken[strings.ToLower(to)] {
			fmt.Fprintf(log, "not renaming %q to %q: that name is in use\n", from, to)
			return false
		}
		src := filepath.Join(dir, from)
		if fi, err := os.Lstat(src); err != nil || !fi.Mode().IsRegular() {
			return false
		}
		if err := os.Rename(src, filepath.Join(dir, to)); err != nil {
			fmt.Fprintf(log, "renaming %q to %q failed: %v\n", from, to, err)
			return false
		}
		delete(taken, strings.ToLower(from))
		taken[strings.ToLower(to)] = true
		fmt.Fprintf(log, "renamed %q to %q (%s)\n", from, to, why)
		n++
		return true
	}

	var rars []namedRAR
	for _, e := range ents {
		if !candidate(e) {
			continue
		}
		name := e.Name()
		head, err := readHead(filepath.Join(dir, name))
		if err != nil {
			fmt.Fprintf(log, "not reading %q: %v\n", name, err)
			continue
		}
		hint := hints[name]
		if info, ok := parseRAR(head); ok {
			rars = append(rars, namedRAR{name: name, info: info, order: subjectOrder(hint.Subject)})
			continue
		}
		stem, ext := splitExt(name)
		newExt, why := ext, ""
		if sig := ExtensionFromSignature(head); sig != "" && (ext == "" || !knownExt(ext)) {
			newExt, why = sig, "extension from the file signature"
		}
		newStem := stem
		if s, e := subjectName(hint.Subject); s != "" {
			newStem = s
			if newExt == "" || (why == "" && !knownExt(newExt)) {
				newExt = e
			}
			why = strings.TrimSpace("name from the NZB subject, " + why)
			why = strings.TrimSuffix(why, ",")
		}
		if to := newStem + newExt; to != name && why != "" {
			mv(name, to, why)
		}
	}
	deobfuscateRARs(rars, jobName, mv, log)
	return n, nil
}

// deobfuscateRARs renames obfuscated RAR volumes: standalone archives one by
// one, volumes as one set. mv counts the renames.
func deobfuscateRARs(rars []namedRAR, jobName string, mv func(from, to, why string) bool, log io.Writer) {
	if len(rars) == 0 {
		return
	}
	base := func(first rarInfo) string {
		if b := innerBase(first.name); b != "" {
			return b
		}
		return jobName
	}
	var vols []namedRAR
	for _, r := range rars {
		if !r.info.volume {
			if b := base(r.info); b != "" && (len(rars) == 1 || innerBase(r.info.name) != "") {
				mv(r.name, b+".rar", "archive name from the RAR headers")
			}
			continue
		}
		vols = append(vols, r)
	}
	if len(vols) == 0 {
		return
	}
	var first *namedRAR
	for i := range vols {
		if vols[i].info.first {
			if first != nil {
				fmt.Fprintf(log, "several archive sets have obfuscated names: left as they are\n")
				return
			}
			first = &vols[i]
		}
	}
	if first == nil {
		fmt.Fprintf(log, "the first volume of the obfuscated archive is missing: names left as they are\n")
		return
	}
	b := base(first.info)
	if b == "" {
		return
	}
	// Order the volumes: by the number RAR 5 records, else by the subjects'
	// [n/m] counters; a lone volume needs neither.
	key := func(r namedRAR) int { return r.info.number }
	switch {
	case len(vols) == 1:
	case allSet(vols, func(r namedRAR) bool { return r.info.number >= 0 }):
	case allSet(vols, func(r namedRAR) bool { return r.order > 0 }):
		key = func(r namedRAR) int { return r.order }
	default:
		fmt.Fprintf(log, "the order of the obfuscated archive volumes is unknown: names left as they are\n")
		return
	}
	sort.SliceStable(vols, func(i, j int) bool { return key(vols[i]) < key(vols[j]) })
	if len(vols) > 1 && !vols[0].info.first {
		fmt.Fprintf(log, "the obfuscated archive volumes are not in an order that starts with the first volume: names left as they are\n")
		return
	}
	width := max(2, len(strconv.Itoa(len(vols)+1)))
	if len(vols) > 1 {
		// Volume numbers from the headers may have gaps (a missing volume);
		// the highest decides the width.
		width = max(width, len(strconv.Itoa(key(vols[len(vols)-1])+1)))
	}
	seen := map[int]bool{}
	for i, v := range vols {
		idx := i
		if v.info.number >= 0 && allSet(vols, func(r namedRAR) bool { return r.info.number >= 0 }) {
			idx = v.info.number
		}
		if seen[idx] {
			fmt.Fprintf(log, "two obfuscated archive volumes claim the same number: names left as they are\n")
			return
		}
		seen[idx] = true
		var to string
		switch {
		case len(vols) == 1:
			to = b + ".rar"
		case v.info.newNumber:
			to = fmt.Sprintf("%s.part%0*d.rar", b, width, idx+1)
		case idx == 0:
			to = b + ".rar"
		case idx <= 100:
			to = fmt.Sprintf("%s.r%02d", b, idx-1)
		default:
			continue
		}
		mv(v.name, to, "archive volume named from the RAR headers")
	}
}

func allSet(vols []namedRAR, ok func(namedRAR) bool) bool {
	for _, v := range vols {
		if !ok(v) {
			return false
		}
	}
	return true
}

// mediaFile is a media file found by RenameLargestToJobName.
type mediaFile struct {
	path string
	size int64
	ext  string
}

// RenameLargestToJobName gives the largest media file under root, together
// with its matching subtitles, the job's name when the file's own name is
// still obfuscated. It leaves a tree with several media files of similar size
// (a season, an album) alone, and files whose extension is in skip (lower
// case, with the dot). root is the job's own tree: only regular files in it
// are renamed, in their own folders. Every rename is written to log. It
// returns the number of files renamed.
func RenameLargestToJobName(root, jobName string, skip []string, log io.Writer) (int, error) {
	name := storage.SafeName(jobName, "")
	if len(name) > 150 {
		name = strings.ToValidUTF8(name[:150], "")
	}
	if name == "" {
		return 0, nil
	}
	skipSet := map[string]bool{}
	for _, s := range skip {
		skipSet[strings.ToLower(s)] = true
	}
	var media []mediaFile
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(d.Name()))
		if ext == "" || !reExt.MatchString(ext) {
			if !Obfuscated(d.Name()) {
				return nil
			}
			head, herr := readHead(p)
			if herr != nil {
				return nil
			}
			ext = ExtensionFromSignature(head)
		}
		if !videoExt[ext] && !audioExt[ext] {
			return nil
		}
		info, ierr := d.Info()
		if ierr != nil {
			return nil
		}
		media = append(media, mediaFile{path: p, size: info.Size(), ext: ext})
		return nil
	})
	if err != nil || len(media) == 0 {
		return 0, err
	}
	sort.Slice(media, func(i, j int) bool { return media[i].size > media[j].size })
	big := media[0]
	stem, _ := splitExt(filepath.Base(big.path))
	if !Obfuscated(stem) && !Obfuscated(filepath.Base(big.path)) {
		return 0, nil
	}
	if skipSet[big.ext] {
		fmt.Fprintf(log, "not renaming %q: %s files are on the exception list\n", filepath.Base(big.path), big.ext)
		return 0, nil
	}
	for _, m := range media[1:] {
		if m.size*4 >= big.size {
			fmt.Fprintf(log, "not renaming %q to the job name: the job has several media files of similar size\n", filepath.Base(big.path))
			return 0, nil
		}
	}
	dir := filepath.Dir(big.path)
	oldName := filepath.Base(big.path)
	oldStem := strings.TrimSuffix(oldName, filepath.Ext(oldName))
	if filepath.Ext(oldName) == "" || !reExt.MatchString(filepath.Ext(oldName)) {
		oldStem = oldName
	}
	n := 0
	rename := func(from, to, why string) {
		dst := filepath.Join(dir, to)
		if _, err := os.Lstat(dst); err == nil {
			fmt.Fprintf(log, "not renaming %q to %q: that name is in use\n", from, to)
			return
		}
		if err := os.Rename(filepath.Join(dir, from), dst); err != nil {
			fmt.Fprintf(log, "renaming %q to %q failed: %v\n", from, to, err)
			return
		}
		fmt.Fprintf(log, "renamed %q to %q (%s)\n", from, to, why)
		n++
	}
	rename(oldName, name+big.ext, "largest media file named after the job")
	ents, err := os.ReadDir(dir)
	if err != nil {
		return n, err
	}
	for _, e := range ents {
		en := e.Name()
		if !e.Type().IsRegular() || en == oldName {
			continue
		}
		ext := strings.ToLower(filepath.Ext(en))
		if !subExt[ext] || skipSet[ext] || !strings.HasPrefix(en, oldStem) {
			continue
		}
		rest := en[len(oldStem):]
		if rest != ext && !strings.HasPrefix(rest, ".") {
			continue
		}
		rename(en, name+rest, "subtitle of the renamed media file")
	}
	return n, nil
}
