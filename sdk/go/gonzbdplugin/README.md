# gonzbdplugin

The Go helper for gonzbd plugins built to WebAssembly.

```go
package main

import plugin "github.com/piwi3910/gonzbd/sdk/go/gonzbdplugin"

func main() { plugin.Run(handle) }

func handle(ev plugin.Event) (*plugin.Reply, error) {
	if ev.Type == "job.added" && ev.Job != nil && ev.Job.Category == "" {
		cat := "misc"
		return &plugin.Reply{Change: &plugin.Change{Category: &cat}}, nil
	}
	return nil, nil
}
```

```sh
GOOS=wasip1 GOARCH=wasm go build -o plugin.wasm .
```

`Run` reads the event from standard input and writes the reply to standard output. The
host API is `Log`, `GetJob`, `ChangeJob`, `Fetch`, `KVGet`, `KVSet`, `KVDelete`, `KVList`,
and `Call` for anything else; a refused call returns an `*Error` whose `Code` is
`capability_denied` (see `Denied`), `host_denied`, `limit`, `bad_request`, `not_found` or
`failed`. Each call needs the capability the manifest declares.

On other platforms the package builds too: assign `Transport` to stand in for the host and
test the handler with `go test`.
