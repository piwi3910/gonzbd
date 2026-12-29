package notify

import (
	"fmt"
	"strconv"
	"time"

	"github.com/piwi3910/gonzo/internal/activity"
)

// Coded events (GONZBD-327) carry a code and params and no sentence: the activity entry, the
// notification log, a webhook body and the live stream hold the code (the activity type) with its
// params, and the web app words them in the user's language. A channel that has to show text (ntfy,
// email, chat, push) gets an English template from Texted, filled in at delivery, never stored.
//
// To add a coded event: give it an event key (channel.go), build its activity.Event and Message in
// one place like SeedingGoalEvent, and add its template to codedText.

// Why a seeding goal ended the seed (the reason param of seeding.goal_reached).
const (
	SeedGoalRatio = "ratio"
	SeedGoalTime  = "time"
)

// States of the kill switch (the state param of torrent.killswitch).
const (
	KillSwitchDown = "down"
	KillSwitchUp   = "up"
)

// States of a debrid premium (the state param of debrid.premium_expiring).
const (
	DebridExpiring = "expiring"
	DebridEnded    = "ended"
)

// Types of the source events (GONZBD-329); Message.Code is the type.
const (
	TypeSourceDown = "source.down"
	TypeSourceUp   = "source.up"
)

// codedText words a coded event in English for the channels that need words: the title and the
// detail. The keys are the codes, which are the activity types.
var codedText = map[string]func(p map[string]any) (title, detail string){
	EventSeedingGoal: func(p map[string]any) (string, string) {
		title := str(p, "name") + " reached its seeding goal"
		if str(p, "reason") == SeedGoalTime {
			return title, "Seeded for " + plural(num(p, "minutes"), "minute") + "."
		}
		return title, "Ratio " + strconv.FormatFloat(num(p, "ratio"), 'f', 2, 64) + " reached."
	},
	EventDebridPremium: func(p map[string]any) (string, string) {
		name := str(p, "name")
		title := name + ": the premium ends in " + plural(num(p, "days_left"), "day")
		switch {
		case str(p, "state") == DebridEnded:
			title = name + ": the premium has ended"
		case num(p, "days_left") < 1:
			title = name + ": the premium ends today"
		}
		end := str(p, "expires_at")
		if t, err := time.Parse(time.RFC3339, end); err == nil {
			end = t.UTC().Format("2006-01-02")
		}
		return title, serviceLabel(str(p, "service")) + " account " + name + ", premium until " + end + ". Renew it to keep downloads going through this account."
	},
	TypeSourceDown: func(p map[string]any) (string, string) {
		return sourceName(p) + " is down", sourceReasonText(str(p, "reason"))
	},
	TypeSourceUp: func(p map[string]any) (string, string) {
		return sourceName(p) + " works again", ""
	},
	EventKillSwitch: func(p map[string]any) (string, string) {
		if str(p, "state") != KillSwitchDown {
			return "Torrent network is back: torrents continue", ""
		}
		return "Torrent network down: torrents are paused", killSwitchReason(p)
	},
}

func sourceName(p map[string]any) string {
	kind := map[string]string{"debrid": "Debrid account", "remote": "Remote source", "http": "Site"}[str(p, "kind")]
	if kind == "" {
		kind = "Source"
	}
	return kind + " " + str(p, "name")
}

// sourceReasonText is the English wording of a state reason code of the sources list.
func sourceReasonText(code string) string {
	switch code {
	case "token_refused":
		return "The service refused the API token."
	case "premium_expired":
		return "The premium has ended."
	case "service_down":
		return "The service is failing."
	case "unreachable":
		return "The source cannot be reached."
	}
	return "It is not working."
}

// serviceLabel is the name of a debrid service as its own page writes it.
func serviceLabel(id string) string {
	switch id {
	case "realdebrid":
		return "Real-Debrid"
	case "alldebrid":
		return "AllDebrid"
	case "premiumize":
		return "Premiumize"
	case "torbox":
		return "TorBox"
	}
	return id
}

// killSwitchReason is the English wording of a reason code of the torrent network path.
func killSwitchReason(p map[string]any) string {
	switch str(p, "reason") {
	case "no_interface":
		return "No network interface is chosen."
	case "interfaces_unreadable":
		return "The network interfaces cannot be listed."
	case "interface_down":
		return "Interface " + str(p, "interface") + " is down."
	case "interface_no_address":
		return "Interface " + str(p, "interface") + " has no address."
	case "interface_missing":
		return "Interface " + str(p, "interface") + " does not exist."
	case "no_proxy":
		return "No SOCKS5 proxy is set."
	case "proxy_invalid":
		return "The SOCKS5 proxy address is invalid."
	case "proxy_unreachable":
		return "The SOCKS5 proxy does not answer."
	}
	return "The network path is not usable."
}

