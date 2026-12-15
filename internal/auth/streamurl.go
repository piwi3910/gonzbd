package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Signed stream links (GONZBD-205). An external player cannot send a session cookie or a
// header, and a long-lived key in a URL ends up in the player's history, its logs and a
// proxy's. So a person who may stream a file gets a link that carries its own proof: an
// expiry and an HMAC-SHA256 over the job, the file and the expiry. The link opens exactly that
// file of that job, with GET or HEAD, until it expires, and nothing else. The secret behind
// the HMAC is stored with the settings; deleting it (or restarting with none) invalidates
// every link. The query parameter that holds the proof is "sig", which the log redaction
// masks, so a link never reaches a log.

const (
	settingStreamKey = "auth.stream_secret"
	// StreamLinkDefaultTTL is how long a link lasts when none is asked for: long enough for a film.
	StreamLinkDefaultTTL = 6 * time.Hour
	// StreamLinkMinTTL and StreamLinkMaxTTL bound what a caller may ask for.
	StreamLinkMinTTL = time.Minute
	StreamLinkMaxTTL = 24 * time.Hour
	streamSigDomain  = "gonzbd-stream-v1"
)

// StreamSigner makes and checks signed stream links.
type StreamSigner struct {
	key []byte
	now func() time.Time
}

// NewStreamSigner returns a signer with the given secret.
func NewStreamSigner(key []byte, now func() time.Time) *StreamSigner {
	if now == nil {
		now = time.Now
	}
	return &StreamSigner{key: key, now: now}
}

func (g *StreamSigner) mac(jobID, name string, exp int64) []byte {
	m := hmac.New(sha256.New, g.key)
	for _, p := range []string{streamSigDomain, jobID, name, strconv.FormatInt(exp, 10)} {
		m.Write([]byte(p))
		m.Write([]byte{0})
	}
	return m.Sum(nil)
}

// ClampTTL applies the default and the bounds to a requested lifetime.
func ClampTTL(ttl time.Duration) time.Duration {
	if ttl <= 0 {
		return StreamLinkDefaultTTL
	}
	return min(max(ttl, StreamLinkMinTTL), StreamLinkMaxTTL)
}

// Sign returns the expiry (unix seconds) and the signature of a link to file name of job jobID.
func (g *StreamSigner) Sign(jobID, name string, ttl time.Duration) (exp int64, sig string) {
	exp = g.now().Add(ClampTTL(ttl)).Unix()
	return exp, base64.RawURLEncoding.EncodeToString(g.mac(jobID, name, exp))
}

// Errors of Verify.
var (
	ErrLinkExpired = errors.New("the link has expired")
	ErrLinkInvalid = errors.New("the link is not valid")
)

// Verify checks a link's proof for file name of job jobID.
func (g *StreamSigner) Verify(jobID, name string, exp int64, sig string) error {
	got, err := base64.RawURLEncoding.DecodeString(sig)
	if err != nil || !hmac.Equal(got, g.mac(jobID, name, exp)) {
		return ErrLinkInvalid
	}
	if !g.now().Before(time.Unix(exp, 0)) {
		return ErrLinkExpired
	}
	return nil
}

// loadStreamSigner reads the signing secret, making one when there is none.
func (s *Service) loadStreamSigner() *StreamSigner {
	key := make([]byte, 32)
	if s.st != nil {
		var v string
		if err := s.st.Read().QueryRow(`SELECT value FROM settings WHERE key = ?`, settingStreamKey).Scan(&v); err == nil {
			if b, derr := hex.DecodeString(v); derr == nil && len(b) == 32 {
				return NewStreamSigner(b, s.now)
			}
		}
	}
	if _, err := rand.Read(key); err != nil {
		panic("auth: no randomness for the stream secret: " + err.Error())
	}
	if s.st != nil {
		err := s.st.Tx(context.Background(), func(tx *sql.Tx) error {
			_, err := tx.Exec(`INSERT INTO settings(key, value, updated_at) VALUES(?,?,?)
				ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
				settingStreamKey, hex.EncodeToString(key), s.now().UTC().Format(timeFormat))
			return err
		})
		if err != nil {
			s.log.Warn("auth: storing the stream link secret failed; links stop working at a restart", "err", err)
		}
	}
	return NewStreamSigner(key, s.now)
}

// StreamSigner is the signer of this service, for the endpoints that make links.
func (s *Service) StreamSigner() *StreamSigner { return s.signer }

// streamFileJob returns the job id of a path /api/v1/jobs/{id}/stream/file.
func streamFileJob(path string) (string, bool) {
	rest, ok := strings.CutPrefix(path, jobsPrefix)
	if !ok {
		return "", false
	}
	id, tail, ok := strings.Cut(rest, "/")
	return id, ok && id != "" && "/"+tail == StreamFileSuffix
}

// serveSignedStream lets a request with a valid signed link through to the stream endpoint,
// and refuses one with a bad or expired link. handled is false when the request carries no
// link, or is not for the file endpoint, so the ordinary credentials decide.
func (s *Service) serveSignedStream(w http.ResponseWriter, r *http.Request, next http.Handler, path string) (handled bool) {
	q := r.URL.Query()
	sig := q.Get("sig")
	if sig == "" {
		return false
	}
	id, ok := streamFileJob(path)
	if !ok {
		return false
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeError(w, http.StatusMethodNotAllowed, "a stream link allows GET and HEAD only")
		return true
	}
	exp, err := strconv.ParseInt(q.Get("exp"), 10, 64)
	if err == nil {
		err = s.signer.Verify(id, q.Get("name"), exp, sig)
	}
	if err != nil {
		if !errors.Is(err, ErrLinkExpired) {
			err = ErrLinkInvalid
		}
		writeError(w, http.StatusForbidden, err.Error())
		return true
	}
	next.ServeHTTP(w, r.WithContext(WithLevel(r.Context(), LevelStream)))
	return true
}
