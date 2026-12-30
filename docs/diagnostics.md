# Profiling

Gonzo can serve Go runtime profiles (pprof) of the running process, to find where CPU, memory
and lock time go. It exists for the benchmark harness and for investigating a slow instance. It
is **off by default**.

## Turning it on

Set `GONZO_PROFILING=true` (config file key `profiling_enabled`) and restart. While it is off the
endpoint answers `404` to everyone. Turning it on also starts sampling the mutex and block
profiles, which costs a little CPU; leave it off in normal use.

## The endpoint

```
GET /api/v1/debug/pprof/{name}
```

| `name`         | What you get                                        |
| -------------- | --------------------------------------------------- |
| `profile`      | CPU profile; `?seconds=N` (1 to 120, default 30)    |
| `trace`        | execution trace; `?seconds=N`                       |
| `heap`         | live heap (`?gc=1` runs a collection first)         |
| `allocs`       | all allocations since start                         |
| `goroutine`    | goroutine stacks (`?debug=2` for text)              |
| `mutex`        | where goroutines waited on a mutex                  |
| `block`        | where goroutines blocked on channels, locks and I/O |
| `threadcreate` | stacks that created OS threads                      |

The command-line and symbol endpoints of `net/http/pprof` are not served.

Who may call it: an admin session, an admin-scope token or the main API key. A user, a viewer, a
read-only or write-scope token, the NZB-only key and an unauthenticated request are refused. It is
mounted only under `/api/v1`, never on the SABnzbd-compatible API. A profile holds stack frames
and counters; it carries no request data, headers or settings, so the redaction of logs and
diagnostics is unaffected.

## Taking a profile

```
curl -H "X-Api-Key: $GONZO_API_KEY" -o cpu.pb.gz \
  "http://localhost:8080/api/v1/debug/pprof/profile?seconds=20"
go tool pprof -top -cum cpu.pb.gz
```

Take the profile while the workload runs (a benchmark scenario, a burst of small jobs), then read
it with `go tool pprof`. A CPU profile of an idle instance shows only the background tickers.

## Certificate verification is switched off

System health reports `tls_verify_off` (a warning) while certificate verification is off for any class of
outbound calls (indexers, webhooks, remote sources); it links to Settings, Network. See
[security.md](security.md#certificate-checks-for-selected-outbound-calls).
