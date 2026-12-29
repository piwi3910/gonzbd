package job

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"syscall"
)

// ReasonCode is the precise, stable reason a job failed (GONZBD-206). It
// refines the coarse FailureCode: every reason belongs to exactly one failure
// code, and the set is closed. A client may switch on a reason code; a new one
// is only ever added, never renamed or removed (GONZBD-ADR-18).
type ReasonCode string

// The reason codes. Reasons lists them; docs/troubleshooting.md explains each.
const (
	ReasonFetchFailed      ReasonCode = "intake.fetch_failed"
	ReasonNZBInvalid       ReasonCode = "intake.nzb_invalid"
	ReasonNZBEmpty         ReasonCode = "intake.nzb_empty"
	ReasonNZBTooLarge      ReasonCode = "intake.nzb_too_large"
	ReasonDuplicate        ReasonCode = "intake.duplicate"
	ReasonArticlesMissing  ReasonCode = "download.articles_missing"
	ReasonHealthCheck      ReasonCode = "download.health_check"
	ReasonCannotComplete   ReasonCode = "download.cannot_complete"
	ReasonNZBGaps          ReasonCode = "download.nzb_gaps"
	ReasonPastRetention    ReasonCode = "download.past_retention"
	ReasonServerAuth       ReasonCode = "download.server_auth"
	ReasonServersDown      ReasonCode = "download.servers_unavailable"
	ReasonDownloadDiskFull ReasonCode = "download.disk_full"
	ReasonDownloadFailed   ReasonCode = "download.failed"
	ReasonChecksumMismatch ReasonCode = "download.checksum_mismatch"
	ReasonVerifyFailed     ReasonCode = "verify.failed"
	ReasonRepairShort      ReasonCode = "repair.insufficient"
	ReasonRepairFailed     ReasonCode = "repair.failed"
	ReasonPar2Invalid      ReasonCode = "repair.par2_invalid"
	ReasonPasswordWrong    ReasonCode = "unpack.password_wrong"
	ReasonPasswordMissing  ReasonCode = "unpack.password_missing"
	ReasonEncrypted        ReasonCode = "unpack.encrypted"
	ReasonUnpackCRC        ReasonCode = "unpack.crc"
	ReasonVolumeMissing    ReasonCode = "unpack.volume_missing"
	ReasonUnsupported      ReasonCode = "unpack.unsupported"
	ReasonUnpackLimit      ReasonCode = "unpack.limit"
	ReasonUnpackNoFiles    ReasonCode = "unpack.no_files"
	ReasonUnpackDiskFull   ReasonCode = "unpack.disk_full"
	ReasonUnwanted         ReasonCode = "unpack.unwanted_extension"
	ReasonUnpackFailed     ReasonCode = "unpack.failed"
	ReasonNothingToPublish ReasonCode = "publish.nothing"
	ReasonPluginRefused    ReasonCode = "publish.plugin_refused"
	ReasonPluginEmptied    ReasonCode = "publish.plugin_emptied"
	ReasonSorterFailed     ReasonCode = "publish.sorter_failed"
	ReasonPublishDiskFull  ReasonCode = "publish.disk_full"
	ReasonPublishFailed    ReasonCode = "publish.failed"
	ReasonPluginFailedJob  ReasonCode = "plugin.job_failed"
	ReasonInterrupted      ReasonCode = "system.interrupted"
	ReasonUnknown          ReasonCode = "system.unknown"
	// ReasonCancelled is recorded on a cancelled job; it is not a failure.
	ReasonCancelled ReasonCode = "user.cancelled"
)

// ReasonStartPaused is not a failure: it is recorded on a job added paused (the submission or the
// instance default asked for it) for as long as it stays paused, and any transition clears it. It is
// outside Reasons.
const ReasonStartPaused ReasonCode = "start_paused"

// startPausedCode is the reason_code a job recorded as paused at intake carries.
func startPausedCode(startPaused bool) string {
	if startPaused {
		return string(ReasonStartPaused)
	}
	return ""
}

// diskFullSab is the one message Sonarr and Radarr compare for equality: a
// failed history item with exactly this message is shown as a warning and is
// neither blocklisted nor searched again. Every disk-full reason sends it as
// it is (no code in brackets), so a full disk of ours never costs a good
// release its place on the blocklist.
const diskFullSab = "Unpacking failed, write error or disk is full?"

