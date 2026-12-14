package settings

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/unwanted"
)

// Keys of the password list, the unwanted extensions and the encrypted
// archive action (GONZBD-174, GONZBD-176). The password list is a secret: its
// key holds "password" so logs redact it, and the backup seals it (see
// internal/backup secretSpecs).
const (
	KeyPasswordList     = "postprocess_passwords"
	KeyPasswordAttempts = "password_attempts"
	KeyUnwantedMode     = "unwanted_mode"
	KeyUnwantedExts     = "unwanted_extensions"
	KeyUnwantedAction   = "unwanted_action"
	KeyEncryptedAction  = "encrypted_action"
	KeyDuplicateAction  = "duplicate_action"
)

// What to do with a job whose archive is encrypted and no password opens.
const (
	EncryptedContinue = "continue" // publish the archive as it is, unextracted
	EncryptedPause    = "pause"    // pause the job and say why
	EncryptedFail     = "fail"     // fail it with code encrypted_no_password
)

// Bounds of the password list.
const (
	MaxPasswords         = 500
	MaxPasswordLen       = 256
	DefaultPasswordTries = 10
	MaxPasswordTries     = 100
)

// ValidEncryptedAction reports whether a is one of the three actions.
func ValidEncryptedAction(a string) bool {
	return a == EncryptedContinue || a == EncryptedPause || a == EncryptedFail
}

// CleanPasswords drops blank lines and duplicates and reports a list that
// cannot be stored. A password keeps its spaces; only a line break is removed.
func CleanPasswords(in []string) ([]string, error) {
	out := []string{}
	seen := map[string]bool{}
	for _, p := range in {
		p = strings.TrimRight(p, "\r\n")
		if strings.TrimSpace(p) == "" || seen[p] {
			continue
		}
		if strings.ContainsAny(p, "\n\x00") || len(p) > MaxPasswordLen {
			return nil, fmt.Errorf("a password is longer than %d characters or holds a control character", MaxPasswordLen)
		}
		seen[p] = true
		out = append(out, p)
	}
	if len(out) > MaxPasswords {
		return nil, fmt.Errorf("use at most %d passwords", MaxPasswords)
	}
	return out, nil
}

// Passwords returns the stored password list in order, empty when none.
func (st *Store) Passwords(ctx context.Context) ([]string, error) {
	v, ok, err := st.Get(ctx, KeyPasswordList)
	if err != nil || !ok || v == "" {
		return []string{}, err
	}
	out, _ := CleanPasswords(strings.Split(v, "\n"))
	return out, nil
}

// SetPasswords replaces the list; an empty list clears it.
func (st *Store) SetPasswords(ctx context.Context, list []string) error {
	clean, err := CleanPasswords(list)
	if err != nil {
		return fmt.Errorf("settings: %w", err)
	}
	return st.Set(ctx, KeyPasswordList, strings.Join(clean, "\n"))
}

// PasswordCount returns how many passwords are stored.
func (st *Store) PasswordCount(ctx context.Context) (int, error) {
	l, err := st.Passwords(ctx)
	return len(l), err
}

// Unwanted returns the stored extension rules (default: off, pause).
func (st *Store) Unwanted(ctx context.Context) (unwanted.Rules, error) {
	r := unwanted.Rules{Mode: unwanted.ModeOff, Action: unwanted.ActionPause, Extensions: []string{}}
	if v, ok, err := st.Get(ctx, KeyUnwantedMode); err != nil {
		return r, err
	} else if ok && (v == unwanted.ModeBlock || v == unwanted.ModeAllow) {
		r.Mode = v
	}
	if v, ok, err := st.Get(ctx, KeyUnwantedAction); err != nil {
		return r, err
	} else if ok && v == unwanted.ActionFail {
		r.Action = v
	}
	if v, ok, err := st.Get(ctx, KeyUnwantedExts); err != nil {
		return r, err
	} else if ok {
		var l []string
		if json.Unmarshal([]byte(v), &l) == nil {
			r.Extensions = unwanted.Clean(l)
		}
	}
	return r, nil
}

// EncryptedAction returns the global default for an encrypted archive no
// password opens; "fail" until one is stored.
func (st *Store) EncryptedAction(ctx context.Context) (string, error) {
	v, ok, err := st.Get(ctx, KeyEncryptedAction)
	if err != nil || !ok || !ValidEncryptedAction(v) {
		return EncryptedFail, err
	}
	return v, nil
}

// DefaultDuplicateAction is the global duplicate action until one is stored.
const DefaultDuplicateAction = "refuse"

// DuplicateAction returns the global default for a job that duplicates another
// one (GONZBD-181); "refuse" until one is stored.
func (st *Store) DuplicateAction(ctx context.Context) (string, error) {
	v, ok, err := st.Get(ctx, KeyDuplicateAction)
	if err != nil || !ok || !categories.ValidDuplicateAction(v) {
		return DefaultDuplicateAction, err
	}
	return v, nil
}

// PasswordAttempts returns how many list passwords are tried per archive.
func (st *Store) PasswordAttempts(ctx context.Context) (int, error) {
	n, err := st.getInt(ctx, KeyPasswordAttempts, DefaultPasswordTries)
	if n < 1 || n > MaxPasswordTries {
		n = DefaultPasswordTries
	}
	return n, err
}

// readUnpack fills the unpacking fields of p.
func (st *Store) readUnpack(ctx context.Context, p *PostProcess) error {
	var err error
	if p.PasswordCount, err = st.PasswordCount(ctx); err != nil {
		return err
	}
	if p.PasswordAttempts, err = st.PasswordAttempts(ctx); err != nil {
		return err
	}
	r, err := st.Unwanted(ctx)
	if err != nil {
		return err
	}
	p.UnwantedMode, p.UnwantedExtensions, p.UnwantedAction = r.Mode, r.Extensions, r.Action
	if p.EncryptedAction, err = st.EncryptedAction(ctx); err != nil {
		return err
	}
	p.DuplicateAction, err = st.DuplicateAction(ctx)
	return err
}

// unpackValues are the rows SetPostProcess writes for the unpacking fields.
func (p PostProcess) unpackValues() map[string]string {
	exts, _ := json.Marshal(unwanted.Clean(p.UnwantedExtensions))
	return map[string]string{
		KeyPasswordAttempts: strconv.Itoa(p.PasswordAttempts),
		KeyUnwantedMode:     p.UnwantedMode,
		KeyUnwantedExts:     string(exts),
		KeyUnwantedAction:   p.UnwantedAction,
		KeyEncryptedAction:  p.EncryptedAction,
		KeyDuplicateAction:  p.DuplicateAction,
	}
}

// Rules returns the unwanted rules of p.
func (p PostProcess) Rules() unwanted.Rules {
	return unwanted.Rules{Mode: p.UnwantedMode, Extensions: p.UnwantedExtensions, Action: p.UnwantedAction}
}