// IsCoded reports whether the activity type is a coded event.
func IsCoded(activityType string) bool {
	_, ok := codedText[activityType]
	return ok
}

// Texted returns m with its title and detail worded in English when m is a coded event that has
// none; every other message is returned as it is.
func Texted(m Message) Message {
	f, ok := codedText[m.Code]
	if !ok || m.Title != "" {
		return m
	}
	m.Title, m.Detail = f(m.Params)
	return m
}

// SeedingGoalEvent is the activity entry of a seed that ended at its goal: reason is SeedGoalRatio or
// SeedGoalTime; ratio is uploaded over the size, minutes how long it seeded.
func SeedingGoalEvent(jobID, name, reason string, ratio float64, minutes int, uploaded int64) activity.Event {
	return activity.Event{
		Type: EventSeedingGoal, Source: activity.SourceJob, Level: activity.LevelSuccess,
		TargetType: "job", TargetID: jobID,
		Params: map[string]any{"name": name, "reason": reason, "ratio": roundRatio(ratio), "minutes": minutes, "uploaded_bytes": uploaded},
	}
}

// KillSwitchEvent is the activity entry of the torrent kill switch changing state. reason is a code of
// torrentnet (for down only) and params the values that word it (the interface name).
func KillSwitchEvent(down bool, reason string, params map[string]any) activity.Event {
	p := map[string]any{"state": KillSwitchUp}
	e := activity.Event{Type: EventKillSwitch, Source: activity.SourceSettings, Level: activity.LevelInfo, Params: p}
	if down {
		p["state"], p["reason"] = KillSwitchDown, reason
		for k, v := range params {
			p[k] = v
		}
		e.Level = activity.LevelWarn
	}
	return e
}

// DebridPremiumEvent is the activity entry of a debrid account's premium nearing its end (state
// DebridExpiring) or having ended (DebridEnded). The params are the account id and name, the service
// id, the end as an RFC 3339 time and the whole days left (negative once it ended).
func DebridPremiumEvent(accountID, name, service string, expires time.Time, daysLeft int, ended bool) activity.Event {
	state, level := DebridExpiring, activity.LevelWarn
	if ended {
		state, level = DebridEnded, activity.LevelError
	}
	return activity.Event{
		Type: EventDebridPremium, Source: activity.SourceSettings, Level: level,
		TargetType: "debrid_account", TargetID: accountID,
		Params: map[string]any{"account_id": accountID, "name": name, "service": service, "expires_at": expires.UTC().Format(time.RFC3339), "days_left": daysLeft, "state": state},
	}
}

// SourceEvent is the activity entry of a source going down (reason is the code of its state reason) or
// working again. kind is the protocol as jobs name it (debrid, remote, http), id the id of the sources
// list and name what the user calls it.
func SourceEvent(down bool, kind, id, name, reason string) activity.Event {
	p := map[string]any{"kind": kind, "id": id, "name": name}
	e := activity.Event{Type: TypeSourceUp, Source: activity.SourceServer, Level: activity.LevelSuccess, TargetType: "source", TargetID: id, Params: p}
	if down {
		e.Type, e.Level = TypeSourceDown, activity.LevelWarn
		p["reason"] = reason
	}
	return e
}

// MessageOf is the notification of an activity entry: for a coded event it carries the code and the
// params and no text.
func MessageOf(e activity.Event) Message {
	m := Message{Type: e.Type, At: e.At, Level: e.Level, Source: e.Source, Title: e.Title, Detail: e.Detail, TargetType: e.TargetType, TargetID: e.TargetID}
	if IsCoded(e.Type) {
		m.Code, m.Params = e.Type, e.Params
	}
	return m
}

// SeedingGoalMessage and KillSwitchMessage are the notifications of the two events, as the sample of
// a test call shows them.
func SeedingGoalMessage(at time.Time, jobID, name, reason string, ratio float64, minutes int, uploaded int64) Message {
	e := SeedingGoalEvent(jobID, name, reason, ratio, minutes, uploaded)
	e.At = at
	return MessageOf(e)
}

func KillSwitchMessage(at time.Time, down bool, reason string, params map[string]any) Message {
	e := KillSwitchEvent(down, reason, params)
	e.At = at
	return MessageOf(e)
}

func roundRatio(r float64) float64 {
	v, _ := strconv.ParseFloat(strconv.FormatFloat(r, 'f', 2, 64), 64)
	return v
}

func str(p map[string]any, k string) string {
	s, _ := p[k].(string)
	return s
}

// num reads a number param whether it still is the Go value or came back from JSON.
func num(p map[string]any, k string) float64 {
	switch v := p[k].(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case int64:
		return float64(v)
	}
	return 0
}

func plural(n float64, unit string) string {
	if n == 1 {
		return "1 " + unit
	}
	return fmt.Sprintf("%d %ss", int(n), unit)
}
