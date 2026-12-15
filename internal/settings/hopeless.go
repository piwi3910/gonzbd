package settings

import (
	"context"
	"strconv"
)

// KeyFailHopeless is the setting that stops a job early when it can no longer
// be completed. It is SABnzbd's fail_hopeless_jobs (on by default).
const KeyFailHopeless = "fail_hopeless_jobs"

// FailHopelessJobs reports whether a job whose missing articles exceed what
// its PAR2 recovery can repair is failed at once instead of being downloaded
// to the end. On unless turned off.
func (st *Store) FailHopelessJobs(ctx context.Context) (bool, error) {
	v, ok, err := st.Get(ctx, KeyFailHopeless)
	if err != nil || !ok {
		return true, err
	}
	return v != "false", nil
}

// SetFailHopelessJobs stores the fail-hopeless-jobs switch.
func (st *Store) SetFailHopelessJobs(ctx context.Context, on bool) error {
	return st.Set(ctx, KeyFailHopeless, strconv.FormatBool(on))
}
