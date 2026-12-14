package notify

import "net/url"

func init() {
	register(&Provider{
		Kind: "pushsafer", Label: "Pushsafer", Group: GroupPush,
		Summary: "Pushsafer push",
		Docs:    "https://www.pushsafer.com/en/pushapi",
		Base:    "https://www.pushsafer.com",
		Fields: []Field{
			secretField("private_key", "Private or alias key", "From your Pushsafer dashboard.", true),
			text("device", "Device or group ID", "Optional: blank sends to all devices.", false),
		},
		Build: func(in Input) ([]Request, error) {
			prio := "0"
			if in.Msg.Level == "error" {
				prio = "1"
			}
			f := url.Values{"k": {in.Cfg["private_key"]}, "t": {in.Msg.Title}, "m": {in.Msg.BodyOrTitle()}, "pr": {prio}}
			if v := in.Cfg["device"]; v != "" {
				f.Set("d", v)
			}
			if in.Msg.Link != "" {
				f.Set("u", in.Msg.Link)
				f.Set("ut", "Open in gonzbd")
			}
			return []Request{{Method: "POST", URL: joinURL(in.Base, "api"), Form: f}}, nil
		},
	})
}
