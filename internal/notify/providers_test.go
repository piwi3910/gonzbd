package notify

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

const testPublic = "https://dl.example.com"

// wantReq is the exact request a provider must send. In the fields, the
// placeholder {srv} stands for the URL of the test server.
type wantReq struct {
	method string
	path   string // the escaped path
	query  url.Values
	header map[string]string
	body   any        // compared as JSON, exactly
	form   url.Values // an urlencoded body, compared exactly
	none   bool       // no request at all
}

type provCase struct {
	kind    string
	fields  map[string]string
	secrets []string // values that must never appear in an error
	msg     *Message
	reply   string
	want    wantReq
}

type seen struct {
	method, path, rawQuery string
	header                 http.Header
	body                   string
}

// runProvider sends msg through a channel of c.kind to a test server and
// checks the request, then that a failing endpoint leaks no secret.
func runProvider(t *testing.T, c provCase) {
	t.Helper()
	var got []seen
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = append(got, seen{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, r.Header.Clone(), string(b)})
		_, _ = io.WriteString(w, c.reply)
	}))
	defer srv.Close()
	fields := map[string]string{}
	for k, v := range c.fields {
		fields[k] = strings.ReplaceAll(v, "{srv}", srv.URL)
	}
	ch := Channel{ID: "c1", Kind: c.kind, Name: "Test " + c.kind, Enabled: true, Events: []string{"job.failed"}, Config: Config{Fields: fields}}
	if ve := ch.Validate(); ve != nil {
		t.Fatalf("the test fields do not validate: %v", ve)
	}
	s := NewSender()
	s.PublicURL = testPublic
	s.Base = map[string]string{c.kind: srv.URL}
	m := msg
	if c.msg != nil {
		m = *c.msg
	}
	if err := s.Send(t.Context(), ch, m); err != nil {
		t.Fatalf("send: %v", err)
	}
	if c.want.none {
		if len(got) != 0 {
			t.Fatalf("a request was sent, want none: %+v", got)
		}
		return
	}
	if len(got) != 1 {
		t.Fatalf("%d requests, want 1", len(got))
	}
	g, w := got[0], c.want
	if g.method != w.method || g.path != w.path {
		t.Errorf("request = %s %s, want %s %s", g.method, g.path, w.method, w.path)
	}
	if gq, _ := url.ParseQuery(g.rawQuery); gq.Encode() != w.query.Encode() {
		t.Errorf("query = %s, want %s", gq.Encode(), w.query.Encode())
	}
	for k, v := range w.header {
		if g.header.Get(k) != v {
			t.Errorf("header %s = %q, want %q", k, g.header.Get(k), v)
		}
	}
	if g.header.Get("User-Agent") != "gonzbd" {
		t.Errorf("User-Agent = %q", g.header.Get("User-Agent"))
	}
	switch {
	case w.form != nil:
		if g.body != w.form.Encode() {
			t.Errorf("form body = %s\nwant      %s", g.body, w.form.Encode())
		}
		if ct := g.header.Get("Content-Type"); ct != "application/x-www-form-urlencoded" {
			t.Errorf("Content-Type = %q", ct)
		}
	case w.body != nil:
		want, _ := json.Marshal(w.body)
		if g.body != string(want) {
			t.Errorf("body = %s\nwant   %s", g.body, want)
		}
		if ct := g.header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("Content-Type = %q", ct)
		}
	default:
		if g.body != "" {
			t.Errorf("body = %q, want none", g.body)
		}
	}

	// A refusing endpoint that echoes the request, and one that is gone: the
	// error text must carry no secret, even when the URL or the body has it.
	echo := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, r.URL.String()+" "+string(b)) //nolint:gosec // a test server echoing the request into a plain-text answer
	}))
	defer echo.Close()
	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close()
	for name, base := range map[string]string{"refused": echo.URL, "gone": dead.URL} {
		bad := map[string]string{}
		for k, v := range c.fields {
			bad[k] = strings.ReplaceAll(v, "{srv}", base)
		}
		ch2 := ch
		ch2.Config = Config{Fields: bad}
		s.Base = map[string]string{c.kind: base}
		err := s.Send(t.Context(), ch2, m)
		if err == nil {
			t.Fatalf("%s: no error", name)
		}
		for _, sec := range c.secrets {
			if strings.Contains(err.Error(), strings.ReplaceAll(sec, "{srv}", base)) {
				t.Errorf("%s: the error carries a secret: %s", name, err)
			}
		}
	}
}

