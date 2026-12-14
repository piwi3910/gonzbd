package notify

import (
	"encoding/json"
	"errors"
)

func init() {
	register(&Provider{
		Kind: "kodi", Label: "Kodi", Group: GroupHome,
		Summary: "Kodi on-screen notification",
		Docs:    "https://kodi.wiki/view/JSON-RPC_API/v12#GUI.ShowNotification",
		Fields: []Field{
			urlField("url", "Kodi web server URL", "Settings, Services, Control: allow remote control over HTTP.", "http://kodi.local:8080", true),
			text("username", "Username", "Optional.", false),
			secretField("password", "Password", "Optional.", false),
		},
		Verify: func(body []byte) error {
			var r struct {
				Error *struct {
					Message string `json:"message"`
				} `json:"error"`
			}
			if json.Unmarshal(body, &r) == nil && r.Error != nil {
				return errors.New("Kodi answered with an error: " + r.Error.Message)
			}
			return nil
		},
		Build: func(in Input) ([]Request, error) {
			h := map[string]string{}
			if u := in.Cfg["username"]; u != "" {
				h["Authorization"] = basicAuth(u, in.Cfg["password"])
			}
			b := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "GUI.ShowNotification",
				"params": map[string]any{"title": clip(in.Msg.Title, 100), "message": clip(in.Msg.BodyOrTitle(), 300), "displaytime": 8000}}
			return []Request{jsonReq("POST", joinURL(in.Cfg["url"], "jsonrpc"), b, h)}, nil
		},
	})
}
