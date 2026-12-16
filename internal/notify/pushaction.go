package notify

import (
	"context"
	"encoding/json"
	"strings"
)

// Buttons on a push notification (GONZBD-239). What a notification offers depends on the event:
//
//	job.failed      Retry, Open
//	job.completed   Open, Remove (from the history; the files are never touched)
//	queue.paused    Resume, Open (only for a manual or timed pause; a schedule rule or vacation
//	                mode is on purpose, so no button undoes it)
//	job.held        Resume, Open for the holds HoldReasons marks Resume (a missing password, a
//	                duplicate to check); the other reasons, and a summary of several holds, only Open
//
// Disk-low and quota events carry no action: "resume anyway" below the free-space margin and
// downloading past a quota are decisions to make with the numbers in view, so they only open the app.
// The same goes for a job held for a full disk or a quota.
// "Open" needs no token; the other buttons carry one made by the ActionIssuer for the user of the
// device, and are left out when the user's role does not allow them.

// Push action names. Open is handled by the service worker alone.
const (
	PushActionOpen   = "open"
	PushActionRetry  = "retry"
	PushActionRemove = "remove"
	PushActionResume = "resume"
)

// PushQueueTarget is the target of an action on the whole queue.
const PushQueueTarget = "queue"

// PushAction is one button in a push message.
type PushAction struct {
	// Action is open, retry, remove or resume; the service worker names the button in the
	// language of the page.
	Action string `json:"action"`
	// Token is the single-use proof the button sends back; empty for open.
	Token string `json:"token,omitempty"`
}

// ActionIssuer makes the tokens of notification actions. IssuePushActions returns a token for each of
// actions that the user's role allows, and none for the others.
type ActionIssuer interface {
	IssuePushActions(ctx context.Context, userID int64, sub, target string, actions []string) (map[string]string, error)
}

// SetActionIssuer lets the dispatcher put action buttons on pushes. It is called once at start,
// before Run, because the issuer (the auth service) is made after the dispatcher.
func (d *Dispatcher) SetActionIssuer(i ActionIssuer) { d.issuer = i }

// PushPlan is what an event offers: the target the tokens are about and the buttons in
// display order, open included. The target is empty for an event with no buttons.
func PushPlan(m Message) (target string, actions []string) {
	switch m.Type {
	case "job.failed":
		if m.TargetType == "job" && m.TargetID != "" {
			return m.TargetID, []string{PushActionRetry, PushActionOpen}
		}
	case "job.completed":
		if m.TargetType == "job" && m.TargetID != "" {
			return m.TargetID, []string{PushActionOpen, PushActionRemove}
		}
	case EventJobHeld:
		if m.TargetType == "job" && m.TargetID != "" && HoldResumable(m.Hold) {
			return m.TargetID, []string{PushActionResume, PushActionOpen}
		}
	case "queue.paused":
		if strings.HasPrefix(m.Detail, "Paused manually") || strings.HasPrefix(m.Detail, "Timed pause") {
			return PushQueueTarget, []string{PushActionResume, PushActionOpen}
		}
	}
	return "", nil
}

// pushPayload is the JSON pushed to device p for m: the message, with the buttons the user of
// the device may use. A device with no known user, a user that may do none of the actions, or an
// issuing error give a plain notification.
func (d *Dispatcher) pushPayload(ctx context.Context, m Message, p PushSub) []byte {
	msg := PushFor(m)
	if target, plan := PushPlan(m); target != "" && d.issuer != nil && p.UserID != 0 {
		var want []string
		for _, a := range plan {
			if a != PushActionOpen {
				want = append(want, a)
			}
		}
		tokens, err := d.issuer.IssuePushActions(ctx, p.UserID, p.ID, target, want)
		if err != nil {
			d.o.Logger.Warn("push: making action tokens", "err", err)
		}
		var acts []PushAction
		offered := false
		for _, a := range plan {
			switch tok := tokens[a]; {
			case a == PushActionOpen:
				acts = append(acts, PushAction{Action: a})
			case tok != "":
				acts = append(acts, PushAction{Action: a, Token: tok})
				offered = true
			}
		}
		// Open stays only next to a button that does something.
		if offered {
			msg.Actions = acts
		}
	}
	b, _ := json.Marshal(msg)
	return b
}
