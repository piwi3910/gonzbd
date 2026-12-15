package backup

import (
	"archive/tar"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/lazyre"
)

// Plugins in a backup (GONZBD-199). A backup carries the plugin folders under
// the state directory's plugins/ (manifest, script or module, whatever the
// package shipped) as the entries plugins/<id>/<path>. Their data is in the
// database snapshot already: key-value storage, settings, state, install
// records; a remote plugin's credentials are secrets and travel sealed in
// secrets.enc like every other one. Links, devices and the staging folder are
// never included, and a restore writes only plain files below plugins/<id>/.

const (
	pluginPrefix = "plugins/"

	// Bounds of the plugin files in one backup. Past them the backup fails with a
	// message rather than leave a plugin out without saying so.
	maxPluginFiles     = 4096
	maxPluginFileBytes = 128 << 20
	maxPluginsBytes    = 512 << 20
	maxPluginDirs      = 64
)

var pluginIDRE = lazyre.New(`^[a-z0-9][a-z0-9-]{1,39}$`)

// PluginsInfo is what the manifest says about the plugin files in the archive.
// A manifest without it is a backup that does not carry plugin files, and a
// restore of it leaves the plugin folders as they are.
type PluginsInfo struct {
	IDs   []string `json:"ids"`
	Files int      `json:"files"`
	Bytes int64    `json:"bytes"`
}

type pluginFile struct {
	rel  string // plugins/<id>/<path>, slash separated
	abs  string
	size int64
}

// snapshotPlugins copies the plugin folders in src into dst (which exists), so
// their sizes cannot change while the archive is written, and lists them.
func snapshotPlugins(src, dst string) ([]pluginFile, *PluginsInfo, error) {
	info := &PluginsInfo{IDs: []string{}}
	var files []pluginFile
	ents, err := os.ReadDir(src)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, info, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("backup: reading the plugins folder: %w", err)
	}
	for _, e := range ents {
		if !e.IsDir() || !pluginIDRE.MatchString(e.Name()) {
			continue
		}
		if len(info.IDs) >= maxPluginDirs {
			return nil, nil, fmt.Errorf("backup: more than %d plugin folders", maxPluginDirs)
		}
		root := filepath.Join(src, e.Name())
		n := len(files)
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.Type().IsRegular() { // directories are implied by the files; links and devices are not kept
				return nil
			}
			fi, ierr := d.Info()
			if ierr != nil {
				return ierr
			}
			rel, rerr := filepath.Rel(src, p)
			if rerr != nil {
				return rerr
			}
			if fi.Size() > maxPluginFileBytes || len(files) >= maxPluginFiles || info.Bytes+fi.Size() > maxPluginsBytes {
				return fmt.Errorf("the plugin files are larger than a backup carries (%d files, %d MiB)", maxPluginFiles, maxPluginsBytes>>20)
			}
			out := filepath.Join(dst, rel)
			if err := os.MkdirAll(filepath.Dir(out), 0o700); err != nil {
				return err
			}
			size, cerr := copyPluginFile(p, out)
			if cerr != nil {
				return cerr
			}
			files = append(files, pluginFile{rel: pluginPrefix + filepath.ToSlash(rel), abs: out, size: size})
			info.Bytes += size
			return nil
		})
		if err != nil {
			return nil, nil, fmt.Errorf("backup: plugin %s: %w", e.Name(), err)
		}
		if len(files) > n {
			info.IDs = append(info.IDs, e.Name())
		}
	}
	info.Files = len(files)
	return files, info, nil
}

func copyPluginFile(src, dst string) (int64, error) {
	in, err := os.Open(src) //nolint:gosec // a plugin file under the state directory
	if err != nil {
		return 0, err
	}
	defer func() { _ = in.Close() }()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // our temp folder
	if err != nil {
		return 0, err
	}
	n, err := io.Copy(out, io.LimitReader(in, maxPluginFileBytes+1))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil && n > maxPluginFileBytes {
		err = errors.New("a plugin file is larger than a backup carries")
	}
	return n, err
}

func writePluginEntries(tw *tar.Writer, files []pluginFile, mod time.Time) error {
	for _, f := range files {
		in, err := os.Open(f.abs) //nolint:gosec // our own snapshot
		if err != nil {
			return err
		}
		err = writeEntry(tw, f.rel, f.size, mod, in)
		_ = in.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// extractPluginEntry writes the archive entry name (plugins/<id>/<path>) below
// dest and returns the bytes written. Anything but a plain relative path of
// ordinary segments is refused.
func extractPluginEntry(dest, name string, size int64, r io.Reader) (int64, error) {
	rest := strings.TrimPrefix(name, pluginPrefix)
	parts := strings.Split(rest, "/")
	if len(parts) < 2 || !pluginIDRE.MatchString(parts[0]) || len(name) > 400 {
		return 0, fmt.Errorf("backup: unexpected archive entry %q", name)
	}
	for _, p := range parts {
		if p == "" || p == "." || p == ".." || strings.ContainsAny(p, "\\\x00") {
			return 0, fmt.Errorf("backup: unexpected archive entry %q", name)
		}
	}
	if path.Clean(rest) != rest || size < 0 || size > maxPluginFileBytes {
		return 0, fmt.Errorf("backup: unexpected archive entry %q", name)
	}
	p := filepath.Join(dest, filepath.FromSlash(rest))
	if rel, err := filepath.Rel(dest, p); err != nil || strings.HasPrefix(rel, "..") {
		return 0, fmt.Errorf("backup: unexpected archive entry %q", name)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		return 0, fmt.Errorf("backup: %w", err)
	}
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // checked above, under a folder chosen by Restore
	if err != nil {
		return 0, fmt.Errorf("backup: plugin file %q: %w", name, err)
	}
	n, err := io.Copy(f, io.LimitReader(r, size+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil || n != size {
		return 0, fmt.Errorf("backup: plugin file %q is truncated", name)
	}
	return n, nil
}

// swapPlugins puts the restored plugin folders in place of the live ones: the
// live folder is kept as <live>.pre-restore. A backup that carries no plugin
// files (an older one) is not swapped in.
func swapPlugins(live, restored string) error {
	prev := live + ".pre-restore"
	if err := os.RemoveAll(prev); err != nil {
		return fmt.Errorf("backup: %w", err)
	}
	if _, err := os.Stat(live); err == nil {
		if err := os.Rename(live, prev); err != nil {
			return fmt.Errorf("backup: keeping the previous plugin files: %w", err)
		}
	}
	if err := os.Rename(restored, live); err != nil {
		_ = os.Rename(prev, live) // put the old ones back
		return fmt.Errorf("backup: putting the plugin files in place: %w", err)
	}
	return nil
}
