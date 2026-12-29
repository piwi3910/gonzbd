// Package job holds the job model, its state machine and its persistence.
package job

import (
	"errors"
	"time"
)

// State is a job's lifecycle state.
type State string

// Job states (spec section 5).
const (
	Submitted       State = "submitted"
	FetchingNZB     State = "fetching_nzb"
	Queued          State = "queued"
	Downloading     State = "downloading"
	Verifying       State = "verifying"
	Repairing       State = "repairing"
	Extracting      State = "extracting"
	Finalizing      State = "finalizing"
	Completed       State = "completed"
	Paused          State = "paused"
	WaitingForSpace State = "waiting_for_space"
	Failed          State = "failed"
	Cancelled       State = "cancelled"
)

// AllStates lists every state.
var AllStates = []State{
	Submitted, FetchingNZB, Queued, Downloading, Verifying, Repairing,
	Extracting, Finalizing, Completed, Paused, WaitingForSpace, Failed, Cancelled,
}

var transitions = map[State][]State{
	Submitted:       {FetchingNZB, Queued, Failed, Cancelled},
	FetchingNZB:     {Queued, Failed, Cancelled},
	Queued:          {Downloading, Paused, Cancelled, Failed},
	Downloading:     {Verifying, Finalizing, Paused, WaitingForSpace, Failed, Cancelled, Queued},
	Verifying:       {Repairing, Extracting, Finalizing, Failed, Cancelled, WaitingForSpace},
	Repairing:       {Extracting, Finalizing, Verifying, Failed, Cancelled, WaitingForSpace},
	Extracting:      {Finalizing, Failed, Cancelled, WaitingForSpace},
	Finalizing:      {Completed, Failed, WaitingForSpace},
	Paused:          {Queued, Downloading, Cancelled},
	WaitingForSpace: {Queued, Downloading, Verifying, Repairing, Extracting, Finalizing, Cancelled, Failed},
	Failed:          {Queued, Verifying, Repairing, Extracting},
}

// CanTransition reports whether from -> to is an allowed move.
func CanTransition(from, to State) bool {
	for _, t := range transitions[from] {
		if t == to {
			return true
		}
	}
	return false
}

// RequiresExplanation reports whether entering s needs a non-empty reason:
// failed and blocked (waiting_for_space) states must say why.
func RequiresExplanation(s State) bool {
	return s == Failed || s == WaitingForSpace
}

// Errors returned by Repo.
var (
	ErrNotFound            = errors.New("job: not found")
	ErrInvalidTransition   = errors.New("job: invalid state transition")
	ErrExplanationRequired = errors.New("job: explanation required for this state")
)

// Job is a download job.
type Job struct {
	ID          string
	Name        string
	Category    string
	Priority    int
	State       State
	Explanation string
	Password    string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Bytes       int64
	// OutputDir is the destination under the complete dir recorded at
	// submission from the job's category ("" = the complete dir itself).
	OutputDir string
	// PostProcess is the post-processing level (categories.PP*) recorded at
	// submission.
	PostProcess int
	// Source says where the NZB came from, secrets redacted ("" = uploaded).
	Source string
	// NZBHash identifies the NZB content (see intake.HashNZB); "" when not
	// known yet.
	NZBHash string
	// DirectUnpack overrides, for this job, whether it extracts finished
	// volumes while the rest downloads; nil follows the category and the
	// post-processing default.
	DirectUnpack *bool
	// NotifyOnCompletion says the job is listed as completed in the SABnzbd
	// history that Sonarr, Radarr and other clients poll. When false the job
	// stays out of that list (see Repo.SetNotify); jobs default to true.
	NotifyOnCompletion bool
	// PostDate is the newest post date among the NZB's files, unix seconds;
	// 0 when the NZB gives none. The propagation delay counts from it.
	PostDate int64
	// Archived says the job moved to the history archive (GONZBD-189).
	Archived bool
	// ViaAPI says another tool added the job through the SABnzbd API or the
	// native API (GONZBD-191); sorting leaves such jobs alone unless a sorter
	// opts in.
	ViaAPI bool
	// MarkedCompleted says the user marked this failed job completed by hand;
	// it did not finish downloading (GONZBD-189).
	MarkedCompleted bool
	// Reason is why a failed job failed, precisely (GONZBD-206); zero for a job
	// that did not fail. A cancelled job carries user.cancelled.
	Reason Reason
	// OwnerID is the user that added the job; owner.System (0) for a job no
	// person added (GONZBD-241). It is set from the actor of the context the job
	// is created with and never changes, except that a deleted user's jobs go to
	// the system.
	OwnerID int64
	// Kind is where the job's data comes from (GONZBD-223); jobs recorded before kinds existed
	// are nzb.
	Kind Kind
	// SpeedLimit caps the job's download speed in decoded bytes per second; 0 is
	// no limit (GONZBD-252). It holds under the global and category limits.
	SpeedLimit int64
}

