package notify

import "net/url"

func init() {
	register(&Provider{
		Kind: "prowl", Label: "Prowl", Group: GroupPush,
		Summary: "Prowl iOS push",
		Docs:    "https://www.prowlapp.com/api.php",
		Base:    "https://api.prowlapp.com",
		Fields:  []Field{secretField("api_key", "API key", "Generate one at prowlapp.com. Several keys may be separated by commas.", true)},
		Build: func(in Input) ([]Request, error) {
			prio := "0"
			switch in.Msg.Level {
			case "error":
				prio = "1"
			case "success":
				prio = "-1"
			}
			f := url.Values{
				"apikey": {in.Cfg["api_key"]}, "application": {"gonzbd"},
				"event": {clip(in.Msg.Title, 1024)}, "description": {clip(in.Msg.BodyOrTitle(), 10000)}, "priority": {prio},
			}
			if in.Msg.Link != "" {
				f.Set("url", in.Msg.Link)
			}
			return []Request{{Method: "POST", URL: joinURL(in.Base, "publicapi/add"), Form: f}}, nil
		},
	})
}
