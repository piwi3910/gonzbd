package integrations

import (
	"net/url"
	"strings"
)

// KindMQTT is the MQTT integration (GONZBD-208). It is not a set of actions run
// on triggers: gonzbd keeps one connection to the broker and publishes its state
// there (package integrations/mqtt). The kind lives in this table so it is
// listed, stored, sealed and tested like the other integrations.
const KindMQTT = "mqtt"

// FieldBroker is a broker address with the scheme mqtt, mqtts, ws or wss.
const FieldBroker = "broker"

// MQTT history triggers: a run of the MQTT integration is a change of the
// connection or a command received, not the answer to an event.
const (
	MQTTConnection = "connection"
	MQTTCommand    = "command"
)

// MQTT field names the package integrations/mqtt reads.
const (
	MQTTBaseTopic      = "base_topic"
	MQTTDiscovery      = "discovery"
	MQTTDiscoveryTopic = "discovery_prefix"
)

func mqttApp() *App {
	yesNo := []Option{{Value: "yes", Label: "Yes"}, {Value: "no", Label: "No"}}
	return &App{
		Kind: KindMQTT, Label: "MQTT", Group: GroupHome,
		Summary: "Publishes the state to an MQTT broker, with Home Assistant discovery, and takes pause, resume and speed limit commands",
		Docs:    "https://github.com/piwi3910/gonzbd/blob/main/docs/mqtt-widgets.md",
		Fields: []Field{
			{Name: "url", Label: "Broker address", Type: FieldBroker, Required: true, Placeholder: "mqtt://broker.local:1883",
				Help: "The scheme is mqtt, mqtts (TLS), ws or wss. The port defaults to 1883 for mqtt, 8883 for mqtts, 80 for ws and 443 for wss."},
			{Name: "username", Label: "Username", Type: FieldText},
			secretF("password", "Password", "Stored sealed; it is never shown again.", false),
			{Name: "client_id", Label: "Client ID", Type: FieldText, Default: "gonzbd", Help: "Must be unique on the broker."},
			{Name: MQTTBaseTopic, Label: "Base topic", Type: FieldText, Default: "gonzbd", Help: "State goes to <base>/state, commands to <base>/command/..., availability to <base>/availability."},
			{Name: MQTTDiscovery, Label: "Discovery messages", Type: FieldSelect, Default: "yes", Options: yesNo,
				Help: "Publishes retained entity configurations in the MQTT discovery format, so a home automation system finds the sensors, the switch and the speed limit by itself."},
			{Name: MQTTDiscoveryTopic, Label: "Discovery prefix", Type: FieldText, Default: "homeassistant", Help: "The discovery prefix of your home automation system."},
			{Name: "qos", Label: "QoS", Type: FieldSelect, Default: "1", Options: []Option{{Value: "0", Label: "0, at most once"}, {Value: "1", Label: "1, at least once"}, {Value: "2", Label: "2, exactly once"}}},
			{Name: "retain", Label: "Retain state messages", Type: FieldSelect, Default: "yes", Options: yesNo,
				Help: "Keeps the last state on the broker so a new subscriber sees it at once."},
			{Name: "interval", Label: "Publish every", Type: FieldSelect, Default: "5", Options: []Option{
				{Value: "5", Label: "5 seconds"}, {Value: "10", Label: "10 seconds"}, {Value: "30", Label: "30 seconds"}, {Value: "60", Label: "60 seconds"}},
				Help: "The state is also published at once when it switches between downloading, paused and idle."},
			{Name: "tls_verify", Label: "TLS certificate check", Type: FieldSelect, Default: "verify", Options: []Option{
				{Value: "verify", Label: "Verify the certificate and the host name"}, {Value: "insecure", Label: "Do not verify (not recommended)"}},
				Help: "Applies to mqtts:// and wss://."},
			{Name: "tls_ca_file", Label: "CA certificate file", Type: FieldPath, Help: "Only for a broker whose certificate a private authority signed: a PEM file with that authority's certificate."},
		},
		Check: func(f map[string]string) *ValidationError {
			if err := checkBrokerURL(f["url"]); err != "" {
				return &ValidationError{Field: "fields.url", Detail: err}
			}
			if t := f[MQTTBaseTopic]; t != "" {
				if err := checkTopic(t); err != "" {
					return &ValidationError{Field: "fields." + MQTTBaseTopic, Detail: err}
				}
			}
			if t := f[MQTTDiscoveryTopic]; t != "" {
				if err := checkTopic(t); err != "" {
					return &ValidationError{Field: "fields." + MQTTDiscoveryTopic, Detail: err}
				}
			}
			if id := f["client_id"]; id != "" && (len(id) > 64 || strings.ContainsAny(id, "\x00\r\n")) {
				return &ValidationError{Field: "fields.client_id", Detail: "a client ID of 1 to 64 characters without control characters"}
			}
			return nil
		},
	}
}

// checkBrokerURL returns why raw is not a broker address, "" when it is.
func checkBrokerURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Hostname() == "" {
		return "must be an address such as mqtt://broker.local:1883"
	}
	switch u.Scheme {
	case "mqtt", "mqtts", "ws", "wss":
	default:
		return "the scheme must be mqtt, mqtts, ws or wss"
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return "the address has no query or fragment"
	}
	if u.User != nil {
		return "put the user name and the password in their own fields, not in the address"
	}
	return ""
}

// checkTopic returns why t is not a topic prefix we publish under, "" when it is.
func checkTopic(t string) string {
	switch {
	case len(t) > 128:
		return "at most 128 characters"
	case strings.HasPrefix(t, "/") || strings.HasSuffix(t, "/"):
		return "no leading or trailing slash"
	case strings.ContainsAny(t, "+#\x00 "):
		return "no wildcards (+, #), spaces or control characters"
	case strings.Contains(t, "//"):
		return "no empty levels"
	}
	return ""
}
