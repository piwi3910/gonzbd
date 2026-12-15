package notify

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"slices"
	"strings"
	"testing"
)

// fakeIssuer hands out a token for every action a user may do; viewers (user 2) may do none.
type fakeIssuer struct{ calls [][]string }

func (f *fakeIssuer) IssuePushActions(_ context.Context, user int64, sub, target string, actions []string) (map[string]string, error) {
	f.calls = append(f.calls, append([]string{sub, target}, actions...))
	out := map[string]string{}
	if user == 2 {
		return out, nil
	}
	for _, a := range actions {
		out[a] = "tok-" + a + "-" + sub
	}
	return out, nil
}

func actionsOf(t *testing.T, b []byte) []PushAction {
	t.Helper()
	var m PushMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m.Actions
}

// TestPushActionsFor fails if an event offers buttons that do not fit it, if a user that may not act,
// or a device that subscribed before actions existed, gets a button, or if a button reaches a
// push of an event that has none.
func TestPushActionsFor(t *testing.T) {
	d := &Dispatcher{o: Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}}
	iss := &fakeIssuer{}
	d.SetActionIssuer(iss)
	admin := PushSub{ID: "dev1", UserID: 1}
	viewer := PushSub{ID: "dev2", UserID: 2}
	legacy := PushSub{ID: "dev3"}
	ctx := t.Context()

	failed := Message{Type: "job.failed", Title: "X failed", TargetType: "job", TargetID: "nzo_1"}
	done := Message{Type: "job.completed", Title: "X done", TargetType: "job", TargetID: "nzo_2"}
	paused := Message{Type: "queue.paused", Title: "Queue paused", Detail: "Paused manually"}
	timed := Message{Type: "queue.paused", Title: "Queue paused", Detail: "Timed pause until 07:00"}

	names := func(as []PushAction) string {
		var s []string
		for _, a := range as {
			s = append(s, a.Action)
		}
		return strings.Join(s, ",")
	}
	for _, c := range []struct {
		msg  Message
		want string
	}{{failed, "retry,open"}, {done, "open,remove"}, {paused, "resume,open"}, {timed, "resume,open"}} {
		got := actionsOf(t, d.pushPayload(ctx, c.msg, admin))
		if names(got) != c.want {
			t.Errorf("%s: buttons = %s, want %s", c.msg.Type, names(got), c.want)
		}
		for _, a := range got {
			if (a.Action == "open") != (a.Token == "") {
				t.Errorf("%s: %s has token %q (only open goes without one)", c.msg.Type, a.Action, a.Token)
			}
		}
	}
	// The tokens are made for this device and this target.
	if got := actionsOf(t, d.pushPayload(ctx, failed, admin)); got[0].Token != "tok-retry-dev1" {
		t.Errorf("token = %q", got[0].Token)
	}
	if !slices.ContainsFunc(iss.calls, func(c []string) bool {
		return c[0] == "dev1" && c[1] == "nzo_1" && slices.Equal(c[2:], []string{"retry"})
	}) {
		t.Errorf("issuer calls = %v: open must not ask for a token", iss.calls)
	}
	if !slices.ContainsFunc(iss.calls, func(c []string) bool { return c[1] == "queue" }) {
		t.Errorf("a queue pause asked for tokens about %v", iss.calls)
	}

	// A role that allows none: no button at all, not even Open (the click opens the job anyway).
	if got := actionsOf(t, d.pushPayload(ctx, failed, viewer)); len(got) != 0 {
		t.Errorf("a viewer was offered %v", got)
	}
	// A device with no user: a plain notification.
	if got := actionsOf(t, d.pushPayload(ctx, failed, legacy)); len(got) != 0 {
		t.Errorf("a device that subscribed before actions existed was offered %v", got)
	}
	// Events that have no button: a schedule rule or vacation pause is deliberate, and disk and quota are decided with the numbers in view.
	for _, m := range []Message{
		{Type: "queue.paused", Detail: `Schedule rule "Night" until 07:00`},
		{Type: "queue.paused", Detail: "Vacation mode"},
		{Type: "storage.intake_paused", Title: "Intake paused", TargetType: "volume", TargetID: "/dl"},
		{Type: "quota.low", Title: "Quota", TargetType: "server", TargetID: "s1"},
		{Type: "job.failed", Title: "no target"},
		{Type: "server.down"},
	} {
		if got := actionsOf(t, d.pushPayload(ctx, m, admin)); len(got) != 0 {
			t.Errorf("%s %q was offered %v", m.Type, m.Detail, got)
		}
	}
	// Without an issuer the push is what it was before.
	plain := &Dispatcher{o: d.o}
	if got := actionsOf(t, plain.pushPayload(ctx, failed, admin)); len(got) != 0 {
		t.Errorf("no issuer, yet %v", got)
	}
	// The base of the message is unchanged.
	var m PushMessage
	if err := json.Unmarshal(d.pushPayload(ctx, failed, admin), &m); err != nil || m.URL != "#/job/nzo_1" || m.Tag != "job-nzo_1" || m.Title != "X failed" {
		t.Errorf("message = %+v %v", m, err)
	}
}
