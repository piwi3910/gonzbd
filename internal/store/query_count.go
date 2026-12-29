package store

import (
	"sync/atomic"

	"github.com/mattn/go-sqlite3"
)

// Counting queries is for tests that prove a call reads the database a fixed number of times, however many
// rows it returns (GONZBD-310). It is off, and costs nothing, unless CountQueries was called before the
// connection was opened: SQLite then asks the authorizer about every statement it prepares.
var (
	countQueries atomic.Bool
	queriesRead  atomic.Int64
)

// CountQueries turns query counting on for the connections opened from now on, in every store of the
// process, and returns the count of SELECT statements prepared on them so far. Tests call it before
// they open their store and read the count before and after the call under test.
func CountQueries() func() int64 {
	countQueries.Store(true)
	return queriesRead.Load
}

// observeQueries makes c count its SELECT statements when counting is on.
func observeQueries(c *sqlite3.SQLiteConn) {
	if !countQueries.Load() {
		return
	}
	c.RegisterAuthorizer(func(op int, _, _, _ string) int {
		if op == sqlite3.SQLITE_SELECT {
			queriesRead.Add(1)
		}
		return sqlite3.SQLITE_OK
	})
}
