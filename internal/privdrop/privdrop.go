// Package privdrop implements the container's PUID/PGID convention: a process
// that starts as root drops to the numeric user and group named by the PUID
// and PGID environment variables, and root is never kept. A process that was
// already started as a non-root user (docker run --user) is left alone.
package privdrop

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrRoot is returned when the process runs as root and no usable PUID/PGID
// were given.
var ErrRoot = errors.New("refusing to run as root: set PUID and PGID or run with --user")

// Action is what Apply must do.
type Action int

const (
	// Keep leaves the process identity alone.
	Keep Action = iota
	// Drop switches from root to UID and GID.
	Drop
)

// Plan is the outcome of Decide.
type Plan struct {
	Action Action
	UID    int
	GID    int
	// Warning is a message to show the operator; it does not stop startup.
	Warning string
}

// Decide chooses what to do from the current ids and the environment (in
// os.Environ form). It has no side effects.
func Decide(uid, gid int, environ []string) (Plan, error) {
	rawU, hasU := lookup(environ, "PUID")
	rawG, hasG := lookup(environ, "PGID")
	if !hasU && !hasG {
		if uid == 0 {
			return Plan{}, ErrRoot
		}
		return Plan{Action: Keep}, nil
	}
	if hasU != hasG {
		return Plan{}, errors.New("PUID and PGID must be set together")
	}
	puid, err := parseID("PUID", rawU)
	if err != nil {
		return Plan{}, err
	}
	pgid, err := parseID("PGID", rawG)
	if err != nil {
		return Plan{}, err
	}
	if uid == 0 {
		return Plan{Action: Drop, UID: puid, GID: pgid}, nil
	}
	if puid == uid && pgid == gid {
		return Plan{Action: Keep}, nil
	}
	return Plan{Action: Keep, Warning: fmt.Sprintf(
		"ignoring PUID=%d PGID=%d: running as %d:%d and not root, so the identity cannot be changed; use --user",
		puid, pgid, uid, gid)}, nil
}

func lookup(environ []string, key string) (string, bool) {
	val, found := "", false
	for _, kv := range environ {
		if k, v, ok := strings.Cut(kv, "="); ok && k == key {
			val, found = v, true
		}
	}
	return val, found
}

func parseID(name, s string) (int, error) {
	n, err := strconv.ParseUint(s, 10, 31)
	if err != nil {
		return 0, fmt.Errorf("%s %q: must be a positive number", name, s)
	}
	if n == 0 {
		return 0, fmt.Errorf("%s must not be 0: root is not allowed", name)
	}
	return int(n), nil
}
