package notify

import (
	"net/mail"
	"net/url"
	"strings"
)

// checkAddresses validates a sender and a recipient list for the mail APIs.
func checkAddresses(cfg map[string]string) (string, string) {
	if _, err := mail.ParseAddress(cfg["from"]); err != nil {
		return "from", "a valid sender address is required"
	}
	for _, a := range recipients(cfg["to"]) {
		if _, err := mail.ParseAddress(a); err != nil {
			return "to", a + " is not a valid address"
		}
	}
	if len(recipients(cfg["to"])) == 0 {
		return "to", "at least one recipient is required"
	}
	return "", ""
}

func mailBody(r Rendered) string {
	s := r.BodyOrTitle()
	if r.Link != "" {
		s += "\n\n" + r.Link
	}
	return s
}

func init() {
	register(&Provider{
		Kind: "mailgun", Label: "Mailgun", Group: GroupEmail,
		Summary: "Mail through the Mailgun API",
		Docs:    "https://documentation.mailgun.com/docs/mailgun/api-reference/send/mailgun/messages",
		Base:    "https://api.mailgun.net",
		Fields: []Field{
			secretField("api_key", "API key", "A private API key or a domain sending key.", true),
			text("domain", "Domain", "The sending domain, e.g. mg.example.com.", true),
			selectField("region", "Region", "", "us", Option{"us", "US"}, Option{"eu", "EU"}),
			text("from", "From", "gonzbd <gonzbd@mg.example.com>", true),
			text("to", "To", "Separate several addresses with commas.", true),
		},
		Check: checkAddresses,
		Build: func(in Input) ([]Request, error) {
			base := in.Base
			if in.Cfg["region"] == "eu" && base == "https://api.mailgun.net" {
				base = "https://api.eu.mailgun.net"
			}
			f := url.Values{
				"from": {in.Cfg["from"]}, "to": {strings.Join(recipients(in.Cfg["to"]), ",")},
				"subject": {"[gonzbd] " + in.Msg.Title}, "text": {mailBody(in.Msg)},
			}
			return []Request{{Method: "POST", URL: joinURL(base, "v3", url.PathEscape(in.Cfg["domain"]), "messages"), Form: f,
				Header: map[string]string{"Authorization": basicAuth("api", in.Cfg["api_key"])}}}, nil
		},
	})
}
