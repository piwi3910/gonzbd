package sorting

import (
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/lazyre"
	"github.com/piwi3910/gonzbd/internal/storage"
)

// File is one file of the staged tree.
type File struct {
	// Rel is its slash-separated path in the tree.
	Rel  string
	Size int64
}

// PlanOptions are what a plan needs to know besides the files.
type PlanOptions struct {
	// MinSize: a file smaller than this is moved, not renamed.
	MinSize int64
	// Label is the sorter's multi-part label.
	Label string
	// IsSample says a file is a sample or proof; those are moved, not renamed.
	IsSample func(rel string) bool
}

// Files that are never renamed: DVD images are usually DVDs (sabnzbd/sorting.py).
var neverRenamed = []string{".vob", ".bin"}

// Folders whose presence says the tree is a disc and keeps its names.
var discFolders = []string{"video_ts", "audio_ts", "bdmv"}

var rePart = lazyre.New(`(?i)^(.*?)[ ._-]*\b(cd|part)[ ._-]?(\d{1,2})\b`)

// Plan decides where each file of the staged tree goes below the sorted folder, as
// SABnzbd's sorter does after unpacking (sabnzbd/sorting.py, Sorter.rename):
//
//   - a format that does not end in a file name keeps every file's place in the tree;
//   - a season pack (several episodes, or a whole season) names each file after the
//     episode in its own name; files that share the name of a renamed file follow it;
//   - several files that are parts ("CD1", "part 2") of one title, numbered without gaps,
//     are named by the format plus the multi-part label;
//   - otherwise the largest file takes the name and the other files of the job follow it:
//     a file with the same extension keeps its name, any other gets the name with its own
//     extension.
//
// Files that are renamed end up directly in the sorted folder. A disc tree keeps its names,
// and files that are small, samples or .vob and .bin files are never the ones renamed. The
// moves are not yet checked against what the folder holds; see Resolve.
func (r Rendered) Plan(files []File, o PlanOptions) []storage.FileMove {
	identity := func() []storage.FileMove {
		out := make([]storage.FileMove, len(files))
		for i, f := range files {
			out[i] = storage.FileMove{From: f.Rel, To: f.Rel}
		}
		return out
	}
	if !r.RenameFiles || len(files) == 0 {
		return identity()
	}
	for _, f := range files {
		if first, _, _ := strings.Cut(strings.ToLower(f.Rel), "/"); contains(discFolders, first) {
			return identity()
		}
	}
	var eligible []File
	for _, f := range files {
		if contains(neverRenamed, strings.ToLower(path.Ext(f.Rel))) || f.Size < o.MinSize || (o.IsSample != nil && o.IsSample(f.Rel)) {
			continue
		}
		eligible = append(eligible, f)
	}
	if len(eligible) == 0 {
		return identity()
	}
	if len(eligible) > 1 {
		if r.SeasonPack {
			if m, ok := r.planPack(files, eligible); ok {
				return m
			}
		}
		if o.Label != "" {
			if parts := multipart(eligible); parts != nil {
				return r.planParts(files, parts, o.Label)
			}
		}
	}
	return r.planLargest(files, eligible)
}

func base(rel string) string { return path.Base(rel) }

func split(name string) (stem, ext string) {
	ext = path.Ext(name)
	return strings.TrimSuffix(name, ext), ext
}

// fill puts a file's own details into a name set.
func fill(set string, extra ...kv) string {
	return subst(set, extra)
}

func (r Rendered) planPack(all, eligible []File) ([]storage.FileMove, bool) {
	moved := map[string]string{} // From -> To
	for _, f := range eligible {
		stem, ext := split(base(f.Rel))
		eps := intake.EpisodesIn(stem)
		if len(eps) == 0 {
			continue
		}
		e, e2 := EpisodeText(eps)
		name := lowerBraces(fill(r.PackSet, kv{"%e", e}, kv{"%0e", e2}, kv{"%fn", clean(stem)}, kv{"%ext", strings.TrimPrefix(ext, ".")}) + ext)
		moved[f.Rel] = name
		// Files named like the renamed one ("Show.S01E02.srt") follow it.
		for _, g := range all {
			if g.Rel == f.Rel || moved[g.Rel] != "" || path.Dir(g.Rel) != path.Dir(f.Rel) || contains(eligibleRels(eligible), g.Rel) {
				continue
			}
			if gb := base(g.Rel); strings.HasPrefix(gb, stem) {
				moved[g.Rel] = strings.Replace(gb, stem, strings.TrimSuffix(name, ext), 1)
			}
		}
	}
	if len(moved) == 0 {
		return nil, false
	}
	return finishMoves(all, moved), true
}

func eligibleRels(l []File) []string {
	out := make([]string, len(l))
	for i, f := range l {
		out[i] = f.Rel
	}
	return out
}

