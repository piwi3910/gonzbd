package sabapi

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/piwi3910/gonzbd/internal/storage"
)

// The disk figures of the queue header (GONZBD-210). SABnzbd's build_header (sabnzbd/api.py)
// writes, for the incomplete folder (1) and the complete folder (2):
//
//	download_dir, complete_dir = diskspace_all()
//	header["diskspace1"] = "%.2f" % download_dir.free
//	header["diskspace1_norm"] = to_units(download_dir.free * GIGI)
//	header["diskspacetotal1"] = "%.2f" % download_dir.size
//
// and diskspace_single (sabnzbd/misc.py) computes free and size in GiB (GIGI = float(2**30)) from
// the first folder level of the path that exists (first_existing_path), and returns 0 for both
// when statvfs fails. The same here, so a client that shows "free space" reads real figures.

// DiskSpace is the free and the total bytes of the filesystem holding path.
type DiskSpace func(path string) (free, total uint64, err error)

func osDiskSpace(path string) (uint64, uint64, error) {
	free, err := storage.FreeSpace(path)
	if err != nil {
		return 0, 0, err
	}
	total, err := storage.TotalSpace(path)
	return free, total, err
}

// firstExisting is the path itself or its nearest parent that exists, as SABnzbd does.
func firstExisting(path string) string {
	for p := filepath.Clean(path); ; {
		if _, err := os.Stat(p); err == nil {
			return p
		}
		parent := filepath.Dir(p)
		if parent == p {
			return p
		}
		p = parent
	}
}

const gibi = float64(1 << 30)

// diskspace returns the header values for the folder at path: the free and the total space as
// "%.2f" of GiB and the "_norm" text of the free space; "0.00" and "0" when the folder is unknown or
// unreadable.
func (a *API) diskspace(path string) (free, total, norm string) {
	var f, t uint64
	if path != "" {
		fn := a.o.DiskSpace
		if fn == nil {
			fn = osDiskSpace
		}
		if ff, tt, err := fn(firstExisting(path)); err == nil {
			f, t = ff, tt
		}
	}
	norm = strconv.FormatUint(f, 10) // to_units: a value under 1024 has no unit
	if f >= 1024 {
		norm = speedStr(int64(min(f, 1<<62))) //nolint:gosec // clamped
	}
	return fmt.Sprintf("%.2f", float64(f)/gibi), fmt.Sprintf("%.2f", float64(t)/gibi), norm
}

// addDiskspace puts the four figures and the two readable ones into the queue header.
func (a *API) addDiskspace(q reply) {
	q["diskspace1"], q["diskspacetotal1"], q["diskspace1_norm"] = a.diskspace(a.incomplete())
	q["diskspace2"], q["diskspacetotal2"], q["diskspace2_norm"] = a.diskspace(a.complete())
}
