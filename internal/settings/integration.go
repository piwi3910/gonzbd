package settings

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// Keys of the API access pane (GONZBD-155).
const (
	// KeyReportFailures is "false" once failed jobs should stay out of the
	// history the SABnzbd API returns; unset reads as on.
	KeyReportFailures = "report_failures"
	// KeyPathMappings is a JSON array of PathMapping.
	KeyPathMappings = "path_mappings"
	// KeyLocalFolders is a JSON array of extra folders mode=addlocalfile may
	// read NZB files from (GONZBD-185).
	KeyLocalFolders = "local_folders"
)

// MaxLocalFolders bounds the list of extra folders.
const MaxLocalFolders = 32

// MaxPathMappings bounds the list, so one request cannot store a huge value.
const MaxPathMappings = 32

// PathMapping rewrites paths below From, as gonzbd sees them, to the same
// place below To, as a client such as Sonarr sees it.
type PathMapping struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Integration is what the SABnzbd API reads on every call.
type Integration struct {
	ReportFailures bool
	Mappings       []PathMapping
	// LocalFolders are the extra folders addlocalfile may read from, besides
	// the watched, incomplete and complete folders.
	LocalFolders []string
}

// Integration returns the report-failures switch (default on) and the path
// mappings, in one query. A stored list that does not parse reads as empty.
func (st *Store) Integration(ctx context.Context) (Integration, error) {
	out := Integration{ReportFailures: true}
	rows, err := st.s.Read().QueryContext(ctx, `SELECT key, value FROM settings WHERE key IN (?, ?, ?)`, KeyReportFailures, KeyPathMappings, KeyLocalFolders)
	if err != nil {
		return out, fmt.Errorf("settings: integration: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return out, fmt.Errorf("settings: integration: %w", err)
		}
		switch k {
		case KeyReportFailures:
			out.ReportFailures = v != "false"
		case KeyPathMappings:
			var ms []PathMapping
			if json.Unmarshal([]byte(v), &ms) == nil {
				out.Mappings = ms
			}
		case KeyLocalFolders:
			var fs []string
			if json.Unmarshal([]byte(v), &fs) == nil {
				out.LocalFolders = fs
			}
		}
	}
	return out, rows.Err()
}

// SetReportFailures stores the report-failures switch.
func (st *Store) SetReportFailures(ctx context.Context, on bool) error {
	v := "true"
	if !on {
		v = "false"
	}
	return st.Set(ctx, KeyReportFailures, v)
}

// SetPathMappings stores the (already validated) mappings.
func (st *Store) SetPathMappings(ctx context.Context, ms []PathMapping) error {
	if ms == nil {
		ms = []PathMapping{}
	}
	b, err := json.Marshal(ms)
	if err != nil {
		return err
	}
	return st.Set(ctx, KeyPathMappings, string(b))
}

// SetLocalFolders stores the (already validated) extra folders.
func (st *Store) SetLocalFolders(ctx context.Context, fs []string) error {
	if fs == nil {
		fs = []string{}
	}
	b, err := json.Marshal(fs)
	if err != nil {
		return err
	}
	return st.Set(ctx, KeyLocalFolders, string(b))
}

