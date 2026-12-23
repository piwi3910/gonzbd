package sabapi

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

// sonarrDiskFull is the only fail_message Sonarr and Radarr compare for
// equality (Sabnzbd.cs: FailMessage.Equals("Unpacking failed, write error or
// disk is full?", StringComparison.InvariantCultureIgnoreCase)): such an item
// is a warning, not a failed download, so the release is neither blocklisted
// nor searched again.
const sonarrDiskFull = "Unpacking failed, write error or disk is full?"

var codeInBrackets = regexp.MustCompile(` \[([a-z_]+\.[a-z0-9_]+)\]$`)

// TestSabFailMessageReason fails when a failed job's SABnzbd history slot
// stops carrying a stable reason code and text: every reason of the closed
// set must come out as SABnzbd's wording followed by its code in brackets,
// except the disk-full reasons, which must be Sonarr's and Radarr's exact
// phrase so those apps do not mark the release failed.
func TestSabFailMessageReason(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()

	// The SABnzbd wording the apps and users know, per reason (SABnzbd 4.x:
	// postproc.py, newsunpack.py, nzb/object.py, urlgrabber.py).
	want := map[job.ReasonCode]string{
		job.ReasonArticlesMissing:  "Download failed - Not on your server(s) [download.articles_missing]",
		job.ReasonHealthCheck:      "Aborted, cannot be completed [download.health_check]",
		job.ReasonCannotComplete:   "Aborted, cannot be completed [download.cannot_complete]",
		job.ReasonRepairShort:      "Repair failed, not enough repair blocks (7 short) [repair.insufficient]",
		job.ReasonRepairFailed:     "Repairing failed [repair.failed]",
		job.ReasonPar2Invalid:      "Invalid par2 files or invalid PAR2 parameters, cannot verify or repair [repair.par2_invalid]",
		job.ReasonPasswordWrong:    "Unpacking failed, archive requires a password [unpack.password_wrong]",
		job.ReasonPasswordMissing:  "Unpacking failed, archive requires a password [unpack.password_missing]",
		job.ReasonEncrypted:        "Unpacking failed, archive requires a password [unpack.encrypted]",
		job.ReasonUnpackCRC:        "Unpacking failed, CRC error [unpack.crc]",
		job.ReasonUnwanted:         "Aborted, unwanted extension detected [unpack.unwanted_extension]",
		job.ReasonDuplicate:        "Duplicate NZB [intake.duplicate]",
		job.ReasonNZBEmpty:         "Empty NZB file [intake.nzb_empty]",
		job.ReasonNZBInvalid:       "Unusable NZB file [intake.nzb_invalid]",
		job.ReasonFetchFailed:      "URL Fetching failed [intake.fetch_failed]",
		job.ReasonInterrupted:      "Post-processing was aborted [system.interrupted]",
		job.ReasonPublishFailed:    "Failed to move files [publish.failed]",
		job.ReasonDownloadDiskFull: sonarrDiskFull,
		job.ReasonUnpackDiskFull:   sonarrDiskFull,
		job.ReasonPublishDiskFull:  sonarrDiskFull,
		job.ReasonPluginRefused:    "Failed by a plugin before publishing [publish.plugin_refused]",
		job.ReasonServerAuth:       "Download failed - server login refused [download.server_auth]",
		job.ReasonPastRetention:    "Download failed - older than the retention of your server(s) [download.past_retention]",
		job.ReasonUnpackNoFiles:    "Unpacking failed, the archives contain no files [unpack.no_files]",
		job.ReasonUnsupported:      "Unpacking failed, unsupported archive [unpack.unsupported]",
		job.ReasonVolumeMissing:    "Unpacking failed, unable to find a volume [unpack.volume_missing]",
		job.ReasonSorterFailed:     "Failed to move files, sorter failed [publish.sorter_failed]",
		job.ReasonPluginFailedJob:  "Failed by a plugin [plugin.job_failed]",
		job.ReasonServersDown:      "Download failed - servers unreachable [download.servers_unavailable]",
		job.ReasonNZBGaps:          "Download failed - the NZB is incomplete [download.nzb_gaps]",
		job.ReasonNZBTooLarge:      "URL Fetching failed; the NZB is too large [intake.nzb_too_large]",
		job.ReasonPluginEmptied:    "Failed by a plugin, nothing to publish [publish.plugin_emptied]",
		job.ReasonNothingToPublish: "Failed to move files, nothing to publish [publish.nothing]",
		job.ReasonUnpackLimit:      "Unpacking failed, archive exceeds the unpack limits [unpack.limit]",
		job.ReasonUnpackFailed:     "Unpacking failed [unpack.failed]",
		job.ReasonVerifyFailed:     "Verification failed [verify.failed]",
		job.ReasonChecksumMismatch: "Verification failed, the checksum does not match [download.checksum_mismatch]",
		job.ReasonDownloadFailed:   "Download failed [download.failed]",
		job.ReasonUnknown:          "Download failed [system.unknown]",
	}

	params := map[job.ReasonCode][]any{
		job.ReasonRepairShort:     {"bad", 12, "available", 5, "short", 7},
		job.ReasonDuplicate:       {"original", "Some.Show.S01E01"},
		job.ReasonArticlesMissing: {"missing", 3, "total", 100},
		job.ReasonCannotComplete:  {"missing", 8, "total", 100},
	}

	covered := map[job.ReasonCode]bool{}
	for _, code := range job.Reasons() {
		if code == job.ReasonCancelled {
			continue // a cancelled job leaves the history; it is not a failure
		}
		t.Run(string(code), func(t *testing.T) {
			j := h.mkJob("fail-"+strings.ReplaceAll(string(code), ".", "-"), "tv", job.Downloading)
			reason := job.NewReason(code, params[code]...)
			if err := h.jobs.FailReason(ctx, j.ID, reason, "recorded explanation"); err != nil {
				t.Fatal(err)
			}
			hist := decode[historyResp](t, h.call(vals("mode", "history", "start", "0", "limit", "0")))
			var got *historyItem
			for i := range hist.History.Slots {
				if hist.History.Slots[i].NzoID == nzoID(j.ID) {
					got = &hist.History.Slots[i]
				}
			}
			if got == nil {
				t.Fatalf("job missing from the history")
			}
			if got.Status != "Failed" {
				t.Errorf("status = %q, want Failed", got.Status)
			}
			if w, ok := want[code]; ok {
				covered[code] = true
				if got.FailMessage != w {
					t.Errorf("fail_message = %q, want %q", got.FailMessage, w)
				}
			}
			diskFull := got.FailMessage == sonarrDiskFull
			switch m := codeInBrackets.FindStringSubmatch(got.FailMessage); {
			case diskFull:
				if code != job.ReasonDownloadDiskFull && code != job.ReasonUnpackDiskFull && code != job.ReasonPublishDiskFull {
					t.Errorf("%s sends the disk-full phrase Sonarr and Radarr show as a warning", code)
				}
			case m == nil:
				t.Errorf("fail_message %q carries no [code]", got.FailMessage)
			case m[1] != string(code):
				t.Errorf("fail_message %q names %s, want %s", got.FailMessage, m[1], code)
			}
		})
	}
	for _, code := range job.Reasons() {
		if code != job.ReasonCancelled && !covered[code] {
			t.Errorf("reason %s has no expected fail_message in this test: add it", code)
		}
	}
}

// TestSabFailMessageLegacy keeps the explanation for a failed job whose row
// has no reason recorded.
func TestSabFailMessageLegacy(t *testing.T) {
	if got := failMessage(job.Job{Explanation: "old text"}); got != "old text" {
		t.Errorf("failMessage = %q", got)
	}
}
