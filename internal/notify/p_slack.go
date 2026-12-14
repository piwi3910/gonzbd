package notify

import "strings"

// slackText formats a message in Slack mrkdwn (also what Google Chat reads,
// with its own link syntax, see p_googlechat.go).
func slackEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func init() {
	register(&Provider{
		Kind: "slack", Label: "Slack", Group: GroupChat,
		Summary: "Slack incoming webhook",
		Docs:    "https://api.slack.com/messaging/webhooks",
		Fields:  []Field{webhookURL("Webhook URL", "An incoming webhook of your Slack app. The URL carries the token, so it is stored as a secret.", "https://hooks.slack.com/services/T000/B000/XXXX")},
		Build: func(in Input) ([]Request, error) {
			t := "*" + slackEscape(in.Msg.Title) + "*"
			if in.Msg.Body != "" {
				t += "\n" + slackEscape(in.Msg.Body)
			}
			if in.Msg.Link != "" {
				t += "\n<" + in.Msg.Link + "|Open in gonzbd>"
			}
			return []Request{jsonReq("POST", in.Cfg["webhook_url"], map[string]any{"text": t, "username": "gonzbd"}, nil)}, nil
		},
	})
}
