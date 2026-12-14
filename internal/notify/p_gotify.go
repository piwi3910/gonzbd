package notify

func init() {
	register(&Provider{
		Kind: "gotify", Label: "Gotify", Group: GroupPush,
		Summary: "Gotify server application",
		Docs:    "https://gotify.net/docs/pushmsg",
		Fields: []Field{
			urlField("url", "Server URL", "", "https://gotify.example.com", true),
			secretField("app_token", "Application token", "Sent in the X-Gotify-Key header.", true),
		},
		Build: func(in Input) ([]Request, error) {
			prio := 3
			switch in.Msg.Level {
			case "error":
				prio = 8
			case "warn":
				prio = 5
			}
			b := map[string]any{"title": in.Msg.Title, "message": in.Msg.BodyOrTitle(), "priority": prio}
			if in.Msg.Link != "" {
				b["extras"] = map[string]any{"client::notification": map[string]any{"click": map[string]any{"url": in.Msg.Link}}}
			}
			return []Request{jsonReq("POST", joinURL(in.Cfg["url"], "message"), b, map[string]string{"X-Gotify-Key": in.Cfg["app_token"]})}, nil
		},
	})
}
