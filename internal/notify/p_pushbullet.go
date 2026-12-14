package notify

func init() {
	register(&Provider{
		Kind: "pushbullet", Label: "Pushbullet", Group: GroupPush,
		Summary: "Pushbullet push",
		Docs:    "https://docs.pushbullet.com/#create-push",
		Base:    "https://api.pushbullet.com",
		Fields: []Field{
			secretField("access_token", "Access token", "Account settings, Create access token.", true),
			text("device_iden", "Device ID", "Optional: one device; blank sends to all.", false),
			text("channel_tag", "Channel tag", "Optional: push to one of your channels instead.", false),
		},
		Build: func(in Input) ([]Request, error) {
			b := map[string]any{"type": "note", "title": in.Msg.Title, "body": in.Msg.BodyOrTitle()}
			if in.Msg.Link != "" {
				b["type"], b["url"] = "link", in.Msg.Link
			}
			if v := in.Cfg["device_iden"]; v != "" {
				b["device_iden"] = v
			}
			if v := in.Cfg["channel_tag"]; v != "" {
				b["channel_tag"] = v
			}
			return []Request{jsonReq("POST", joinURL(in.Base, "v2/pushes"), b, map[string]string{"Access-Token": in.Cfg["access_token"]})}, nil
		},
	})
}
