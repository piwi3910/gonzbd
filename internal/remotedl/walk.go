package remotedl

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/piwi3910/gonzbd/internal/backup/remote"
)

// Limits of a folder walk. A folder that goes past them fails the job (or is skipped by the watcher)
// with a message, instead of being cut short: a half-listed folder would publish an incomplete job.
const (
	// MaxDepth is how many levels of folders below the job's path are entered.
	MaxDepth = 16
	// MaxFiles is how many files one job may hold.
	MaxFiles = 10000
	// MaxListed is how many entries (files and folders) a walk reads before it gives up.
	MaxListed = 100000
)

// File is one file of a job: its path below the job's path, and what the server said about it when it
// was listed.
type File struct {
	Rel     string
	Size    int64
	ModTime time.Time
}

// Plan is what a path holds.
type Plan struct {
	// Dir says the path is a folder; its files are below it. For a single file Dir is false and Files
	// holds one entry named like the file.
	Dir   bool
	Files []File
}

// Total is the size of all the files.
func (p Plan) Total() int64 {
	var n int64
	for _, f := range p.Files {
		n += f.Size
	}
	return n
}

// safeName reports whether name can be a file or folder name on this machine and in a job folder: it
// is never a path, and has no control characters. The error never echoes the raw name.
func safeName(name string) error {
	switch {
	case name == "" || name == "." || name == "..":
		return fmt.Errorf("the server lists an entry named %q", name)
	case strings.ContainsAny(name, `/\`):
		return fmt.Errorf("the server lists an entry whose name holds a slash or backslash (%q)", strings.Map(printableRune, name))
	case strings.ContainsFunc(name, unicode.IsControl):
		return fmt.Errorf("the server lists an entry whose name holds a control character (%q)", strings.Map(printableRune, name))
	case len(name) > 255:
		return fmt.Errorf("the server lists an entry whose name is longer than 255 bytes")
	}
	return nil
}

func printableRune(r rune) rune {
	if unicode.IsControl(r) {
		return '?'
	}
	return r
}

// Walk lists what root holds: one file, or every file of a folder and its subfolders. A symbolic link
// is never listed by the tree, so nothing is followed out of the folder. A name that is not a plain
// name, a depth or a number of files past the limits, and two names that differ only in case (they
// would overwrite each other on a case-insensitive disk) fail the walk.
func Walk(ctx context.Context, tr remote.Tree, root string) (Plan, error) {
	root, err := remote.CleanRel(root)
	if err != nil {
		return Plan{}, err
	}
	e, err := tr.Stat(ctx, root)
	if err != nil {
		return Plan{}, err
	}
	if !e.Dir {
		name := path.Base(root)
		if root == "" {
			name = e.Name
		}
		if err := safeName(name); err != nil {
			return Plan{}, err
		}
		return Plan{Files: []File{{Rel: name, Size: e.Size, ModTime: e.ModTime}}}, nil
	}
	plan := Plan{Dir: true}
	listed := 0
	folded := map[string]string{}
	var visit func(dir, rel string, depth int) error
	visit = func(dir, rel string, depth int) error {
		if depth > MaxDepth {
			return fmt.Errorf("the folder goes deeper than %d levels", MaxDepth)
		}
		es, err := tr.List(ctx, dir)
		if err != nil {
			return err
		}
		listed += len(es)
		if listed > MaxListed {
			return fmt.Errorf("the folder holds more than %d entries", MaxListed)
		}
		slices.SortFunc(es, func(a, b remote.TreeEntry) int { return strings.Compare(a.Name, b.Name) })
		for _, c := range es {
			if err := safeName(c.Name); err != nil {
				return err
			}
			crel := c.Name
			if rel != "" {
				crel = rel + "/" + c.Name
			}
			key := strings.ToLower(crel)
			if prev, dup := folded[key]; dup {
				return fmt.Errorf("two entries differ only in case: %q and %q", prev, crel)
			}
			folded[key] = crel
			cdir := c.Name
			if dir != "" {
				cdir = dir + "/" + c.Name
			}
			if c.Dir {
				if err := visit(cdir, crel, depth+1); err != nil {
					return err
				}
				continue
			}
			if len(plan.Files) >= MaxFiles {
				return fmt.Errorf("the folder holds more than %d files", MaxFiles)
			}
			plan.Files = append(plan.Files, File{Rel: crel, Size: c.Size, ModTime: c.ModTime})
		}
		return nil
	}
	if err := visit(root, "", 0); err != nil {
		return Plan{}, err
	}
	return plan, nil
}
