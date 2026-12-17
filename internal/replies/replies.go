// Package replies keeps a bounded, aggregated summary of the replies a news
// server gave that were not a success: the NNTP reply code (or, for a failure
// of the connection itself, its class), the server's own text, and how often.
//
// It exists so that a server's complaints are visible: Giganews answering
// "451 0 <id>" for every article a takedown removed, a provider refusing
// logins with 502, a TLS or DNS failure. Nothing here is per article on the
// outside: the tracker holds at most MaxPerServer distinct replies per server
// and MaxJobs jobs, each count is a number, and callers (the API, the
// activity log) read aggregates.
package replies

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"log/slog"
	"net"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/redact"
)

// Kinds of reply.
const (
	// KindNotFound is 430, 423 or 411: the server does not have the article.
	KindNotFound = "not_found"
	// KindRemoved is 451: the provider took the article down.
	KindRemoved = "removed"
	// KindError is any other reply the server gave: 400, 502, 503, 48x ...
	KindError = "error"
	// KindConnection is a failure of the connection itself; Class says which.
	KindConnection = "connection"
)

// Bounds.
const (
	MaxPerServer = 32
	MaxJobs      = 64
	MaxText      = 200
	// erroringWindow and erroringMin: a server is erroring when it gave at
	// least erroringMin error or connection replies in the last erroringWindow.
	erroringWindow = 5 * time.Minute
	erroringMin    = 10
	// NoticeEvery is the most often one server's "started returning errors"
	// entry is made.
	NoticeEvery = 10 * time.Minute
)

// Reply is one distinct reply of a server and how often it came.
type Reply struct {
	Code  int    `json:"code"`
	Kind  string `json:"kind"`
	Class string `json:"class,omitempty"`
	// Text is the server's reply text, first line, trimmed and scrubbed of
	// credentials.
	Text string `json:"text"`
	// Sample is the request of the last error reply of this kind ("BODY
	// <id>"), scrubbed, so an error that follows one article can be told from
	// a random one. It is set for error replies only (not for 430 or 451).
	Sample     string    `json:"sample,omitempty"`
	CountHour  int64     `json:"count_hour"`
	CountTotal int64     `json:"count_total"`
	FirstSeen  time.Time `json:"first_seen"`
	LastSeen   time.Time `json:"last_seen"`
	LastJobID  string    `json:"last_job_id,omitempty"`
	// Endpoint is the id of the endpoint of the server that gave the reply;
	// empty for a server with a single address.
	Endpoint string `json:"endpoint,omitempty"`
}

// Classify reduces err to what the tracker stores: kind, NNTP code (0 for a
// connection failure), class for connection failures and the scrubbed text.
func Classify(err error) (kind string, code int, class, text string) {
	var ne *nntp.Error
	if errors.As(err, &ne) {
		code = ne.Code
		switch {
		case code == 451:
			kind = KindRemoved
		case nntp.IsNotFoundCode(code):
			kind = KindNotFound
		default:
			kind = KindError
		}
		return kind, code, "", Text(ne.Msg)
	}
	return KindConnection, 0, connClass(err), Text(err.Error())
}

func connClass(err error) string {
	var dns *net.DNSError
	var cert x509.UnknownAuthorityError
	var hostErr x509.HostnameError
	var certInvalid x509.CertificateInvalidError
	var rec tls.RecordHeaderError
	var nerr net.Error
	switch {
	case errors.As(err, &dns):
		return "dns"
	case errors.As(err, &cert), errors.As(err, &hostErr), errors.As(err, &certInvalid), errors.As(err, &rec),
		strings.Contains(err.Error(), "tls:"), strings.Contains(err.Error(), "x509:"):
		return "tls"
	case errors.Is(err, syscall.ECONNREFUSED):
		return "refused"
	case errors.Is(err, syscall.ECONNRESET), errors.Is(err, syscall.EPIPE):
		return "reset"
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		return "eof"
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &nerr) && nerr.Timeout():
		return "timeout"
	}
	return "other"
}

// Text is the first line of a reply text, scrubbed and cut to MaxText runes.
func Text(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	s = redact.String(s)
	if r := []rune(s); len(r) > MaxText {
		s = string(r[:MaxText]) + "..."
	}
	return s
}

type key struct {
	kind  string
	code  int
	class string
	// endpoint is the endpoint of the server that gave the reply, "" for a
	// server with one endpoint (GONZBD-247).
	endpoint string
}

// hourly counts events per minute for the last hour.
type hourly struct {
	n     [60]int64
	stamp [60]int64 // the minute (unix/60) the slot counts
}

func (h *hourly) add(now time.Time) {
	m := now.Unix() / 60
	i := int(m % 60)
	if h.stamp[i] != m {
		h.stamp[i], h.n[i] = m, 0
	}
	h.n[i]++
}

