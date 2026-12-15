package mqtt

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	paho "github.com/eclipse/paho.mqtt.golang"

	"github.com/piwi3910/gonzbd/internal/integrations"
)

// A broker keeps a retained message until an empty retained one replaces it, so what an
// integration announced stays in Home Assistant (as entities that are unavailable for good)
// after the integration is deleted, after discovery is switched off, and after the base
// topic, the node id (the client id), the discovery prefix or the broker changes. cleanup
// takes down what the new settings no longer announce, before the new session starts and
// can announce its own. A disabled integration keeps its entities (they read unavailable,
// as the last will and the clean stop say) until it is deleted.
//
// Only what this process announced since it started is known: an integration deleted while
// gonzbd was not running leaves its retained messages on the broker.

// clearTimeout bounds one clean-up: a broker that is down must not hold the reconcile loop.
const clearTimeout = 10 * time.Second

// discoveryTopics are the configuration topics Home Assistant discovery uses for c.
func discoveryTopics(c Config) []string {
	if !c.Discovery {
		return nil
	}
	var out []string
	for _, m := range DiscoveryMessages(c, "") {
		out = append(out, m.Topic)
	}
	return out
}

// stateTopics are the retained availability and state topics of c.
func stateTopics(c Config) []string {
	t := Topics{Base: c.BaseTopic}
	return []string{t.Availability(), t.State()}
}

// staleTopics are the retained topics old announced that next (nil for none) does not
// announce again: all of them when the integration is gone or moved to another broker.
func staleTopics(old Config, next *Config) []string {
	if next == nil || old.URL != next.URL {
		return append(discoveryTopics(old), stateTopics(old)...)
	}
	var out []string
	var keep []string
	if next.Discovery {
		keep = discoveryTopics(*next)
	}
	for _, tp := range discoveryTopics(old) {
		if !slices.Contains(keep, tp) {
			out = append(out, tp)
		}
	}
	if old.BaseTopic != next.BaseTopic {
		out = append(out, stateTopics(old)...)
	}
	return out
}

// cleanup settles every integration whose announcement outlived its session.
func (m *Manager) cleanup(ctx context.Context, all []integrations.Integration, want map[string]integrations.Integration) {
	m.mu.Lock()
	old := make(map[string]Config, len(m.announced))
	for id, c := range m.announced {
		old[id] = c
	}
	m.mu.Unlock()
	exists := map[string]bool{}
	for _, i := range all {
		exists[i.ID] = true
	}
	for id, oc := range old {
		var next *Config
		switch {
		case !exists[id]:
		case want[id].ID == "":
			continue // switched off: the entities stay, unavailable
		default:
			nc, err := ParseConfig(want[id])
			if err != nil {
				continue
			}
			next = &nc
		}
		if topics := staleTopics(oc, next); len(topics) > 0 {
			if err := m.clearRetained(ctx, oc, topics); err != nil {
				m.log.Warn("mqtt: clearing retained messages", "integration", want[id].Name, "topics", len(topics), "err", err)
				continue // tried again at the next poll
			}
		}
		m.mu.Lock()
		delete(m.announced, id)
		m.mu.Unlock()
	}
}

// clearRetained connects to the broker of c once, with a client id of its own, and replaces
// each topic's retained message with an empty one.
func (m *Manager) clearRetained(ctx context.Context, c Config, topics []string) error {
	ctx, cancel := context.WithTimeout(ctx, clearTimeout)
	defer cancel()
	o, err := clientOptions(c, newClientID(c.ClientID), func(error) {})
	if err != nil {
		return err
	}
	// A will that is not retained cannot put "offline" back on the availability topic.
	o.SetWill(Topics{Base: c.BaseTopic}.Availability(), "offline", 0, false)
	cl := paho.NewClient(o)
	tok := cl.Connect()
	if !waitToken(ctx, tok) {
		cl.Disconnect(0)
		return errors.New("the broker did not answer in time")
	}
	if err := tok.Error(); err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer cl.Disconnect(250)
	for _, tp := range topics {
		pt := cl.Publish(tp, 1, true, []byte{})
		if !waitToken(ctx, pt) {
			return errors.New("the broker did not confirm a message in time")
		}
		if err := pt.Error(); err != nil {
			return fmt.Errorf("publish %s: %w", tp, err)
		}
	}
	return nil
}

func waitToken(ctx context.Context, t paho.Token) bool {
	done := make(chan struct{})
	go func() { t.Wait(); close(done) }()
	select {
	case <-done:
		return true
	case <-ctx.Done():
		return false
	}
}
