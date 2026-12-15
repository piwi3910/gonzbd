// Package mqtt is the MQTT integration (GONZBD-208): gonzbd keeps one
// connection to a broker, publishes its state there at a bounded rate (an
// aggregate, never per article), announces its entities to Home Assistant with
// retained discovery messages, and accepts a few validated commands (pause,
// resume, speed limit). The settings and the history are those of an
// integration of the kind "mqtt" (package integrations); this package owns the
// connection.
package mqtt

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/integrations"
)

// Config is an integration's fields, parsed.
type Config struct {
	URL          string // with its port
	Username     string
	Password     string
	ClientID     string
	BaseTopic    string
	Discovery    bool
	DiscoveryPre string
	QoS          byte
	Retain       bool
	Interval     time.Duration
	Insecure     bool
	CAFile       string
}

// Bounds of the publish interval and the intervals' defaults.
const (
	DefaultInterval = 5 * time.Second
	minInterval     = time.Second
)

// ParseConfig reads the fields of an MQTT integration. Defaults fill what is
// blank, so a stored integration from before a field existed still works.
func ParseConfig(i integrations.Integration) (Config, error) {
	f := i.Fields
	c := Config{
		Username: f["username"], Password: f["password"], ClientID: first(f["client_id"], "gonzbd"),
		BaseTopic: first(f[integrations.MQTTBaseTopic], "gonzbd"), Discovery: first(f[integrations.MQTTDiscovery], "yes") == "yes",
		DiscoveryPre: first(f[integrations.MQTTDiscoveryTopic], "homeassistant"),
		Retain:       first(f["retain"], "yes") == "yes", Insecure: f["tls_verify"] == "insecure", CAFile: f["tls_ca_file"],
	}
	if msg := checkBroker(f["url"]); msg != "" {
		return c, errors.New(msg)
	}
	u, _ := url.Parse(f["url"])
	if u.Port() == "" {
		u.Host = net.JoinHostPort(u.Hostname(), map[string]string{"mqtt": "1883", "mqtts": "8883", "ws": "80", "wss": "443"}[u.Scheme])
	}
	c.URL = u.String()
	q, err := strconv.Atoi(first(f["qos"], "1"))
	if err != nil || q < 0 || q > 2 {
		return c, errors.New("QoS must be 0, 1 or 2")
	}
	c.QoS = byte(q) //nolint:gosec // 0..2
	secs, err := strconv.Atoi(first(f["interval"], "5"))
	if err != nil || secs < 1 || secs > 3600 {
		return c, errors.New("the interval must be 1 to 3600 seconds")
	}
	c.Interval = max(time.Duration(secs)*time.Second, minInterval)
	return c, nil
}

func checkBroker(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return "the broker address is not valid"
	}
	switch u.Scheme {
	case "mqtt", "mqtts", "ws", "wss":
		return ""
	}
	return "the broker address must start with mqtt, mqtts, ws or wss, as in mqtt://broker.lan:1883"
}

func first(s ...string) string {
	for _, v := range s {
		if v != "" {
			return v
		}
	}
	return ""
}

// secure reports whether the connection is TLS.
func (c Config) secure() bool {
	return strings.HasPrefix(c.URL, "mqtts:") || strings.HasPrefix(c.URL, "wss:")
}

// tlsConfig is the TLS setup of a secure connection: the system roots, plus the
// CA file when one is set, with the certificate and the host name verified
// unless the integration says not to.
func (c Config) tlsConfig() (*tls.Config, error) {
	if !c.secure() {
		return nil, nil
	}
	u, _ := url.Parse(c.URL)
	cfg := &tls.Config{MinVersion: tls.VersionTLS12, ServerName: u.Hostname(), InsecureSkipVerify: c.Insecure} //nolint:gosec // an explicit setting of the integration
	if c.CAFile != "" {
		pem, err := os.ReadFile(c.CAFile)
		if err != nil {
			return nil, fmt.Errorf("the CA certificate file cannot be read: %w", errors.Unwrap(err))
		}
		pool, err := x509.SystemCertPool()
		if err != nil || pool == nil {
			pool = x509.NewCertPool()
		}
		if !pool.AppendCertsFromPEM(pem) {
			return nil, errors.New("the CA certificate file holds no PEM certificate")
		}
		cfg.RootCAs = pool
	}
	return cfg, nil
}

// Topics are the topics of one integration, all under its base topic.
type Topics struct{ Base string }

// Availability is where the online or offline status goes (the last will).
func (t Topics) Availability() string { return t.Base + "/availability" }

// State is where the aggregated state goes, as one JSON object.
func (t Topics) State() string { return t.Base + "/state" }

// Command is where a command goes: pause, resume, downloads, limit, limit_percent.
func (t Topics) Command(name string) string { return t.Base + "/command/" + name }

// Commands lists the command names.
var Commands = []string{"pause", "resume", "downloads", "limit", "limit_percent"}
