// Package volumeset finds the 7z and ZIP sets among the file names of a job.
//
// Both formats keep their index (the 7z end header, the ZIP central
// directory) in the last volume, so a set is described by its volumes in the
// order they are read, with the one that holds the index last. The download
// order (internal/engine) and direct unpack (internal/directunpack) both use
// it, which keeps them agreeing on what a set is.
//
// Only a complete, gap-free numbering is a set: a job whose NZB lacks a volume
// is left to the normal extract stage, which reports it.
package volumeset

import (
	"slices"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/lazyre"
)

// Kind is the archive format of a set.
type Kind int

// The formats a Set can have.
const (
	Kind7z Kind = iota + 1
	KindZip
)

// Layout says how the volumes of a set are laid out.
type Layout int

// The layouts a Set can have.
const (
	// Single is one file (.7z, .zip).
	Single Layout = iota
	// Numbered is a byte split: name.7z.001, name.zip.001, ...
	Numbered
	// Spanned is name.z01, name.z02, ... then name.zip.
	Spanned
)

// Set is one archive among the files of a job.
type Set struct {
	Kind   Kind
	Layout Layout
	// Volumes are the names of the set's files, in the order they are read;
	// the last one holds the end header or the central directory.
	Volumes []string
}

// First is the volume extraction opens.
func (s Set) First() string { return s.Volumes[0] }

// Last is the volume that holds the index of the archive.
func (s Set) Last() string { return s.Volumes[len(s.Volumes)-1] }

var (
	re7zNum = lazyre.New(`(?i)^(.*\.7z)\.(\d{3,})$`)
	reZipNo = lazyre.New(`(?i)^(.*\.zip)\.(\d{3,})$`)
	reZNN   = lazyre.New(`(?i)^(.*)\.z(\d{2,})$`)
)

// Find returns the 7z and ZIP sets among names (plain file names, as the NZB
// gives them), in the order of their first volume in names. A file belongs to
// at most one set.
func Find(names []string) []Set {
	byLower := map[string]string{}
	pos := map[string]int{}
	for i, n := range names {
		l := strings.ToLower(n)
		if _, ok := byLower[l]; !ok {
			byLower[l], pos[l] = n, i
		}
	}
	var found []Set
	taken := map[string]bool{}
	add := func(s Set) {
		found = append(found, s)
		for _, v := range s.Volumes {
			taken[strings.ToLower(v)] = true
		}
	}
	for _, spec := range []struct {
		re   *lazyre.Regexp
		kind Kind
	}{{re7zNum, Kind7z}, {reZipNo, KindZip}} {
		groups, order := group(names, spec.re)
		for _, k := range order {
			if vols, ok := contiguous(groups[k]); ok {
				add(Set{Kind: spec.kind, Layout: Numbered, Volumes: vols})
			}
		}
	}
	// name.z01 ... name.zNN with name.zip: a spanned ZIP.
	groups, order := group(names, reZNN)
	for _, k := range order {
		last, ok := byLower[k+".zip"]
		if !ok {
			continue
		}
		if vols, ok := contiguous(groups[k]); ok {
			add(Set{Kind: KindZip, Layout: Spanned, Volumes: append(vols, last)})
		}
	}
	for _, k := range order {
		taken[k+".zip"] = true // the last part of a spanned ZIP is never a ZIP of its own, even with a part missing
	}
	for _, n := range names {
		l := strings.ToLower(n)
		if taken[l] || byLower[l] != n {
			continue
		}
		switch {
		case strings.HasSuffix(l, ".7z"):
			add(Set{Kind: Kind7z, Layout: Single, Volumes: []string{n}})
		case strings.HasSuffix(l, ".zip"):
			add(Set{Kind: KindZip, Layout: Single, Volumes: []string{n}})
		}
	}
	slices.SortStableFunc(found, func(a, b Set) int {
		return pos[strings.ToLower(a.First())] - pos[strings.ToLower(b.First())]
	})
	return found
}

type numVol struct {
	n    int
	name string
}

// group collects the files that re matches by the lower-cased prefix (its
// first group) and returns the prefixes in the order they first appear.
func group(names []string, re *lazyre.Regexp) (map[string][]numVol, []string) {
	groups := map[string][]numVol{}
	var order []string
	for _, n := range names {
		m := re.FindStringSubmatch(n)
		if m == nil {
			continue
		}
		k := strings.ToLower(m[1])
		num, err := strconv.Atoi(m[2])
		if err != nil {
			continue
		}
		if _, ok := groups[k]; !ok {
			order = append(order, k)
		}
		groups[k] = append(groups[k], numVol{num, n})
	}
	return groups, order
}

// contiguous returns the names ordered by number when they number 1..N
// without a gap or a repeat.
func contiguous(v []numVol) ([]string, bool) {
	slices.SortFunc(v, func(a, b numVol) int { return a.n - b.n })
	out := make([]string, 0, len(v))
	for i, x := range v {
		if x.n != i+1 {
			return nil, false
		}
		out = append(out, x.name)
	}
	return out, len(out) > 0
}
