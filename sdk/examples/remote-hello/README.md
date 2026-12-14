# remote-hello: a remote plugin in Go

A small HTTP service. gonzbd POSTs each event it subscribed to as JSON, signed like a
custom webhook. This service files jobs whose name says "audiobook" under the category
`audiobooks` before they start, and, when a job completes, reads the job back from
gonzbd's native API with the plugin's own key.

```sh
go build -o remote-hello .
GONZBD_PLUGIN_SECRET=... GONZBD_API=http://gonzbd:8080 GONZBD_PLUGIN_KEY=gzp_... ./remote-hello
```

Setup:

1. Copy `gonzbd-plugin.json` to `plugins/remote-hello/` in gonzbd's state directory and
   set `entry` and `hosts` to where the service listens. The entry's host must be listed
   in `hosts`.
2. Enable it: `POST /api/v1/plugins/remote-hello/enable`. The reply carries the
   `credentials` once: the **signing secret** (`GONZBD_PLUGIN_SECRET`) and the **API key**
   (`GONZBD_PLUGIN_KEY`). Replace them any time with `POST /api/v1/plugins/remote-hello/key`.

What the service must do:

- Check `X-Gonzbd-Signature` (`sha256=` and the hex HMAC-SHA256 of the raw body with the
  signing secret) and answer 401 for anything else (`verify` in `main.go`).
- For the hooks that can change a job (`job.added`, `postprocess.before_publish`), answer
  within the plugin's time limit (`limits.timeout_ms`) with `{"change": {...}}` or `204`.
  A late, failing or invalid answer is skipped and the job goes on unchanged. Five in a
  row switch the plugin off.
- For the other hooks the answer is not read; any 2xx is a success.

The key is scoped by the manifest's capabilities: `job.read` lets it read jobs, queue and
history, `job.write` lets it also change them, and nothing else of the API is reachable.
