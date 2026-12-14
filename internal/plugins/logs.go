package plugins

import (
	"context"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/redact"
)

// Log bounds. A plugin's log is a ring in memory; the activity log gets the
// warnings and errors, at most one entry in logActivityEvery per plugin.
const (
	LogLines         = 200
	MaxLogLine       = 500
	logRate          = 10.0 // lines per second
	logBurst         = 30.0
	logActivityEvery = 30 * time.Second
)

// LogEntry is one line of a plugin's log.
type LogEntry struct {
	At    time.Time `json:"at"`
	Level string    `json:"level"`
	Msg   string    `json:"msg"`
	// Source is "plugin" for what the plugin wrote and "host" for what gonzbd
	// recorded about it (a failure, a refused call, an auto-disable).
	Source string `json:"source"`
}

// pluginLog is the rate-limited log of one plugin.
type pluginLog struct {
	id string

	mu      sync.Mutex
	ring    []LogEntry
	tokens  float64
	last    time.Time
	dropped int
	lastAct time.Time
}

func newPluginLog(id string) *pluginLog {
	return &pluginLog{id: id, tokens: logBurst}
}

func clipLine(s string) string {
	s = redact.String(strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == '\t' {
			return ' '
		}
		if r < ' ' || r == 0x7f {
			return -1
		}
		return r
	}, s))
	if utf8.RuneCountInString(s) > MaxLogLine {
		s = string([]rune(s)[:MaxLogLine-3]) + "..."
	}
	return s
}

// add records a line the plugin wrote (fromPlugin) or the host wrote about it.
// A plugin's lines are rate limited: past the burst they are dropped and
// counted, and the count is logged when lines flow again. It reports whether
// the line was kept.
func (l *pluginLog) add(m *Manager, level, msg string, fromPlugin bool) bool {
	now := time.Now()
	msg = clipLine(msg)
	l.mu.Lock()
	if fromPlugin {
		l.tokens = min(logBurst, l.tokens+now.Sub(l.last).Seconds()*logRate)
		l.last = now
		if l.tokens < 1 {
			l.dropped++
			l.mu.Unlock()
			return false
		}
		l.tokens--
		if l.dropped > 0 {
			l.push(LogEntry{At: now, Level: "warn", Msg: strconv.Itoa(l.dropped) + " log lines were dropped: the plugin writes more than 10 lines a second", Source: "host"})
			l.dropped = 0
		}
	}
	src := "host"
	if fromPlugin {
		src = "plugin"
	}
	l.push(LogEntry{At: now, Level: level, Msg: msg, Source: src})
	note := (level == "warn" || level == "error") && now.Sub(l.lastAct) >= logActivityEvery
	if note {
		l.lastAct = now
	}
	l.mu.Unlock()

	if m != nil {
		lv := map[string]slog.Level{"debug": slog.LevelDebug, "info": slog.LevelInfo, "warn": slog.LevelWarn, "error": slog.LevelError}[level]
		m.log.Log(context.Background(), lv, "plugin: "+msg, "plugin", l.id, "source", src)
		if note {
			al := activity.LevelWarn
			if level == "error" {
				al = activity.LevelError
			}
			m.activity(activity.Event{Type: "plugin." + level, Source: activity.SourcePlugin, Level: al,
				Title: "Plugin " + l.id + ": " + clip(msg, 120), Detail: msg, TargetType: "plugin", TargetID: l.id})
		}
	}
	return true
}

func (l *pluginLog) push(e LogEntry) {
	if len(l.ring) >= LogLines {
		copy(l.ring, l.ring[1:])
		l.ring = l.ring[:len(l.ring)-1]
	}
	l.ring = append(l.ring, e)
}

// entries returns the log, oldest first.
func (l *pluginLog) entries() []LogEntry {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]LogEntry, len(l.ring))
	copy(out, l.ring)
	return out
}

func clip(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n-3]) + "..."
}

// scrub removes credentials from text a plugin may see or the log keeps.
func scrub(s string) string { return clip(redact.String(s), 300) }
