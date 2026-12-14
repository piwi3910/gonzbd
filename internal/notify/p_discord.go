package notify

import "time"

func init() {
	register(&Provider{
		Kind: "discord", Label: "Discord", Group: GroupChat,
		Summary: "Discord channel webhook",
		Docs:    "https://discord.com/developers/docs/resources/webhook#execute-webhook",
		Fields: []Field{
			webhookURL("Webhook URL", "Channel settings, Integrations, Webhooks. The URL carries the token, so it is stored as a secret.", "https://discord.com/api/webhooks/123/abc"),
			text("username", "Display name", "Defaults to gonzbd.", false),
		},
		Build: func(in Input) ([]Request, error) {
			e := map[string]any{
				"title": clip(in.Msg.Title, 256), "color": levelColor(in.Msg.Level),
				"timestamp": in.Msg.At.UTC().Format(time.RFC3339),
			}
			if in.Msg.Body != "" {
				e["description"] = clip(in.Msg.Body, 4000)
			}
			if in.Msg.Link != "" {
				e["url"] = in.Msg.Link
			}
			name := firstNonEmpty(in.Cfg["username"], "gonzbd")
			return []Request{jsonReq("POST", in.Cfg["webhook_url"], map[string]any{"username": name, "embeds": []any{e}}, nil)}, nil
		},
	})
}
