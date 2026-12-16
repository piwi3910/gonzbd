// Package dl holds the small contract shared by the download engine
// (internal/engine), server management (internal/servers), the NNTP pool
// (internal/nntp) and the event bus (internal/events). It has no logic, so
// those packages can be built and tested independently and wired in cmd.
package dl

import (
	"context"
	"sync"
)

// Outcome classifies one article fetch for statistics and quota accounting.
type Outcome int

// Fetch outcomes.
const (
	OK      Outcome = iota // body received and decoded
	Missing                // the server definitively does not have the article (NNTP 430, 423, 451 or 411)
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

// ChunkSize is the size of a Chunk: what a connection reads at once, and the
// unit in which decoded article data travels to the file writers.
const ChunkSize = 192 << 10

// Chunk is a pooled buffer. A connection reads into one, the decoder decodes
// in place in it, and a decoder that keeps the decoded bytes takes the whole
// buffer over (OwnedDecoder), so the bytes are never copied between the
// socket and the writer.
type Chunk struct{ B []byte }

var chunkPool = sync.Pool{New: func() any { return &Chunk{B: make([]byte, ChunkSize)} }}

// GetChunk returns a Chunk with len(B) == ChunkSize and arbitrary contents.
func GetChunk() *Chunk { return chunkPool.Get().(*Chunk) }

// PutChunk gives a Chunk back. Its B must still be ChunkSize long.
func PutChunk(c *Chunk) {
	if len(c.B) == ChunkSize {
		chunkPool.Put(c)
	}
}

// OwnedDecoder is a BodyDecoder that can keep the buffer it decodes in.
type OwnedDecoder interface {
	BodyDecoder
	// FeedOwned is Feed for a raw that lies in c.B. When kept is true the
	// decoder holds decoded bytes in c.B and will own c, until it calls
	// PutChunk, once the caller has called Handoff. The caller first copies
	// out of c.B whatever it still needs (the bytes of raw after consumed),
	// since after Handoff c.B may be written by another goroutine.
	FeedOwned(raw []byte, c *Chunk) (consumed int, done, kept bool)
	// Handoff completes a FeedOwned that returned kept.
	Handoff()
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
	// RetentionDays is how many days back the server keeps articles; 0 means
	// unknown or unlimited. The engine does not ask a server for an article
	// posted before that (GONZBD-152).
	RetentionDays int
	// SkipPastRetention: never ask this server for an article older than
	// RetentionDays (GONZBD-180).
	SkipPastRetention bool
	// Required: while the server is unreachable no job downloads (GONZBD-179).
	// Optional: after repeated connection failures it is skipped for a back-off
	// period and nothing waits for it.
	Required, Optional bool
	// Group is the provider the entry belongs to, "" for none: an article one
	// member reported missing is not asked of the others.
	Group string
	// Held: the provider-hours tuner holds the server in a bad hour
	// (GONZBD-243). It is asked for an article only when every other server
	// has already failed to supply it, so it is never cut off from an article
	// nobody else has.
	Held    bool
	Fetcher Fetcher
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

// RecoverySink is an optional extension of UsageSink: Recovered is called
// when serverID delivered an article that at least one other server had
// reported missing. Like Record it must be cheap and non-blocking.
type RecoverySink interface {
	Recovered(serverID string)
}

// ReplySink is an optional extension of UsageSink: Reply is called with the
// error a server gave for an article (a 430 or 451 reply, a 502, a timeout)
// and the job that asked, so the replies can be summarised per server. It is
// called once per failed or missing article, must be cheap and non-blocking,
// and must never publish per article.
type ReplySink interface {
	Reply(serverID, jobID string, err error)
}

// ArticleSink is an optional extension of UsageSink for the measured success
// per server and article age (GONZBD-204). Article is called once per article
// outcome with the date the article was posted (unix seconds, 0 when the NZB
// gives none) and fill, which is true when at least one other server had
// already failed to supply the article. It must be cheap and non-blocking: it
// runs on the download path and aggregates in memory.
type ArticleSink interface {
	Article(serverID string, posted int64, o Outcome, fill bool)
}

// Ranker orders servers of the same priority tier and role by what they
// measured to deliver (GONZBD-204). Both methods are called on the routing path
// and must not block.
type Ranker interface {
	// Enabled reports whether automatic ranking is on.
	Enabled() bool
	// Score is the measured success rate (0..1) of serverID for articles
	// posted at the given time; ok is false while there is too little evidence
	// for the server's age band.
	Score(serverID string, posted int64) (rate float64, ok bool)
}

// Publisher accepts state for live UI updates. Implementations coalesce by
// (topic, key) and flush at a fixed interval, so callers may publish often.
type Publisher interface {
	Publish(topic, key string, data any)
}
