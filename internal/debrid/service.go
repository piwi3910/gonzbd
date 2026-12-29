package debrid

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
)

// Service names a debrid service.
type Service string

// The supported services.
const (
	RealDebrid Service = "realdebrid"
	AllDebrid  Service = "alldebrid"
	Premiumize Service = "premiumize"
	TorBox     Service = "torbox"
)

// Services lists every supported service.
var Services = []Service{RealDebrid, AllDebrid, Premiumize, TorBox}

// Valid reports whether s is a supported service.
func (s Service) Valid() bool {
	for _, v := range Services {
		if v == s {
			return true
		}
	}
	return false
}

// Label is the service's name as its own site writes it.
func (s Service) Label() string {
	switch s {
	case RealDebrid:
		return "Real-Debrid"
	case AllDebrid:
		return "AllDebrid"
	case Premiumize:
		return "Premiumize"
	case TorBox:
		return "TorBox"
	}
	return string(s)
}

// Input is what a job sends to the service.
type Input struct {
	Kind    string // job.DebridMagnet, job.DebridTorrent or job.DebridLink
	Magnet  string // the magnet link
	Link    string // the hoster link
	Torrent []byte // the .torrent file
	Name    string // a name for the upload
}

// File is one file the service serves.
type File = job.DebridFile

// State is where an item is at the service.
type State string

// States of an item at the service.
const (
	StateQueued      State = "queued"      // waiting, converting a magnet, selecting files
	StateDownloading State = "downloading" // the service fetches or prepares it
	StateReady       State = "ready"       // the files can be downloaded
	StateFailed      State = "failed"
)

// Status is what the service reports about an item.
type Status struct {
	State   State
	Percent float64 // 0 to 100, while downloading
	Files   []File  // set when State is StateReady
	Message string  // why the item failed
}

// Added is the answer to adding an input.
type Added struct {
	// RemoteID is the item's id at the service; "" when there is nothing to poll (a hoster link the
	// service answered at once).
	RemoteID string
	// Ready, when non-nil, are the files already; the item needs no polling.
	Ready []File
}

// UserInfo is what a token's account looks like at the service.
type UserInfo struct {
	Username string
	Premium  bool
	Expires  time.Time // zero when the service does not say
}

// Client talks to one account at one service.
type Client interface {
	Service() Service
	// Verify checks the token and returns who it belongs to.
	Verify(ctx context.Context) (UserInfo, error)
	// Add sends the input to the service.
	Add(ctx context.Context, in Input) (Added, error)
	// Status polls an item added with Add. link says the item came from a hoster link.
	Status(ctx context.Context, remoteID string, link bool) (Status, error)
	// Resolve returns the download address of a file of an item. It may be called again after a
	// restart: addresses are not kept.
	Resolve(ctx context.Context, remoteID string, link bool, f File) (string, error)
	// Cached asks whether the service has the torrents of the given info hashes (lower-case hex)
	// already (GONZBD-293). Every hash is in the answer. A service without a cache check returns
	// ErrNoCacheCheck.
	Cached(ctx context.Context, hashes []string) (map[string]CacheState, error)
	// Delete removes an item Gonzo added; an item that is gone already is not an error.
	Delete(ctx context.Context, remoteID string, link bool) error
}

// Errors.
var (
	// ErrAuth means the service refused the token.
	ErrAuth = errors.New("the service refused the API token")
	// ErrNotFound means the service has no such item.
	ErrNotFound = errors.New("the service has no such item")
)

// APIError is an error answer of a service. Its text never holds the token.
type APIError struct {
	Service Service
	Status  int    // the HTTP status, 0 when the service answered 200 with an error
	Code    string // the service's error code or name
	Message string
	// Temporary says a later attempt may work: a rate limit or a failing service.
	Temporary  bool
	RetryAfter time.Duration
}

func (e *APIError) Error() string {
	msg := e.Message
	if msg == "" {
		msg = "request failed"
	}
	s := e.Service.Label() + ": " + msg
	if e.Code != "" {
		s += " (" + e.Code + ")"
	}
	if e.Status != 0 {
		s += fmt.Sprintf(" [HTTP %d]", e.Status)
	}
	return s
}

// Is makes errors.Is(err, ErrAuth) and ErrNotFound true for the matching answers.
func (e *APIError) Is(target error) bool {
	switch target {
	case ErrAuth:
		return e.Status == 401 || e.Status == 403 && e.Code != "PLAN_RESTRICTED_FEATURE" || e.Code == "AUTH_BAD_APIKEY" || e.Code == "AUTH_MISSING_APIKEY" || e.Code == "BAD_TOKEN" || e.Code == "NO_AUTH" || e.Code == "authentication_failed" || e.Code == "8"
	case ErrNotFound:
		return e.Status == 404 || e.Code == "7"
	}
	return false
}
