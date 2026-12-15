package mqtt

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	paho "github.com/eclipse/paho.mqtt.golang"

	"github.com/piwi3910/gonzbd/internal/integrations"
	"github.com/piwi3910/gonzbd/internal/notify"
)

// Timing of a session.
const (
	connectTimeout = 15 * time.Second
	publishTimeout = 10 * time.Second
	keepAlive      = 30 * time.Second
	firstBackoff   = time.Second
	maxBackoff     = 5 * time.Minute
	stableAfter    = 30 * time.Second
	// minGap is the shortest time between two state messages, whatever kicks them.
	minGap = time.Second
	// A broker (or whoever may publish to it) can send commands faster than
	// anyone needs them: at most commandBurst in commandWindow are run.
	commandBurst  = 20
	commandWindow = 10 * time.Second
)

type received struct {
	topic   string
	payload []byte
}

// session is the connection of one MQTT integration.
type session struct {
	m    *Manager
	in   integrations.Integration
	cfg  Config
	top  Topics
	kick chan struct{}
	cmds chan received

	connected atomic.Bool
	// announcedAny is set once the session put something retained on the broker.
	announcedAny atomic.Bool
	cancel       context.CancelFunc
	done         chan struct{}
	// reported is what was last written as the integration's status.
	reported string
	// window counts the commands of the current window.
	windowAt time.Time
	window   int
}

func newSession(m *Manager, in integrations.Integration, cfg Config) *session {
	return &session{m: m, in: in, cfg: cfg, top: Topics{Base: cfg.BaseTopic},
		kick: make(chan struct{}, 1), cmds: make(chan received, 16), done: make(chan struct{})}
}

func (s *session) start(ctx context.Context) {
	ctx, s.cancel = context.WithCancel(ctx)
	go func() {
		defer close(s.done)
		s.run(ctx)
	}()
}

func (s *session) stop() {
	s.cancel()
	<-s.done
}

// poke asks for a state message soon.
func (s *session) poke() {
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

func (s *session) secrets() []string { return s.in.Secrets() }

// clientOptions builds the options of one connection attempt.
func clientOptions(cfg Config, clientID string, lost func(error)) (*paho.ClientOptions, error) {
	tc, err := cfg.tlsConfig()
	if err != nil {
		return nil, err
	}
	top := Topics{Base: cfg.BaseTopic}
	o := paho.NewClientOptions().AddBroker(cfg.URL).SetClientID(clientID).
		SetCleanSession(true).SetAutoReconnect(false).SetConnectRetry(false).
		SetKeepAlive(keepAlive).SetConnectTimeout(connectTimeout).SetWriteTimeout(publishTimeout).
		SetOrderMatters(true).
		SetWill(top.Availability(), "offline", 1, true).
		SetConnectionLostHandler(func(_ paho.Client, err error) { lost(err) })
	if cfg.Username != "" {
		o.SetUsername(cfg.Username).SetPassword(cfg.Password)
	}
	if tc != nil {
		o.SetTLSConfig(tc)
	}
	return o, nil
}

// run connects, serves until the connection is lost and connects again, with a
// growing wait between failed attempts.
func (s *session) run(ctx context.Context) {
	backoff := firstBackoff
	for ctx.Err() == nil {
		began := time.Now()
		err := s.serve(ctx)
		if ctx.Err() != nil {
			return
		}
		s.connected.Store(false)
		s.report(false, err)
		if time.Since(began) >= stableAfter {
			backoff = firstBackoff
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, maxBackoff)
	}
}

// serve is one connection, from connecting to its loss. It returns why it ended.
func (s *session) serve(ctx context.Context) error {
	lostc := make(chan error, 1)
	o, err := clientOptions(s.cfg, s.cfg.ClientID, func(err error) {
		select {
		case lostc <- err:
		default:
		}
	})
	if err != nil {
		return err
	}
	c := paho.NewClient(o)
	if tok := c.Connect(); !tok.WaitTimeout(connectTimeout + time.Second) {
		c.Disconnect(0)
		return errors.New("the broker did not answer in time")
	} else if tok.Error() != nil {
		return tok.Error()
	}
	defer func() {
		if ctx.Err() != nil { // a clean stop: say so, the will only covers a lost connection
			_ = s.publish(c, s.top.Availability(), "offline", true)
		}
		c.Disconnect(250)
	}()
	if err := s.subscribe(c); err != nil {
		return err
	}
	if err := s.publish(c, s.top.Availability(), "online", true); err != nil {
		return err
	}
	s.announcedAny.Store(true)
	if s.cfg.Discovery {
		if err := s.publishDiscovery(c); err != nil {
			return err
		}
	}
	s.connected.Store(true)
	s.report(true, nil)
	if err := s.publishState(ctx, c); err != nil {
		return err
	}
	last, lastSent := time.Now(), time.Now()
	lastState, _ := s.m.o.Source.State(ctx)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-lostc:
			return fmt.Errorf("the connection was lost: %w", err)
		case r := <-s.cmds:
			if r.topic == s.cfg.DiscoveryPre+"/status" {
				// Home Assistant says it started: it forgot what it knew, so say it again.
				if strings.EqualFold(strings.TrimSpace(string(r.payload)), "online") {
					if err := s.publishDiscovery(c); err != nil {
						return err
					}
				}
				continue
			}
			s.command(ctx, r)
			s.poke()
		case <-s.kick:
			if time.Since(lastSent) < minGap {
				continue
			}
			if err := s.publishState(ctx, c); err != nil {
				return err
			}
			last, lastSent = time.Now(), time.Now()
			lastState, _ = s.m.o.Source.State(ctx)
		case <-tick.C:
			// The state is published every interval, and at once when it switches
			// between downloading, paused and idle: the one cheap read here is the
			// summary the queue keeps, not a query.
			st, _ := s.m.o.Source.State(ctx)
			if time.Since(last) < s.cfg.Interval && (st == lastState || time.Since(lastSent) < minGap) {
				continue
			}
			if err := s.publishState(ctx, c); err != nil {
				return err
			}
			last, lastSent, lastState = time.Now(), time.Now(), st
		}
	}
}