var jsonCT = map[string]string{"Content-Type": "application/json"}

func hdr(kv ...string) map[string]string {
	h := map[string]string{}
	for i := 0; i+1 < len(kv); i += 2 {
		h[kv[i]] = kv[i+1]
	}
	return h
}

const link = testPublic + "/#/job/j1"

func TestDiscordChannel(t *testing.T) {
	runProvider(t, provCase{kind: "discord",
		fields:  map[string]string{"webhook_url": "{srv}/api/webhooks/1000000000000000/DiscordTokenSecret123"},
		secrets: []string{"DiscordTokenSecret123"},
		want: wantReq{method: "POST", path: "/api/webhooks/1000000000000000/DiscordTokenSecret123", header: jsonCT,
			body: map[string]any{"username": "gonzbd", "embeds": []any{map[string]any{
				"title": "Elephants.Dream failed", "description": "Verify: 1.7% short", "url": link,
				"color": levelColor("error"), "timestamp": "2026-12-12T14:44:03Z"}}}}})
}

func TestSlackChannel(t *testing.T) {
	runProvider(t, provCase{kind: "slack",
		fields:  map[string]string{"webhook_url": "{srv}/services/T000/B000/SlackTokenSecret999"},
		secrets: []string{"SlackTokenSecret999"},
		want: wantReq{method: "POST", path: "/services/T000/B000/SlackTokenSecret999", header: jsonCT,
			body: map[string]any{"username": "gonzbd", "text": "*Elephants.Dream failed*\nVerify: 1.7% short\n<" + link + "|Open in gonzbd>"}}})
}

func TestTelegramChannel(t *testing.T) {
	runProvider(t, provCase{kind: "telegram",
		fields:  map[string]string{"bot_token": "123456:TelegramBotSecret", "chat_id": "-1001234", "thread_id": "7"},
		secrets: []string{"123456:TelegramBotSecret"},
		want: wantReq{method: "POST", path: "/bot123456:TelegramBotSecret/sendMessage", header: jsonCT,
			body: map[string]any{"chat_id": "-1001234", "parse_mode": "HTML", "disable_web_page_preview": true, "disable_notification": false,
				"message_thread_id": "7",
				"text":              "<b>Elephants.Dream failed</b>\nVerify: 1.7% short\n<a href=\"" + link + "\">Open in gonzbd</a>"}}})
}

func TestPushoverChannel(t *testing.T) {
	runProvider(t, provCase{kind: "pushover",
		fields:  map[string]string{"user_key": "PushoverUserSecret", "app_token": "PushoverAppSecret", "device": "phone"}, //nolint:gosec // test values
		secrets: []string{"PushoverUserSecret", "PushoverAppSecret"},
		want: wantReq{method: "POST", path: "/1/messages.json", form: url.Values{
			"token": {"PushoverAppSecret"}, "user": {"PushoverUserSecret"}, "title": {"Elephants.Dream failed"},
			"message": {"Verify: 1.7% short"}, "priority": {"1"}, "timestamp": {"1797086643"},
			"url": {link}, "url_title": {"Open in gonzbd"}, "device": {"phone"}}}})
}

func TestPushbulletChannel(t *testing.T) {
	runProvider(t, provCase{kind: "pushbullet",
		fields:  map[string]string{"access_token": "PushbulletTokenSecret"},
		secrets: []string{"PushbulletTokenSecret"},
		want: wantReq{method: "POST", path: "/v2/pushes", header: hdr("Access-Token", "PushbulletTokenSecret", "Content-Type", "application/json"),
			body: map[string]any{"type": "link", "title": "Elephants.Dream failed", "body": "Verify: 1.7% short", "url": link}}})
}

func TestGotifyChannel(t *testing.T) {
	runProvider(t, provCase{kind: "gotify",
		fields:  map[string]string{"url": "{srv}/", "app_token": "GotifyAppSecret"},
		secrets: []string{"GotifyAppSecret"},
		want: wantReq{method: "POST", path: "/message", header: hdr("X-Gotify-Key", "GotifyAppSecret", "Content-Type", "application/json"),
			body: map[string]any{"title": "Elephants.Dream failed", "message": "Verify: 1.7% short", "priority": 8,
				"extras": map[string]any{"client::notification": map[string]any{"click": map[string]any{"url": link}}}}}})
}

