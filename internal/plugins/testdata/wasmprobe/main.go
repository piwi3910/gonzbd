// Command wasmprobe is a plugin that misbehaves on request, for the runtime's
// tests. The event's title says how.
package main

import (
	"errors"
	"strings"

	plugin "github.com/piwi3910/gonzbd/sdk/go/gonzbdplugin"
)

func main() { plugin.Run(handle) }

var sink [][]byte

func handle(ev plugin.Event) (*plugin.Reply, error) {
	rename := func(s string) *plugin.Reply { return &plugin.Reply{Change: &plugin.Change{Name: &s}} }
	switch ev.Title {
	case "loop":
		n := 0
		for {
			n++
		}
	case "alloc":
		for {
			b := make([]byte, 1<<20)
			for i := range b {
				b[i] = 1
			}
			sink = append(sink, b)
		}
	case "panic":
		panic("boom")
	case "error":
		return nil, errors.New("handler failed")
	case "echo":
		return rename("echo:" + ev.Job.Name), nil
	case "denied":
		_, err := plugin.Fetch(plugin.Request{URL: "https://example.org/"})
		var e *plugin.Error
		if errors.As(err, &e) {
			return rename(e.Code), nil
		}
		return rename("allowed"), nil
	case "kv":
		if err := plugin.KVSet("k", "v1"); err != nil {
			return rename("set:" + err.Error()), nil
		}
		v, found, err := plugin.KVGet("k")
		if err != nil || !found {
			return rename("get failed"), nil
		}
		return rename(strings.ToUpper(v)), nil
	case "log":
		_ = plugin.Log("info", "hello from wasm")
		return nil, nil
	}
	return nil, nil
}
