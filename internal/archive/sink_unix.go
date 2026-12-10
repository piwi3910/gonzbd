//go:build unix

package archive

import "syscall"

// oNoFollow makes open fail instead of following a symlink in the last path
// component.
const oNoFollow = syscall.O_NOFOLLOW
