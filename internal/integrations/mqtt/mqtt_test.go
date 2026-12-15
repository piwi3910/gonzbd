package mqtt

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	mochi "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/hooks/auth"
	"github.com/mochi-mqtt/server/v2/listeners"
	"github.com/mochi-mqtt/server/v2/packets"

	"github.com/piwi3910/gonzbd/internal/api"
	"github.com/piwi3910/gonzbd/internal/integrations"
	"github.com/piwi3910/gonzbd/internal/notify"
	"github.com/piwi3910/gonzbd/internal/store"
)

// ---- an in-process broker (mochi-mqtt, a test dependency only) ----

type seen struct {
	topic   string
	payload []byte
	retain  bool
}

type broker struct {
	srv  *mochi.Server
	addr string
	mu   sync.Mutex
	got  []seen
}

func startBroker(t *testing.T) *broker {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	_ = l.Close()
	s := mochi.New(&mochi.Options{InlineClient: true, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	_ = s.AddHook(new(auth.AllowHook), nil)
	if err := s.AddListener(listeners.NewTCP(listeners.Config{ID: "t", Address: addr})); err != nil {
		t.Fatal(err)
	}
	b := &broker{srv: s, addr: addr}
	if err := s.Subscribe("#", 1, func(_ *mochi.Client, _ packets.Subscription, pk packets.Packet) {
		b.mu.Lock()
		b.got = append(b.got, seen{pk.TopicName, slices.Clone(pk.Payload), pk.FixedHeader.Retain})
		b.mu.Unlock()
	}); err != nil {
		t.Fatal(err)
	}
	go func() { _ = s.Serve() }()
	t.Cleanup(func() { _ = s.Close() })
	waitFor(t, "the broker", func() bool {
		c, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err == nil {
			_ = c.Close()
		}
		return err == nil
	})
	return b
}

func (b *broker) messages(topic string) []seen {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []seen
	for _, m := range b.got {
		if m.topic == topic {
			out = append(out, m)
		}
	}
	return out
}

func (b *broker) topics() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []string
	for _, m := range b.got {
		out = append(out, m.topic)
	}
	return out
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if ok() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// ---- fakes of the app ----

type fakeApp struct {
	mu     sync.Mutex
	data   api.WidgetData
	bodies []map[string]any
	fail   error
}

func (f *fakeApp) Snapshot(context.Context) (api.WidgetData, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.data, nil
}

func (f *fakeApp) State(context.Context) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.data.State, nil
}

func (f *fakeApp) ApplyStatus(_ context.Context, body map[string]any) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return f.fail
	}
	f.bodies = append(f.bodies, body)
	return nil
}

func (f *fakeApp) applied() []map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.bodies)
}

type env struct {
	b    *broker
	app  *fakeApp
	repo *integrations.Repo
	mgr  *Manager
	in   integrations.Integration
}

// start saves an MQTT integration with fields over the defaults and runs a manager.
func start(t *testing.T, fields map[string]string) *env { return startWith(t, fields, nil) }

