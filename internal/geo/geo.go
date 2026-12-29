// Package geo answers the country of an IP address from the DB-IP "IP to
// Country Lite" database (GONZBD-332). The database is a file the container
// image carries (CC BY 4.0, attribution in THIRD_PARTY_NOTICES.md and the
// About page); it is read through a memory map, never fetched, and a lookup
// never opens a network connection.
package geo

import (
	"errors"
	"fmt"
	"net/netip"
	"os"
	"strings"
	"time"

	"github.com/oschwald/maxminddb-golang/v2"
)

// DefaultPath is where the image carries the database (read-only).
const DefaultPath = "/usr/share/gonzo/geo/dbip-country-lite.mmdb"

// Unknown is what Lookup answers for an address it cannot place: a private,
// loopback, link-local, multicast or unspecified address, an address the
// database has no entry for, and any address when no database is loaded.
const Unknown = ""

// ErrMissing is the error of Open when the file does not exist: an image or
// binary built without the data, which starts normally.
var ErrMissing = errors.New("country database not found")

// DB is an open database. A nil *DB is valid and answers Unknown to every
// lookup, so callers need no check for a build without the file.
type DB struct {
	r     *maxminddb.Reader
	built time.Time
}

// record is the only part of an entry that Lookup decodes.
type record struct {
	Country struct {
		ISOCode string `maxminddb:"iso_code"`
	} `maxminddb:"country"`
}

// Open maps the database at path. A missing file gives ErrMissing; a file that
// is not a country database gives another error. Neither is fatal to Gonzo:
// the caller keeps a nil DB.
func Open(path string) (*DB, error) {
	if path == "" {
		path = DefaultPath
	}
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s", ErrMissing, path)
	}
	r, err := maxminddb.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open country database %s: %w", path, err)
	}
	if !strings.Contains(strings.ToLower(r.Metadata.DatabaseType), "country") {
		_ = r.Close()
		return nil, fmt.Errorf("open country database %s: not a country database (%q)", path, r.Metadata.DatabaseType)
	}
	return &DB{r: r, built: r.Metadata.BuildTime()}, nil
}

// Close releases the map. The DB must not be used afterwards.
func (d *DB) Close() error {
	if d == nil {
		return nil
	}
	return d.r.Close()
}

// Available reports whether a database is loaded.
func (d *DB) Available() bool { return d != nil && d.r != nil }

// Built is when the database was built (the month of the DB-IP release); zero
// when none is loaded.
func (d *DB) Built() time.Time {
	if d == nil {
		return time.Time{}
	}
	return d.built
}

// Lookup returns the upper-case ISO 3166-1 alpha-2 code of the country of ip,
// or Unknown. IPv4-mapped IPv6 addresses are treated as IPv4. It is safe for
// concurrent use.
func (d *DB) Lookup(ip netip.Addr) string {
	if !d.Available() || !ip.IsValid() {
		return Unknown
	}
	ip = ip.Unmap().WithZone("")
	if ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() || ip.IsUnspecified() {
		return Unknown
	}
	res := d.r.Lookup(ip)
	if !res.Found() {
		return Unknown
	}
	var rec record
	if err := res.Decode(&rec); err != nil {
		return Unknown
	}
	return strings.ToUpper(rec.Country.ISOCode)
}
