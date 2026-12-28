// Package grafana carries the Grafana dashboard that ships with Gonzo
// (deploy/grafana/gonzo.json) so the app can offer it for download.
package grafana

import _ "embed"

// Dashboard is the Grafana dashboard JSON for Gonzo's Prometheus metrics.
//
//go:embed gonzo.json
var Dashboard []byte
