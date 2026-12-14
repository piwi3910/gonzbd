package notify

import "net/url"

func init() {
	register(&Provider{
		Kind: "homeassistant", Label: "Home Assistant", Group: GroupHome,
		Summary: "Home Assistant notify service",
		Docs:    "https://developers.home-assistant.io/docs/api/rest/#post-apiservicesdomainservice",
		Fields: []Field{
			urlField("url", "Home Assistant URL", "", "http://homeassistant.local:8123", true),
			secretField("token", "Long-lived access token", "Profile, Security, Long-lived access tokens.", true),
			{Name: "service", Label: "Notify service", Type: FieldText, Default: "notify", Help: "The service under notify., e.g. notify or mobile_app_pixel."},
		},
		Build: func(in Input) ([]Request, error) {
			data := map[string]any{}
			if in.Msg.Link != "" {
				data["url"], data["clickAction"] = in.Msg.Link, in.Msg.Link
			}
			b := map[string]any{"title": in.Msg.Title, "message": in.Msg.BodyOrTitle(), "data": data}
			u := joinURL(in.Cfg["url"], "api/services/notify", url.PathEscape(firstNonEmpty(in.Cfg["service"], "notify")))
			return []Request{jsonReq("POST", u, b, map[string]string{"Authorization": "Bearer " + in.Cfg["token"]})}, nil
		},
	})
}
