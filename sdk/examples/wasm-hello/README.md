# wasm-hello: a Go plugin built to WebAssembly

Does the same as [js-hello](../js-hello): starts jobs named PROPER or REPACK with high
priority and counts the jobs it has seen.

Build it with the standard Go toolchain (Go 1.24 or newer for `wasmimport`; no TinyGo,
no cgo):

```sh
GOOS=wasip1 GOARCH=wasm go build -o plugin.wasm .
```

Put `plugin.wasm` next to `gonzbd-plugin.json` in `plugins/wasm-hello/` in gonzbd's
state directory and enable it (see [the SDK README](../../README.md)).

How it works: gonzbd starts the module for each event, writes the event as JSON to
standard input and reads the reply from standard output.
`github.com/piwi3910/gonzbd/sdk/go/gonzbdplugin` does both for you (`plugin.Run`) and
wraps the host API (`plugin.KVGet`, `plugin.GetJob`, `plugin.Fetch`, `plugin.Log`, ...).
Anything written to standard error goes to the plugin's log. Memory is capped by
`limits.memory_mb` (a Go program needs a few megabytes to start, so keep it at 16 or
more) and every call has a deadline, after which the module is closed.

`main_test.go` tests the rule (`decide`) with a plain `go test`. gonzbd's own tests
build this plugin to WebAssembly and run it in the plugin host
(`TestPluginWasmRuntime`), and CI builds it on every change.
