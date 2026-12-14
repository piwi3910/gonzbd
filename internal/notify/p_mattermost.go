package notify

// markdownMessage is the text Mattermost and Rocket.Chat render.
func markdownMessage(r Rendered) string {
	t := "#### " + r.Title
	if r.Body != "" {
		t += "\n" + r.Body
	}
	if r.Link != "" {
		t += "\n[Open in gonzbd](" + r.Link + ")"
	}
	return t
}

func init() {
	register(&Provider{
		Kind: "mattermost", Label: "Mattermost", Group: GroupChat,
		Summary: "Mattermost incoming webhook",
		Docs:    "https://developers.mattermost.com/integrate/webhooks/incoming/",
		Fields: []Field{
			webhookURL("Webhook URL", "Integrations, Incoming Webhooks. The URL carries the token, so it is stored as a secret.", "https://mattermost.example.com/hooks/xxxx"),
			text("channel", "Channel", "Optional: override the webhook's channel, e.g. downloads.", false),
		},
		Build: func(in Input) ([]Request, error) {
			b := map[string]any{"text": markdownMessage(in.Msg), "username": "gonzbd"}
			if c := in.Cfg["channel"]; c != "" {
				b["channel"] = c
			}
			return []Request{jsonReq("POST", in.Cfg["webhook_url"], b, nil)}, nil
		},
	})
}
