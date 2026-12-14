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

## The plugin manager

Settings > Plugins lists every plugin with its state (running, off, switched off
after failures, unusable), its kind, where it came from and how its signature
fared. Select a plugin to see its description, what it may do (capabilities,
hosts, hooks), where it came from, its resource use and its log; from there you
enable or disable it, update it, make new credentials for a remote plugin or
remove it. Everything that changes what code runs needs an admin; a viewer sees
the list, the use and the log.

**Enabling** shows what the plugin asks for first when you did not approve it
already: a plugin that was put in the plugins folder by hand is shown for approval
the first time, and a plugin installed through the manager whose files now ask for
more than you approved is refused until you approve the difference.

**Resource use** is kept for the life of the plugin, also across a restart:

| Figure          | Meaning                                                                                                                                                                                                                                         |
| --------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Calls, failed   | Invocations, and the ones that failed (an error, a time-limit stop or an invalid reply).                                                                                                                                                        |
| Time spent      | The sum of the time of all calls, and the longest call.                                                                                                                                                                                         |
| Memory, highest | The highest memory sampled in a call. JavaScript: the growth of the heap while the call ran (an estimate, see Failures and limits). WebAssembly: the module's memory when it called the host. A remote plugin is its own process: not measured. |
| Storage         | The key-value store (keys and bytes) plus the plugin's files.                                                                                                                                                                                   |

