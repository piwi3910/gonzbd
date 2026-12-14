package notify

func init() {
	register(&Provider{
		Kind: "signal", Label: "Signal", Group: GroupChat,
		Summary: "Signal through a signal-cli REST API",
		Docs:    "https://bbernhard.github.io/signal-cli-rest-api/#/Messages/post_v2_send",
		Fields: []Field{
			urlField("url", "signal-cli REST API URL", "The signal-cli-rest-api container.", "http://signal-api:8080", true),
			text("number", "Sender number", "The registered number, with country code, e.g. +31612345678.", true),
			text("recipients", "Recipients", "Comma separated numbers or group IDs.", true),
			text("username", "Username", "Optional: basic authentication in front of the API.", false),
			secretField("password", "Password", "Optional.", false),
		},
		Build: func(in Input) ([]Request, error) {
			h := map[string]string{}
			if u := in.Cfg["username"]; u != "" {
				h["Authorization"] = basicAuth(u, in.Cfg["password"])
			}
			b := map[string]any{"message": in.Msg.Text(), "number": in.Cfg["number"], "recipients": recipients(in.Cfg["recipients"])}
			return []Request{jsonReq("POST", joinURL(in.Cfg["url"], "v2/send"), b, h)}, nil
		},
	})
}