func TestJoinChannel(t *testing.T) {
	runProvider(t, provCase{kind: "join",
		fields:  map[string]string{"api_key": "JoinApiKeySecret"},
		secrets: []string{"JoinApiKeySecret"},
		want: wantReq{method: "GET", path: "/_ah/api/messaging/v1/sendPush", query: url.Values{
			"apikey": {"JoinApiKeySecret"}, "deviceId": {"group.all"}, "title": {"Elephants.Dream failed"},
			"text": {"Verify: 1.7% short"}, "url": {link}}}})
}

func TestProwlChannel(t *testing.T) {
	runProvider(t, provCase{kind: "prowl",
		fields:  map[string]string{"api_key": "ProwlApiKeySecret"},
		secrets: []string{"ProwlApiKeySecret"},
		want: wantReq{method: "POST", path: "/publicapi/add", form: url.Values{
			"apikey": {"ProwlApiKeySecret"}, "application": {"gonzbd"}, "event": {"Elephants.Dream failed"},
			"description": {"Verify: 1.7% short"}, "priority": {"1"}, "url": {link}}}})
}

func TestSimplepushChannel(t *testing.T) {
	runProvider(t, provCase{kind: "simplepush",
		fields:  map[string]string{"key": "SimplepushKeySecret", "event": "downloads"},
		secrets: []string{"SimplepushKeySecret"},
		want: wantReq{method: "POST", path: "/send", header: jsonCT,
			body: map[string]any{"key": "SimplepushKeySecret", "title": "Elephants.Dream failed", "msg": "Verify: 1.7% short", "event": "downloads",
				"actions": []any{map[string]any{"name": "Open in gonzbd", "url": link}}}}})
}

func TestPushsaferChannel(t *testing.T) {
	runProvider(t, provCase{kind: "pushsafer",
		fields:  map[string]string{"private_key": "PushsaferKeySecret", "device": "12"},
		secrets: []string{"PushsaferKeySecret"},
		want: wantReq{method: "POST", path: "/api", form: url.Values{
			"k": {"PushsaferKeySecret"}, "t": {"Elephants.Dream failed"}, "m": {"Verify: 1.7% short"}, "pr": {"1"},
			"d": {"12"}, "u": {link}, "ut": {"Open in gonzbd"}}}})
}

func TestPushcutChannel(t *testing.T) {
	runProvider(t, provCase{kind: "pushcut",
		fields:  map[string]string{"api_key": "PushcutKeySecret", "notification": "Downloads Done"},
		secrets: []string{"PushcutKeySecret"},
		want: wantReq{method: "POST", path: "/v1/notifications/Downloads%20Done", header: hdr("API-Key", "PushcutKeySecret", "Content-Type", "application/json"),
			body: map[string]any{"title": "Elephants.Dream failed", "text": "Verify: 1.7% short", "isTimeSensitive": true,
				"defaultAction": map[string]any{"url": link}}}})
}

func TestNotifiarrChannel(t *testing.T) {
	runProvider(t, provCase{kind: "notifiarr",
		fields:  map[string]string{"api_key": "NotifiarrKeySecret", "channel": "100000000000000078"},
		secrets: []string{"NotifiarrKeySecret"},
		want: wantReq{method: "POST", path: "/api/v1/notification/passthrough/NotifiarrKeySecret", header: jsonCT,
			body: map[string]any{
				"notification": map[string]any{"update": false, "name": "gonzbd", "event": "job.failed"},
				"discord": map[string]any{"color": "E5484D", "ids": map[string]any{"channel": int64(100000000000000078)},
					"text": map[string]any{"title": "Elephants.Dream failed", "icon": "", "description": "Verify: 1.7% short", "footer": "gonzbd", "content": link}}}}})
}

func TestSignalChannel(t *testing.T) {
	runProvider(t, provCase{kind: "signal",
		fields: map[string]string{"url": "{srv}", "number": "+31600000000", "recipients": "+31611111111, +31622222222",
			"username": "sig", "password": "SignalPassSecret"},
		secrets: []string{"SignalPassSecret"},
		want: wantReq{method: "POST", path: "/v2/send", header: hdr("Authorization", basicAuth("sig", "SignalPassSecret"), "Content-Type", "application/json"),
			body: map[string]any{"message": "Elephants.Dream failed\nVerify: 1.7% short\n" + link, "number": "+31600000000",
				"recipients": []string{"+31611111111", "+31622222222"}}}})
}