The log is the one in [The host API](#the-host-api): the last 200 lines, what the
plugin wrote and what gonzbd recorded about it.

## Installing a plugin

Install from the dialog under Settings > Plugins > Install plugin. It never installs
on its first step: the package is downloaded or read, checked and parked for 15
minutes, and you are shown **what it asks for** (capabilities, hosts, hooks and the
interface slots it adds) and **how its signature fared**. You approve that, and for a
package that is not verified you confirm that, and only then are the files put in
place. There are three ways in:

- **From a file.** A `.zip` or `.tar.gz` of at most 32 MiB, with an optional
  signature file. The package holds the files of the plugin folder, either at its
  top or in one folder.
- **From a catalogue.** The address of a [catalogue](#catalogues): you see its
  plugins, pick one and gonzbd downloads it, checks the SHA-256 the catalogue lists
  and its signature.
- **A remote plugin, from its manifest address.** A remote plugin runs on another
  machine, so there is nothing to download but its `gonzbd-plugin.json`. It cannot be
  signed; you always confirm that.

Downloads go through the outbound proxy setting. They follow at most 5 redirects and
never from https to http. The address of a catalogue or manifest is an admin's
choice, so it may be on your own network; it is kept for updates, without a query or
credentials in what the API shows, and sealed in backups.

**Archives are read as carefully as the archives gonzbd unpacks for jobs.** A package
with an absolute path, a path that leaves its folder (`..`), a backslash or control
character in a name, a link of any kind or a device file is refused whole; so is one
with more than 256 files, more than 8 levels of folders, more than 64 MiB once
unpacked (counted as written, so a compressed bomb stops) or a file listed twice.
Nothing is written outside the staging folder. A plugin that does not load (a script
that does not compile, a module that is not WebAssembly) is refused at this step too.

### Approving what it asks for

The approval lists, in words:

| Item            | Shown as                                                                            |
| --------------- | ----------------------------------------------------------------------------------- |
| Capabilities    | The name of each and what it lets the plugin do, see [Capabilities](#capabilities). |
| Hosts           | The allow-list of its HTTP calls (a remote plugin's entry host included).           |
| Hooks           | The events it is told about.                                                        |
| Interface slots | The menu entries, pages and panels it adds, from the manifest's `ui` section.       |

gonzbd stores what you approved with the plugin. **An update that asks for more**
(a new capability, host, hook or slot) shows the difference marked New and needs you
to approve it again; confirming without it is refused. An update that asks for the
same or less needs no new approval. The same applies when you enable a plugin whose
files were replaced by hand.

### Updating, and going back

**Update** on a plugin installed from a catalogue or a manifest address downloads the
latest version from the same source and stages it like an installation; a plugin
installed from a file is updated by installing a new file with the same id. The
plugin **keeps its data**: key-value storage, state, credentials and settings stay
as they are, only its files change. A running plugin is stopped, its files are
replaced and it is started again; **if the new version does not start, the previous
files are put back and the plugin runs as before**, and the log says so.

### Removing a plugin

Remove stops the plugin, deletes its folder and **deletes its data for good**:
key-value storage, state, credentials, install record and counters. The screen asks
for a confirmation that says so; the API needs `?confirm=true`. Jobs and their
history are not touched.

## Signatures and trust

Plugin packages can be signed with **ed25519**. The signature is over the package's
SHA-256, so it covers every byte of the file; the manifest, with its capabilities, is
inside it.

- The **digest** is the SHA-256 of the package file (the `.zip` or `.tar.gz`), in
  lower-case hexadecimal.
- The **message** that is signed is the ASCII text `gonzbd-plugin-sha256:` followed
  by the digest. The prefix keeps a signature made for another purpose from passing
  as a package signature.
- The **key id** is the first 16 hexadecimal characters of the SHA-256 of the raw
  32-byte public key.
- The **signature document** is JSON, next to the package as `<package>.sig` (and
  the same fields in a catalogue entry):

```json
{
  "format": "gonzbd-plugin-signature",
  "version": 1,
  "algorithm": "ed25519",
  "key_id": "15cc10cfaf0fcba5",
  "sha256": "<digest of the package>",
  "signature": "<base64 of the 64-byte signature>"
}
```

gonzbd checks a signature against its **trusted keys**: the first-party key, which is
built into gonzbd and cannot be removed, and the keys you add under Settings >
Plugins > Trusted keys (or `POST /api/v1/plugin-trust-keys`). The outcome is one of:

| Outcome     | What it means                                                                                       | What you are asked                            |
| ----------- | --------------------------------------------------------------------------------------------------- | --------------------------------------------- |
| Valid       | The package is what the key's owner signed.                                                         | Only the capability approval                  |
| Unsigned    | There is no signature. gonzbd cannot tell who made it or whether it was changed.                    | A warning, and an explicit confirmation       |
| Unknown key | It is signed with a key you do not trust, so gonzbd cannot check it.                                | The same as unsigned, and it names the key id |
| Invalid     | The signature does not match the package: it was changed after signing, or the signature is forged. | Nothing: it is refused, there is no override  |

A catalogue's checksum is checked first: a download that is not the file the
catalogue lists is refused as a checksum mismatch.

### Signing your own plugins

The `gonzbd plugin` tool is for authors; it does not touch a running gonzbd:

```sh
gonzbd plugin keygen -out my.key             # private key (mode 0600) and the public key to share
gonzbd plugin pack   -o proper-first.zip proper-first/
gonzbd plugin sign   -key my.key proper-first.zip      # writes proper-first.zip.sig
gonzbd plugin verify -pub <public key> proper-first.zip
```

`sign` reads the key from `-key` or, for a CI job, from `GONZBD_PLUGIN_SIGNING_KEY`
(the content of the key file). Users add your public key under Trusted keys, then
install `proper-first.zip` with its `.sig` file, or list both in a catalogue.

## Catalogues

A catalogue is a JSON document served over HTTP(S) that lists plugins, each with its
versions, where to download them, their checksum and signature. It needs no server
beyond static files:

```json
{
  "format": "gonzbd-plugin-catalogue",
  "version": 1,
  "name": "My plugins",
  "plugins": [
    {
      "id": "proper-first",
      "name": "Proper and repack first",
      "description": "Starts jobs named PROPER or REPACK with high priority.",
      "kind": "js",
      "versions": [
        {
          "version": "1.2.0",
          "url": "packages/proper-first-1.2.0.zip",
          "sha256": "<digest of the package>",
          "signature": "<base64, as in the signature document>",
          "key_id": "<key id>",
          "min_gonzbd": "0.1.0",
          "capabilities": ["events", "job.write", "log"]
        }
      ]
    }
  ]
}
```

`url` may be relative to the catalogue. `sha256` is required; `signature` and
`key_id` are optional (an entry without them is listed as unsigned). The
`capabilities` and `hosts` of an entry are only a preview for the list: the manifest
inside the package is what is shown for approval and what counts. The highest version
is the latest. A catalogue is at most 2 MiB and lists at most 500 plugins.

## Plugins in backups

A backup holds the **files of every plugin** (`plugins/<id>/...`, plain files only: no
links, no staging folder) and, in its database snapshot, their **data**: key-value
storage, state, install records and the trusted keys. A **remote plugin's signing
secret** and the address a plugin was installed from are secrets: like server
passwords they are left out of the snapshot and travel sealed in `secrets.enc`, and a
restore with the backup key or passphrase brings them back (see [Backup and
restore](backup.md)). Restoring replaces the plugin folder with the backup's, keeps
the previous one as `plugins.pre-restore` next to it, and starts the plugins that
were enabled in the restored state. A backup made before plugins were included
carries no plugin files, and restoring it leaves the plugin folder alone.

## Native API for the manager

| Call                                           | Needs | What it does                                                                             |
| ---------------------------------------------- | ----- | ---------------------------------------------------------------------------------------- |
| `GET /api/v1/plugins`                          | read  | Lists the plugins, running or not                                                        |
| `GET /api/v1/plugins/{id}`                     | read  | One plugin, with its resource use                                                        |
| `POST /api/v1/plugins/rescan`                  | admin | Reads the plugins folder again                                                           |
| `POST /api/v1/plugins/{id}/enable`             | admin | Loads the plugin and starts its events; the body may carry `approve`                     |
| `POST /api/v1/plugins/{id}/disable`            | admin | Stops it                                                                                 |
| `GET /api/v1/plugins/{id}/log`                 | read  | The last 200 lines of its log                                                            |
| `POST /api/v1/plugins/{id}/key`                | admin | New credentials for a remote plugin, shown once                                          |
| `DELETE /api/v1/plugins/{id}/key`              | admin | Deletes them                                                                             |
| `POST /api/v1/plugin-installs`                 | admin | Stages a package: multipart `file` (+ `signature`), or JSON `{source, url, id, version}` |
| `POST /api/v1/plugin-installs/{token}/confirm` | admin | Installs the staged package: `{approve, accept_unsigned, enable}`                        |
| `DELETE /api/v1/plugin-installs/{token}`       | admin | Discards it                                                                              |
| `POST /api/v1/plugins/{id}/update`             | admin | Stages the update from the plugin's source                                               |
| `DELETE /api/v1/plugins/{id}?confirm=true`     | admin | Removes the plugin and its data                                                          |
| `POST /api/v1/plugin-catalogue`                | admin | Reads a catalogue `{url}`                                                                |
| `GET /api/v1/plugin-trust-keys`                | read  | The first-party key and the keys you added                                               |
| `POST /api/v1/plugin-trust-keys`               | admin | Trusts a public key `{public_key, label}`                                                |
| `DELETE /api/v1/plugin-trust-keys/{id}`        | admin | Stops trusting a key (not the first-party key)                                           |

The shapes are in [`api/openapi.yaml`](https://github.com/piwi3910/gonzbd/blob/main/api/openapi.yaml).
Errors carry a stable `reason`: `approval_required`, `unsigned_confirm_required`,
`bad_signature`, `checksum_mismatch`, `invalid_package`, `update_failed`. Staging,
installing, updating, removing, enabling, disabling, key changes and trusted key
changes are written to the audit log.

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
