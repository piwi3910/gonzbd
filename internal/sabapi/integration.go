package sabapi

import (
	"context"
	"strings"

	"github.com/piwi3910/gonzbd/internal/settings"
)

// integrationSettings is what a Settings may also implement to carry the
// Sonarr and Radarr pane's switches (*settings.Store does). Without it
// failures are reported and paths are left as they are.
type integrationSettings interface {
	Integration(ctx context.Context) (settings.Integration, error)
}

// integration reads the report-failures switch and the path mappings.
func (a *API) integration(ctx context.Context) (settings.Integration, error) {
	if s, ok := a.o.Settings.(integrationSettings); ok {
		return s.Integration(ctx)
	}
	return settings.Integration{ReportFailures: true}, nil
}

// fingerprint names the integration settings in a history page's cache key.
func fingerprint(in settings.Integration) string {
	var b strings.Builder
	if in.ReportFailures {
		b.WriteByte('1')
	} else {
		b.WriteByte('0')
	}
	for _, m := range in.Mappings {
		b.WriteByte('\x00')
		b.WriteString(m.From)
		b.WriteByte('\x00')
		b.WriteString(m.To)
	}
	return b.String()
}