// startWith runs before first, with the broker up and the integration not yet connected.
func startWith(t *testing.T, fields map[string]string, before func(b *broker)) *env {
	t.Helper()
	b := startBroker(t)
	if before != nil {
		before(b)
	}
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "gonzbd.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	repo := integrations.NewRepo(st)
	app := &fakeApp{data: api.WidgetData{State: api.WidgetDownloading, SpeedBytesPerSecond: 5_000_000, QueueJobs: 3, BytesLeft: 9_000_000_000,
		TimeLeftSeconds: 1800, TimeLeft: "0:30:00", CurrentJob: "Some.Release.1080p", DiskFreeIncompleteBytes: 100_000_000_000, DiskFreeCompleteBytes: -1}}
	f := map[string]string{"url": "mqtt://" + b.addr, "client_id": "gonzbd-test", "base_topic": "gonzbd", "interval": "1", "qos": "1"}
	for k, v := range fields {
		f[k] = v
	}
	in := integrations.Integration{ID: notify.NewID(), Kind: integrations.KindMQTT, Name: "Home", Enabled: true, Fields: f, Categories: []string{}, Rules: []integrations.Rule{}}
	if ve, err := repo.Save(context.Background(), in, true); ve != nil || err != nil {
		t.Fatalf("save: %v %v", ve, err)
	}
	m := NewManager(Options{Repo: repo, Source: app, Control: app, Version: "1.2.3", Poll: 100 * time.Millisecond})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { _ = m.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	return &env{b: b, app: app, repo: repo, mgr: m, in: in}
}

// TestMQTTDiscovery fails if the connection does not announce itself online on
// the availability topic (retained, with the last will as offline), if the
// Home Assistant discovery messages are not retained configurations on the
// documented topics with a unique id, the availability topic, the device (with
// the version) and the origin, if the sensors, the switch, the buttons and the
// speed limit numbers are missing, if the state is not one JSON object with the
// figures, if discovery switched off still publishes them, or if a lost
// connection is not announced offline by the broker and then restored with the
// discovery and state again.
func TestMQTTDiscovery(t *testing.T) {
	e := start(t, nil)
	waitFor(t, "state", func() bool { return len(e.b.messages("gonzbd/state")) > 0 })

	av := e.b.messages("gonzbd/availability")
	if len(av) == 0 || string(av[0].payload) != "online" || !av[0].retain {
		t.Fatalf("availability = %+v", av)
	}

	var state map[string]any
	if err := json.Unmarshal(e.b.messages("gonzbd/state")[0].payload, &state); err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]any{"state": "downloading", "speed_bytes_per_second": 5e6, "queue_jobs": 3.0, "bytes_left": 9e9, "current_job": "Some.Release.1080p", "time_left_seconds": 1800.0} {
		if state[k] != want {
			t.Errorf("state[%s] = %v, want %v", k, state[k], want)
		}
	}
	if _, ok := state["disk_free_incomplete_bytes"]; !ok {
		t.Error("the state has no free space of the incomplete folder")
	}
	if !e.b.messages("gonzbd/state")[0].retain {
		t.Error("the state is not retained although retain is on")
	}

	topicRE := regexp.MustCompile(`^homeassistant/(sensor|switch|button|number)/gonzbd-test/([a-z_]+)/config$`)
	want := map[string]string{"speed": "sensor", "queue_jobs": "sensor", "bytes_left": "sensor", "state": "sensor", "current_job": "sensor", "time_left": "sensor",
		"disk_free_incomplete": "sensor", "disk_free_complete": "sensor", "downloads": "switch", "pause": "button", "resume": "button", "limit": "number", "limit_percent": "number"}
	waitFor(t, "the discovery messages", func() bool {
		n := 0
		for _, tp := range e.b.topics() {
			if topicRE.MatchString(tp) {
				n++
			}
		}
		return n >= len(entities(Topics{Base: "gonzbd"}))
	})
	found := map[string]bool{}
	e.b.mu.Lock()
	for _, m := range e.b.got {
		sub := topicRE.FindStringSubmatch(m.topic)
		if sub == nil {
			continue
		}
		found[sub[2]] = true
		if want[sub[2]] != "" && want[sub[2]] != sub[1] {
			t.Errorf("%s is a %s, want %s", sub[2], sub[1], want[sub[2]])
		}
		if !m.retain {
			t.Errorf("%s is not retained", m.topic)
		}
		var p map[string]any
		if err := json.Unmarshal(m.payload, &p); err != nil {
			t.Errorf("%s: %v", m.topic, err)
			continue
		}
		if p["unique_id"] != "gonzbd-test_"+sub[2] || p["availability_topic"] != "gonzbd/availability" || p["payload_not_available"] != "offline" || p["name"] == "" {
			t.Errorf("%s: common keys: %v", m.topic, p)
		}
		dev, _ := p["device"].(map[string]any)
		if ids, _ := dev["identifiers"].([]any); len(ids) != 1 || ids[0] != "gonzbd_gonzbd-test" || dev["sw_version"] != "1.2.3" {
			t.Errorf("%s: device: %v", m.topic, dev)
		}
		if org, _ := p["origin"].(map[string]any); org["name"] != "gonzbd" || org["sw_version"] != "1.2.3" {
			t.Errorf("%s: origin: %v", m.topic, p["origin"])
		}
		switch sub[1] {
		case "switch", "button", "number":
			if c, _ := p["command_topic"].(string); !strings.HasPrefix(c, "gonzbd/command/") {
				t.Errorf("%s: command_topic = %v", m.topic, p["command_topic"])
			}
		default:
			if p["state_topic"] != "gonzbd/state" {
				t.Errorf("%s: state_topic = %v", m.topic, p["state_topic"])
			}
		}
	}
	e.b.mu.Unlock()
	for k := range want {
		if !found[k] {
			t.Errorf("no discovery message for %s", k)
		}
	}

	// A lost connection: the broker publishes the will, the client connects again and says so.
	cl, ok := e.b.srv.Clients.Get("gonzbd-test")
	if !ok {
		t.Fatal("the client is not connected")
	}
	before := len(e.b.messages("gonzbd/availability"))
	cl.Stop(errors.New("the test cut the connection"))
	waitFor(t, "the will", func() bool {
		a := e.b.messages("gonzbd/availability")
		return len(a) > before && string(a[before].payload) == "offline" && a[before].retain
	})
	waitFor(t, "the reconnect", func() bool {
		a := e.b.messages("gonzbd/availability")
		return len(a) > before+1 && string(a[len(a)-1].payload) == "online"
	})
	runs, _, err := e.repo.Runs(context.Background(), integrations.RunFilter{Integration: e.in.ID})
	if err != nil {
		t.Fatal(err)
	}
	var actions []string
	for _, r := range runs {
		if r.Trigger == integrations.MQTTConnection {
			actions = append(actions, r.Action+":"+r.Status)
		}
	}
	if !slices.Contains(actions, "disconnected:failed") || !slices.Contains(actions, "connected:ok") {
		t.Errorf("history = %v, want a loss and a connection", actions)
	}
	waitFor(t, "the status to read ok after the reconnect", func() bool {
		got, _, _ := e.repo.Get(context.Background(), e.in.ID)
		return got.Last != nil && got.Last.Status == integrations.StatusOK
	})
}

