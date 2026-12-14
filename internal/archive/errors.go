package archive

import (
	"errors"
	"fmt"
)

// Typed failures. Callers match them with errors.Is; the wrapped message adds
// the entry, volume or reason. No error produced by this package ever contains
// a password.
var (
	// ErrWrongPassword means a password was supplied but does not decrypt the
	// archive. For RAR4 data encryption, which has no password check value,
	// a wrong password is only visible as a checksum failure, so such errors
	// match both ErrWrongPassword and ErrCorrupt.
	ErrWrongPassword = errors.New("archive: wrong password")
	// ErrPasswordRequired means the archive is encrypted and no password was
	// supplied.
	ErrPasswordRequired = errors.New("archive: password required")
	// ErrCorrupt means a header, checksum or compressed stream is damaged. The
	// message names the entry when one is known.
	ErrCorrupt = errors.New("archive: corrupt data")
	// ErrMissingVolume means a volume of a multi-volume archive is not
	// available.
	ErrMissingVolume = errors.New("archive: missing volume")
	// ErrUnsupported means the input uses a format feature gonzbd does not
	// implement; the message gives the reason. See docs/archive-formats.md.
	ErrUnsupported = errors.New("archive: unsupported")
	// ErrLimit means the archive holds more files or bytes than
	// Options.MaxFiles or Options.MaxBytes allow.
	ErrLimit = errors.New("archive: over the size or file limit")
)

func unsupported(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrUnsupported, fmt.Sprintf(format, args...))
}

func corrupt(entry string, cause error) error {
	if entry == "" {
		return fmt.Errorf("%w: %w", ErrCorrupt, cause)
	}
	return fmt.Errorf("%w: entry %q: %w", ErrCorrupt, entry, cause)
}
