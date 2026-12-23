// Package sqlitex is the stub counterpart of github.com/go-llsqlite/adapter/sqlitex (see VENDORED.md).
package sqlitex

import (
	sqlite "github.com/go-llsqlite/adapter"
)

// ExecScript always fails.
func ExecScript(*sqlite.Conn, string) error { return sqlite.ErrUnavailable }

// Exec always fails.
func Exec(*sqlite.Conn, string, func(*sqlite.Stmt) error, ...any) error { return sqlite.ErrUnavailable }