func TestMatrixChannel(t *testing.T) {
	s := NewSender()
	s.PublicURL = testPublic
	txn := idemKey(s.render(msg))
	if !strings.HasPrefix(txn, "gonzbd-") || txn != idemKey(s.render(msg)) {
		t.Fatalf("the transaction id %q is not stable", txn)
	}
	runProvider(t, provCase{kind: "matrix",
		fields:  map[string]string{"homeserver": "{srv}", "room_id": "!AbCdEf:example.org", "access_token": "MatrixTokenSecret"},
		secrets: []string{"MatrixTokenSecret"},
		want: wantReq{method: "PUT", path: "/_matrix/client/v3/rooms/%21AbCdEf:example.org/send/m.room.message/" + txn,
			header: hdr("Authorization", "Bearer MatrixTokenSecret", "Content-Type", "application/json"),
			body: map[string]any{"msgtype": "m.text", "body": "Elephants.Dream failed\nVerify: 1.7% short\n" + link,
				"format":         "org.matrix.custom.html",
				"formatted_body": "<b>Elephants.Dream failed</b><br/>Verify: 1.7% short<br/><a href=\"" + link + "\">Open in gonzbd</a>"}}})
	ch := Channel{Name: "m", Kind: "matrix", Config: Config{Fields: map[string]string{"homeserver": "https://m.org", "room_id": "room", "access_token": "x"}}}
	if ve := ch.Validate(); ve == nil || ve.Field != "config.fields.room_id" {
		t.Errorf("a room alias passed validation: %v", ve)
	}
}

func TestMailgunChannel(t *testing.T) {
	runProvider(t, provCase{kind: "mailgun",
		fields: map[string]string{"api_key": "MailgunKeySecret", "domain": "mg.example.com", "from": "gonzbd <gonzbd@mg.example.com>",
			"to": "a@example.com, b@example.com"},
		secrets: []string{"MailgunKeySecret"},
		want: wantReq{method: "POST", path: "/v3/mg.example.com/messages", header: hdr("Authorization", basicAuth("api", "MailgunKeySecret")),
			form: url.Values{"from": {"gonzbd <gonzbd@mg.example.com>"}, "to": {"a@example.com,b@example.com"},
				"subject": {"[gonzbd] Elephants.Dream failed"}, "text": {"Verify: 1.7% short\n\n" + link}}}})
}

func TestSendGridChannel(t *testing.T) {
	runProvider(t, provCase{kind: "sendgrid",
		fields:  map[string]string{"api_key": "SendGridKeySecret", "from": "gonzbd <gonzbd@example.com>", "to": "a@example.com"},
		secrets: []string{"SendGridKeySecret"},
		want: wantReq{method: "POST", path: "/v3/mail/send", header: hdr("Authorization", "Bearer SendGridKeySecret", "Content-Type", "application/json"),
			body: map[string]any{
				"personalizations": []any{map[string]any{"to": []any{map[string]any{"email": "a@example.com"}}}},
				"from":             map[string]any{"email": "gonzbd@example.com"},
				"subject":          "[gonzbd] Elephants.Dream failed",
				"content":          []any{map[string]any{"type": "text/plain", "value": "Verify: 1.7% short\n\n" + link}}}}})
}

func TestHomeAssistantChannel(t *testing.T) {
	runProvider(t, provCase{kind: "homeassistant",
		fields:  map[string]string{"url": "{srv}", "token": "HomeAssistantTokenSecret", "service": "mobile_app_pixel"},
		secrets: []string{"HomeAssistantTokenSecret"},
		want: wantReq{method: "POST", path: "/api/services/notify/mobile_app_pixel",
			header: hdr("Authorization", "Bearer HomeAssistantTokenSecret", "Content-Type", "application/json"),
			body: map[string]any{"title": "Elephants.Dream failed", "message": "Verify: 1.7% short",
				"data": map[string]any{"url": link, "clickAction": link}}}})
}