// DefaultPostProcess is the post-processing level of a job that was given
// none: verify, repair, extract and clean up.
const DefaultPostProcess = 3

// NewJob is the input to Repo.Create.
type NewJob struct {
	Name     string
	Category string
	Password string
	Priority int
	Bytes    int64
	NZB      []byte // stored gzip-compressed

	OutputDir   string
	PostProcess *int // nil = DefaultPostProcess
	Source      string
	NZBHash     string
	// Kind is the source kind; the zero value is nzb.
	Kind Kind
	// HTTP is where a job of kind http downloads from (GONZBD-224); it is recorded in the same
	// transaction as the job.
	HTTP *HTTPSource
	// Debrid is where a job of kind debrid gets its files (GONZBD-227); it is recorded in the same
	// transaction as the job.
	Debrid *DebridSource
	// Remote is where a job of kind remote downloads from (GONZBD-226); it is recorded in the same
	// transaction as the job.
	Remote *RemoteSource
	// Torrent is what a job of kind torrent downloads (GONZBD-228); it is recorded in the same
	// transaction as the job.
	Torrent *TorrentSource
	// Route records the route a torrent took and why (GONZBD-293), in the same transaction as the job.
	Route *Route
	// ViaAPI records that another tool added the job through an API.
	ViaAPI bool
	// Client names the tool that added the job, as the history shows it
	// ("" when unknown). It is recorded in the same transaction as the job.
	Client string
	// Origin names the compatibility API that added the job (OriginSABnzbd, OriginQBittorrent), ""
	// for any other way in. It is recorded in the same transaction as the job (GONZBD-318).
	Origin string
	// StartPaused records the job as paused instead of queued, in the same
	// transaction, so it never starts before the user resumes it.
	StartPaused bool
	// Dup, when set, says the job duplicates another one: it is recorded with
	// the job and its action (pause, fail, backup) is applied in the same
	// transaction.
	Dup *Dup
	// ArchiveKey, when set, records which entry of which uploaded archive the
	// job is (see ByArchiveKey) in the same transaction.
	ArchiveKey string
	// ArchiveRefusals are NZBs of the same archive that were refused as
	// duplicates; they are recorded in the same transaction (see
	// ArchiveRefusal).
	ArchiveRefusals []ArchiveRefusal
}

// Transition is one recorded state change.
type Transition struct {
	From, To    State
	Explanation string
	At          time.Time
}

// ListFilter selects jobs for Repo.List and Repo.Count. Empty States means
// all; Limit <= 0 means no limit. Search matches a case-insensitive substring
// of the name, Category matches exactly, and NewestFirst orders by last
// update (history view) instead of queue position.
type ListFilter struct {
	States      []State
	Search      string
	Category    string
	NewestFirst bool
	Limit       int
	Offset      int
	// HideSilent leaves out completed jobs whose notify-on-completion flag is
	// off: the SABnzbd history lists jobs this way (GONZBD-158).
	HideSilent bool
	// Archived selects by the archive (GONZBD-189); the zero value does not
	// look at it.
	Archived ArchiveMode
	// Owner keeps the jobs of one owner (an admin's filter, GONZBD-241); nil
	// does not look at it. The Repo overrides it with the actor of a scoped
	// context, whatever the caller asked for.
	Owner *int64
	// Kinds keeps the jobs of these source kinds; empty does not look at it. The SABnzbd-compatible
	// API asks for nzb only (GONZBD-223).
	Kinds []Kind
}

// ArchiveMode says which side of the history archive a listing wants.
type ArchiveMode int

// Archive modes.
const (
	ArchiveAny  ArchiveMode = iota // archived and not
	ArchiveHide                    // only jobs in the history
	ArchiveOnly                    // only archived jobs
)
