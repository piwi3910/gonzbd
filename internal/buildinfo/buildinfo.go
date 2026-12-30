// Package buildinfo carries version information stamped in at link time.
package buildinfo

import (
	"runtime"
	"runtime/debug"
)

// Version is set with -ldflags "-X github.com/piwi3910/gonzo/internal/buildinfo.Version=...".
var Version = "dev"

// Commit and Date are set the same way (the Makefile and the Dockerfile do);
// when they are not, Get falls back to what the Go toolchain recorded.
var (
	Commit = ""
	Date   = ""
)

// Info is what the About pane shows.
type Info struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildDate string `json:"build_date"`
	GoVersion string `json:"go_version"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
}

// Get returns the build information. A commit or date that was not stamped in
// is read from the VCS data of the Go build when there is any, else it is empty.
func Get() Info {
	i := Info{Version: Version, Commit: Commit, BuildDate: Date, GoVersion: runtime.Version(), OS: runtime.GOOS, Arch: runtime.GOARCH}
	if i.Commit == "" || i.BuildDate == "" {
		if bi, ok := debug.ReadBuildInfo(); ok {
			for _, s := range bi.Settings {
				switch s.Key {
				case "vcs.revision":
					if i.Commit == "" {
						i.Commit = s.Value
					}
				case "vcs.time":
					if i.BuildDate == "" {
						i.BuildDate = s.Value
					}
				}
			}
		}
	}
	return i
}

// Licence names a component that ships in the binary and its licence.
type Licence struct {
	Name    string `json:"name"`
	Licence string `json:"licence"`
	Note    string `json:"note,omitempty"`
}

// Licences lists the third-party components compiled into Gonzo. It is kept
// by hand next to go.mod and third_party/.
func Licences() []Licence {
	return []Licence{
		{Name: "SQLite (through go-sqlite3)", Licence: "Public domain; go-sqlite3 is MIT"},
		{Name: "golang.org/x/crypto", Licence: "BSD-3-Clause"},
		{Name: "github.com/oschwald/maxminddb-golang/v2", Licence: "ISC", Note: "reads the country database"},
		{Name: "golang.org/x/sys", Licence: "BSD-3-Clause"},
		{Name: "gopkg.in/yaml.v3", Licence: "MIT and Apache-2.0"},
		{Name: "github.com/bodgit/sevenzip", Licence: "BSD-3-Clause", Note: "7z extraction"},
		{Name: "github.com/klauspost/compress", Licence: "BSD-3-Clause, Apache-2.0 and MIT", Note: "ZIP inflate; also a decoder of 7z"},
		{Name: "github.com/ulikunitz/xz", Licence: "BSD-3-Clause", Note: "tar.xz, ZIP xz and LZMA extraction"},
		{Name: "sevenzip's dependencies (bodgit/plumbing, bodgit/windows, klauspost/compress, pierrec/lz4, andybalholm/brotli, stangelandcl/ppmd, spf13/afero, go4.org, hashicorp/golang-lru, golang.org/x/text)", Licence: "BSD-3-Clause, MIT, Apache-2.0 and MPL-2.0", Note: "7z decoders; each licence is in THIRD_PARTY_NOTICES.md"},
		{Name: "rapidyenc", Licence: "Public domain (CC0)", Note: "yEnc decoding"},
		{Name: "ParPar GF(2^16) kernels", Licence: "Public domain (CC0)", Note: "PAR2 repair"},
		{Name: "UnRAR", Licence: "UnRAR licence (freeware)", Note: "RAR extraction; may not be used to create RAR archives"},
		{Name: "IP Geolocation by DB-IP (IP to Country Lite database)", Licence: "CC BY 4.0", Note: "https://db-ip.com; places torrent peers in a country"},
		{Name: "React and React DOM", Licence: "MIT", Note: "the web interface"},
	}
}
