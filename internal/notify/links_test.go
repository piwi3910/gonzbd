package notify

import (
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

// formerRoutes are the addresses the pages Dashboard, Queue and Search had before GONZBD-353 renamed
// them to Overview, Downloads and Discover. The old addresses still redirect in the web app, but a link
// that Gonzo writes now must not point at them.
var formerRoutes = regexp.MustCompile(`#/(dashboard|queue|search)\b`)

// TestNotificationLinksUseNewRoutes: the link of every notification (the push click target and the
// link of the chat and webhook providers) names the pages by their current address.
func TestNotificationLinksUseNewRoutes(t *testing.T) {
	// The push click target of the events that open a page of the web app.
	push := map[string]struct {
		msg  Message
		want string
	}{
		"held summary opens Downloads":             {heldMessage([]HeldJob{{ID: "a"}, {ID: "b"}}, 0), "#/downloads"},
		"one held job opens the job":               {heldMessage([]HeldJob{{ID: "a", Kind: HoldPassword}}, 0), "#/job/a"},
		"an event without a target opens Activity": {Message{Type: "queue.finished", Title: "Queue finished", At: time.Now()}, "#/activity"},
	}
	for name, c := range push {
		if got := PushFor(c.msg).URL; got != c.want {
			t.Errorf("%s: push URL = %q, want %q", name, got, c.want)
		}
		if got := PushFor(c.msg).URL; formerRoutes.MatchString(got) {
			t.Errorf("%s: push URL %q points at a former route", name, got)
		}
	}

	// The link the providers add to a message: the Activity page, or the job.
	s := NewSender()
	s.PublicURL = "https://dl.example.com/"
	if got := s.render(Message{Type: "queue.finished", Title: "Queue finished", At: time.Now()}).Link; got != "https://dl.example.com/#/activity" {
		t.Errorf("link of an event = %q", got)
	}
	if got := s.render(Message{Type: EventJobFailed, Title: "x", TargetType: "job", TargetID: "j 1", At: time.Now()}).Link; got != "https://dl.example.com/#/job/j%201" {
		t.Errorf("link of a job = %q", got)
	}

	// The service worker falls back to Activity for a push without an address of its own.
	sw, err := os.ReadFile("../../web/public/sw.js")
	if err != nil {
		t.Fatalf("read the service worker: %v", err)
	}
	if formerRoutes.Match(sw) {
		t.Errorf("the service worker holds a link to a former route: %s", formerRoutes.Find(sw))
	}
	if !strings.Contains(string(sw), `"#/activity"`) {
		t.Error("the service worker has no #/activity fallback")
	}
}
