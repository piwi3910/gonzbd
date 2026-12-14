package schedule

import (
	"os"
	"path/filepath"
	"testing"
)

// Fails if the host zone is not read from TZ first, then /etc/localtime, then
// /etc/timezone, or an unusable value is returned instead of UTC.
func TestHostZoneResolution(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "localtime")
	if err := os.Symlink("/usr/share/zoneinfo/Europe/Paris", link); err != nil {
		t.Fatal(err)
	}
	none := filepath.Join(dir, "none")
	if got := hostZone("Asia/Tokyo", link, none, "Local"); got != "Asia/Tokyo" {
		t.Errorf("TZ = %q", got)
	}
	if got := hostZone("", link, none, "Local"); got != "Europe/Paris" {
		t.Errorf("localtime link = %q", got)
	}
	tzfile := filepath.Join(dir, "timezone")
	if err := os.WriteFile(tzfile, []byte("America/Chicago\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := hostZone("", none, tzfile, "Local"); got != "America/Chicago" {
		t.Errorf("timezone file = %q", got)
	}
	if got := hostZone("Bogus/Zone", none, none, "Local"); got != "UTC" {
		t.Errorf("nothing usable = %q, want UTC", got)
	}
}
