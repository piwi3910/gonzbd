package mqtt

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/url"
	"sync"
	"time"

	paho "github.com/eclipse/paho.mqtt.golang"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/api"
	"github.com/piwi3910/gonzbd/internal/integrations"
)

// Source is where the state comes from. *api.API implements Snapshot; State is
// the one cheap read that tells downloading, paused and idle apart.
type Source interface {
	Snapshot(ctx context.Context) (api.WidgetData, error)
	State(ctx context.Context) (string, error)
}

// Controller makes the changes commands ask for. *api.API implements it: the
// change goes through the same checks, records and events as PUT /api/v1/status.
type Controller interface {
	ApplyStatus(ctx context.Context, body map[string]any) error
}

// Options configure a Manager.
type Options struct {
	Repo    *integrations.Repo
	Source  Source
	Control Controller
	// Version is the app version shown in the device and origin of the discovery messages.
	Version string
	Logger  *slog.Logger
	// Publish sends an aggregated live event (events.Bus.Publish); optional.
	Publish func(topic, key string, data any)
	// Poll is how often the list of integrations is read to start, change and
	// stop connections; default 3 seconds.
	Poll time.Duration
}

// Manager keeps one session per enabled MQTT integration: it starts a
// connection when one is added or changed, stops it when it is switched off or
// deleted, and nudges the sessions when something changed that is worth a state
// message now.
type Manager struct {
	o   Options
	log *slog.Logger

	mu       sync.Mutex
	sessions map[string]*running
	// announced is what each integration put on its broker (retained), kept after its
	// session stopped, so a delete or a change can take it down again (see cleanup.go).
	announced map[string]Config
}

type running struct {
	hash string
	s    *session
}

// NewManager returns a Manager; start it with Run.
func NewManager(o Options) *Manager {
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	if o.Poll <= 0 {
		o.Poll = 3 * time.Second
	}
	return &Manager{o: o, log: o.Logger, sessions: map[string]*running{}, announced: map[string]Config{}}
}

// Run reconciles the sessions with the stored integrations until ctx is done,
// then stops every session (each says it is offline first).
func (m *Manager) Run(ctx context.Context) error {
	m.reconcile(ctx)
	t := time.NewTicker(m.o.Poll)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			m.stopAll()
			return nil
		case <-t.C:
			m.reconcile(ctx)
		}
	}
}

func hashOf(i integrations.Integration) string {
	b, _ := json.Marshal([]any{i.Name, i.Fields})
	return string(b)
}

func (m *Manager) reconcile(ctx context.Context) {
	all, err := m.o.Repo.List(ctx)
	if err != nil {
		m.log.Warn("mqtt: listing integrations", "err", err)
		return
	}
	want := map[string]integrations.Integration{}
	for _, i := range all {
		if i.Kind == integrations.KindMQTT && i.Enabled {
			want[i.ID] = i
		}
	}
	m.mu.Lock()
	var stopping []*session
	for id, r := range m.sessions {
		if i, ok := want[id]; !ok || hashOf(i) != r.hash {
			stopping = append(stopping, r.s)
			delete(m.sessions, id)
		}
	}
	m.mu.Unlock()
	for _, s := range stopping {
		s.stop()
		if s.announcedAny.Load() {
			m.mu.Lock()
			m.announced[s.in.ID] = s.cfg
			m.mu.Unlock()
		}
	}
	m.cleanup(ctx, all, want)
	for id, i := range want {
		m.mu.Lock()
		_, have := m.sessions[id]
		m.mu.Unlock()
		if have {
			continue
		}
		cfg, err := ParseConfig(i)
		if err != nil {
			m.log.Warn("mqtt: integration not started", "integration", i.Name, "err", err)
			continue
		}
		s := newSession(m, i, cfg)
		s.start(ctx)
		m.mu.Lock()
		m.sessions[id] = &running{hash: hashOf(i), s: s}
		m.mu.Unlock()
	}
}

func (m *Manager) stopAll() {
	m.mu.Lock()
	var all []*session
	for id, r := range m.sessions {
		all = append(all, r.s)
		delete(m.sessions, id)
	}
	m.mu.Unlock()
	for _, s := range all {
		s.stop()
	}
}

// Connected reports whether the integration's session is connected now.
func (m *Manager) Connected(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.sessions[id]
	return ok && r.s.connected.Load()
}

// Notify is an activity listener: what changes the state at once (the queue
// paused or resumed or finished, a job added, completed or failed) asks the
// sessions for a state message. They send at most one a second.
func (m *Manager) Notify(e activity.Event) {
	switch e.Type {
	case "queue.paused", "queue.resumed", "queue.finished", "job.added", "job.completed", "job.failed":
		m.Poke()
	}
}

// Poke asks every session for a state message soon.
func (m *Manager) Poke() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range m.sessions {
		r.s.poke()
	}
}

// Probe is the connection test of an integration (Runner.Options.Probes): it
// connects with a client id of its own, so a running session is not pushed off
// the broker, and disconnects. It publishes nothing. The answer is a line about
// the broker, the error is in words for the form.
func (m *Manager) Probe(ctx context.Context, i integrations.Integration) (string, error) {
	cfg, err := ParseConfig(i)
	if err != nil {
		return "", err
	}
	o, err := clientOptions(cfg, newClientID(cfg.ClientID), func(error) {})
	if err != nil {
		return "", err
	}
	c := paho.NewClient(o)
	tok := c.Connect()
	done := make(chan struct{})
	go func() { tok.Wait(); close(done) }()
	select {
	case <-done:
	case <-ctx.Done():
		c.Disconnect(0)
		return "", ctx.Err()
	case <-time.After(connectTimeout + time.Second):
		c.Disconnect(0)
		return "", errors.New("the broker did not answer in time")
	}
	if err := tok.Error(); err != nil {
		return "", err
	}
	c.Disconnect(100)
	u, _ := url.Parse(cfg.URL)
	return u.Host, nil
}
