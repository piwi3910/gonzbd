// Command wasm-hello is an example gonzbd plugin written in Go and built to
// WebAssembly:
//
//	GOOS=wasip1 GOARCH=wasm go build -o plugin.wasm .
//
// It moves a job whose name says PROPER or REPACK to high priority when the job
// is about to start downloading, and counts the jobs it has seen in its storage.
package main

import (
	"fmt"
	"strconv"
	"strings"

	plugin "github.com/piwi3910/gonzbd/sdk/go/gonzbdplugin"
)

func main() { plugin.Run(handle) }

func handle(ev plugin.Event) (*plugin.Reply, error) {
	if ev.Type != "job.added" || ev.Job == nil {
		return nil, nil
	}
	// Count the jobs. Storage is optional: a refusal is not an error.
	n := 0
	if v, found, err := plugin.KVGet("seen"); err == nil && found {
		n, _ = strconv.Atoi(v)
	}
	if err := plugin.KVSet("seen", strconv.Itoa(n+1)); err != nil {
		return nil, fmt.Errorf("storing the count: %w", err)
	}
	_ = plugin.Log("info", fmt.Sprintf("job %d: %s", n+1, ev.Job.Name))
	return decide(*ev.Job), nil
}

// decide is the whole rule, kept apart so it can be tested without gonzbd.
func decide(j plugin.Job) *plugin.Reply {
	name := strings.ToUpper(j.Name)
	if j.Priority < 1 && (strings.Contains(name, "PROPER") || strings.Contains(name, "REPACK")) {
		high := 1
		return &plugin.Reply{Change: &plugin.Change{Priority: &high}}
	}
	return nil
}