func (s *session) subscribe(c paho.Client) error {
	filters := map[string]byte{}
	for _, n := range Commands {
		filters[s.top.Command(n)] = s.cfg.QoS
	}
	if s.cfg.Discovery {
		filters[s.cfg.DiscoveryPre+"/status"] = 0
	}
	tok := c.SubscribeMultiple(filters, s.onMessage)
	if !tok.WaitTimeout(publishTimeout) {
		return errors.New("the broker did not confirm the subscription")
	}
	if err := tok.Error(); err != nil {
		return fmt.Errorf("subscribing: %w", err)
	}
	return nil
}

// onMessage runs on the client's goroutine: it only queues. A retained message
// is the broker replaying an old command to a new subscriber; it is not run.
func (s *session) onMessage(_ paho.Client, m paho.Message) {
	if m.Retained() {
		return
	}
	r := received{topic: m.Topic(), payload: append([]byte(nil), m.Payload()...)}
	select {
	case s.cmds <- r:
	default: // a flood: the rest is dropped
	}
}

func (s *session) publish(c paho.Client, topic, payload string, retain bool) error {
	return s.publishBytes(c, topic, []byte(payload), retain, 1)
}

func (s *session) publishBytes(c paho.Client, topic string, payload []byte, retain bool, qos byte) error {
	tok := c.Publish(topic, qos, retain, payload)
	if !tok.WaitTimeout(publishTimeout) {
		return errors.New("the broker did not confirm a message in time")
	}
	return tok.Error()
}

func (s *session) publishDiscovery(c paho.Client) error {
	for _, m := range DiscoveryMessages(s.cfg, s.m.o.Version) {
		if err := s.publishBytes(c, m.Topic, m.Payload, m.Retain, s.cfg.QoS); err != nil {
			return err
		}
	}
	return nil
}

func (s *session) publishState(ctx context.Context, c paho.Client) error {
	snap, err := s.m.o.Source.Snapshot(ctx)
	if err != nil {
		return nil // the next one tries again; the connection is fine
	}
	b, err := json.Marshal(snap)
	if err != nil {
		return nil
	}
	return s.publishBytes(c, s.top.State(), b, s.cfg.Retain, s.cfg.QoS)
}

// command runs one received message when it is a valid command.
func (s *session) command(ctx context.Context, r received) {
	name := strings.TrimPrefix(r.topic, s.top.Command(""))
	now := time.Now()
	if now.Sub(s.windowAt) > commandWindow {
		s.windowAt, s.window = now, 0
	}
	if s.window++; s.window > commandBurst {
		if s.window == commandBurst+1 {
			s.record(integrations.MQTTCommand, name, "", false, "too many commands: more than 20 in 10 seconds are ignored")
		}
		return
	}
	cmd, err := ParseCommand(name, r.payload)
	if err != nil {
		s.record(integrations.MQTTCommand, name, preview(r.payload), false, err.Error())
		return
	}
	if err := s.m.o.Control.ApplyStatus(ctx, cmd.Body); err != nil {
		s.record(integrations.MQTTCommand, name, preview(r.payload), false, err.Error())
		return
	}
	s.record(integrations.MQTTCommand, name, cmd.Detail, true, "")
}

func preview(b []byte) string {
	s := strings.ToValidUTF8(string(b), "?")
	if len(s) > 40 {
		s = s[:40] + "..."
	}
	return s
}

// report writes the connection state as the integration's status and, when it
// changed, as a run of the history.
func (s *session) report(up bool, err error) {
	state := "up"
	text := ""
	if !up {
		state = "down"
		text = "not connected"
		if err != nil {
			text = notify.CleanText(err.Error(), s.secrets())
		}
		state += ": " + text
	}
	if state == s.reported {
		return
	}
	s.reported = state
	if up {
		s.record(integrations.MQTTConnection, "connected", "", true, "")
		return
	}
	s.record(integrations.MQTTConnection, "disconnected", "", false, text)
}

func (s *session) record(trigger, action, request string, ok bool, errText string) {
	m := s.m
	ctx := context.Background()
	status := integrations.StatusOK
	if !ok {
		status = integrations.StatusFailed
	}
	errText = notify.CleanText(errText, s.secrets())
	run := integrations.Run{IntegrationID: s.in.ID, IntegrationName: s.in.Name, Kind: integrations.KindMQTT, Trigger: trigger, Action: action,
		Attempt: 1, Status: status, Target: notify.SafeTarget(s.cfg.URL, s.secrets()), Request: request, Error: errText}
	if _, err := m.o.Repo.AddRun(ctx, run); err != nil {
		m.log.Warn("mqtt: recording a run", "err", err)
	}
	if trigger == integrations.MQTTConnection {
		_ = m.o.Repo.SetResult(ctx, s.in.ID, time.Now(), status, 0, errText)
	}
	if m.o.Publish != nil {
		m.o.Publish("integrations", s.in.ID, map[string]string{"id": s.in.ID})
	}
}

// newClientID returns id with a random suffix, for a test connection that must
// not push the running session off the broker.
func newClientID(id string) string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return id + "-test-" + hex.EncodeToString(b[:])
}
