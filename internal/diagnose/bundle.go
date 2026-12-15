package diagnose

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/metrics"
	"github.com/piwi3910/gonzbd/internal/redact"
)

// BundleServer is a server entry as the support bundle lists it: where it
// connects and how, never the credentials.
type BundleServer struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Host          string `json:"host"`
	Port          int    `json:"port"`
	TLS           bool   `json:"tls"`
	MaxConns      int    `json:"max_connections"`
	PipelineDepth int    `json:"pipeline_depth"`
	Priority      int    `json:"priority"`
	Role          string `json:"role"`
	Enabled       bool   `json:"enabled"`
	RetentionDays int    `json:"retention_days"`
	Account       string `json:"account,omitempty"`
	// EndpointMode and Endpoints are the addresses of a server with several
	// (GONZBD-247), in order of preference; the host above is the first.
	EndpointMode   string           `json:"endpoint_mode,omitempty"`
	EndpointTuning *bool            `json:"endpoint_tuning,omitempty"`
	Endpoints      []BundleEndpoint `json:"endpoints,omitempty"`
}

// BundleEndpoint is one endpoint of a server in the support bundle.
type BundleEndpoint struct {
	ID    string `json:"id"`
	Label string `json:"label,omitempty"`
	Host  string `json:"host"`
	Port  int    `json:"port"`
	TLS   bool   `json:"tls"`
}

// LogLines is a source of recent, already redacted log lines, oldest first.
type LogLines interface{ Lines() []string }

// BundleSources is what the support bundle is built from. Every field is
// optional: a missing source leaves its file out.
type BundleSources struct {
	// Version is the build version string.
	Version string
	// Config is the effective configuration; secrets in it (any field whose
	// name looks secret) are masked.
	Config any
	// Servers lists the configured servers without credentials.
	Servers func(ctx context.Context) ([]BundleServer, error)
	// Secrets returns literal secret values (server credentials, API keys)
	// that must not appear anywhere in the bundle. It is the second line of
	// defense after the pattern based redaction of internal/redact.
	Secrets func(ctx context.Context) []string
	// Series and Summary supply the metrics.
	Series  *metrics.Series
	Summary func() metrics.Summary
	// Verdict supplies the current verdict.
	Verdict func() (Bottleneck, bool)
	// Benchmark supplies the last benchmark report.
	Benchmark func() any
	// Logs is the recent log tail.
	Logs LogLines
	// SchemaVersion reads the database schema version.
	SchemaVersion func(ctx context.Context) (int, error)
	// Now is the clock; time.Now when nil.
	Now func() time.Time
}

// minSecretLen is the shortest literal secret that is searched for: shorter
// strings would mangle ordinary text.
const minSecretLen = 3

// bundleSeries are the windows of the series files: an hour at the ring's
// resolution and the full day at five minutes, both bounded.
var bundleSeries = []struct {
	name         string
	window, step time.Duration
}{
	{"series-1h.json", time.Hour, metrics.SeriesInterval},
	{"series-24h.json", metrics.SeriesWindow, 5 * time.Minute},
}

// scrubber removes credentials from everything that goes into the bundle.
type scrubber struct{ secrets []string }

// text scrubs free text: URLs, key=value secrets and the literal secrets.
func (s scrubber) text(in string) string {
	out := redact.String(in)
	for _, sec := range s.secrets {
		out = strings.ReplaceAll(out, sec, redact.Mask)
	}
	return out
}

// value scrubs a decoded JSON value: members whose name looks secret are
// masked, strings are scrubbed as text.
func (s scrubber) value(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			if redact.SensitiveKey(k) {
				if str, ok := e.(string); !ok || str != "" {
					x[k] = redact.Mask
				}
				continue
			}
			x[k] = s.value(e)
		}
		return x
	case []any:
		for i, e := range x {
			x[i] = s.value(e)
		}
		return x
	case string:
		return s.text(x)
	}
	return v
}

// json encodes v indented and scrubbed. v goes through JSON first so the
// scrubbing sees field names as the reader will.
func (s scrubber) json(v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var generic any
	if err := json.Unmarshal(raw, &generic); err != nil {
		return nil, err
	}
	out, err := json.MarshalIndent(s.value(generic), "", "  ")
	if err != nil {
		return nil, err
	}
	// Last line of defense on the encoded text (keys excluded by design).
	return []byte(s.text(string(out)) + "\n"), nil
}

// WriteBundle writes the support bundle as a zip to w. It writes entry by
// entry, so nothing larger than one file is held in memory.
func WriteBundle(ctx context.Context, w io.Writer, src BundleSources) error {
	now := time.Now
	if src.Now != nil {
		now = src.Now
	}
	sc := scrubber{}
	if src.Secrets != nil {
		for _, s := range src.Secrets(ctx) {
			if len(s) >= minSecretLen {
				sc.secrets = append(sc.secrets, s)
			}
		}
	}
	zw := zip.NewWriter(w)
	add := func(name string, data []byte) error {
		h := &zip.FileHeader{Name: "gonzbd-support/" + name, Method: zip.Deflate, Modified: now()}
		f, err := zw.CreateHeader(h)
		if err != nil {
			return err
		}
		_, err = f.Write(data)
		return err
	}
	addJSON := func(name string, v any) error {
		b, err := sc.json(v)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		return add(name, b)
	}

	about := map[string]any{
		"generated_at": now().UTC().Format(time.RFC3339),
		"version":      src.Version,
		"go_version":   runtime.Version(),
		"os":           runtime.GOOS,
		"arch":         runtime.GOARCH,
		"cpus":         runtime.NumCPU(),
		"note":         "Credentials, API keys and secret URL parameters are removed from every file of this bundle.",
	}
	if bi, ok := debug.ReadBuildInfo(); ok {
		about["module"] = bi.Main.Path
	}
	if src.SchemaVersion != nil {
		if v, err := src.SchemaVersion(ctx); err == nil {
			about["schema_version"] = v
		} else {
			about["schema_version_error"] = err.Error()
		}
	}
	if err := addJSON("about.json", about); err != nil {
		return err
	}
	if src.Config != nil {
		if err := addJSON("config.json", src.Config); err != nil {
			return err
		}
	}
	if src.Servers != nil {
		list, err := src.Servers(ctx)
		if err != nil {
			list = nil
		}
		if list == nil {
			list = []BundleServer{}
		}
		if err := addJSON("servers.json", list); err != nil {
			return err
		}
	}
	if src.Summary != nil {
		if err := addJSON("metrics/summary.json", src.Summary()); err != nil {
			return err
		}
	}
	if src.Series != nil {
		for _, w := range bundleSeries {
			res, err := src.Series.Query(w.window, w.step, "")
			if err != nil {
				continue
			}
			if err := addJSON("metrics/"+w.name, res); err != nil {
				return err
			}
		}
	}
	if src.Verdict != nil {
		if v, ok := src.Verdict(); ok {
			if err := addJSON("verdict.json", v); err != nil {
				return err
			}
		}
	}
	if src.Benchmark != nil {
		if err := addJSON("benchmark.json", src.Benchmark()); err != nil {
			return err
		}
	}
	if src.Logs != nil {
		var buf bytes.Buffer
		for _, l := range src.Logs.Lines() {
			buf.WriteString(sc.text(l))
			buf.WriteByte('\n')
		}
		if err := add("logs/gonzbd.log", buf.Bytes()); err != nil {
			return err
		}
	}
	return zw.Close()
}
