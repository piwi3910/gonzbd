package notify

import (
	"html"
	"net/url"
)

func init() {
	register(&Provider{
		Kind: "matrix", Label: "Matrix", Group: GroupChat,
		Summary: "Matrix room message",
		Docs:    "https://spec.matrix.org/latest/client-server-api/#put_matrixclientv3roomsroomidsendeventtypetxnid",
		Fields: []Field{
			urlField("homeserver", "Homeserver URL", "", "https://matrix.example.org", true),
			text("room_id", "Room ID", "The internal id, like !abc:example.org (Room settings, Advanced). The account must have joined the room.", true),
			secretField("access_token", "Access token", "Of the account (a bot user is best) that posts.", true),
		},
		Check: func(cfg map[string]string) (string, string) {
			if r := cfg["room_id"]; len(r) < 3 || r[0] != '!' {
				return "room_id", "must be a room ID starting with !"
			}
			return "", ""
		},
		Build: func(in Input) ([]Request, error) {
			body := in.Msg.Text()
			formatted := "<b>" + html.EscapeString(in.Msg.Title) + "</b>"
			if in.Msg.Body != "" {
				formatted += "<br/>" + html.EscapeString(in.Msg.Body)
			}
			if in.Msg.Link != "" {
				formatted += "<br/><a href=\"" + html.EscapeString(in.Msg.Link) + "\">Open in gonzbd</a>"
			}
			b := map[string]any{"msgtype": "m.text", "body": body, "format": "org.matrix.custom.html", "formatted_body": formatted}
			u := joinURL(in.Cfg["homeserver"], "_matrix/client/v3/rooms", url.PathEscape(in.Cfg["room_id"]), "send/m.room.message", idemKey(in.Msg))
			return []Request{jsonReq("PUT", u, b, map[string]string{"Authorization": "Bearer " + in.Cfg["access_token"]})}, nil
		},
	})
}