// TestMQTTDiscoveryOff fails if discovery switched off still publishes entity configurations.
func TestMQTTDiscoveryOff(t *testing.T) {
	e := start(t, map[string]string{"discovery": "no", "retain": "no"})
	waitFor(t, "state", func() bool { return len(e.b.messages("gonzbd/state")) > 0 })
	for _, tp := range e.b.topics() {
		if strings.HasPrefix(tp, "homeassistant/") {
			t.Fatalf("discovery is off but %s was published", tp)
		}
	}
	if e.b.messages("gonzbd/state")[0].retain {
		t.Error("the state is retained although retain is off")
	}
}

// TestMQTTRate fails if the state is published more often than the interval
// (plus the one at a change), so a busy queue could flood the broker.
func TestMQTTRate(t *testing.T) {
	e := start(t, map[string]string{"interval": "1"})
	waitFor(t, "state", func() bool { return len(e.b.messages("gonzbd/state")) > 0 })
	time.Sleep(3500 * time.Millisecond)
	if n := len(e.b.messages("gonzbd/state")); n > 6 {
		t.Errorf("%d state messages in 3.5 seconds with an interval of 1 second", n)
	}
}

// TestMQTTCommands fails if pause, resume, the downloads switch and the speed
// limit (KiB/s and percent) commands are not turned into the status change the
// API makes, if an invalid payload (not a number, negative, a fraction, too
// large, too long, the wrong word) or an unknown command changes anything or is
// not recorded as failed in the history, or if more than a burst of commands
// is run.
func TestMQTTCommands(t *testing.T) {
	e := start(t, nil)
	waitFor(t, "the subscription", func() bool { return len(e.b.messages("gonzbd/availability")) > 0 })
	time.Sleep(200 * time.Millisecond)
	pub := func(name, payload string, retain bool) {
		t.Helper()
		if err := e.b.srv.Publish("gonzbd/command/"+name, []byte(payload), retain, 1); err != nil {
			t.Fatal(err)
		}
	}
	applied := func(n int) []map[string]any {
		waitFor(t, fmt.Sprintf("%d applied commands", n), func() bool { return len(e.app.applied()) >= n })
		return e.app.applied()
	}

	pub("pause", "PRESS", false)
	pub("resume", "PRESS", false)
	pub("downloads", "PAUSE", false)
	pub("downloads", "RESUME", false)
	pub("limit", "2048", false)
	pub("limit", "0", false)
	pub("limit_percent", "50", false)
	pub("limit_percent", "0", false)
	got := applied(8)
	want := []map[string]any{
		{"downloads_paused": true}, {"downloads_paused": false}, {"downloads_paused": true}, {"downloads_paused": false},
		{"bandwidth_limit": int64(2048 * 1024)}, {"bandwidth_limit": int64(0)}, {"bandwidth_percent": 50}, {"bandwidth_limit": 0},
	}
	for i, w := range want {
		if fmt.Sprint(got[i]) != fmt.Sprint(w) {
			t.Errorf("command %d applied %v, want %v", i, got[i], w)
		}
	}

	// Nothing invalid changes anything.
	for _, c := range [][2]string{
		{"limit", "-5"}, {"limit", "abc"}, {"limit", "1.5"}, {"limit", "99999999"}, {"limit", ""}, {"limit", "1e3"}, {"limit", strings.Repeat("9", 40)},
		{"limit_percent", "101"}, {"limit_percent", "-1"}, {"pause", "NOW"}, {"downloads", "TOGGLE"}, {"nonsense", "PRESS"},
	} {
		pub(c[0], c[1], false)
	}
	time.Sleep(700 * time.Millisecond)
	if n := len(e.app.applied()); n != 8 {
		t.Fatalf("an invalid command changed something: %d applied", n)
	}
	runs, _, err := e.repo.Runs(context.Background(), integrations.RunFilter{Integration: e.in.ID, Trigger: integrations.MQTTCommand, Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	failed, okRuns := 0, 0
	for _, r := range runs {
		if r.Status == integrations.StatusFailed && r.Error != "" {
			failed++
		}
		if r.Status == integrations.StatusOK {
			okRuns++
		}
	}
	if okRuns != 8 || failed < 11 {
		t.Errorf("history: %d ok, %d failed commands, want 8 ok and the invalid ones failed", okRuns, failed)
	}
}

// TestMQTTRetainedCommandIgnored fails if a retained message on a command topic,
// which the broker replays to every new subscriber, is run as a command.
func TestMQTTRetainedCommandIgnored(t *testing.T) {
	e := startWith(t, nil, func(b *broker) {
		if err := b.srv.Publish("gonzbd/command/pause", []byte("PRESS"), true, 1); err != nil {
			t.Fatal(err)
		}
	})
	waitFor(t, "state", func() bool { return len(e.b.messages("gonzbd/state")) > 0 })
	time.Sleep(500 * time.Millisecond)
	if n := len(e.app.applied()); n != 0 {
		t.Fatalf("a retained command was run: %d applied", n)
	}
}

// TestMQTTCommandBurst fails if a flood of valid commands is all run.
func TestMQTTCommandBurst(t *testing.T) {
	e := start(t, nil)
	waitFor(t, "state", func() bool { return len(e.b.messages("gonzbd/state")) > 0 })
	time.Sleep(200 * time.Millisecond)
	for i := 0; i < 40; i++ {
		_ = e.b.srv.Publish("gonzbd/command/limit", []byte("100"), false, 0)
	}
	time.Sleep(time.Second)
	if n := len(e.app.applied()); n < 1 || n > commandBurst {
		t.Errorf("%d of 40 commands run, want at most %d", n, commandBurst)
	}
}

// TestMQTTCommandRefused fails if a refusal of the app (an invalid status
// change) is not recorded as a failed command with the app's words.
func TestMQTTCommandRefused(t *testing.T) {
	e := start(t, nil)
	e.app.mu.Lock()
	e.app.fail = errors.New("invalid bandwidth_percent: use 1 to 100 percent")
	e.app.mu.Unlock()
	waitFor(t, "state", func() bool { return len(e.b.messages("gonzbd/state")) > 0 })
	time.Sleep(200 * time.Millisecond)
	if err := e.b.srv.Publish("gonzbd/command/limit_percent", []byte("30"), false, 1); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the failed command", func() bool {
		runs, _, _ := e.repo.Runs(context.Background(), integrations.RunFilter{Integration: e.in.ID, Trigger: integrations.MQTTCommand})
		return len(runs) == 1 && runs[0].Status == integrations.StatusFailed && strings.Contains(runs[0].Error, "use 1 to 100")
	})
}