func TestTeamsChannel(t *testing.T) {
	runProvider(t, provCase{kind: "teams",
		fields:  map[string]string{"webhook_url": "{srv}/workflows/0123456789abcdef0123456789abcdef/triggers/manual/paths/invoke?sig=TeamsSigSecret"},
		secrets: []string{"TeamsSigSecret"},
		want: wantReq{method: "POST", path: "/workflows/0123456789abcdef0123456789abcdef/triggers/manual/paths/invoke",
			query:  url.Values{"sig": {"TeamsSigSecret"}},
			header: jsonCT,
			body: map[string]any{"type": "message", "attachments": []any{map[string]any{
				"contentType": "application/vnd.microsoft.card.adaptive", "contentUrl": nil,
				"content": map[string]any{
					"$schema": "http://adaptivecards.io/schemas/adaptive-card.json", "type": "AdaptiveCard", "version": "1.4",
					"body": []any{
						map[string]any{"type": "TextBlock", "text": "Elephants.Dream failed", "weight": "Bolder", "size": "Medium", "wrap": true},
						map[string]any{"type": "TextBlock", "text": "Verify: 1.7% short", "wrap": true}},
					"actions": []any{map[string]any{"type": "Action.OpenUrl", "title": "Open in gonzbd", "url": link}}}}}}}})
}

func TestGoogleChatChannel(t *testing.T) {
	runProvider(t, provCase{kind: "googlechat",
		fields:  map[string]string{"webhook_url": "{srv}/v1/spaces/AAAA/messages?key=GChatKeySecret&token=GChatTokenSecret"},
		secrets: []string{"GChatKeySecret", "GChatTokenSecret"},
		want: wantReq{method: "POST", path: "/v1/spaces/AAAA/messages", query: url.Values{"key": {"GChatKeySecret"}, "token": {"GChatTokenSecret"}},
			header: jsonCT,
			body:   map[string]any{"text": "*Elephants.Dream failed*\nVerify: 1.7% short\n<" + link + "|Open in gonzbd>"}}})
}

func TestMattermostChannel(t *testing.T) {
	runProvider(t, provCase{kind: "mattermost",
		fields:  map[string]string{"webhook_url": "{srv}/hooks/MattermostHookSecret1", "channel": "downloads"},
		secrets: []string{"MattermostHookSecret1"},
		want: wantReq{method: "POST", path: "/hooks/MattermostHookSecret1", header: jsonCT,
			body: map[string]any{"text": "#### Elephants.Dream failed\nVerify: 1.7% short\n[Open in gonzbd](" + link + ")", "username": "gonzbd", "channel": "downloads"}}})
}

func TestRocketChatChannel(t *testing.T) {
	runProvider(t, provCase{kind: "rocketchat",
		fields:  map[string]string{"webhook_url": "{srv}/hooks/RocketId/RocketTokenSecret"},
		secrets: []string{"RocketTokenSecret"},
		want: wantReq{method: "POST", path: "/hooks/RocketId/RocketTokenSecret", header: jsonCT,
			body: map[string]any{"text": "#### Elephants.Dream failed\nVerify: 1.7% short\n[Open in gonzbd](" + link + ")", "alias": "gonzbd"}}})
}

