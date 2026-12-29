package clientimport

import (
	"errors"
	"net/http"
)

// Problem is an error the HTTP layer answers with its status. Msg is the
// English fallback; Code and Params are what the web app renders in the
// user's language, so server-written text never bypasses i18n.
type Problem struct {
	Status int
	Code   string
	Params map[string]any
	Msg    string
	Err    error
}

func (p *Problem) Error() string { return p.Msg }
func (p *Problem) Unwrap() error { return p.Err }

// NewProblem returns a Problem.
func NewProblem(status int, code, msg string, params map[string]any) *Problem {
	return &Problem{Status: status, Code: code, Msg: msg, Params: params}
}

// Wrap answers err with status, keeping its text and its identity for
// errors.Is. An empty code leaves the response with the text alone.
func Wrap(err error, status int, code string) error {
	if err == nil {
		return nil
	}
	return &Problem{Status: status, Code: code, Msg: err.Error(), Err: err}
}

// Sentinels of the generic flow, each a Problem.
var (
	ErrUnknownClient     = NewProblem(http.StatusNotFound, "import.unknown_client", "this client cannot be imported from", nil)
	ErrUnknownToken      = NewProblem(http.StatusNotFound, "import.unknown_token", "the preview token is unknown or has expired; upload the file again", nil)
	ErrNoImport          = NewProblem(http.StatusNotFound, "import.no_import", "there is no import to roll back", nil)
	ErrNotLatest         = NewProblem(http.StatusConflict, "import.not_latest", "only the most recent import can be rolled back", nil)
	ErrAlreadyRolledBack = NewProblem(http.StatusConflict, "import.already_rolled_back", "this import was already rolled back", nil)
	ErrNoSnapshot        = NewProblem(http.StatusConflict, "import.no_snapshot", "the rollback copy of this import is no longer available", nil)
	// ErrBadChoice is the base of a rejected choice; use BadChoice.
	ErrBadChoice = NewProblem(http.StatusBadRequest, "import.bad_choice", "invalid choice", nil)
)

// BadChoice rejects a choice of the apply request.
func BadChoice(code, msg string, params map[string]any) error {
	return &Problem{Status: http.StatusBadRequest, Code: code, Msg: msg, Params: params, Err: ErrBadChoice}
}

// NotRecognised is what a Parser returns for a file that is not the client's
// file: nothing in it is quoted back.
func NotRecognised(client string) error {
	return NewProblem(http.StatusUnprocessableEntity, "import.not_recognised", "this does not look like a "+client+" file", map[string]any{"client": client})
}

// asProblem finds the Problem in err.
func asProblem(err error) (*Problem, bool) {
	var p *Problem
	if errors.As(err, &p) {
		return p, true
	}
	return nil, false
}