// TestMQTTProbe fails if the connection test does not connect with a client id
// of its own (a running session would be pushed off the broker), or reports an
// unreachable broker without a secret in the text.
func TestMQTTProbe(t *testing.T) {
	e := start(t, nil)
	waitFor(t, "state", func() bool { return len(e.b.messages("gonzbd/state")) > 0 })
	info, err := e.mgr.Probe(context.Background(), e.in)
	if err != nil || info != e.b.addr {
		t.Fatalf("probe = %q, %v", info, err)
	}
	if !e.mgr.Connected(e.in.ID) {
		t.Error("the probe pushed the running session off the broker")
	}
	bad := e.in
	bad.Fields = map[string]string{"url": "mqtt://127.0.0.1:1", "password": "hunter2-secret"}
	if _, err := e.mgr.Probe(context.Background(), bad); err == nil {
		t.Error("an unreachable broker was reported reachable")
	} else if strings.Contains(err.Error(), "hunter2") {
		t.Errorf("the error holds the password: %v", err)
	}
}

// TestMQTTConfig fails if the broker address and the topics are accepted when
// they could publish somewhere unintended: a wrong scheme, credentials in the
// address, wildcards in a topic.
func TestMQTTConfig(t *testing.T) {
	good := map[string]string{"url": "mqtts://broker.lan", "base_topic": "home/gonzbd"}
	app, _ := integrations.AppOf(integrations.KindMQTT)
	_ = app
	for name, tc := range map[string]struct {
		fields map[string]string
		ok     bool
	}{
		"good":            {good, true},
		"http":            {map[string]string{"url": "http://broker.lan"}, false},
		"credentials":     {map[string]string{"url": "mqtt://user:pw@broker.lan"}, false}, //nolint:gosec // a test address
		"no host":         {map[string]string{"url": "mqtt://"}, false},
		"wildcard topic":  {map[string]string{"url": "mqtt://b", "base_topic": "gonzbd/#"}, false},
		"plus topic":      {map[string]string{"url": "mqtt://b", "base_topic": "+/x"}, false},
		"leading slash":   {map[string]string{"url": "mqtt://b", "base_topic": "/gonzbd"}, false},
		"websocket":       {map[string]string{"url": "wss://b/mqtt"}, true},
		"bad qos":         {map[string]string{"url": "mqtt://b", "qos": "3"}, false},
		"bad discovery":   {map[string]string{"url": "mqtt://b", "discovery_prefix": "a/#"}, false},
		"missing address": {map[string]string{}, false},
	} {
		in := integrations.Integration{Kind: integrations.KindMQTT, Name: "x", Fields: tc.fields}
		ve := in.Validate()
		if (ve == nil) != tc.ok {
			t.Errorf("%s: validate = %v, want ok=%v", name, ve, tc.ok)
		}
	}
	in := integrations.Integration{Kind: integrations.KindMQTT, Name: "x", Fields: map[string]string{"url": "mqtts://broker.lan"}}
	if ve := in.Validate(); ve != nil {
		t.Fatal(ve)
	}
	c, err := ParseConfig(in)
	if err != nil || c.URL != "mqtts://broker.lan:8883" || c.BaseTopic != "gonzbd" || !c.Discovery || c.QoS != 1 || c.Interval != 5*time.Second || !c.secure() {
		t.Errorf("config = %+v, %v", c, err)
	}
	if tc, err := (Config{URL: "mqtts://b:8883", CAFile: filepath.Join(t.TempDir(), "missing.pem")}).tlsConfig(); err == nil || tc != nil {
		t.Error("an unreadable CA file was accepted")
	}
	tc, err := Config{URL: "wss://b:443", Insecure: true}.tlsConfig()
	if err != nil || !tc.InsecureSkipVerify {
		t.Errorf("insecure = %+v, %v", tc, err)
	}
	if tc, _ := (Config{URL: "mqtts://b:8883"}).tlsConfig(); tc.InsecureSkipVerify || tc.ServerName != "b" {
		t.Errorf("the default verifies: %+v", tc)
	}
}

