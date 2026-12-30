package main

import (
	"errors"
	"log/slog"

	"github.com/piwi3910/gonzo/internal/geo"
)

// openGeo opens the IP-to-country database (GONZBD-332). A build without the
// file, or one that cannot be read, starts normally: the answer is nil, which
// the lookup treats as "unavailable". The map lives as long as the process.
func openGeo(path string, logger *slog.Logger) *geo.DB {
	db, err := geo.Open(path)
	switch {
	case err == nil:
		logger.Info("country lookup ready", "database", "DB-IP IP to Country Lite", "built", db.Built().UTC().Format("2006-01"))
	case errors.Is(err, geo.ErrMissing):
		logger.Info("country lookup unavailable: this build has no country database", "err", err)
	default:
		logger.Warn("country lookup unavailable", "err", err)
	}
	return db
}