func (h *hourly) sum(now time.Time, minutes int64) int64 {
	m := now.Unix() / 60
	var t int64
	for i := range h.n {
		if h.stamp[i] > m-minutes && h.stamp[i] <= m {
			t += h.n[i]
		}
	}
	return t
}

type entry struct {
	key
	text        string
	sample      string
	total       int64
	first, last time.Time
	lastJob     string
	hour        hourly
}

func (e *entry) reply(now time.Time) Reply {
	return Reply{Code: e.code, Kind: e.kind, Class: e.class, Text: e.text, Sample: e.sample, CountHour: e.hour.sum(now, 60),
		CountTotal: e.total, FirstSeen: e.first, LastSeen: e.last, LastJobID: e.lastJob, Endpoint: e.endpoint}
}

type server struct {
	entries map[key]*entry
	errs    hourly // error and connection replies, for the erroring state
	// erroring is the state last reported by Transitions; noticed is when the
	// "started" entry was made.
	erroring bool
	noticed  time.Time
}

type jobKey struct{ job, server string }

// Tracker aggregates replies. It is safe for concurrent use; Record takes one
// short lock and allocates only for a reply it has not seen before.
type Tracker struct {
	mu      sync.Mutex
	now     func() time.Time
	log     *slog.Logger
	servers map[string]*server
	jobs    map[jobKey]map[key]*entry
	jobList []string // job ids, oldest first, for eviction
	jobSeen map[string]bool
}

// New returns a Tracker; log may be nil.
func New(log *slog.Logger) *Tracker {
	return &Tracker{now: time.Now, log: log, servers: map[string]*server{}, jobs: map[jobKey]map[key]*entry{}, jobSeen: map[string]bool{}}
}

// SetClock replaces the clock (tests).
func (t *Tracker) SetClock(now func() time.Time) { t.now = now }

// Record counts one reply err of server serverID while working for jobID.
// A nil err is ignored. The endpoint of the server that gave the reply is
// taken from err when it carries one (nntp.EndpointError).
func (t *Tracker) Record(serverID, jobID string, err error) {
	if err == nil || serverID == "" {
		return
	}
	kind, code, class, text := Classify(err)
	sample := sampleOf(err, kind)
	k := key{kind: kind, code: code, class: class, endpoint: nntp.EndpointOf(err)}
	now := t.now()
	t.mu.Lock()
	s := t.servers[serverID]
	if s == nil {
		s = &server{entries: map[key]*entry{}}
		t.servers[serverID] = s
	}
	e := s.entries[k]
	fresh := e == nil
	if fresh {
		if len(s.entries) >= MaxPerServer {
			t.evictLocked(s)
		}
		e = &entry{key: k, first: now}
		s.entries[k] = e
	}
	bump(e, now, text, jobID)
	e.sample = sample
	if kind == KindError || kind == KindConnection {
		s.errs.add(now)
	}
	if jobID != "" {
		t.recordJobLocked(serverID, jobID, k, now, text, sample)
	}
	t.mu.Unlock()
	if kind == KindError && t.log != nil {
		// Per reply, so at debug only: which request drew the error.
		t.log.Debug("server error reply", "server", serverID, "code", code, "text", text, "request", sample, "job", jobID)
	}
	if fresh && t.log != nil {
		// The first time a server gives this reply: aggregated by nature (one
		// line per distinct reply, not per article), and in the diagnostics.
		t.log.Info("server reply", "server", serverID, "kind", kind, "code", code, "class", class, "text", text, "job", jobID)
	}
}

// sampleOf is the request that drew an error reply, "BODY <id>", scrubbed; ""
// when err names none or is not an error reply.
func sampleOf(err error, kind string) string {
	var ne *nntp.Error
	if kind != KindError || !errors.As(err, &ne) || ne.Cmd == "" {
		return ""
	}
	return Text(ne.Cmd + " <" + ne.ID + ">")
}

func bump(e *entry, now time.Time, text, jobID string) {
	e.total++
	e.last = now
	e.text = text
	if jobID != "" {
		e.lastJob = jobID
	}
	e.hour.add(now)
}

func (t *Tracker) evictLocked(s *server) {
	var old *entry
	for _, e := range s.entries {
		if old == nil || e.last.Before(old.last) {
			old = e
		}
	}
	if old != nil {
		delete(s.entries, old.key)
	}
}

