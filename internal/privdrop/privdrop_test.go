package privdrop

import (
	"errors"
	"strings"
	"testing"
)

func TestDecide(t *testing.T) {
	tests := []struct {
		name     string
		uid, gid int
		env      []string
		want     Plan
		wantErr  string
		isRoot   bool
	}{
		// Fails if root without PUID/PGID stops being refused.
		{name: "root without ids", uid: 0, env: []string{"A=b"}, isRoot: true},
		// Fails if a non-root start without PUID/PGID stops being left alone.
		{name: "non-root plain", uid: 1000, gid: 1000, want: Plan{Action: Keep}},
		// Fails if root with valid ids stops dropping to them.
		{name: "root drops", uid: 0, env: []string{"PUID=1000", "PGID=1001"}, want: Plan{Action: Drop, UID: 1000, GID: 1001}},
		// Fails if PUID=0 is accepted (root must never be kept).
		{name: "puid zero", uid: 0, env: []string{"PUID=0", "PGID=1000"}, wantErr: "PUID must not be 0"},
		// Fails if PGID=0 is accepted.
		{name: "pgid zero", uid: 0, env: []string{"PUID=1000", "PGID=0"}, wantErr: "PGID must not be 0"},
		// Fails if non-numeric ids are accepted.
		{name: "non numeric", uid: 0, env: []string{"PUID=bob", "PGID=1000"}, wantErr: "PUID"},
		// Fails if a negative id is accepted.
		{name: "negative", uid: 0, env: []string{"PUID=1000", "PGID=-5"}, wantErr: "PGID"},
		// Fails if only one of the two is tolerated.
		{name: "only puid", uid: 0, env: []string{"PUID=1000"}, wantErr: "together"},
		// Fails if matching ids as non-root start to warn or act.
		{name: "non-root same ids", uid: 1000, gid: 1000, env: []string{"PUID=1000", "PGID=1000"}, want: Plan{Action: Keep}},
		// Fails if differing ids as non-root stop warning or start to act.
		{name: "non-root other ids", uid: 1000, gid: 1000, env: []string{"PUID=1001", "PGID=1000"}, want: Plan{Action: Keep, Warning: "ignoring PUID=1001 PGID=1000: running as 1000:1000 and not root, so the identity cannot be changed; use --user"}},
		// Fails if the last duplicate variable stops winning.
		{name: "duplicate", uid: 0, env: []string{"PUID=5", "PGID=6", "PUID=7"}, want: Plan{Action: Drop, UID: 7, GID: 6}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Decide(tt.uid, tt.gid, tt.env)
			switch {
			case tt.isRoot:
				if !errors.Is(err, ErrRoot) {
					t.Fatalf("err = %v, want ErrRoot", err)
				}
			case tt.wantErr != "":
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want containing %q", err, tt.wantErr)
				}
			case err != nil:
				t.Fatal(err)
			case got != tt.want:
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

// Fails if the refusal message drifts from the documented one.
func TestErrRootMessage(t *testing.T) {
	want := "refusing to run as root: set PUID and PGID or run with --user"
	if ErrRoot.Error() != want {
		t.Fatalf("got %q", ErrRoot)
	}
}