func TestKodiChannel(t *testing.T) {
	runProvider(t, provCase{kind: "kodi", reply: `{"id":1,"jsonrpc":"2.0","result":"OK"}`,
		fields:  map[string]string{"url": "{srv}", "username": "kodi", "password": "KodiPassSecret"},
		secrets: []string{"KodiPassSecret"},
		want: wantReq{method: "POST", path: "/jsonrpc", header: hdr("Authorization", basicAuth("kodi", "KodiPassSecret"), "Content-Type", "application/json"),
			body: map[string]any{"jsonrpc": "2.0", "id": 1, "method": "GUI.ShowNotification",
				"params": map[string]any{"title": "Elephants.Dream failed", "message": "Verify: 1.7% short", "displaytime": 8000}}}})
	// Kodi answers 200 with an error object when the call is wrong.
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"jsonrpc":"2.0","error":{"code":-32601,"message":"Method not found."},"id":1}`)
	}))
	defer bad.Close()
	ch := Channel{Kind: "kodi", Name: "k", Config: Config{Fields: map[string]string{"url": bad.URL}}}
	if err := NewSender().Send(t.Context(), ch, msg); err == nil || !strings.Contains(err.Error(), "Method not found") {
		t.Errorf("a JSON-RPC error was not reported: %v", err)
	}
}

// The media servers refresh their library when a job completes, and ignore
// other events.
func TestPlexChannel(t *testing.T) {
	done := msg
	done.Type, done.Level = "job.completed", "success"
	f := map[string]string{"url": "{srv}", "token": "PlexTokenSecret", "section": "3"}
	runProvider(t, provCase{kind: "plex", fields: f, secrets: []string{"PlexTokenSecret"}, msg: &done,
		want: wantReq{method: "GET", path: "/library/sections/3/refresh", header: hdr("X-Plex-Token", "PlexTokenSecret", "Accept", "application/json")}})
	runProvider(t, provCase{kind: "plex", fields: f, secrets: []string{"PlexTokenSecret"}, want: wantReq{none: true}})
}

func TestEmbyChannel(t *testing.T) {
	done := msg
	done.Type = "job.completed"
	runProvider(t, provCase{kind: "emby", fields: map[string]string{"url": "{srv}", "api_key": "EmbyKeySecret"}, secrets: []string{"EmbyKeySecret"}, msg: &done,
		want: wantReq{method: "POST", path: "/Library/Refresh", header: hdr("X-Emby-Token", "EmbyKeySecret")}})
}

func TestJellyfinChannel(t *testing.T) {
	done := msg
	done.Type = "job.completed"
	runProvider(t, provCase{kind: "jellyfin", fields: map[string]string{"url": "{srv}", "api_key": "JellyfinKeySecret"}, secrets: []string{"JellyfinKeySecret"}, msg: &done,
		want: wantReq{method: "POST", path: "/Library/Refresh", header: hdr("Authorization", `MediaBrowser Token="JellyfinKeySecret"`)}})
}

// TestProviderSchemas covers the schema the frontend builds its forms from.
// Fails if: a provider has no group, label, docs link, an unknown field type,
// a secret that is not a text or URL field, a select without choices, or
// validation accepts an empty required field.
func TestProviderSchemas(t *testing.T) {
	groups := map[string]bool{GroupChat: true, GroupPush: true, GroupEmail: true, GroupHome: true, GroupOther: true}
	seen := map[string]bool{}
	for _, p := range Providers() {
		if seen[p.Kind] {
			t.Errorf("%s listed twice", p.Kind)
		}
		seen[p.Kind] = true
		if !groups[p.Group] || p.Label == "" {
			t.Errorf("%s: group %q label %q", p.Kind, p.Group, p.Label)
		}
		if !p.Builtin && !strings.HasPrefix(p.Docs, "https://") {
			t.Errorf("%s: no documentation link", p.Kind)
		}
		for _, f := range p.Fields {
			switch f.Type {
			case FieldText, FieldURL, FieldNumber:
			case FieldSelect:
				if len(f.Options) == 0 {
					t.Errorf("%s.%s: a select without choices", p.Kind, f.Name)
				}
			default:
				t.Errorf("%s.%s: type %q", p.Kind, f.Name, f.Type)
			}
			if f.Secret && f.Type == FieldNumber {
				t.Errorf("%s.%s: a numeric secret", p.Kind, f.Name)
			}
		}
		if p.Builtin {
			continue
		}
		c := Channel{Kind: p.Kind, Name: "x", Config: Config{Fields: map[string]string{}}}
		if ve := c.Validate(); ve == nil && hasRequired(p) {
			t.Errorf("%s: an empty channel validated", p.Kind)
		}
	}
	for _, k := range []string{"discord", "slack", "telegram", "pushover", "pushbullet", "gotify", "join", "prowl", "simplepush", "signal", "matrix",
		"mailgun", "sendgrid", "notifiarr", "pushcut", "homeassistant", "teams", "googlechat", "mattermost", "rocketchat", "kodi", "plex", "emby", "jellyfin", "pushsafer"} {
		if !seen[k] {
			t.Errorf("provider %s is missing", k)
		}
	}
}

func hasRequired(p ProviderInfo) bool {
	for _, f := range p.Fields {
		if f.Required {
			return true
		}
	}
	return false
}

// TestProviderUsesProxy covers the outbound proxy for the provider channels.
// Fails if a provider request ignores the proxy or keeps it after removal.
func TestProviderUsesProxy(t *testing.T) {
	proxyKinds(t, "discord", func(u string) Config { return Config{Fields: map[string]string{"webhook_url": u}} })
	proxyKinds(t, "gotify", func(u string) Config { return Config{Fields: map[string]string{"url": u, "app_token": "t"}} })
}
