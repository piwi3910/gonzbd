package job

import (
	"errors"
	"syscall"
)

// FailureCode is the stable machine code recorded with a failed job.
type FailureCode string

// The codes a stage records at the point of failure. FailureCodes lists them.
const (
	CodeFetchFailed        FailureCode = "fetch_failed"
	CodeArticlesMissing    FailureCode = "articles_missing"
	CodeVerifyFailed       FailureCode = "verify_failed"
	CodeRepairInsufficient FailureCode = "repair_insufficient"
	CodePasswordRequired   FailureCode = "password_required"
	CodeExtractFailed      FailureCode = "extract_failed"
	CodeNoSpace            FailureCode = "no_space"
	CodePublishFailed      FailureCode = "publish_failed"
	CodeInterrupted        FailureCode = "interrupted"
	CodePastRetention      FailureCode = "past_retention"
	CodeFailed             FailureCode = "failed"
)

// FailureCodes lists every code a job can be filtered by.
var FailureCodes = []FailureCode{
	CodeFetchFailed, CodeArticlesMissing, CodeVerifyFailed, CodeRepairInsufficient,
	CodePasswordRequired, CodeExtractFailed, CodeNoSpace, CodePublishFailed,
	CodeInterrupted, CodePastRetention, CodeFailed,
}

// Valid reports whether c is a known code.
func (c FailureCode) Valid() bool {
	for _, k := range FailureCodes {
		if k == c {
			return true
		}
	}
	return false
}

// FailureError carries the code of a failure through the error chain, so the
// code is decided where the failure happens and never read back from text.
type FailureError struct {
	Code FailureCode
	Err  error
}

func (e *FailureError) Error() string { return e.Err.Error() }
func (e *FailureError) Unwrap() error { return e.Err }

// WithCode tags err with a failure code; nil stays nil.
func WithCode(code FailureCode, err error) error {
	if err == nil {
		return nil
	}
	return &FailureError{Code: code, Err: err}
}

// CodeOf returns the code err was tagged with, or no_space for a full disk,
// or fallback when it carries neither.
func CodeOf(err error, fallback FailureCode) FailureCode {
	var fe *FailureError
	if errors.As(err, &fe) {
		return fe.Code
	}
	if errors.Is(err, syscall.ENOSPC) {
		return CodeNoSpace
	}
	return fallback
}
