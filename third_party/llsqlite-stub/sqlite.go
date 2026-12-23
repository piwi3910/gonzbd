// Package sqlite is a stub that stands in for github.com/go-llsqlite/adapter (see VENDORED.md): it has
// the few names the torrent library's SQLite piece completion compiles against, and none of the SQLite
// they would run on.
package sqlite

import "errors"

// ErrUnavailable is what every use of the stub returns.
var ErrUnavailable = errors.New("the library's SQLite piece completion is not part of gonzbd")

// OpenFlags are the flags of OpenConn.
type OpenFlags int

// Conn is a database connection; there is none.
type Conn struct{}

// Stmt is a prepared statement; there is none.
type Stmt struct{}

// OpenConn always fails.
func OpenConn(string, OpenFlags) (*Conn, error) { return nil, ErrUnavailable }

// Close does nothing.
func (*Conn) Close() error { return nil }

// ColumnInt returns 0.
func (*Stmt) ColumnInt(int) int { return 0 }
