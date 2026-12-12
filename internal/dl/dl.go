// Package dl holds the small contract shared by the download engine
// (internal/engine), server management (internal/servers), the NNTP pool
// (internal/nntp) and the event bus (internal/events). It has no logic, so
// those packages can be built and tested independently and wired in cmd.
package dl

import "context"

// Outcome classifies one article fetch for statistics and quota accounting.
type Outcome int

// Fetch outcomes.
const (
	OK      Outcome = iota // body received and decoded
	Missing                // the server definitively does not have the article (NNTP 430/423)
	Failed                 // transient or protocol failure; the article may succeed on retry
)

func (o Outcome) String() string {
	switch o {
	case OK:
		return "ok"
	case Missing:
		return "missing"
	default:
		return "failed"
	}
}

// Fetcher retrieves raw article bodies (dot-unstuffed, as nntp.Conn.Body
// returns them) from one Usenet server. Implementations are safe for
// concurrent use; nntp.Pool is the production implementation.
type Fetcher interface {
	Body(ctx context.Context, messageID string, dst []byte) ([]byte, error)
}

// BodyDecoder consumes an article body as it arrives from the server, so no
// fetcher has to hold a whole article (GONZBD-121).
type BodyDecoder interface {
	// Feed gets the next bytes of the raw body: dot-stuffed, CRLF lines,
	// ending with the line ".\r\n". It may modify raw in place and must not
	// keep it. It returns how many bytes it consumed; when done is true the
	// terminating line was among them and the rest of raw (the next reply) must
	// be left alone. Until then it consumes all of raw.
	Feed(raw []byte) (consumed int, done bool)
}

// StreamFetcher is a Fetcher that can hand an article to a BodyDecoder in
// pieces instead of returning it whole. BodyStream returns nil when the
// decoder saw the end of the article (whether or not it liked the content),
// and ErrArticleNotFound-style errors for replies that carry no body.
type StreamFetcher interface {
	Fetcher
	BodyStream(ctx context.Context, messageID string, d BodyDecoder) error
}

// Server is one eligible Usenet server as the engine sees it.
type Server struct {
	ID       string
	Name     string
	Priority int  // lower is tried first
	Fallback bool // fallback servers only get articles the primaries could not supply
	Slots    int  // concurrent requests worth issuing (connections × pipeline depth)
	Fetcher  Fetcher
}

// ServerSource returns the servers currently eligible for work — enabled and
// under quota — ordered by priority. The engine consults it for every
// assignment, so changes (disable, quota reached) apply without restarts.
type ServerSource interface {
	Eligible() []Server
}

// UsageSink receives per-article results for statistics and quota
// accounting. Record must be cheap and non-blocking: it is called once per
// article on the download path and must aggregate in memory.
type UsageSink interface {
	Record(serverID string, bytes int64, o Outcome)
}

// Publisher accepts state for live UI updates. Implementations coalesce by
// (topic, key) and flush at a fixed interval, so callers may publish often.
type Publisher interface {
	Publish(topic, key string, data any)
}
