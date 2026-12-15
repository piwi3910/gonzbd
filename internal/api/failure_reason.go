package api

import "github.com/piwi3910/gonzbd/internal/job"

// reasonDTO is the precise reason a job failed (GONZBD-206): a stable code
// from the closed set in docs/troubleshooting.md, its parameters and the
// English text. A client switches on code; the GUI translates by code and
// params and falls back to text.
type reasonDTO struct {
	Code   string         `json:"code"`
	Params map[string]any `json:"params"`
	Text   string         `json:"text"`
}

func toReasonDTO(r job.Reason) *reasonDTO {
	if r.Zero() {
		return nil
	}
	p := map[string]any(r.Params)
	if p == nil {
		p = map[string]any{}
	}
	return &reasonDTO{Code: string(r.Code), Params: p, Text: r.Text()}
}
