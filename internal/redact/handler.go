package redact

import (
	"context"
	"io"
	"log/slog"
	"strings"
)

// Log formats.
const (
	FormatJSON = "json"
	FormatText = "text"
)

// NewHandler returns a slog handler writing to w as JSON, or as text when
// format is "text", with ReplaceAttr applied to every attribute and the
// message scrubbed too. level filters records.
func NewHandler(w io.Writer, format string, level slog.Leveler) slog.Handler {
	o := &slog.HandlerOptions{Level: level, ReplaceAttr: ReplaceAttr}
	var h slog.Handler
	if strings.EqualFold(format, FormatText) {
		h = slog.NewTextHandler(w, o)
	} else {
		h = slog.NewJSONHandler(w, o)
	}
	return &messageHandler{h}
}

// messageHandler scrubs the record message, which ReplaceAttr never sees.
type messageHandler struct{ slog.Handler }

func (m *messageHandler) Handle(ctx context.Context, r slog.Record) error {
	r.Message = String(r.Message)
	return m.Handler.Handle(ctx, r)
}

func (m *messageHandler) WithAttrs(a []slog.Attr) slog.Handler {
	return &messageHandler{m.Handler.WithAttrs(a)}
}

func (m *messageHandler) WithGroup(n string) slog.Handler {
	return &messageHandler{m.Handler.WithGroup(n)}
}
