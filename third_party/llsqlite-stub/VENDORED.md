# go-llsqlite adapter stub

The torrent engine (github.com/anacrolix/torrent, MPL-2.0, GONZBD-228) has an optional piece completion
store on SQLite in its `storage` package. That package is always compiled, and it brings
github.com/go-llsqlite/adapter and github.com/go-llsqlite/crawshaw with it: a second copy of the SQLite
C library. gonzbd already links one (github.com/mattn/go-sqlite3), and two copies in one binary fail to
link (duplicate `sqlite3_*` symbols).

The library's own answer is the build tag `nosqlite`, but a tag has to be passed to every `go build`,
`go test`, `go vet`, linter and Docker build, and a missing one is a link error. A `replace` in go.mod
cannot be forgotten, so this directory stands in for the adapter module: the same import paths and the
handful of names `storage/sqlite-piece-completion.go` compiles against, with no SQLite behind them.
`OpenConn` fails, and nothing calls it: gonzbd gives every torrent a piece completion of its own
(internal/torrentdl/completion.go) and never uses the library's default store, so the library never
writes a database of its own (that would be a writer outside gonzbd's control).

This is not a copy of the adapter and contains none of its code. When the torrent library is updated,
check that `storage/sqlite-piece-completion.go` still uses only these names; the build says so if not.
