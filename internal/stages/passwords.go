package stages

import (
	"bytes"
	"context"
	"strings"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nzb"
)

// Password sources, in order of precedence.
const (
	SourceExplicit = "explicit" // the password given with the submission
	SourceName     = "name"     // "Name{{password}}"
	SourceMeta     = "meta"     // <meta type="password"> in the NZB
	SourceNone     = "none"
)

// ChoosePassword picks the archive password for a job: explicit input wins
// over the name convention, which wins over the NZB meta element. It returns
// the password and where it came from. nzbData may be nil (no NZB stored).
// Only the source is ever logged, never the password.
func ChoosePassword(j job.Job, nzbData []byte) (password, source string) {
	if j.Password != "" {
		return j.Password, SourceExplicit
	}
	if _, pw := job.SplitNamePassword(j.Name); pw != "" {
		return pw, SourceName
	}
	if len(nzbData) > 0 {
		if docs, err := nzb.Open("", bytes.NewReader(nzbData)); err == nil {
			for _, d := range docs {
				for _, pw := range d.Meta["password"] {
					if pw = strings.TrimSpace(pw); pw != "" {
						return pw, SourceMeta
					}
				}
			}
		}
	}
	return "", SourceNone
}

// jobPassword reads the stored NZB (only when needed) and applies
// ChoosePassword.
func (s *Set) jobPassword(ctx context.Context, j job.Job) (string, string) {
	if j.Password != "" {
		return j.Password, SourceExplicit
	}
	var data []byte
	if _, pw := job.SplitNamePassword(j.Name); pw == "" && s.o.Jobs != nil {
		data, _ = s.o.Jobs.NZB(ctx, j.ID)
	}
	return ChoosePassword(j, data)
}

// redact removes every occurrence of secret from b; a stage log must never
// carry the password even if a tool echoed it.
func redact(b []byte, secret string) []byte {
	if secret == "" {
		return b
	}
	return bytes.ReplaceAll(b, []byte(secret), []byte("***"))
}
