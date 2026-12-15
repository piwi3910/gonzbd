package stages

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/postproc"
	"github.com/piwi3910/gonzbd/internal/unwanted"
)

// Policy is what the user decided about encrypted archives and unwanted files
// (GONZBD-174, GONZBD-176), read when a job is processed.
type Policy struct {
	// Passwords is the user's password list, tried in order for an encrypted
	// archive when the job's own sources do not open it. A secret: it is never
	// logged.
	Passwords []string
	// PasswordAttempts caps how many list passwords are tried per archive.
	PasswordAttempts int
	// EncryptedAction is "continue", "pause" or "fail" (settings.Encrypted*),
	// already resolved for the job's category.
	EncryptedAction string
	// Unwanted are the extension rules checked after extraction.
	Unwanted unwanted.Rules
	// Opened, when set, is told which list password opened an archive, so it
	// is tried first in its list from then on (GONZBD-235).
	Opened func(ctx context.Context, password string)
}

// Encrypted archive actions, the values of settings.EncryptedContinue,
// EncryptedPause and EncryptedFail (the stages do not import settings).
const (
	actionContinue = "continue"
	actionPause    = "pause"
)

func (s *Set) policy(ctx context.Context, j job.Job) Policy {
	if s.o.Policy == nil {
		return Policy{}
	}
	return s.o.Policy(ctx, j)
}

// passwordState is the password of a job while its archives are extracted: the
// one that is known, the list to fall back on and every secret that must stay
// out of logs.
type passwordState struct {
	password string
	pol      Policy
	tried    []string // list passwords that were tried (for redaction)
}

// candidates are the list passwords to try for one archive, in order: the
// list without the password the job already has, at most PasswordAttempts.
func (p *passwordState) candidates() []string {
	out := make([]string, 0, len(p.pol.Passwords))
	for _, c := range p.pol.Passwords {
		if c != p.password && c != "" {
			out = append(out, c)
		}
	}
	if n := p.pol.PasswordAttempts; n > 0 && len(out) > n {
		out = out[:n]
	}
	return out
}

func (p *passwordState) redact(b []byte) []byte {
	b = redact(b, p.password)
	for _, t := range p.tried {
		b = redact(b, t)
	}
	return b
}

// errSkipEncrypted tells the extract stage to leave an archive it cannot open
// as it is and carry on (the "continue" action).
var errSkipEncrypted = errors.New("encrypted archive left as it is")

// encryptedOutcome applies the encrypted archive action to an archive no
// password opened. wrong is true when a password was known and it failed;
// tried is how many list passwords were tried.
func encryptedOutcome(pol Policy, name string, wrong bool, tried int) error {
	code, reason := job.CodeEncryptedNoPassword, job.ReasonEncrypted
	var msg string
	switch {
	case tried > 0:
		msg = fmt.Sprintf("the archive is encrypted and no password opens it, after %d from the password list (%s)", tried, name)
	case wrong:
		code, reason = job.CodePasswordRequired, job.ReasonPasswordWrong
		msg = fmt.Sprintf("the archive password is wrong (%s)", name)
	default:
		reason = job.ReasonPasswordMissing
		msg = fmt.Sprintf("the archive needs a password (%s)", name)
	}
	switch pol.EncryptedAction {
	case actionContinue:
		return errSkipEncrypted
	case actionPause:
		return postproc.Hold(job.HoldEncrypted, fmt.Errorf("%s; give the job its password or add it to the password list in Settings, then resume the job", msg))
	}
	return postproc.Permanent(job.WithReasonCode(code, job.NewReason(reason).With("tried", tried), errors.New(msg)))
}

// keepVolumes links the volumes of an archive that was not extracted into dir
// so the output holds them as they are.
func keepVolumes(first, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // output must be readable by other tools
		return err
	}
	for _, v := range Volumes(first) {
		to := filepath.Join(dir, filepath.Base(v))
		if _, err := os.Lstat(to); err == nil {
			continue
		}
		if err := linkOrCopy(v, to); err != nil {
			return err
		}
	}
	return nil
}

// checkUnwanted applies the extension rules to the extracted files (relative
// names below unpacked), except the archives left in place. A job the user
// resumed past an unwanted file is not checked again.
func (s *Set) checkUnwanted(ctx context.Context, j job.Job, rules unwanted.Rules, unpacked string, skip map[string]bool, log *bytes.Buffer) error {
	if !rules.Active() {
		return nil
	}
	if ok, err := s.o.Jobs.HoldReleased(ctx, j.ID, job.HoldUnwanted); err == nil && ok {
		fmt.Fprintln(log, "unwanted extensions: not checked, the job was resumed past an unwanted file")
		return nil
	}
	var names []string
	err := walkFiles(unpacked, func(_, rel string) error {
		if !skip[filepath.ToSlash(rel)] {
			names = append(names, rel)
		}
		return nil
	})
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	name, bad := rules.First(names)
	if !bad {
		return nil
	}
	why := "unwanted file: " + rules.Describe(name)
	fmt.Fprintln(log, why)
	if rules.Action == unwanted.ActionFail {
		return postproc.Permanent(job.WithReason(job.NewReason(job.ReasonUnwanted).WithDetail(rules.Describe(name)), errors.New(why)))
	}
	return postproc.Hold(job.HoldUnwanted, errors.New(why+"; resume the job to accept it"))
}
