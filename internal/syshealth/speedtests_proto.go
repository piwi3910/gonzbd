package syshealth

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/outbound"
)

// Protocols a speed test can name (GONZBD-349). Usenet, http and remote have a test; debrid and torrent
// do not, because an honest figure needs a file or a swarm the user chose.
const (
	ProtocolUsenet  = "usenet"
	ProtocolHTTP    = "http"
	ProtocolRemote  = "remote"
	ProtocolDebrid  = "debrid"
	ProtocolTorrent = "torrent"
)

// Codes of what a speed test answers. The web app renders each in the user's language; the English text
// that goes with one is for the logs and the clients that read no code.
const (
	CodeNotSupported  = "speedtest_not_supported"
	CodeTargetNeeded  = "speedtest_target_required"
	CodeTargetInvalid = "speedtest_target_invalid"
	CodeNoSuchTarget  = "speedtest_no_such_target"
	CodeInvalid       = "speedtest_invalid"
	CodeBusy          = "speedtest_busy"
	CodeSlotsBusy     = "speedtest_slots_busy"
	CodeUnavailable   = "speedtest_unavailable"
	CodeConnectFailed = "speedtest_connect_failed"
	CodeNoArticles    = "speedtest_no_articles_downloaded"
	CodeFetchFailed   = "speedtest_fetch_failed"
	CodeHTTPStatus    = "speedtest_http_status"
	CodeEmpty         = "speedtest_empty"
	CodeNoFile        = "speedtest_no_file"
	CodeFailed        = "speedtest_failed"
	// Notes: a run that ended well but could measure only part of what it was asked to.
	NoteNoArticles = "speedtest_note_no_articles"
	NoteNoJob      = "speedtest_note_no_job"
	NoteNoURL      = "speedtest_note_no_url"
)

// Msg is a message with a code and its parameters. As an error it reads as its English text.
type Msg struct {
	Code   string
	Params map[string]any
	Text   string
}

func (m *Msg) Error() string { return m.Text }

// Errors a probe returns, for the code to be told from the text.
var (
	// ErrSlotsBusy means jobs hold every connection or transfer the protocol allows.
	ErrSlotsBusy = errors.New("syshealth: every connection of the protocol is in use")
	// ErrNoSuchTarget means the server or remote source does not exist.
	ErrNoSuchTarget = errors.New("syshealth: no such target")
	// ErrNoFile means the remote source holds no file to read.
	ErrNoFile = errors.New("syshealth: no file to read")
	// ErrBadAddress means the address is not one the protocol reads.
	ErrBadAddress = errors.New("syshealth: the address is not accepted")
)

// StatusError is a status code a server answered that is not a success.
type StatusError struct{ Status int }

func (e *StatusError) Error() string { return "the server answered " + strconv.Itoa(e.Status) }

// asMsg gives any error a code. An error that carries none answers speedtest_failed and passes no text.
func asMsg(err error) *Msg {
	var m *Msg
	var se *StatusError
	switch {
	case errors.As(err, &m):
		return m
	case errors.Is(err, ErrBusy):
		return &Msg{Code: CodeBusy, Text: err.Error()}
	case errors.Is(err, ErrNoSuchServer), errors.Is(err, ErrNoSuchTarget):
		return &Msg{Code: CodeNoSuchTarget, Text: err.Error()}
	case errors.Is(err, ErrSlotsBusy):
		return &Msg{Code: CodeSlotsBusy, Text: err.Error()}
	case errors.Is(err, ErrNoFile):
		return &Msg{Code: CodeNoFile, Text: err.Error()}
	case errors.Is(err, ErrBadAddress):
		return &Msg{Code: CodeTargetInvalid, Text: err.Error()}
	case errors.As(err, &se):
		return &Msg{Code: CodeHTTPStatus, Params: map[string]any{"status": se.Status}, Text: err.Error()}
	case err == nil:
		return &Msg{Code: CodeFailed}
	}
	return &Msg{Code: CodeFailed, Text: err.Error()}
}

// reasonOf names why a request failed, from the error alone; the text it came with is never passed on.
func reasonOf(err error) string {
	if errors.Is(err, outbound.ErrBlocked) {
		return "blocked_address"
	}
	return reasonText(err.Error())
}

