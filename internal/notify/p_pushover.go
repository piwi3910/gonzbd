package notify

import (
	"net/url"
	"strconv"
)

func init() {
	register(&Provider{
		Kind: "pushover", Label: "Pushover", Group: GroupPush,
		Summary: "Pushover application message",
		Docs:    "https://pushover.net/api",
		Base:    "https://api.pushover.net",
		Fields: []Field{
			secretField("user_key", "User or group key", "Shown on your Pushover dashboard.", true),
			secretField("app_token", "Application token", "Create an application at pushover.net/apps.", true),
			text("device", "Device", "Optional: a device name; blank sends to all.", false),
			text("sound", "Sound", "Optional: a Pushover sound name.", false),
		},
		Build: func(in Input) ([]Request, error) {
			prio := 0
			if in.Msg.Level == "error" {
				prio = 1
			}
			f := url.Values{
				"token": {in.Cfg["app_token"]}, "user": {in.Cfg["user_key"]},
				"title": {clip(in.Msg.Title, 250)}, "message": {clip(in.Msg.BodyOrTitle(), 1024)},
				"priority": {strconv.Itoa(prio)}, "timestamp": {strconv.FormatInt(in.Msg.At.Unix(), 10)},
			}
			if in.Msg.Link != "" {
				f.Set("url", in.Msg.Link)
				f.Set("url_title", "Open in gonzbd")
			}
			if v := in.Cfg["device"]; v != "" {
				f.Set("device", v)
			}
			if v := in.Cfg["sound"]; v != "" {
				f.Set("sound", v)
			}
			return []Request{{Method: "POST", URL: joinURL(in.Base, "1/messages.json"), Form: f}}, nil
		},
	})
}
