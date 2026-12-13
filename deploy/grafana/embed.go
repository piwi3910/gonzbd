// Package grafana carries the Grafana dashboard that ships with gonzbd
// (deploy/grafana/gonzbd.json) so the app can offer it for download.
package grafana

import _ "embed"

// Dashboard is the Grafana dashboard JSON for gonzbd's Prometheus metrics.
//
//go:embed gonzbd.json
var Dashboard []byte
