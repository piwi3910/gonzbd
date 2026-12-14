# Plugins

A plugin is a small program that gonzbd calls at fixed points in a job's life.
It can look at a job and, at two of those points, change it: rename it, move it
to another category, change its priority, hold it back or fail it. Plugins are
for the things that are too particular for a setting, such as "audiobooks go to
their own category" or "tell my chat when a job is done".

You choose the form of a plugin:

| Kind     | Written in                                                                             | Runs                                                                        | Good for                                                  |
| -------- | -------------------------------------------------------------------------------------- | --------------------------------------------------------------------------- | --------------------------------------------------------- |
| `js`     | JavaScript, no build step, no Node.js                                                  | Inside gonzbd, in a pure-Go engine ([goja](https://github.com/dop251/goja)) | Small rules and glue                                      |
| `wasm`   | Anything that builds to WebAssembly (WASI), for example Go with the standard toolchain | Inside gonzbd, in a pure-Go runtime ([wazero](https://wazero.io/))          | Plugins you want to ship as one file, in a typed language |
| `remote` | Anything that serves HTTP                                                              | In its own process, anywhere gonzbd can reach                               | Heavy work, other libraries, existing services            |

All three kinds share one manifest, one set of capabilities and one host API,
so a plugin can change kind without changing what it is allowed to do. Nothing
runs until an admin enables it. The [SDK](https://github.com/piwi3910/gonzbd/tree/main/sdk)
has one example of each kind with a README.

## Where plugins live

Each plugin is a folder in `plugins/` under the state directory (`/config` in the
container, so a read-only root filesystem is fine):

```text
/config/plugins/
  proper-first/
    gonzbd-plugin.json     the manifest
    index.js               the entry (js) or plugin.wasm (wasm)
```

The folder's name is the plugin's id. gonzbd reads the folders at start and on
`POST /api/v1/plugins/rescan`. A folder with an invalid manifest is listed with
the reason and is never run.

## Enabling and disabling

The native API has a minimal plugin interface (the manager screens come later);
see the [API reference](api-reference.md) for the shapes.

| Call                                | Needs | What it does                                      |
| ----------------------------------- | ----- | ------------------------------------------------- |
| `GET /api/v1/plugins`               | read  | Lists the plugins, running or not                 |
| `POST /api/v1/plugins/rescan`       | admin | Reads the plugins folder again                    |
| `POST /api/v1/plugins/{id}/enable`  | admin | Loads the plugin and starts delivering its events |
| `POST /api/v1/plugins/{id}/disable` | admin | Stops it                                          |
| `GET /api/v1/plugins/{id}/log`      | read  | The last 200 lines of its log                     |
| `POST /api/v1/plugins/{id}/key`     | admin | New credentials for a remote plugin, shown once   |
| `DELETE /api/v1/plugins/{id}/key`   | admin | Deletes them                                      |

Enabling, disabling and key changes are written to the audit log.

## The manifest

`gonzbd-plugin.json`:

```json
{
  "id": "proper-first",
  "name": "Proper and repack first",
  "version": "1.0.0",
  "description": "Starts jobs named PROPER or REPACK with high priority.",
  "kind": "js",
  "entry": "index.js",
  "capabilities": ["events", "job.write", "kv", "log"],
  "hooks": ["job.added"],
  "hosts": [],
  "min_gonzbd": "0.1.0",
  "limits": { "timeout_ms": 2000, "memory_mb": 32 },
  "settings": {}
}
```

| Field                            | Meaning                                                                                                                                                                    |
| -------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `id`                             | 2 to 40 characters: lower-case letters, digits, hyphens. Must be the folder's name.                                                                                        |
| `name`, `version`, `description` | For people. The version looks like `1.2.3`.                                                                                                                                |
| `kind`                           | `js`, `wasm` or `remote`.                                                                                                                                                  |
| `entry`                          | `js`, `wasm`: a `.js` or `.wasm` file inside the folder (a link that leaves the folder is refused). `remote`: the `http://` or `https://` URL events are posted to.        |
| `capabilities`                   | What the plugin may do, see below. Anything not listed is refused.                                                                                                         |
| `hooks`                          | The events it subscribes to. Needs the `events` capability.                                                                                                                |
| `hosts`                          | The allow-list of its HTTP calls. A `remote` plugin's entry host must be listed too.                                                                                       |
| `min_gonzbd`                     | The oldest gonzbd that works with it. A plugin that needs a newer gonzbd is listed as unusable.                                                                            |
| `limits`                         | `timeout_ms` (1 to 10000, default 2000) and `memory_mb` (4 to 256, default 32). They can lower the defaults for a plugin that needs less, or raise them up to the maximum. |
| `settings`                       | A JSON object, the plugin's settings schema. gonzbd stores and shows it; the screens that render it come with the plugin manager.                                          |

A manifest with an unknown field, an unknown capability or hook, hooks without
`events`, `http` without `hosts`, or limits past the maximum is refused: a typo
must not silently change what a plugin may do.

## Capabilities

A host call needs the capability that guards it. A call without it is refused
with the error code `capability_denied`, and the refusal is written to the
plugin's log.

| Capability  | Allows                                                                                           |
| ----------- | ------------------------------------------------------------------------------------------------ |
| `events`    | Receiving the hooks listed in `hooks`.                                                           |
| `job.read`  | Reading a job (`job.get`). For a remote plugin, read calls of the native API with its key.       |
| `job.write` | Changing a job: in the reply of a hook, with `job.change`, and for a remote plugin with its key. |
| `http`      | HTTP requests to the hosts in `hosts` (`http.fetch`).                                            |
| `kv`        | A small key-value store of its own.                                                              |
| `log`       | Writing to its log.                                                                              |

## Hooks

| Hook                                                                                                                                  | When                                                                     | Can change the job |
| ------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------ | ------------------ |
| `job.added`                                                                                                                           | A job is about to start downloading, before the first article is fetched | Yes                |
| `postprocess.before_publish`                                                                                                          | Post-processing is done and the output is about to be published          | Yes                |
| `job.completed`                                                                                                                       | The job finished and its output is published                             | No                 |
| `job.failed`                                                                                                                          | The job failed                                                           | No                 |
| `queue.finished`, `queue.paused`, `queue.resumed`, `disk.low`, `server.down`, `quota.low`, `update.available`, `backup.upload_failed` | As in [notifications](notifications.md)                                  | No                 |

`job.added` runs once for each job, when the job starts, on that job's own task:
a plugin that takes its whole time limit delays only that job's start. gonzbd
records that the hook ran, so it never runs again for the same job, not even
after a restart. `postprocess.before_publish` runs
inside the finalize step; the output is published from the job as the plugins
left it.

The two hooks that can change the job are **synchronous**: gonzbd waits for the
reply, at most the plugin's time limit, and at most 10 seconds for all plugins of
one hook together. A plugin that is late, fails or crashes is skipped and the job
goes on **unchanged by it**. Plugins run in order of their id, and each sees the
job as the one before left it. The other hooks are **asynchronous**: each plugin
has its own queue of 64 events and its own worker, delivery never waits on the
download pipeline, and an event for a plugin whose queue is full is dropped and
logged.

### The reply

A synchronous hook's handler returns nothing (no change) or:

```json
{
  "change": {
    "name": "...",
    "category": "...",
    "priority": 1,
    "pause": true,
    "fail": "reason"
  }
}
```

| Field      | Effect                                                                                      |
| ---------- | ------------------------------------------------------------------------------------------- |
| `name`     | The job's name (1 to 200 characters, no control characters).                                |
| `category` | A category that exists; the job gets its destination.                                       |
| `priority` | An integer from -100 to 100. `job.added` only.                                              |
| `pause`    | `true` holds the job back; it does not download until someone resumes it. `job.added` only. |
| `fail`     | Ends the job as failed with this reason (at most 300 characters).                           |

A reply needs `job.write`. An unknown field, a field the hook does not allow, or
a category that does not exist makes the reply invalid: nothing is applied and
the plugin counts a failure.

## The host API

The same operations exist for every kind. Arguments and results are JSON.

| Operation     | Capability  | Arguments                                         | Result                                         |
| ------------- | ----------- | ------------------------------------------------- | ---------------------------------------------- |
| `log`         | `log`       | `level` (`debug`, `info`, `warn`, `error`), `msg` | `{logged}`                                     |
| `job.get`     | `job.read`  | `id`                                              | `{id, name, category, state, priority, bytes}` |
| `job.change`  | `job.write` | `id`, `change` (as in the reply)                  | `{changed}`                                    |
| `http.fetch`  | `http`      | `url`, `method`, `headers`, `body`, `timeout_ms`  | `{status, headers, body, truncated}`           |
| `kv.get`      | `kv`        | `key`                                             | `{found, value}`                               |
| `kv.set`      | `kv`        | `key`, `value`                                    | `{stored}`                                     |
| `kv.delete`   | `kv`        | `key`                                             | `{deleted}`                                    |
| `kv.list`     | `kv`        | `prefix`                                          | `{keys}`                                       |
| `plugin.info` | none        |                                                   | `{id, version, hook}`                          |

A refused or failed call carries a stable `code`: `capability_denied`,
`bad_request`, `not_found`, `limit`, `host_denied` or `failed`.

**JavaScript.** `onEvent(event)` is called for each event. The host API is the
global `gonzbd` object, `console.log`, `info`, `warn` and `error` write to the
log:

```js
function onEvent(event) {
  if (event.type !== "job.added") return;
  const n = Number(gonzbd.kv.get("seen") || 0) + 1;
  gonzbd.kv.set("seen", String(n));
  const r = gonzbd.http.fetch({
    url: "https://api.example.com/x",
    method: "GET",
  });
  if (r.status === 200) return { change: { category: "tv" } };
}
```

`gonzbd.log(level, msg)`, `gonzbd.job.get(id)`, `gonzbd.job.change(id, change)`,
`gonzbd.http.fetch(request)`, `gonzbd.kv.get/set/delete/list`. A refused call
throws an `Error` with a `code` property. The engine supports ES2015 and most
later features. There is no `require`, no module loader, no timers and no
`fetch`; `async` functions are not supported (return the reply directly). Every
call starts in a fresh engine, so a plugin keeps state in `kv`, not in variables.

**WebAssembly.** A plugin is a WASI command. gonzbd starts the module for each
event, writes the event as JSON to its standard input and reads the reply from
its standard output; what it writes to standard error goes to its log. The
module imports two functions from the module `gonzbd`: `call(op_ptr, op_len,
arg_ptr, arg_len) -> len` and `result(ptr, cap) -> len`, which run an operation
and copy its answer (`{"ok": ...}` or `{"error": {"code", "message"}}`). Go
plugins do not need to know this: the package
`github.com/piwi3910/gonzbd/sdk/go/gonzbdplugin` wraps it, and the standard
toolchain builds the module:

```sh
GOOS=wasip1 GOARCH=wasm go build -o plugin.wasm .
```

**Remote.** gonzbd POSTs each event as JSON to `entry`, signed like a custom
webhook: `X-Gonzbd-Signature: sha256=<hex HMAC-SHA256 of the body>` with the
plugin's signing secret, plus `X-Gonzbd-Event`, `X-Gonzbd-Delivery` and
`X-Gonzbd-Plugin`. A synchronous hook reads the 2xx answer as the reply (empty or
`204` means no change); redirects are not followed. A remote plugin has no
`gonzbd.*` functions: it is its own process. It calls gonzbd's native API with
its own key instead.

### The event

```json
{
  "id": "5f0c...",
  "type": "job.added",
  "at": "2026-12-14T10:00:00Z",
  "job": {
    "id": "...",
    "name": "...",
    "category": "...",
    "state": "downloading",
    "priority": 0,
    "bytes": 123
  },
  "level": "",
  "title": "",
  "detail": "",
  "reply": true
}
```

`reply` says whether the answer can change the job. The job is never sent with
its NZB, its archive password or its source address.

### HTTP

`http.fetch` reaches only the hosts in `hosts`, and goes through the instance's
outbound proxy setting. An entry is a host name, `*.example.com` for every
sub-domain, an address, optionally with `:port` (without one, any port). Anything
else is refused (`host_denied`), including a redirect to a host that is not
listed. A **private, loopback or link-local address** (the home network, the
machine itself, the cloud metadata address) is reachable only when the entry
names that host or address itself; a wildcard never reaches one, even when a name
under it resolves there. The address is checked at connection time, so a name
that changes its answer cannot slip past. At most 8 requests per call, 256 KiB
request and 1 MiB response, 10 seconds each.

### Storage

`kv` is per plugin and kept in gonzbd's database by the main process: at most 256
keys, keys up to 128 characters, values up to 64 KiB of text, 1 MiB in all. A
write past that is refused with `limit`.

### Log

A plugin's log keeps the last 200 lines. Lines a plugin writes are limited to 10 a
second (a burst of 30) and 500 characters, credentials in them are masked, and
what is dropped is counted. gonzbd adds its own lines: failures, refused calls,
switching a plugin off. Warnings and errors also reach the
[activity log](usage.md), at most one entry in 30 seconds for each plugin.

## Remote plugins and the native API

When a remote plugin is first enabled, gonzbd makes its **credentials** and shows
them once: an **API key** (`gzp_...`) and a **signing secret**. Only the key's
SHA-256 is stored; the signing secret has to be kept to sign events, like a webhook's.
`POST /api/v1/plugins/{id}/key` replaces both.

The key is sent as `Authorization: Bearer <key>` (not as `X-Api-Key`, not in the
query string) and is scoped by the plugin's capabilities:

- `job.read`: the reads of the jobs, queue and history (`GET /api/v1/jobs/...`,
  `/api/v1/queue`, `/api/v1/history`).
- `job.write`: also the calls that change jobs, the queue and the history.
- Nothing else of the API, ever: no settings, no users or tokens, no other plugin,
  and not the queue's global pause. A plugin with neither capability has no working
  key. The key stops working while the plugin is disabled.

The calls are rate limited like any token and appear in the audit log under the
plugin's name.

## Failures and limits

A plugin that returns an error, throws, panics, crashes, answers late or invalidly
is **skipped and logged**; the job continues. After **5 failures in a row** gonzbd
switches the plugin off and records why: `disabled_reason` in the API, a line in
its log and an entry in the activity log. The reason survives a restart. Enabling
the plugin again clears it. One success ends a streak.

| Limit                     | JavaScript                         | WebAssembly                                        | Remote                   |
| ------------------------- | ---------------------------------- | -------------------------------------------------- | ------------------------ |
| Time per call             | Hard for code that runs; see below | Hard: the module is closed at the deadline         | The request is cancelled |
| Memory per call           | Estimated, see below               | Hard: the runtime refuses to grow past `memory_mb` | Not gonzbd's             |
| Files, sockets, processes | None are offered                   | None are offered                                   | Its own process          |

**Time.** Every call has a deadline (`timeout_ms`). JavaScript is interrupted
between instructions; WebAssembly is closed by the runtime, which checks the
deadline at function calls and loop iterations, so an endless loop stops. Whatever
the plugin does, the job's own task is released at the deadline plus 250 ms.
A regular expression match cannot be interrupted, so each match is limited to
250 ms: a longer one throws and ends the call as a time-limit failure. The one
thing JavaScript cannot be interrupted in is any other single built-in that does
not return: the job is released and the call is left to finish by itself, and
counts as a failure.

**Memory.** WebAssembly memory is capped by the runtime: `memory_mb` is the
maximum, a module that needs more does not start or fails when it grows. The
JavaScript engine has no heap cap, so gonzbd estimates. A sampler looks at the
process heap every 2 ms; once the heap has grown by half the limit it forces a
collection and stops the call if the live heap is more than `memory_mb` above where
it was when the call began. Garbage that is collected does not count. The
estimate is process-wide: memory that other parts of gonzbd retain during the call
is charged to the plugin, and a call can hold up to about half again the limit
(plus what it allocates in one sampling step) before it stops. Strings built in one
step by `repeat`, `padStart` and `padEnd` are refused beyond a quarter of the limit,
the call stack is limited to 256 frames, and everything that crosses into or out of
the plugin (arguments, results, replies, log lines, storage) is size limited. Treat
`memory_mb` of a JavaScript plugin as a safety net against runaway scripts, not as
a hard quota.

## Security model

A plugin is code someone else wrote, run on your download server. The model is to
give it nothing by default and to make everything it gets visible.

**What a plugin can do**

- Only what its enabled manifest declares, and only through the host API. Reading
  and changing jobs, a small store of its own, a log, HTTP to the hosts it listed.
- Change a job only at `job.added` and `postprocess.before_publish`, only the
  name, category, priority, pause and failure, and only with `job.write`.
- See jobs as `{id, name, category, state, priority, bytes}`.

**What it cannot do**

- Read the NZB, the archive password, the source address, settings, credentials,
  API keys, users, other plugins or their storage.
- Touch files: JavaScript has no file API and a WebAssembly module has no
  pre-opened directory. It cannot start processes or open sockets of its own.
- Reach a host it did not list, or the local network, loopback or the metadata
  address unless it named that host or address; a redirect cannot add hosts.
- Write to the database other than its own storage, or hold the download pipeline:
  hooks that can change a job have a deadline and default to no change, other events
  go through bounded queues.
- Run before an admin enabled it, or stay running after it failed repeatedly.

**What you are trusting**

- A **remote** plugin is its own process: it can do what that process can do. gonzbd
  only gives it the events you subscribed it to and the API key scoped to its
  capabilities. Declare the hosts it needs and nothing more, serve it over a network
  you trust, and check the signature of each event.
- A JavaScript or WebAssembly plugin runs in gonzbd's process. The engines are
  written in Go (no cgo) and isolate it from the process's memory, but a bug in an
  engine is a bug in gonzbd, and the JavaScript memory limit is an estimate. Install
  plugins from authors you trust, read what they ask for under `capabilities` and
  `hosts`, and keep the engines up to date.
- A plugin that is allowed `job.write` can fail or hold back your jobs. A plugin that
  is allowed `http` can send a job's name and category to the hosts it listed.
- The manifest is the declaration, not a review: gonzbd does not verify who wrote a
  plugin.

## Writing a plugin

The [SDK](https://github.com/piwi3910/gonzbd/tree/main/sdk) has an example of each kind:

- `sdk/examples/js-hello`: JavaScript, a single file.
- `sdk/examples/wasm-hello`: Go built with `GOOS=wasip1 GOARCH=wasm`, using
  `sdk/go/gonzbdplugin`. gonzbd's tests build it and run it in the plugin host.
- `sdk/examples/remote-hello`: a small Go HTTP service that verifies the signature
  and replies.

The Go package also builds on other platforms; set `gonzbdplugin.Transport` to
stand in for the host and test the plugin's logic with `go test`.