// multipart finds one set of files that look like numbered parts of one title and returns
// part number -> file, or nil (sabnzbd/sorting.py, check_for_multiple).
func multipart(files []File) map[int]File {
	found := map[int]File{}
	title, indicator := "", ""
	for _, f := range files {
		stem, _ := split(base(f.Rel))
		m := rePart.FindStringSubmatch(stem)
		if m == nil || strings.TrimSpace(m[1]) == "" {
			continue
		}
		if title == "" {
			title = m[1]
		}
		if m[1] != title || (indicator != "" && !strings.EqualFold(m[2], indicator)) {
			continue
		}
		n, _ := strconv.Atoi(m[3])
		if _, dup := found[n]; !dup {
			found[n] = f
			indicator = strings.ToLower(m[2])
		}
	}
	if len(found) < 2 {
		return nil
	}
	nums := make([]int, 0, len(found))
	for n := range found {
		nums = append(nums, n)
	}
	sort.Ints(nums)
	for i, n := range nums {
		if n != nums[0]+i {
			return nil
		}
	}
	return found
}

func (r Rendered) planParts(all []File, parts map[int]File, label string) []storage.FileMove {
	moved := map[string]string{}
	skipExt := ""
	nums := make([]int, 0, len(parts))
	for n := range parts {
		nums = append(nums, n)
	}
	sort.Ints(nums)
	for _, n := range nums {
		f := parts[n]
		stem, ext := split(base(f.Rel))
		moved[f.Rel] = lowerBraces(fill(r.FileSet+label, kv{"%1", strconv.Itoa(n)}, kv{"%fn", clean(stem)}, kv{"%ext", strings.TrimPrefix(ext, ".")}) + ext)
		skipExt = strings.ToLower(ext)
	}
	r.followers(all, moved, skipExt)
	return finishMoves(all, moved)
}

func (r Rendered) planLargest(all, eligible []File) []storage.FileMove {
	big := eligible[0]
	for _, f := range eligible[1:] {
		if f.Size > big.Size {
			big = f
		}
	}
	stem, ext := split(base(big.Rel))
	moved := map[string]string{
		big.Rel: lowerBraces(fill(r.FileSet, kv{"%fn", clean(stem)}, kv{"%ext", strings.TrimPrefix(ext, ".")}) + ext),
	}
	r.followers(all, moved, strings.ToLower(ext))
	return finishMoves(all, moved)
}

// followers moves every file that is not named yet to the sorted folder's top: a file of the
// extension skipExt keeps its name, any other is named like the set with its own extension.
func (r Rendered) followers(all []File, moved map[string]string, skipExt string) {
	for _, g := range all {
		if _, ok := moved[g.Rel]; ok {
			continue
		}
		stem, ext := split(base(g.Rel))
		if strings.ToLower(ext) == skipExt {
			moved[g.Rel] = base(g.Rel)
			continue
		}
		moved[g.Rel] = lowerBraces(fill(r.FileSet, kv{"%fn", clean(stem)}, kv{"%ext", strings.TrimPrefix(ext, ".")}) + ext)
	}
}

// finishMoves lists a move for every file: the renamed ones to their new name, the rest in the
// place they had in the tree.
func finishMoves(all []File, moved map[string]string) []storage.FileMove {
	out := make([]storage.FileMove, 0, len(all))
	for _, f := range all {
		to, ok := moved[f.Rel]
		if !ok {
			to = f.Rel
		}
		out = append(out, storage.FileMove{From: f.Rel, To: to})
	}
	return out
}

// PreviewPath is the sorted path a name gets from a format, below the category's folder, as
// the settings preview shows it: "original filename" stands for the file's own name and the
// extension is ".ext"; a format that sorts folders only ends in "/". renames is true when the
// format ends in a file name.
func PreviewPath(format, label string, n Name) (p string, renames bool) {
	r := Render(format, n)
	parts := append([]string(nil), r.Dir...)
	if !r.RenameFiles {
		if len(parts) == 0 {
			return "", false
		}
		return strings.Join(parts, "/") + "/", false
	}
	set := r.FileSet + label
	set = subst(set, []kv{{"%1", "1"}, {"%fn", "original filename"}, {"%ext", "ext"}})
	return strings.Join(append(parts, lowerBraces(set)+".ext"), "/"), true
}

// Resolve gives every move a free place under the sorted folder: a name that the folder holds
// (exists says so, for a path below it) or that an earlier move took gets a number, "name
// (2).mkv", so nothing is overwritten.
func Resolve(moves []storage.FileMove, exists func(rel string) bool) []storage.FileMove {
	taken := map[string]bool{}
	out := make([]storage.FileMove, len(moves))
	for i, m := range moves {
		to := storage.FreeFile(m.To, func(p string) bool { return taken[strings.ToLower(p)] || exists(p) })
		taken[strings.ToLower(to)] = true
		out[i] = storage.FileMove{From: m.From, To: to}
	}
	return out
}
