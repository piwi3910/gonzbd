package notify

func init() {
	register(&Provider{
		Kind: "rocketchat", Label: "Rocket.Chat", Group: GroupChat,
		Summary: "Rocket.Chat incoming webhook",
		Docs:    "https://docs.rocket.chat/docs/integrations",
		Fields: []Field{
			webhookURL("Webhook URL", "Administration, Integrations, Incoming. The URL carries the token, so it is stored as a secret.", "https://chat.example.com/hooks/ID/TOKEN"),
			text("channel", "Channel", "Optional: #channel or @user, when the integration allows overriding.", false),
		},
		Build: func(in Input) ([]Request, error) {
			b := map[string]any{"text": markdownMessage(in.Msg), "alias": "gonzbd"}
			if c := in.Cfg["channel"]; c != "" {
				b["channel"] = c
			}
			return []Request{jsonReq("POST", in.Cfg["webhook_url"], b, nil)}, nil
		},
	})
}
