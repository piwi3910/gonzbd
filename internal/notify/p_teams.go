package notify

func init() {
	register(&Provider{
		Kind: "teams", Label: "Microsoft Teams", Group: GroupChat,
		Summary: "Teams workflow webhook",
		Docs:    "https://learn.microsoft.com/en-us/microsoftteams/platform/webhooks-and-connectors/how-to/add-incoming-webhook",
		Fields:  []Field{webhookURL("Workflow webhook URL", "A Workflows webhook (\"Post to a channel when a webhook request is received\"). The URL carries a signature, so it is stored as a secret.", "https://prod-00.westeurope.logic.azure.com/workflows/...")},
		Build: func(in Input) ([]Request, error) {
			body := []any{map[string]any{"type": "TextBlock", "text": in.Msg.Title, "weight": "Bolder", "size": "Medium", "wrap": true}}
			if in.Msg.Body != "" {
				body = append(body, map[string]any{"type": "TextBlock", "text": in.Msg.Body, "wrap": true})
			}
			card := map[string]any{
				"$schema": "http://adaptivecards.io/schemas/adaptive-card.json", "type": "AdaptiveCard", "version": "1.4", "body": body,
			}
			if in.Msg.Link != "" {
				card["actions"] = []any{map[string]any{"type": "Action.OpenUrl", "title": "Open in gonzbd", "url": in.Msg.Link}}
			}
			b := map[string]any{"type": "message", "attachments": []any{map[string]any{
				"contentType": "application/vnd.microsoft.card.adaptive", "contentUrl": nil, "content": card}}}
			return []Request{jsonReq("POST", in.Cfg["webhook_url"], b, nil)}, nil
		},
	})
}
