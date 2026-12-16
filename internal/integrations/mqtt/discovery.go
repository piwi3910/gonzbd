package mqtt

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/api"
	"github.com/piwi3910/gonzbd/internal/lazyre"
)

// Home Assistant's MQTT discovery: one retained configuration message per
// entity, on <prefix>/<component>/<node_id>/<object_id>/config, each with the
// device the entity belongs to, the origin (this app and its version) and the
// availability topic the last will keeps up to date. The node and object ids
// may only hold [a-zA-Z0-9_-] (the documentation of the MQTT integration).

// Message is one message to publish.
type Message struct {
	Topic   string
	Payload []byte
	Retain  bool
}

var unsafeID = lazyre.New(`[^a-zA-Z0-9_-]+`)

// NodeID turns a client id into a discovery node id.
func NodeID(clientID string) string {
	id := strings.Trim(unsafeID.ReplaceAllString(clientID, "_"), "_")
	if id == "" {
		return "gonzbd"
	}
	return id
}

// entity is one discovered entity: its component and the keys of its config
// beyond the common ones.
type entity struct {
	component string
	key       string
	name      string
	extra     map[string]any
}

func tpl(field string) string { return "{{ value_json." + field + " }}" }

func mega(field string, div int) string {
	return "{{ (value_json." + field + " / " + strconv.Itoa(div) + ") | round(2) }}"
}

func entities(t Topics) []entity {
	st := t.State()
	return []entity{
		{"sensor", "speed", "Speed", map[string]any{"state_topic": st, "value_template": mega("speed_bytes_per_second", 1e6),
			"device_class": "data_rate", "unit_of_measurement": "MB/s", "state_class": "measurement"}},
		{"sensor", "queue_jobs", "Jobs in the queue", map[string]any{"state_topic": st, "value_template": tpl("queue_jobs"),
			"state_class": "measurement", "icon": "mdi:format-list-numbered"}},
		{"sensor", "bytes_left", "Left to download", map[string]any{"state_topic": st, "value_template": mega("bytes_left", 1e9),
			"device_class": "data_size", "unit_of_measurement": "GB", "state_class": "measurement"}},
		{"sensor", "state", "State", map[string]any{"state_topic": st, "value_template": tpl("state"),
			"device_class": "enum", "options": []string{api.WidgetDownloading, api.WidgetPaused, api.WidgetIdle}}},
		{"sensor", "current_job", "Current job", map[string]any{"state_topic": st, "value_template": tpl("current_job"), "icon": "mdi:download"}},
		{"sensor", "time_left", "Time left", map[string]any{"state_topic": st, "value_template": tpl("time_left_seconds"),
			"device_class": "duration", "unit_of_measurement": "s", "state_class": "measurement"}},
		{"sensor", "current_job_time_left", "Current job time left", map[string]any{"state_topic": st, "value_template": tpl("current_job_time_left_seconds"),
			"device_class": "duration", "unit_of_measurement": "s", "state_class": "measurement"}},
		{"sensor", "disk_free_incomplete", "Free space, incomplete folder", map[string]any{"state_topic": st,
			"value_template": "{{ (value_json.disk_free_incomplete_bytes / 1000000000) | round(1) if value_json.disk_free_incomplete_bytes >= 0 else none }}",
			"device_class":   "data_size", "unit_of_measurement": "GB", "state_class": "measurement", "entity_category": "diagnostic"}},
		{"sensor", "disk_free_complete", "Free space, complete folder", map[string]any{"state_topic": st,
			"value_template": "{{ (value_json.disk_free_complete_bytes / 1000000000) | round(1) if value_json.disk_free_complete_bytes >= 0 else none }}",
			"device_class":   "data_size", "unit_of_measurement": "GB", "state_class": "measurement", "entity_category": "diagnostic"}},
		{"sensor", "completed_today", "Completed today", map[string]any{"state_topic": st, "value_template": tpl("completed_today"), "state_class": "measurement", "icon": "mdi:check"}},
		{"sensor", "failed_today", "Failed today", map[string]any{"state_topic": st, "value_template": tpl("failed_today"), "state_class": "measurement", "icon": "mdi:alert-circle-outline"}},
		{"switch", "downloads", "Downloads", map[string]any{"state_topic": st, "value_template": "{{ 'OFF' if value_json.paused else 'ON' }}",
			"command_topic": t.Command("downloads"), "payload_on": "RESUME", "payload_off": "PAUSE", "state_on": "ON", "state_off": "OFF", "icon": "mdi:download-circle"}},
		{"button", "pause", "Pause downloads", map[string]any{"command_topic": t.Command("pause"), "payload_press": "PRESS", "icon": "mdi:pause"}},
		{"button", "resume", "Resume downloads", map[string]any{"command_topic": t.Command("resume"), "payload_press": "PRESS", "icon": "mdi:play"}},
		{"number", "limit", "Speed limit", map[string]any{"state_topic": st,
			"value_template": "{{ (value_json.bandwidth_limit_bytes_per_second / 1024) | round(0) | int }}",
			"command_topic":  t.Command("limit"), "min": 0, "max": MaxLimitKiB, "step": 100, "mode": "box", "unit_of_measurement": "KiB/s", "icon": "mdi:speedometer"}},
		{"number", "limit_percent", "Speed limit, share of the line", map[string]any{"state_topic": st, "value_template": tpl("bandwidth_percent"),
			"command_topic": t.Command("limit_percent"), "min": 0, "max": 100, "step": 5, "mode": "slider", "unit_of_measurement": "%", "icon": "mdi:speedometer-medium"}},
	}
}

// DiscoveryMessages are the retained configuration messages of every entity.
func DiscoveryMessages(c Config, version string) []Message {
	t := Topics{Base: c.BaseTopic}
	node := NodeID(c.ClientID)
	device := map[string]any{"identifiers": []string{"gonzbd_" + node}, "name": "gonzbd", "manufacturer": "gonzbd", "model": "Usenet downloader"}
	origin := map[string]any{"name": "gonzbd"}
	if version != "" {
		device["sw_version"], origin["sw_version"] = version, version
	}
	var out []Message
	for _, e := range entities(t) {
		p := map[string]any{
			"name": e.name, "unique_id": node + "_" + e.key,
			"availability_topic": t.Availability(), "payload_available": "online", "payload_not_available": "offline",
			"device": device, "origin": origin, "qos": int(c.QoS),
		}
		for k, v := range e.extra {
			p[k] = v
		}
		b, _ := json.Marshal(p)
		out = append(out, Message{Topic: c.DiscoveryPre + "/" + e.component + "/" + node + "/" + e.key + "/config", Payload: b, Retain: true})
	}
	return out
}

// MaxLimitKiB bounds a speed limit command: 10 GiB/s, far above any line.
const MaxLimitKiB = 10 * 1024 * 1024
