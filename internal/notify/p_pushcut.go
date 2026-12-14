package notify

import "net/url"

func init() {
	register(&Provider{
		Kind: "pushcut", Label: "Pushcut", Group: GroupPush,
		Summary: "Pushcut iOS notification",
		Docs:    "https://www.pushcut.io/webapi",
		Base:    "https://api.pushcut.io",
		Fields: []Field{
			secretField("api_key", "API key", "Pushcut app, Account, Integration.", true),
			text("notification", "Notification name", "The name of a notification defined in the Pushcut app.", true),
		},
		Build: func(in Input) ([]Request, error) {
			b := map[string]any{"title": in.Msg.Title, "text": in.Msg.BodyOrTitle(), "isTimeSensitive": in.Msg.Level == "error"}
			if in.Msg.Link != "" {
				b["defaultAction"] = map[string]any{"url": in.Msg.Link}
			}
			return []Request{jsonReq("POST", joinURL(in.Base, "v1/notifications", url.PathEscape(in.Cfg["notification"])), b, map[string]string{"API-Key": in.Cfg["api_key"]})}, nil
		},
	})
}
