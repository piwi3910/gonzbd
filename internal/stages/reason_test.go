package stages

import (
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

// TestExtractFailureReasons fails when an unpack failure reaches the job
// without the precise reason code (GONZBD-206) or under the wrong coarse code.
func TestExtractFailureReasons(t *testing.T) {
	for _, tc := range []struct {
		worker string
		detail string
		want   job.ReasonCode
		coarse job.FailureCode
	}{
		{"password_required", "", job.ReasonPasswordMissing, job.CodePasswordRequired},
		{"wrong_password", "", job.ReasonPasswordWrong, job.CodePasswordRequired},
		{"missing_volume", "", job.ReasonVolumeMissing, job.CodeExtractFailed},
		{"corrupt", "crc", job.ReasonUnpackCRC, job.CodeExtractFailed},
		{"unsupported", "", job.ReasonUnsupported, job.CodeExtractFailed},
		{"limit", "", job.ReasonUnpackLimit, job.CodeExtractFailed},
		{"error", "write /x: no space left on device", job.ReasonUnpackDiskFull, job.CodeNoSpace},
		{"error", "boom", job.ReasonUnpackFailed, job.CodeExtractFailed},
	} {
		err := extractFailure("a.rar", tc.worker, tc.detail)
		r, ok := job.ReasonOf(err, "extract")
		if !ok || r.Code != tc.want {
			t.Errorf("%s/%q: reason = %v, %v; want %s", tc.worker, tc.detail, r, ok, tc.want)
		}
		if got := job.CodeOf(err, ""); got != tc.coarse {
			t.Errorf("%s/%q: coarse code = %s, want %s", tc.worker, tc.detail, got, tc.coarse)
		}
	}
}

func TestEncryptedOutcomeReasons(t *testing.T) {
	pol := Policy{EncryptedAction: "fail"}
	for _, tc := range []struct {
		wrong  bool
		tried  int
		want   job.ReasonCode
		coarse job.FailureCode // the code recorded before reasons existed stays
	}{
		{false, 0, job.ReasonPasswordMissing, job.CodeEncryptedNoPassword},
		{true, 0, job.ReasonPasswordWrong, job.CodePasswordRequired},
		{true, 3, job.ReasonEncrypted, job.CodeEncryptedNoPassword},
	} {
		err := encryptedOutcome(pol, "a.rar", tc.wrong, tc.tried)
		if r, ok := job.ReasonOf(err, "extract"); !ok || r.Code != tc.want {
			t.Errorf("wrong=%v tried=%d: reason = %v, %v; want %s", tc.wrong, tc.tried, r, ok, tc.want)
		}
		if got := job.CodeOf(err, ""); got != tc.coarse {
			t.Errorf("wrong=%v tried=%d: coarse code = %s, want %s", tc.wrong, tc.tried, got, tc.coarse)
		}
	}
}