// reasonDef describes one reason: the coarse failure code it belongs to, the
// English text of the native API and the GUI fallback, and the text of the
// SABnzbd history fail_message (SABnzbd's own wording where it has one).
type reasonDef struct {
	code    ReasonCode
	failure FailureCode
	text    string // {name} marks a parameter
	sab     string // SABnzbd fail_message without the code
	noCode  bool   // send sab as it is, without " [code]"
}

var reasonDefs = []reasonDef{
	{ReasonFetchFailed, CodeFetchFailed, "The NZB could not be fetched from its URL", "URL Fetching failed", false},
	{ReasonNZBInvalid, CodeFetchFailed, "The NZB is not valid or uses something Gonzo does not support", "Unusable NZB file", false},
	{ReasonNZBEmpty, CodeFetchFailed, "The NZB lists no files", "Empty NZB file", false},
	{ReasonNZBTooLarge, CodeFetchFailed, "The NZB is larger than the size limit", "URL Fetching failed; the NZB is too large", false},
	{ReasonDuplicate, CodeFailed, "A download with the same content or name exists: {original}", "Duplicate NZB", false},
	{ReasonArticlesMissing, CodeArticlesMissing, "{missing} of {total} articles are missing on every server and no recovery data covers them", "Download failed - Not on your server(s)", false},
	{ReasonHealthCheck, CodeArticlesMissing, "The health check before the download found only about {percent}% of the articles on the servers", "Aborted, cannot be completed", false},
	{ReasonCannotComplete, CodeArticlesMissing, "{missing} of {total} articles are missing on every server and the job cannot be completed, so it was stopped early", "Aborted, cannot be completed", false},
	{ReasonNZBGaps, CodeArticlesMissing, "The NZB lacks articles or files are shorter than declared, so the output would have holes", "Download failed - the NZB is incomplete", false},
	{ReasonPastRetention, CodePastRetention, "The release is older than the retention of every server", "Download failed - older than the retention of your server(s)", false},
	{ReasonServerAuth, CodeArticlesMissing, "A server refused the login, so articles could not be fetched: {servers}", "Download failed - server login refused", false},
	{ReasonServersDown, CodeArticlesMissing, "Servers were unreachable, so articles could not be fetched: {servers}", "Download failed - servers unreachable", false},
	{ReasonDownloadDiskFull, CodeNoSpace, "The disk is full or cannot be written while downloading", diskFullSab, true},
	{ReasonDownloadFailed, CodeFailed, "The download stopped with an error", "Download failed", false},
	{ReasonChecksumMismatch, CodeVerifyFailed, "The downloaded file does not match its checksum, so nothing was published", "Verification failed, the checksum does not match", false},
	{ReasonVerifyFailed, CodeVerifyFailed, "Verifying the downloaded files failed", "Verification failed", false},
	{ReasonRepairShort, CodeRepairInsufficient, "{bad} blocks are damaged or missing but only {available} recovery blocks exist", "Repair failed, not enough repair blocks ({short} short)", false},
	{ReasonRepairFailed, CodeRepairInsufficient, "PAR2 repair failed", "Repairing failed", false},
	{ReasonPar2Invalid, CodeVerifyFailed, "The PAR2 files are invalid, so the files cannot be verified or repaired", "Invalid par2 files or invalid PAR2 parameters, cannot verify or repair", false},
	{ReasonPasswordWrong, CodePasswordRequired, "The archive password is wrong", "Unpacking failed, archive requires a password", false},
	{ReasonPasswordMissing, CodePasswordRequired, "The archive needs a password", "Unpacking failed, archive requires a password", false},
	{ReasonEncrypted, CodeEncryptedNoPassword, "The archive is encrypted and no known password opens it", "Unpacking failed, archive requires a password", false},
	{ReasonUnpackCRC, CodeExtractFailed, "The archive is damaged (checksum error)", "Unpacking failed, CRC error", false},
	{ReasonVolumeMissing, CodeExtractFailed, "A volume of the archive is missing: {name}", "Unpacking failed, unable to find a volume", false},
	{ReasonUnsupported, CodeExtractFailed, "The archive format or method is not supported", "Unpacking failed, unsupported archive", false},
	{ReasonUnpackLimit, CodeExtractFailed, "The archive is larger than the unpack limits allow", "Unpacking failed, archive exceeds the unpack limits", false},
	{ReasonUnpackNoFiles, CodeExtractFailed, "The archives contain no files", "Unpacking failed, the archives contain no files", false},
	{ReasonUnpackDiskFull, CodeNoSpace, "The disk is full or cannot be written while unpacking", diskFullSab, true},
	{ReasonUnwanted, CodeUnwantedExtension, "A file with an unwanted extension was found", "Aborted, unwanted extension detected", false},
	{ReasonUnpackFailed, CodeExtractFailed, "Unpacking failed", "Unpacking failed", false},
	{ReasonNothingToPublish, CodePublishFailed, "There is nothing to publish", "Failed to move files, nothing to publish", false},
	{ReasonPluginRefused, CodePublishFailed, "A plugin refused the job before it was published", "Failed by a plugin before publishing", false},
	{ReasonPluginEmptied, CodePublishFailed, "A plugin removed every file, so nothing is left to publish", "Failed by a plugin, nothing to publish", false},
	{ReasonSorterFailed, CodePublishFailed, "A sorter could not place the output", "Failed to move files, sorter failed", false},
	{ReasonPublishDiskFull, CodeNoSpace, "The disk is full or cannot be written while publishing", diskFullSab, true},
	{ReasonPublishFailed, CodePublishFailed, "The output could not be published", "Failed to move files", false},
	{ReasonPluginFailedJob, CodeFailed, "A plugin failed the job", "Failed by a plugin", false},
	{ReasonInterrupted, CodeInterrupted, "Gonzo stopped or restarted while the job was running", "Post-processing was aborted", false},
	{ReasonUnknown, CodeFailed, "The job failed", "Download failed", false},
	{ReasonCancelled, CodeFailed, "Cancelled by the user", "Cancelled", false},
}