// retained lists the topics the broker holds a retained message for, worked out from the
// publishes it saw: an empty retained message takes a topic out of the list, as a broker drops it.
func (b *broker) retained() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	held := map[string]bool{}
	for _, m := range b.got {
		if !m.retain || strings.HasPrefix(m.topic, "$SYS/") {
			continue
		}
		if len(m.payload) == 0 {
			delete(held, m.topic)
		} else {
			held[m.topic] = true
		}
	}
	var out []string
	for tp := range held {
		out = append(out, tp)
	}
	slices.Sort(out)
	return out
}

func (b *broker) retainedUnder(prefix string) []string {
	var out []string
	for _, tp := range b.retained() {
		if strings.HasPrefix(tp, prefix) {
			out = append(out, tp)
		}
	}
	return out
}

// resave saves the test integration again with change applied to its fields.
func (e *env) resave(t *testing.T, change func(f map[string]string)) {
	t.Helper()
	in := e.in
	in.Fields = map[string]string{}
	for k, v := range e.in.Fields {
		in.Fields[k] = v
	}
	change(in.Fields)
	if ve, err := e.repo.Save(context.Background(), in, false); ve != nil || err != nil {
		t.Fatalf("save: %v %v", ve, err)
	}
}

// TestMQTTDiscoveryCleared fails if what an integration announced stays retained on the broker
// (so Home Assistant keeps its entities, unavailable for good) after the integration is
// deleted (every configuration topic, the availability and the state), after discovery is
// switched off, or after the base topic or the node id (the client id) changes; or if the
// clean-up wipes what the changed integration announces under its new settings.
func TestMQTTDiscoveryCleared(t *testing.T) {
	announced := func(e *env, base, node string) {
		t.Helper()
		waitFor(t, "the announcement", func() bool {
			return len(e.b.retainedUnder("homeassistant/")) >= len(entities(Topics{Base: base})) && slices.Contains(e.b.retained(), base+"/state")
		})
		for _, tp := range e.b.retainedUnder("homeassistant/") {
			if !strings.Contains(tp, "/"+node+"/") {
				t.Fatalf("announced %s, want node %s", tp, node)
			}
		}
	}
	t.Run("delete", func(t *testing.T) {
		e := start(t, nil)
		announced(e, "gonzbd", "gonzbd-test")
		if ok, err := e.repo.Delete(context.Background(), e.in.ID); !ok || err != nil {
			t.Fatal(ok, err)
		}
		waitFor(t, "nothing retained", func() bool { return len(e.b.retained()) == 0 })
	})
	t.Run("delete while switched off", func(t *testing.T) {
		e := start(t, nil)
		announced(e, "gonzbd", "gonzbd-test")
		in := e.in
		in.Enabled = false
		if ve, err := e.repo.Save(context.Background(), in, false); ve != nil || err != nil {
			t.Fatal(ve, err)
		}
		waitFor(t, "the offline message", func() bool {
			a := e.b.messages("gonzbd/availability")
			return string(a[len(a)-1].payload) == "offline"
		})
		if got := e.b.retainedUnder("homeassistant/"); len(got) == 0 {
			t.Fatal("switching the integration off took its entities down; only a delete does")
		}
		if _, err := e.repo.Delete(context.Background(), e.in.ID); err != nil {
			t.Fatal(err)
		}
		waitFor(t, "nothing retained", func() bool { return len(e.b.retained()) == 0 })
	})
	t.Run("discovery off", func(t *testing.T) {
		e := start(t, nil)
		announced(e, "gonzbd", "gonzbd-test")
		e.resave(t, func(f map[string]string) { f["discovery"] = "no" })
		waitFor(t, "the configurations cleared", func() bool { return len(e.b.retainedUnder("homeassistant/")) == 0 })
		waitFor(t, "the state of the new session", func() bool { return slices.Contains(e.b.retained(), "gonzbd/state") })
	})
	t.Run("base topic", func(t *testing.T) {
		e := start(t, nil)
		announced(e, "gonzbd", "gonzbd-test")
		e.resave(t, func(f map[string]string) { f["base_topic"] = "usenet" })
		waitFor(t, "the old topics cleared and the new announced", func() bool {
			r := e.b.retained()
			return !slices.Contains(r, "gonzbd/state") && !slices.Contains(r, "gonzbd/availability") &&
				slices.Contains(r, "usenet/availability") && slices.Contains(r, "usenet/state") &&
				len(e.b.retainedUnder("homeassistant/")) == len(entities(Topics{Base: "usenet"}))
		})
	})
	t.Run("node id", func(t *testing.T) {
		e := start(t, nil)
		announced(e, "gonzbd", "gonzbd-test")
		e.resave(t, func(f map[string]string) { f["client_id"] = "other-node" })
		waitFor(t, "only the new node announced", func() bool {
			got := e.b.retainedUnder("homeassistant/")
			if len(got) != len(entities(Topics{Base: "gonzbd"})) {
				return false
			}
			for _, tp := range got {
				if !strings.Contains(tp, "/other-node/") {
					return false
				}
			}
			return true
		})
	})
}
