package notify

import "net/url"

func init() {
	register(&Provider{
		Kind: "join", Label: "Join", Group: GroupPush,
		Summary: "Join by joaoapps push",
		Docs:    "https://joaoapps.com/join/api/",
		Base:    "https://joinjoaomgcd.appspot.com",
		Fields: []Field{
			secretField("api_key", "API key", "From the Join web app, Settings.", true),
			text("device_ids", "Device IDs", "Comma separated device ids or names; blank is group.all.", false),
		},
		Build: func(in Input) ([]Request, error) {
			q := url.Values{
				"apikey": {in.Cfg["api_key"]}, "deviceId": {firstNonEmpty(in.Cfg["device_ids"], "group.all")},
				"title": {in.Msg.Title}, "text": {in.Msg.BodyOrTitle()},
			}
			if in.Msg.Link != "" {
				q.Set("url", in.Msg.Link)
			}
			return []Request{{Method: "GET", URL: joinURL(in.Base, "_ah/api/messaging/v1/sendPush") + "?" + q.Encode()}}, nil
		},
	})
}
