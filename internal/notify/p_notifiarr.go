package notify

import (
	"fmt"
	"strconv"
)

func init() {
	register(&Provider{
		Kind: "notifiarr", Label: "Notifiarr", Group: GroupChat,
		Summary: "Notifiarr passthrough to a Discord channel",
		Docs:    "https://notifiarr.wiki/en/Website/Integrations/Passthrough",
		Base:    "https://notifiarr.com",
		Fields: []Field{
			secretField("api_key", "API key", "Your Notifiarr API key; it is part of the request URL, so it is stored as a secret.", true),
			numberField("channel", "Discord channel ID", "The channel Notifiarr posts to.", true),
		},
		Build: func(in Input) ([]Request, error) {
			ch, _ := strconv.ParseInt(in.Cfg["channel"], 10, 64)
			text := map[string]any{"title": in.Msg.Title, "icon": "", "description": in.Msg.BodyOrTitle(), "footer": "gonzbd"}
			if in.Msg.Link != "" {
				text["content"] = in.Msg.Link
			}
			b := map[string]any{
				"notification": map[string]any{"update": false, "name": "gonzbd", "event": in.Msg.Event},
				"discord": map[string]any{
					"color": fmt.Sprintf("%06X", levelColor(in.Msg.Level)),
					"text":  text,
					"ids":   map[string]any{"channel": ch},
				},
			}
			return []Request{jsonReq("POST", joinURL(in.Base, "api/v1/notification/passthrough", in.Cfg["api_key"]), b, nil)}, nil
		},
	})
}