// reasonText names what a failure text says.
func reasonText(msg string) string {
	m := strings.ToLower(msg)
	has := func(subs ...string) bool {
		for _, s := range subs {
			if strings.Contains(m, s) {
				return true
			}
		}
		return false
	}
	switch {
	case has("private, loopback and link-local"):
		return "blocked_address"
	case has("auth", "credential", "password", "481", "482", "401", "403", "unauthor", "forbidden"):
		return "auth_failed"
	case has("timeout", "timed out", "deadline"):
		return "timeout"
	case has("no such host", "lookup "):
		return "dns_failed"
	case has("refused"):
		return "connection_refused"
	case has("tls", "certificate", "x509"):
		return "tls_failed"
	case has("reset", "eof", "broken pipe", "closed"):
		return "connection_lost"
	}
	return "failed"
}

// normalize turns a request into the kind of test it asks for, or says why it cannot run.
func normalize(req Request) (Request, error) {
	req.Protocol = strings.ToLower(strings.TrimSpace(req.Protocol))
	req.Target = strings.TrimSpace(req.Target)
	if req.Protocol == "" {
		switch req.Kind {
		case KindServer:
			if req.ServerID == "" {
				return req, &Msg{Code: CodeTargetNeeded, Params: map[string]any{"protocol": ProtocolUsenet}, Text: "server_id is required for a server test"}
			}
			req.Protocol = ProtocolUsenet
			return req, nil // the older request: its result keeps the English texts
		case KindDisk, KindNetwork:
			return req, nil
		case KindHTTP:
			req.Protocol = ProtocolHTTP
		case KindRemote:
			req.Protocol = ProtocolRemote
		default:
			return req, &Msg{Code: CodeNotSupported, Params: map[string]any{"protocol": req.Kind}, Text: "kind must be server, disk, network, http or remote"}
		}
	}
	req.codesOnly = true
	need := func() error {
		if req.Target == "" {
			return &Msg{Code: CodeTargetNeeded, Params: map[string]any{"protocol": req.Protocol}, Text: "target is required for a " + req.Protocol + " test"}
		}
		return nil
	}
	switch req.Protocol {
	case ProtocolUsenet, "nzb":
		req.Protocol, req.Kind = ProtocolUsenet, KindServer
		if req.Target == "" {
			req.Target = req.ServerID
		}
		if err := need(); err != nil {
			return req, err
		}
		req.ServerID = req.Target
	case ProtocolHTTP:
		req.Kind = KindHTTP
		if err := need(); err != nil {
			return req, err
		}
		u, err := url.Parse(req.Target)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
			return req, &Msg{Code: CodeTargetInvalid, Params: map[string]any{"protocol": ProtocolHTTP}, Text: "target must be an http or https address"}
		}
	case ProtocolRemote:
		req.Kind = KindRemote
		if err := need(); err != nil {
			return req, err
		}
	default:
		return req, &Msg{Code: CodeNotSupported, Params: map[string]any{"protocol": req.Protocol}, Text: "there is no speed test for " + req.Protocol}
	}
	return req, nil
}

// targetID is the id a result names its target by: a server or a remote source, never an address.
func targetID(req Request) string {
	switch req.Kind {
	case KindServer:
		return req.ServerID
	case KindRemote:
		return req.Target
	}
	return ""
}

// probeTest runs the http or the remote test through the probe the app gave.
func (t *Tests) probeTest(ctx context.Context, req Request, probe func(context.Context, string, int64, time.Duration) (ProbeFigure, error)) (*ProbeFigure, error) {
	if probe == nil {
		return nil, &Msg{Code: CodeUnavailable, Params: map[string]any{"protocol": req.Protocol}, Text: "this test is not available"}
	}
	limit := time.Duration(probeSeconds) * time.Second
	if req.Seconds > 0 {
		limit = min(limit, time.Duration(req.Seconds)*time.Second)
	}
	fig, err := probe(ctx, req.Target, MaxProbeBytes, limit)
	if err != nil {
		if ctx.Err() != nil {
			return &fig, ctx.Err()
		}
		var m *Msg
		if errors.As(err, &m) {
			return &fig, err
		}
		a := asMsg(err)
		if a.Code == CodeFailed {
			a = &Msg{Code: CodeFetchFailed, Params: map[string]any{"reason": reasonOf(err)}}
		}
		if a.Params == nil {
			a.Params = map[string]any{}
		}
		a.Params["protocol"] = req.Protocol
		a.Text = "the " + req.Protocol + " test failed (" + a.Code + ")"
		return &fig, a
	}
	if fig.Bytes == 0 {
		return &fig, &Msg{Code: CodeEmpty, Params: map[string]any{"protocol": req.Protocol}, Text: "nothing was read"}
	}
	if fig.Seconds > 0 {
		fig.BytesPerSec = float64(fig.Bytes) / fig.Seconds
	}
	return &fig, nil
}
