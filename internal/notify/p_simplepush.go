package notify

func init() {
	register(&Provider{
		Kind: "simplepush", Label: "Simplepush", Group: GroupPush,
		Summary: "Simplepush Android push",
		Docs:    "https://simplepush.io/api",
		Base:    "https://api.simplepush.io",
		Fields: []Field{
			secretField("key", "Key", "Shown in the Simplepush app.", true),
			text("event", "Event", "Optional: the event name for Simplepush's sound and vibration rules.", false),
		},
		Build: func(in Input) ([]Request, error) {
			b := map[string]any{"key": in.Cfg["key"], "title": in.Msg.Title, "msg": in.Msg.BodyOrTitle()}
			if v := in.Cfg["event"]; v != "" {
				b["event"] = v
			}
			if in.Msg.Link != "" {
				b["actions"] = []any{map[string]any{"name": "Open in gonzbd", "url": in.Msg.Link}}
			}
			return []Request{jsonReq("POST", joinURL(in.Base, "send"), b, nil)}, nil
		},
	})
}
