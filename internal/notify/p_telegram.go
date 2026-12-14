package notify

import "html"

func init() {
	register(&Provider{
		Kind: "telegram", Label: "Telegram", Group: GroupChat,
		Summary: "Telegram bot message",
		Docs:    "https://core.telegram.org/bots/api#sendmessage",
		Base:    "https://api.telegram.org",
		Fields: []Field{
			secretField("bot_token", "Bot token", "From @BotFather.", true),
			text("chat_id", "Chat ID", "A user, group or channel id, or @channelname. The bot must be a member.", true),
			numberField("thread_id", "Topic (thread) ID", "Optional: a topic of a forum group.", false),
			selectField("silent", "Notification sound", "", "on", Option{"on", "Normal"}, Option{"off", "Silent"}),
		},
		Build: func(in Input) ([]Request, error) {
			t := "<b>" + html.EscapeString(in.Msg.Title) + "</b>"
			if in.Msg.Body != "" {
				t += "\n" + html.EscapeString(clip(in.Msg.Body, 3500))
			}
			if in.Msg.Link != "" {
				t += "\n<a href=\"" + html.EscapeString(in.Msg.Link) + "\">Open in gonzbd</a>"
			}
			body := map[string]any{
				"chat_id": in.Cfg["chat_id"], "text": t, "parse_mode": "HTML",
				"disable_web_page_preview": true, "disable_notification": in.Cfg["silent"] == "off",
			}
			if th := in.Cfg["thread_id"]; th != "" {
				body["message_thread_id"] = th
			}
			return []Request{jsonReq("POST", joinURL(in.Base, "bot"+in.Cfg["bot_token"], "sendMessage"), body, nil)}, nil
		},
	})
}