func (t *Tracker) recordJobLocked(serverID, jobID string, k key, now time.Time, text, sample string) {
	if !t.jobSeen[jobID] {
		t.jobSeen[jobID] = true
		t.jobList = append(t.jobList, jobID)
		if len(t.jobList) > MaxJobs {
			old := t.jobList[0]
			t.jobList = t.jobList[1:]
			delete(t.jobSeen, old)
			for jk := range t.jobs {
				if jk.job == old {
					delete(t.jobs, jk)
				}
			}
		}
	}
	jk := jobKey{jobID, serverID}
	m := t.jobs[jk]
	if m == nil {
		m = map[key]*entry{}
		t.jobs[jk] = m
	}
	e := m[k]
	if e == nil {
		if len(m) >= MaxPerServer {
			return
		}
		e = &entry{key: k, first: now}
		m[k] = e
	}
	bump(e, now, text, jobID)
	e.sample = sample
}

func sorted(es []*entry, now time.Time) []Reply {
	out := make([]Reply, 0, len(es))
	for _, e := range es {
		out = append(out, e.reply(now))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CountHour != out[j].CountHour {
			return out[i].CountHour > out[j].CountHour
		}
		if out[i].CountTotal != out[j].CountTotal {
			return out[i].CountTotal > out[j].CountTotal
		}
		return out[i].Code < out[j].Code
	})
	return out
}

// Server returns the replies of a server, the most frequent in the last hour
// first; never nil.
func (t *Tracker) Server(serverID string) []Reply {
	now := t.now()
	t.mu.Lock()
	defer t.mu.Unlock()
	s := t.servers[serverID]
	if s == nil {
		return []Reply{}
	}
	es := make([]*entry, 0, len(s.entries))
	for _, e := range s.entries {
		es = append(es, e)
	}
	return sorted(es, now)
}

// Job returns, per server id, the replies seen while working for the job.
func (t *Tracker) Job(jobID string) map[string][]Reply {
	now := t.now()
	t.mu.Lock()
	defer t.mu.Unlock()
	out := map[string][]Reply{}
	for jk, m := range t.jobs {
		if jk.job != jobID {
			continue
		}
		es := make([]*entry, 0, len(m))
		for _, e := range m {
			es = append(es, e)
		}
		out[jk.server] = sorted(es, now)
	}
	return out
}

// Erroring reports whether the server gave at least erroringMin error or
// connection replies in the last five minutes, and how many in the last hour.
func (t *Tracker) Erroring(serverID string) (erroring bool, lastHour int64) {
	now := t.now()
	t.mu.Lock()
	defer t.mu.Unlock()
	s := t.servers[serverID]
	if s == nil {
		return false, 0
	}
	return s.errs.sum(now, int64(erroringWindow/time.Minute)) >= erroringMin, s.errs.sum(now, 60)
}

// TopError describes the most frequent error or connection reply of the last
// hour of a server ("502 too many connections"), "" when there is none. The
// tuner names it in a back-off.
func (t *Tracker) TopError(serverID string) string {
	var best *Reply
	for _, r := range t.Server(serverID) {
		if (r.Kind == KindError || r.Kind == KindConnection) && r.CountHour > 0 {
			best = &r
			break
		}
	}
	if best == nil {
		return ""
	}
	return Describe(*best)
}

// Describe is "502 too many connections" or "timeout: i/o timeout".
func Describe(r Reply) string {
	head := r.Class
	if r.Code != 0 {
		head = itoa(r.Code)
	}
	if r.Text == "" {
		return head
	}
	return head + " " + r.Text
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for ; n > 0; n /= 10 {
		i--
		b[i] = byte('0' + n%10)
	}
	return string(b[i:])
}

// Transition is a change of a server's erroring state to announce.
type Transition struct {
	ServerID string
	// Started is true when the server began returning errors, false when it
	// stopped. Top is the most frequent error of the hour, Count the errors of
	// the last five minutes.
	Started bool
	Top     string
	Count   int64
}

// Transitions compares every server with the state last reported and returns
// the changes to announce. "Started" is announced at most once per NoticeEvery
// per server; "stopped" only follows an announced start. Call it from a
// poller; it is cheap.
func (t *Tracker) Transitions() []Transition {
	now := t.now()
	t.mu.Lock()
	var out []Transition
	for id, s := range t.servers {
		n := s.errs.sum(now, int64(erroringWindow/time.Minute))
		switch {
		case n >= erroringMin && !s.erroring:
			s.erroring = true
			if s.noticed.IsZero() || now.Sub(s.noticed) >= NoticeEvery {
				s.noticed = now
				out = append(out, Transition{ServerID: id, Started: true, Count: n})
			} else {
				s.erroring = false // announced recently: look again next time
			}
		case n == 0 && s.erroring:
			s.erroring = false
			out = append(out, Transition{ServerID: id, Count: 0})
		}
	}
	t.mu.Unlock()
	for i := range out {
		if out[i].Started {
			out[i].Top = t.TopError(out[i].ServerID)
		}
	}
	return out
}