var reasonIndex = func() map[ReasonCode]*reasonDef {
	m := make(map[ReasonCode]*reasonDef, len(reasonDefs))
	for i := range reasonDefs {
		m[reasonDefs[i].code] = &reasonDefs[i]
	}
	return m
}()

// Reasons lists every failure reason code, sorted.
func Reasons() []ReasonCode {
	out := make([]ReasonCode, 0, len(reasonDefs))
	for _, d := range reasonDefs {
		out = append(out, d.code)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// Valid reports whether c is a known reason code.
func (c ReasonCode) Valid() bool { _, ok := reasonIndex[c]; return ok }

// Failure returns the coarse failure code the reason belongs to.
func (c ReasonCode) Failure() FailureCode {
	if d, ok := reasonIndex[c]; ok {
		return d.failure
	}
	return CodeFailed
}

// Params are the values a reason's text names: counts, a file name, a server.
// They hold no secrets. A param named "detail" is free text, shown after the
// message.
type Params map[string]any

// Reason is the precise reason of a failure: a code and its parameters.
type Reason struct {
	Code   ReasonCode `json:"code"`
	Params Params     `json:"params,omitempty"`
}

// Zero reports whether no reason is recorded.
func (r Reason) Zero() bool { return r.Code == "" }

// NewReason builds a reason from a code and alternating parameter names and
// values.
func NewReason(code ReasonCode, kv ...any) Reason {
	r := Reason{Code: code}
	for i := 0; i+1 < len(kv); i += 2 {
		if k, ok := kv[i].(string); ok {
			if r.Params == nil {
				r.Params = Params{}
			}
			r.Params[k] = kv[i+1]
		}
	}
	return r
}

// With returns r with one more parameter.
func (r Reason) With(name string, v any) Reason {
	p := make(Params, len(r.Params)+1)
	for k, x := range r.Params {
		p[k] = x
	}
	p[name] = v
	r.Params = p
	return r
}

// maxDetail bounds the free text a reason carries.
const maxDetail = 200

// WithDetail adds free text to the reason, cut to a bounded length.
func (r Reason) WithDetail(detail string) Reason {
	detail = strings.Join(strings.Fields(detail), " ")
	if detail == "" {
		return r
	}
	if rs := []rune(detail); len(rs) > maxDetail {
		detail = string(rs[:maxDetail]) + "..."
	}
	return r.With("detail", detail)
}

func (r Reason) def() *reasonDef {
	if d, ok := reasonIndex[r.Code]; ok {
		return d
	}
	return reasonIndex[ReasonUnknown]
}

// Failure returns the coarse failure code of the reason.
func (r Reason) Failure() FailureCode { return r.def().failure }

func render(tpl string, p Params) string {
	if !strings.Contains(tpl, "{") {
		return tpl
	}
	pairs := make([]string, 0, 2*len(p))
	for k, v := range p {
		pairs = append(pairs, "{"+k+"}", fmt.Sprint(v))
	}
	out := strings.NewReplacer(pairs...).Replace(tpl)
	// A parameter the stage did not know is left out rather than shown raw.
	for {
		i := strings.IndexByte(out, '{')
		if i < 0 {
			return out
		}
		j := strings.IndexByte(out[i:], '}')
		if j < 0 {
			return out
		}
		out = strings.TrimSpace(out[:i] + "?" + out[i+j+1:])
	}
}

// Text is the English description of the reason, with its parameters filled
// in and any free text appended. The GUI shows its own translation chosen by
// the code; Text is what the API and the logs carry.
func (r Reason) Text() string {
	t := render(r.def().text, r.Params)
	if d, ok := r.Params["detail"]; ok && fmt.Sprint(d) != "" {
		t += ": " + fmt.Sprint(d)
	}
	return t
}

// SabMessage is the text of the SABnzbd history fail_message: SABnzbd's own
// wording where it has one, followed by the stable code in brackets
// ("Unpacking failed, archive requires a password [unpack.password_missing]").
// The disk-full reasons send SABnzbd's exact phrase without a code, which
// Sonarr and Radarr show as a warning instead of a failed download.
func (r Reason) SabMessage() string {
	d := r.def()
	msg := render(d.sab, r.Params)
	if d.noCode {
		return msg
	}
	if det, ok := r.Params["detail"]; ok && fmt.Sprint(det) != "" {
		msg += ": " + fmt.Sprint(det)
	}
	return msg + " [" + string(d.code) + "]"
}

// marshalParams is the stored form of the parameters.
func (r Reason) marshalParams() string {
	if len(r.Params) == 0 {
		return ""
	}
	b, err := json.Marshal(r.Params)
	if err != nil {
		return ""
	}
	return string(b)
}

func unmarshalParams(s string) Params {
	if s == "" {
		return nil
	}
	var p Params
	if err := json.Unmarshal([]byte(s), &p); err != nil {
		return nil
	}
	return p
}

// DefaultReason is the reason of a failure that no stage described more
// precisely: it follows from the coarse failure code and the stage the job
// failed in (see stageOf). detail is the explanation recorded with it.
func DefaultReason(stage string, code FailureCode, detail string) Reason {
	var c ReasonCode
	switch code {
	case CodeFetchFailed:
		c = ReasonFetchFailed
	case CodeArticlesMissing:
		c = ReasonArticlesMissing
	case CodeVerifyFailed:
		c = ReasonVerifyFailed
	case CodeRepairInsufficient:
		c = ReasonRepairFailed
	case CodePasswordRequired:
		c = ReasonPasswordMissing
	case CodeEncryptedNoPassword:
		c = ReasonEncrypted
	case CodeUnwantedExtension:
		c = ReasonUnwanted
	case CodeExtractFailed:
		c = ReasonUnpackFailed
	case CodeNoSpace:
		switch stage {
		case "extract":
			c = ReasonUnpackDiskFull
		case "publish":
			c = ReasonPublishDiskFull
		default:
			c = ReasonDownloadDiskFull
		}
	case CodePublishFailed:
		c = ReasonPublishFailed
	case CodeInterrupted:
		c = ReasonInterrupted
	case CodePastRetention:
		c = ReasonPastRetention
	default:
		c = ReasonUnknown
		if stage == "download" {
			c = ReasonDownloadFailed
		}
	}
	r := Reason{Code: c}
	switch c {
	case ReasonArticlesMissing, ReasonInterrupted, ReasonPastRetention:
		// The text says it all; the explanation holds figures the
		// parameters would only repeat.
		return r
	}
	return r.WithDetail(detail)
}

// WithReason tags err with a reason: the failure code follows from it.
func WithReason(r Reason, err error) error {
	if err == nil {
		return nil
	}
	return &FailureError{Code: r.Failure(), Reason: r, Err: err}
}

// WithReasonCode is WithReason for a failure that keeps a coarse failure code
// other than the one its reason belongs to.
func WithReasonCode(code FailureCode, r Reason, err error) error {
	if err == nil {
		return nil
	}
	return &FailureError{Code: code, Reason: r, Err: err}
}

// ReasonOf returns the reason err was tagged with. A full disk is recognised
// anywhere in the chain; stage says which disk-full reason applies. ok is
// false when err carries neither.
func ReasonOf(err error, stage string) (Reason, bool) {
	var fe *FailureError
	if errors.As(err, &fe) && !fe.Reason.Zero() {
		return fe.Reason, true
	}
	if errors.Is(err, syscall.ENOSPC) {
		return DefaultReason(stage, CodeNoSpace, ""), true
	}
	return Reason{}, false
}
