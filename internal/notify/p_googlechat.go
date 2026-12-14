package notify

func init() {
	register(&Provider{
		Kind: "googlechat", Label: "Google Chat", Group: GroupChat,
		Summary: "Google Chat space webhook",
		Docs:    "https://developers.google.com/workspace/chat/quickstart/webhooks",
		Fields:  []Field{webhookURL("Webhook URL", "Space, Apps and integrations, Webhooks. The URL carries a key and token, so it is stored as a secret.", "https://chat.googleapis.com/v1/spaces/AAA/messages?key=...&token=...")},
		Build: func(in Input) ([]Request, error) {
			t := "*" + in.Msg.Title + "*"
			if in.Msg.Body != "" {
				t += "\n" + in.Msg.Body
			}
			if in.Msg.Link != "" {
				t += "\n<" + in.Msg.Link + "|Open in gonzbd>"
			}
			return []Request{jsonReq("POST", in.Cfg["webhook_url"], map[string]any{"text": t}, nil)}, nil
		},
	})
}