// ValidateLocalFolders checks and normalises the extra folders for
// addlocalfile: each must be an absolute path with no "." or ".." part and no
// control characters; trailing separators go and duplicates are dropped.
func ValidateLocalFolders(in []string) ([]string, error) {
	if len(in) > MaxLocalFolders {
		return nil, fmt.Errorf("at most %d folders", MaxLocalFolders)
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for i, f := range in {
		f = strings.TrimSpace(f)
		n := fmt.Sprintf("folder %d", i+1)
		switch {
		case f == "":
			return nil, fmt.Errorf("%s: the path is empty", n)
		case hasControl(f):
			return nil, fmt.Errorf("%s: a path cannot contain control characters", n)
		case !strings.HasPrefix(f, "/"):
			return nil, fmt.Errorf("%s: the path must be absolute (start with /)", n)
		case dotParts(f):
			return nil, fmt.Errorf("%s: the path cannot contain . or .. parts", n)
		}
		f = trimSlash(f, "/")
		if f == "/" {
			return nil, fmt.Errorf("%s: the root folder is not allowed", n)
		}
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	return out, nil
}

// isWindowsAbs reports whether p is a drive path such as C:\media or C:/media.
func isWindowsAbs(p string) bool {
	return len(p) >= 3 && (p[0] >= 'A' && p[0] <= 'Z' || p[0] >= 'a' && p[0] <= 'z') && p[1] == ':' && (p[2] == '\\' || p[2] == '/')
}

// isUNC reports whether p is a network share path such as \\nas\media.
func isUNC(p string) bool { return strings.HasPrefix(p, `\\`) && len(p) > 2 && p[2] != '\\' }

func hasControl(p string) bool {
	for _, r := range p {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

// trimSlash removes trailing separators, keeping a lone root and "C:\".
func trimSlash(p, seps string) string {
	for len(p) > 1 && strings.ContainsRune(seps, rune(p[len(p)-1])) {
		if len(p) == 3 && p[1] == ':' {
			break
		}
		p = p[:len(p)-1]
	}
	return p
}

func dotParts(p string) bool {
	for _, part := range strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == '\\' }) {
		if part == ".." || part == "." {
			return true
		}
	}
	return false
}

// ValidatePathMappings checks and normalises a list: gonzbd's side must be an
// absolute path below the root with no "." or ".." parts; the client's side an
// absolute path in POSIX, drive (C:\media) or share (\\nas\media) form.
// Trailing separators go. A prefix may appear once, and the list is capped.
func ValidatePathMappings(in []PathMapping) ([]PathMapping, error) {
	if len(in) > MaxPathMappings {
		return nil, fmt.Errorf("at most %d path mappings", MaxPathMappings)
	}
	seen := map[string]bool{}
	out := make([]PathMapping, 0, len(in))
	for i, m := range in {
		from, to := strings.TrimSpace(m.From), strings.TrimSpace(m.To)
		n := fmt.Sprintf("mapping %d", i+1)
		switch {
		case from == "" || to == "":
			return nil, fmt.Errorf("%s: both paths are needed", n)
		case hasControl(from) || hasControl(to):
			return nil, fmt.Errorf("%s: a path cannot contain control characters", n)
		case !strings.HasPrefix(from, "/"):
			return nil, fmt.Errorf("%s: the gonzbd path must be absolute (start with /)", n)
		case !strings.HasPrefix(to, "/") && !isWindowsAbs(to) && !isUNC(to):
			return nil, fmt.Errorf("%s: the client path must be absolute (/path, C:\\path or \\\\host\\share)", n)
		case dotParts(from) || dotParts(to):
			return nil, fmt.Errorf("%s: a path cannot contain . or .. parts", n)
		}
		for strings.Contains(from, "//") {
			from = strings.ReplaceAll(from, "//", "/")
		}
		from, to = trimSlash(from, "/"), trimSlash(to, `/\`)
		if from == "/" {
			return nil, fmt.Errorf("%s: map a folder, not the root", n)
		}
		if seen[from] {
			return nil, fmt.Errorf("%s: %s is mapped twice", n, from)
		}
		seen[from] = true
		out = append(out, PathMapping{From: from, To: to})
	}
	return out, nil
}

// MapPath rewrites p with the mapping whose From is the longest prefix of it
// on a path boundary; a path no mapping covers is returned as it is. When the
// client's prefix is a Windows path the rest takes backslashes.
func MapPath(ms []PathMapping, p string) string {
	if p == "" || len(ms) == 0 {
		return p
	}
	var best *PathMapping
	for i := range ms {
		m := &ms[i]
		if p != m.From && !strings.HasPrefix(p, m.From+"/") {
			continue
		}
		if best == nil || len(m.From) > len(best.From) {
			best = m
		}
	}
	if best == nil {
		return p
	}
	rest := strings.TrimPrefix(p, best.From)
	to := best.To
	if strings.HasPrefix(to, "/") {
		return strings.TrimSuffix(to, "/") + rest
	}
	return strings.TrimRight(to, `/\`) + strings.ReplaceAll(rest, "/", `\`)
}
