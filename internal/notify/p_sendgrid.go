package notify

func init() {
	register(&Provider{
		Kind: "sendgrid", Label: "SendGrid", Group: GroupEmail,
		Summary: "Mail through the SendGrid API",
		Docs:    "https://www.twilio.com/docs/sendgrid/api-reference/mail-send/mail-send",
		Base:    "https://api.sendgrid.com",
		Fields: []Field{
			secretField("api_key", "API key", "A key with the Mail Send permission.", true),
			text("from", "From", "A verified sender: gonzbd <gonzbd@example.com>", true),
			text("to", "To", "Separate several addresses with commas.", true),
		},
		Check: checkAddresses,
		Build: func(in Input) ([]Request, error) {
			var to []any
			for _, a := range recipients(in.Cfg["to"]) {
				to = append(to, map[string]any{"email": addrOnly(a)})
			}
			from := map[string]any{"email": addrOnly(in.Cfg["from"])}
			b := map[string]any{
				"personalizations": []any{map[string]any{"to": to}},
				"from":             from,
				"subject":          "[gonzbd] " + in.Msg.Title,
				"content":          []any{map[string]any{"type": "text/plain", "value": mailBody(in.Msg)}},
			}
			return []Request{jsonReq("POST", joinURL(in.Base, "v3/mail/send"), b, map[string]string{"Authorization": "Bearer " + in.Cfg["api_key"]})}, nil
		},
	})
}
