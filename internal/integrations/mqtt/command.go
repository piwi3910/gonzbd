package mqtt

import (
	"fmt"
	"strconv"
	"strings"
)

// maxPayload bounds a command payload; the longest valid one is a number of
// eight digits.
const maxPayload = 32

// Command is a validated command: the fields of the status change it makes
// (the body PUT /api/v1/status takes) and a line for the history.
type Command struct {
	Name   string
	Body   map[string]any
	Detail string
}

// ParseCommand validates the payload of a message on <base>/command/<name>. An
// error says what is wrong in words fit for the history; nothing changes then.
//
//	pause, resume   the payload PRESS (a button press)
//	downloads       PAUSE or RESUME (the switch)
//	limit           the speed limit in KiB/s (1 KiB is 1024 bytes), 0 for none
//	limit_percent   the speed limit as a share of the measured line speed, 1 to 100; 0 for none
func ParseCommand(name string, payload []byte) (Command, error) {
	if len(payload) > maxPayload {
		return Command{}, fmt.Errorf("the payload is longer than %d bytes", maxPayload)
	}
	p := strings.TrimSpace(string(payload))
	switch name {
	case "pause", "resume":
		if !strings.EqualFold(p, "PRESS") {
			return Command{}, fmt.Errorf("the payload of %s must be PRESS", name)
		}
		return Command{Name: name, Body: map[string]any{"downloads_paused": name == "pause"}, Detail: name}, nil
	case "downloads":
		switch strings.ToUpper(p) {
		case "PAUSE":
			return Command{Name: name, Body: map[string]any{"downloads_paused": true}, Detail: "pause"}, nil
		case "RESUME":
			return Command{Name: name, Body: map[string]any{"downloads_paused": false}, Detail: "resume"}, nil
		}
		return Command{}, fmt.Errorf("the payload of downloads must be PAUSE or RESUME")
	case "limit":
		n, err := wholeNumber(p, MaxLimitKiB)
		if err != nil {
			return Command{}, fmt.Errorf("the speed limit must be a whole number of KiB/s from 0 to %d: %w", MaxLimitKiB, err)
		}
		return Command{Name: name, Body: map[string]any{"bandwidth_limit": int64(n) * 1024}, Detail: "limit " + strconv.Itoa(n) + " KiB/s"}, nil
	case "limit_percent":
		n, err := wholeNumber(p, 100)
		if err != nil {
			return Command{}, fmt.Errorf("the speed limit share must be a whole number from 0 to 100: %w", err)
		}
		if n == 0 {
			return Command{Name: name, Body: map[string]any{"bandwidth_limit": 0}, Detail: "limit off"}, nil
		}
		return Command{Name: name, Body: map[string]any{"bandwidth_percent": n}, Detail: "limit " + strconv.Itoa(n) + "% of the line"}, nil
	}
	return Command{}, fmt.Errorf("unknown command %q", name)
}

// wholeNumber parses digits only: no sign, no decimals, no exponent.
func wholeNumber(s string, limit int) (int, error) {
	if s == "" || len(s) > 9 {
		return 0, fmt.Errorf("%q is not a number", s)
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("%q is not a number", s)
		}
	}
	n, _ := strconv.Atoi(s)
	if n > limit {
		return 0, fmt.Errorf("%d is above %d", n, limit)
	}
	return n, nil
}
