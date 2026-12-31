# Plugins

A plugin is a small program that Gonzo calls at fixed points in a job's life.
It can look at a job and, at two of those points, change it: rename it, move it
to another category, change its priority, hold it back or fail it. Plugins are
for the things that are too particular for a setting, such as "audiobooks go to
their own category" or "tell my chat when a job is done".

You choose the form of a plugin:

| Kind     | Written in                                                                             | Runs                                                                       | Good for                                                  |
| -------- | -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------- | --------------------------------------------------------- |
| `js`     | JavaScript, no build step, no Node.js                                                  | Inside Gonzo, in a pure-Go engine ([goja](https://github.com/dop251/goja)) | Small rules and glue                                      |
| `wasm`   | Anything that builds to WebAssembly (WASI), for example Go with the standard toolchain | Inside Gonzo, in a pure-Go runtime ([wazero](https://wazero.io/))          | Plugins you want to ship as one file, in a typed language |
| `remote` | Anything that serves HTTP                                                              | In its own process, anywhere Gonzo can reach                               | Heavy work, other libraries, existing services            |

All three kinds share one manifest, one set of capabilities and one host API,
so a plugin can change kind without changing what it is allowed to do. Nothing
runs until an admin enables it. A plugin can also add to the interface: menu entries,
pages, panels and a settings form, see [the interface of a plugin](#the-interface-of-a-plugin). The [SDK](https://github.com/piwi3910/gonzo/tree/main/sdk)
has one example of each kind with a README.

## First-party plugins

Gonzo ships three plugins of its own. Each is useful on its own and shows something a built-in setting
cannot do. They are in the first-party [catalogue](#catalogues) (`plugins/catalogue.json` in the
repository, packages in `plugins/dist/`), signed with the first-party key, so the manager shows them as
verified. The catalogue's address, for Settings > Plugins > Install plugin > From a catalogue, is
`https://raw.githubusercontent.com/piwi3910/gonzo/main/plugins/catalogue.json`.

| Plugin                                                  | Kind     | What it does                                                                                      |
| ------------------------------------------------------- | -------- | ------------------------------------------------------------------------------------------------- |
| [Indexer link for failed jobs](plugins/failure-link.md) | `js`     | A button in the details of a failed job that opens the page of the indexer the release came from. |
| [Clean up the output](plugins/cleanup.md)               | `wasm`   | Removes the files your rules name from a job's output before it is published.                     |
| [Job tags](plugins/tagging.md)                          | `remote` | A service you run tags each new job from rules on its name, category and size.                    |

Their sources are in `plugins/<id>/` and `make plugins` builds the packages (reproducibly: the same
sources and Go version give the same bytes, so the checksum and the signature stay valid).

## Where plugins live

Each plugin is a folder in `plugins/` under the state directory (`/config` in the
container, so a read-only root filesystem is fine):

```text
/config/plugins/
  proper-first/
    gonzo-plugin.json     the manifest
    index.js               the entry (js) or plugin.wasm (wasm)
```

The folder's name is the plugin's id. Gonzo reads the folders at start and on
`POST /api/v1/plugins/rescan`. A folder with an invalid manifest is listed with
the reason and is never run.

## The plugin manager

Settings > Plugins lists every plugin in a table with its state (running, off, switched off
after failures, unusable), its kind, where it came from and how its signature
fared. Select a plugin to see its description, what it may do (capabilities,
hosts, hooks, and how many hosts it may reach on the network), where it came from, its resource use and its log; from there you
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
plugin wrote and what Gonzo recorded about it.

## Installing a plugin

Install from the dialog under Settings > Plugins > Install plugin. It never installs
on its first step: the package is downloaded or read, checked and parked for 15
minutes (at most 8 packages wait at once), and you are shown **what it asks for** (capabilities, hosts, hooks and the
interface slots it adds) and **how its signature fared**. You approve that, and for a
package that is not verified you confirm that, and only then are the files put in
place. There are three ways in:

- **From a file.** A `.zip` or `.tar.gz` of at most 32 MiB, with an optional
  signature file. The package holds the files of the plugin folder, either at its
  top or in one folder.
- **From a catalogue.** The address of a [catalogue](#catalogues): you see its
  plugins, pick one and Gonzo downloads it, checks the SHA-256 the catalogue lists
  and its signature.
- **A remote plugin, from its manifest address.** A remote plugin runs on another
  machine, so there is nothing to download but its `gonzo-plugin.json`. It cannot be
  signed; you always confirm that.

Downloads go through the outbound proxy setting. They follow at most 5 redirects and
never from https to http. The address of a catalogue or manifest is an admin's
choice, so it may be on your own network; it is kept for updates, without a query or
credentials in what the API shows, and sealed in backups.

**Archives are read as carefully as the archives Gonzo unpacks for jobs.** A package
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

Gonzo stores what you approved with the plugin. **An update that asks for more**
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
- The **message** that is signed is the ASCII text `gonzo-plugin-sha256:` followed
  by the digest. The prefix keeps a signature made for another purpose from passing
  as a package signature.
- The **key id** is the first 16 hexadecimal characters of the SHA-256 of the raw
  32-byte public key.
- The **signature document** is JSON, next to the package as `<package>.sig` (and
  the same fields in a catalogue entry):

```json
{
  "format": "gonzo-plugin-signature",
  "version": 1,
  "algorithm": "ed25519",
  "key_id": "15cc10cfaf0fcba5",
  "sha256": "<digest of the package>",
  "signature": "<base64 of the 64-byte signature>"
}
```

Gonzo checks a signature against its **trusted keys**: the first-party key, which is
built into Gonzo and cannot be removed, and the keys you add (at most 32) under Settings >
Plugins > Trusted keys (or `POST /api/v1/plugin-trust-keys`). The outcome is one of:

| Outcome     | What it means                                                                                       | What you are asked                            |
| ----------- | --------------------------------------------------------------------------------------------------- | --------------------------------------------- |
| Valid       | The package is what the key's owner signed.                                                         | Only the capability approval                  |
| Unsigned    | There is no signature. Gonzo cannot tell who made it or whether it was changed.                     | A warning, and an explicit confirmation       |
| Unknown key | It is signed with a key you do not trust, so Gonzo cannot check it.                                 | The same as unsigned, and it names the key id |
| Invalid     | The signature does not match the package: it was changed after signing, or the signature is forged. | Nothing: it is refused, there is no override  |

Settings > Plugins has a **Plugin policy** panel with the switch **Allow unsigned plugins** (it is the same setting as the one in Settings > General), (`allow_unsigned_plugins` of `PUT /api/v1/settings/general`),
off until you turn it on. While it is off, a package that is not signed by a trusted key (unsigned, or signed with
a key you do not trust) cannot be installed or updated: staging and confirming answer 403 with the reason
`unsigned_plugins_not_allowed`, and a remote plugin installed from a manifest address is refused too, because it is
never signed. A package signed by a trusted key installs whatever the switch says, and plugins installed earlier
keep running, switch on and off as before. Turning the switch on or off is one audit entry and one Activity entry
(`audit.plugin.allow_unsigned`, param `allowed`).

A catalogue's checksum is checked first: a download that is not the file the
catalogue lists is refused as a checksum mismatch.

### Signing your own plugins

The `gonzod plugin` tool is for authors; it does not touch a running Gonzo:

```sh
gonzod plugin keygen -out my.key             # private key (mode 0600) and the public key to share
gonzod plugin pack   -o proper-first.zip proper-first/
gonzod plugin sign   -key my.key proper-first.zip      # writes proper-first.zip.sig
gonzod plugin verify -pub <public key> proper-first.zip
```

`sign` reads the key from `-key` or, for a CI job, from `GONZO_PLUGIN_SIGNING_KEY`
(the content of the key file). Users add your public key under Trusted keys, then
install `proper-first.zip` with its `.sig` file, or list both in a catalogue.

## Catalogues

A catalogue is a JSON document served over HTTP(S) that lists plugins, each with its
versions, where to download them, their checksum and signature. It needs no server
beyond static files:

```json
{
  "format": "gonzo-plugin-catalogue",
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
          "min_gonzo": "0.1.0",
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
| `PUT /api/v1/plugins/{id}/network`             | admin | Grants or revokes its network access `{granted}`                                         |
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
| `GET /api/v1/plugins/{id}/settings`            | read  | The values of the plugin's settings form                                                 |
| `PUT /api/v1/plugins/{id}/settings`            | admin | Saves them                                                                               |
| `POST /api/v1/plugins/{id}/bridge`             | read  | What the bridge of a plugin page sends; the methods that change something need write     |

The shapes are in [`api/openapi.yaml`](https://github.com/piwi3910/gonzo/blob/main/api/openapi.yaml).
Errors carry a stable `reason`: `approval_required`, `unsigned_confirm_required`,
`unsigned_plugins_not_allowed` (403, `allow_unsigned_plugins` is off), `plugin_no_network`,
`bad_signature`, `checksum_mismatch`, `invalid_package`, `update_failed`,
`confirm_required` (a removal without `?confirm=true`) and `no_source` (an
update of a plugin that has no source address). Staging,
installing, updating, removing, enabling, disabling, key changes and trusted key
changes are written to the audit log.

## The manifest

`gonzo-plugin.json`:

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
  "min_gonzo": "0.1.0",
  "limits": { "timeout_ms": 2000, "memory_mb": 32 },
  "settings": {}
}
```

| Field                            | Meaning                                                                                                                                                                    |
| -------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `id`                             | 2 to 40 characters: lower-case letters, digits, hyphens, starting with a letter or digit. Must be the folder's name.                                                       |
| `name`, `version`, `description` | For people. `name` is 1 to 80 characters, `description` at most 500. The version looks like `1.2.3`.                                                                       |
| `kind`                           | `js`, `wasm` or `remote`.                                                                                                                                                  |
| `entry`                          | `js`, `wasm`: a `.js` or `.wasm` file inside the folder (a link that leaves the folder is refused). `remote`: the `http://` or `https://` URL events are posted to.        |
| `capabilities`                   | What the plugin may do, see below. Anything not listed is refused.                                                                                                         |
| `hooks`                          | The events it subscribes to. Needs the `events` capability.                                                                                                                |
| `hosts`                          | The allow-list of its HTTP calls, at most 32 entries. A `remote` plugin's entry host must be listed too.                                                                   |
| `min_gonzo`                      | The oldest Gonzo that works with it. A plugin that needs a newer Gonzo is listed as unusable.                                                                              |
| `limits`                         | `timeout_ms` (1 to 10000, default 2000) and `memory_mb` (4 to 256, default 32). They can lower the defaults for a plugin that needs less, or raise them up to the maximum. |
| `settings`                       | The plugin's settings form, see [the settings form](#the-settings-form). `{}` is a form without fields.                                                                    |
| `ui`                             | Menu entries, pages and panels, see [the interface of a plugin](#the-interface-of-a-plugin). Needs the `ui` capability.                                                    |

A manifest with an unknown field, an unknown capability or hook, hooks without
`events`, `http` without `hosts`, `hosts` without `http` (a `remote` plugin excepted), a
`files` capability on a `remote` plugin or without the
`postprocess.before_publish` hook, a settings form without `kv`, or limits past
the maximum is refused: a typo must not silently change what a plugin may do.
At most 64 plugin folders are read.

## Capabilities

A host call needs the capability that guards it. A call without it is refused
with the error code `capability_denied`, and the refusal is written to the
plugin's log.

| Capability  | Allows                                                                                                                     |
| ----------- | -------------------------------------------------------------------------------------------------------------------------- |
| `events`    | Receiving the hooks listed in `hooks`.                                                                                     |
| `job.read`  | Reading a job (`job.get`). For a remote plugin, read calls of the native API with its key.                                 |
| `job.write` | Changing a job: in the reply of a hook, with `job.change`, and for a remote plugin with its key.                           |
| `http`      | HTTP requests to the hosts in `hosts` (`http.fetch`).                                                                      |
| `kv`        | A small key-value store of its own, and its settings form (`settings.get`).                                                |
| `log`       | Writing to its log.                                                                                                        |
| `files`     | Listing and removing files in the job's staged output at `postprocess.before_publish`, see [Files](#files). `js`, `wasm`.  |
| `ui`        | Adding menu entries, pages and panels (`ui`), shown in a sandboxed frame; see [the interface](#the-interface-of-a-plugin). |

## Hooks

| Hook                                                                                                                                  | When                                                                     | Can change the job |
| ------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------ | ------------------ |
| `job.added`                                                                                                                           | A job is about to start downloading, before the first article is fetched | Yes                |
| `postprocess.before_publish`                                                                                                          | Post-processing is done and the output is about to be published          | Yes                |
| `job.completed`                                                                                                                       | The job finished and its output is published                             | No                 |
| `job.failed`                                                                                                                          | The job failed                                                           | No                 |
| `queue.finished`, `queue.paused`, `queue.resumed`, `disk.low`, `server.down`, `quota.low`, `update.available`, `backup.upload_failed` | As in [notifications](notifications.md)                                  | No                 |

`job.added` runs once for each job, when the job starts, on that job's own task:
a plugin that takes its whole time limit delays only that job's start. Gonzo
records that the hook ran, so it never runs again for the same job, not even
after a restart (the record is committed before the plugin is called, so a crash
after the call does not repeat it; with no plugin subscribed it is written lazily).
`postprocess.before_publish` runs
inside the finalize step, once the output is staged: the plugins see the job and, with the `files`
capability, the staged files; the output is published from the job and the staged tree as the plugins
left them.

The two hooks that can change the job are **synchronous**: Gonzo waits for the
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

A reply of a synchronous hook may also write to the plugin's storage, for a plugin that has no
host API of its own, which is what a remote plugin is:

```json
{ "store": { "tags.5f0c": "[\"4K\",\"Big\"]" } }
```

`store` needs the `kv` capability. It takes at most 16 keys, each with a prefix (`tags.<id>`: text,
a dot, text) and not starting with `settings.`, and values as for `kv.set`. A write that finds the
prefix full keeps the 200 most recent keys of it and drops the oldest, so a plugin that records
something for every job never fills its storage. A refused `store` counts as a failure of the call.

## The host API

The same operations exist for every kind. Arguments and results are JSON.

| Operation      | Capability  | Arguments                                         | Result                                         |
| -------------- | ----------- | ------------------------------------------------- | ---------------------------------------------- |
| `log`          | `log`       | `level` (`debug`, `info`, `warn`, `error`), `msg` | `{logged}`                                     |
| `job.get`      | `job.read`  | `id`                                              | `{id, name, category, state, priority, bytes}` |
| `job.change`   | `job.write` | `id`, `change` (as in the reply)                  | `{changed}`                                    |
| `http.fetch`   | `http`      | `url`, `method`, `headers`, `body`, `timeout_ms`  | `{status, headers, body, truncated}`           |
| `kv.get`       | `kv`        | `key`                                             | `{found, value}`                               |
| `kv.set`       | `kv`        | `key`, `value`                                    | `{stored}`                                     |
| `kv.delete`    | `kv`        | `key`                                             | `{deleted}`                                    |
| `kv.list`      | `kv`        | `prefix`                                          | `{keys}`                                       |
| `settings.get` | `kv`        | `key` (optional)                                  | `{found, value}`, or `{values}` without a key  |
| `plugin.info`  | none        |                                                   | `{id, version, hook}`                          |
| `files.list`   | `files`     |                                                   | `{files: [{path, size, kind}], truncated}`     |
| `files.remove` | `files`     | `paths`                                           | `{removed, missing, kept}`                     |

`job.get` also takes `detail: true` (JavaScript: `gonzo.job.get(id, true)`), which adds where the
job came from: `source_host`, the host the NZB was fetched from (never the address, which can hold
an indexer's key), and `meta`, the meta tags of the NZB's head by lower-case name (at most 20 names
with a few short values each; a name that says it holds a password, key or token is left out).

One invocation may make at most 64 host calls (8 of them `http.fetch`); arguments
are limited to 512 KiB, a result to 2 MiB and a hook's reply to 64 KiB. At
`postprocess.before_publish`, `job.change` cannot set `fail`: the job fails
through the reply of the hook.

A refused or failed call carries a stable `code`: `capability_denied`,
`bad_request`, `not_found`, `limit`, `host_denied` or `failed`.

**JavaScript.** `onEvent(event)` is called for each event. The host API is the
global `gonzo` object, `console.log`, `info`, `warn` and `error` write to the
log:

```js
function onEvent(event) {
  if (event.type !== "job.added") return;
  const n = Number(gonzo.kv.get("seen") || 0) + 1;
  gonzo.kv.set("seen", String(n));
  const r = gonzo.http.fetch({
    url: "https://api.example.com/x",
    method: "GET",
  });
  if (r.status === 200) return { change: { category: "tv" } };
}
```

`gonzo.log(level, msg)`, `gonzo.job.get(id)`, `gonzo.job.change(id, change)`,
`gonzo.http.fetch(request)`, `gonzo.kv.get/set/delete/list`. A refused call
throws an `Error` with a `code` property. The engine supports ES2015 and most
later features. There is no `require`, no module loader, no timers and no
`fetch`; `async` functions are not supported (return the reply directly). Every
call starts in a fresh engine, so a plugin keeps state in `kv`, not in variables.

**WebAssembly.** A plugin is a WASI command. Gonzo starts the module for each
event, writes the event as JSON to its standard input and reads the reply from
its standard output; what it writes to standard error goes to its log. The
module imports two functions from the module `gonzo`: `call(op_ptr, op_len,
arg_ptr, arg_len) -> len` and `result(ptr, cap) -> len`, which run an operation
and copy its answer (`{"ok": ...}` or `{"error": {"code", "message"}}`). Go
plugins do not need to know this: the package
`github.com/piwi3910/gonzo/sdk/go/gonzoplugin` wraps it, and the standard
toolchain builds the module:

```sh
GOOS=wasip1 GOARCH=wasm go build -o plugin.wasm .
```

**Remote.** Gonzo POSTs each event as JSON to `entry`, signed like a custom
webhook: `X-Gonzo-Signature: sha256=<hex HMAC-SHA256 of the body>` with the
plugin's signing secret, plus `X-Gonzo-Event`, `X-Gonzo-Delivery` and
`X-Gonzo-Plugin`. A synchronous hook reads the 2xx answer as the reply (empty or
`204` means no change); redirects are not followed. A remote plugin has no
`gonzo.*` functions: it is its own process. It calls Gonzo's native API with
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
its NZB, its archive password or its source address. An event sent to a **remote** plugin that has
a settings form also carries `settings`: the saved values of the form, secrets left out, because a
remote plugin has no `settings.get`.

### Files

The `files` capability (`js` and `wasm` plugins, hook `postprocess.before_publish`, which a manifest
that asks for it has to subscribe to) lists and removes files of the job's **staged output**: the tree
Gonzo has built and is about to publish. It is made of hard links to the job's downloaded files, so
removing a file from it never removes a downloaded file and a retry keeps everything.

`files.list` returns the files and links of the tree (not folders, at most 5000, `truncated` says the
list was cut). `files.remove` takes 1 to 1000 `paths` as `files.list` gave them and removes files,
links and empty folders; it answers how many were `removed`, `missing` and `kept` (a folder that still
holds files). The folder is enforced by Gonzo, with the guards of archive extraction: a path that is
absolute, has `..`, a backslash or a control character, is not in its plain form (`./a`, `a//b`, `a/`)
or goes through a link is refused with `bad_request`, and one such path refuses the whole call before
anything is removed. A link as the last element is removed itself and never followed, and the removal
goes through a handle on the folder, so a link that appears between the check and the removal cannot
lead out of it. At any other hook the operations answer `not_found`; without the capability,
`capability_denied`. If the plugins leave no file at all, the job fails with that reason instead of
publishing an empty output. [Clean up the output](plugins/cleanup.md) is the first-party plugin that
uses it.

### HTTP

A plugin that asked for `http` has its network access granted when you approve the install. You can revoke it
afterwards and grant it again without a reinstall: `PUT /api/v1/plugins/{id}/network` with `{"granted": false}`
or `{"granted": true}`. The plugin answer carries `network` (`granted` and the `hosts` allow-list). A revoke holds
from the next host call of a running plugin, which is refused with `denied` and a line in the plugin's log; the
plugin keeps running and keeps its other capabilities, and the choice survives a restart and an update. The
call answers 409 `plugin_no_network` for a plugin that never asked for `http`. Each change is one audit entry
and one Activity entry (`audit.plugin.network`, params `granted`, `plugin`, `name`); a call that changes nothing
records nothing.

`http.fetch` reaches only the hosts in `hosts`, and goes through the instance's
outbound proxy setting. An entry is a host name, `*.example.com` for every
sub-domain, an address, optionally with `:port` (without one, any port). Anything
else is refused (`host_denied`), including a redirect to a host that is not
listed (at most 3 redirects are followed). A **private, loopback or link-local address** (the home network, the
machine itself, the cloud metadata address) is reachable only when the entry
names that host or address itself; a wildcard never reaches one, even when a name
under it resolves there. The address is checked at connection time, so a name
that changes its answer cannot slip past. At most 8 requests per call, 256 KiB
request and 1 MiB response, 10 seconds each.

The name of a host is looked up with the DNS servers and the IPv6 setting of Settings, Network and proxy
(`dns_servers`, `ipv6`), like every other outbound connection of Gonzo. The same holds for installing or updating
a plugin from a link and for the events a remote plugin receives.

### Storage

`kv` is per plugin and kept in Gonzo's database by the main process: at most 256
keys, keys up to 128 characters, values up to 64 KiB of text, 1 MiB in all. A
write past that is refused with `limit`.

### Log

A plugin's log keeps the last 200 lines. Lines a plugin writes are limited to 10 a
second (a burst of 30) and 500 characters, credentials in them are masked, and
what is dropped is counted. Gonzo adds its own lines: failures, refused calls,
switching a plugin off. Warnings and errors also reach the
[Activity](usage.md), at most one entry in 30 seconds for each plugin.

## The interface of a plugin

A plugin that declares the `ui` capability can add four things to Gonzo's interface. It
adds them only while it is enabled, and only what its manifest names; it cannot draw
anywhere else.

| What          | Declared in | Where it shows                                                                                           |
| ------------- | ----------- | -------------------------------------------------------------------------------------------------------- |
| Menu entry    | `ui.menu`   | The main navigation, before Settings, and the More sheet on a phone. It opens one of the plugin's pages. |
| Page          | `ui.pages`  | `#/plugins/<id>/<page>`, below the usual page head.                                                      |
| Panel         | `ui.panels` | A fixed slot: `job-detail`, `history-detail` (the details of a finished job) or `dashboard`.             |
| Settings form | `settings`  | Settings, in the group Plugin settings: one pane for each plugin that has a form.                        |

```json
{
  "capabilities": ["ui", "kv", "job.read"],
  "ui": {
    "dir": "ui",
    "menu": [
      {
        "id": "main",
        "icon": "puzzle",
        "label": { "en": "Hello", "nl": "Hallo" },
        "page": "main"
      }
    ],
    "pages": [
      {
        "id": "main",
        "title": { "en": "Hello from a plugin" },
        "entry": "index.html"
      }
    ],
    "panels": [
      {
        "id": "job",
        "slot": "job-detail",
        "title": { "en": "Seen by hello" },
        "entry": "panel.html",
        "height": 120
      }
    ]
  }
}
```

| Field       | Meaning                                                                                                                                                                                                                                                                                  |
| ----------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ui.dir`    | The folder of the plugin that is served, default `ui`. It must be a folder below the plugin's own: the manifest, the entry and everything beside it stay out of reach.                                                                                                                   |
| `ui.menu`   | At most 8 entries: `id`, `icon`, `label` and the `page` it opens. The icon is one of `puzzle`, `plug`, `star`, `bell`, `chart-column`, `list`, `folder`, `tag`, `wrench`, `globe`, `rss`, `search`, `calendar-clock`, `activity`, `zap`, `shield`, `link`, `flag`, `bookmark`, `layers`. |
| `ui.pages`  | At most 16: `id`, `title` and the `entry`, an `.html` file inside `ui.dir`. A file served from `ui.dir` is at most 8 MiB.                                                                                                                                                                |
| `ui.panels` | At most 8: `id`, `slot`, `title`, `entry` and the starting `height` (80 to 800 pixels, default 200). A panel can ask for another height with `resize`.                                                                                                                                   |

A `label` or `title` is a text for each locale (`en`, `nl`, `pt-BR`). English is required and is what
a language without its own text shows. A manifest that names an icon outside the set, a page that
does not exist, a slot that is not listed, a folder that leaves the plugin's own, or `ui` without the
`ui` capability (or the capability without `ui`) is refused.

### How a page is shown

Gonzo serves the files of `ui.dir` under `/plugin-ui/<id>/` and the interface shows a page or
panel in an `iframe` with `sandbox="allow-scripts"` and nothing else:

- **No origin.** There is no `allow-same-origin`, so the page has an opaque origin. It cannot read
  Gonzo's session cookie (`document.cookie` throws), cannot use `localStorage`, cannot reach
  `parent.document`, and cannot make a request to Gonzo's API that carries the session.
- **No way out.** There is no `allow-top-navigation`, `allow-popups` or `allow-forms`: the page
  cannot navigate the interface away, open windows or submit forms.
- **A strict policy.** Every response under `/plugin-ui/` carries
  `Content-Security-Policy: default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline';
img-src 'self' data:; connect-src 'none'; frame-ancestors 'self'; sandbox allow-scripts`, plus
  `X-Content-Type-Options: nosniff` and `Referrer-Policy: no-referrer`. Scripts are files of the
  plugin (no inline script, no `eval`); styles may be inline; there is no `fetch`, XHR, WebSocket
  or form target; only Gonzo's own page may frame it. The `sandbox` directive means a page that
  is opened on its own has no origin either.
- **Stays in its frame.** Gonzo's own pages carry `Content-Security-Policy: frame-src 'self';
child-src 'self'`, so a frame can load only Gonzo's own addresses: a page that sends its frame
  to another site gets an error page and no request goes out. A page can still send it to a page of
  another plugin or to one of its own, so the bridge does not trust the frame but the document: it
  talks over a channel (a `MessageChannel`) that Gonzo opens after the load it asked for, and a
  document the frame reached on its own, by any later load, never gets the port and has the old one
  closed. Requests posted to the window are not read at all.
- **No cookies.** The path is outside `/api`: Gonzo does not read the `Cookie` header there and
  sets no cookie, so what a page gets does not depend on who asks. The files of a plugin are not
  secret, and `/plugin-ui/<id>/` answers only while the plugin is enabled and has the `ui`
  capability.
- **Confined files.** Only regular files of a known type (`.html`, `.js`, `.mjs`, `.css`, `.json`,
  `.txt`, `.svg`, `.png`, `.jpg`, `.gif`, `.webp`, `.ico`, `.woff2`, `.map`) of `ui.dir` are served.
  A `..` segment, a backslash, a hidden file, a symbolic link that leaves the folder, and anything
  of the plugin outside `ui.dir` answer `404`. A directory answers its `index.html`.

### The bridge

A page reaches Gonzo only over a **port** that Gonzo gives it. When the page that Gonzo asked the
frame to load has loaded, Gonzo creates a `MessageChannel` and posts one message to the page's
window, with the channel's second port transferred:

```text
gonzo -> window   { "gonzo": "gonzo:init", "version": 1 }   + the port in event.ports[0]
```

Everything else is one JSON object on that port. A page waits for the init message (a call made
before it arrives waits too, in the SDK) and takes the port only from the window that framed it
(`event.source === parent`):

```text
page -> gonzo   { "gonzo": 1, "id": "7", "method": "storage.get", "params": { "key": "seen" } }
gonzo -> page   { "gonzo": 1, "id": "7", "result": { "found": true, "value": "12" } }
                 { "gonzo": 1, "id": "7", "error": { "code": "capability_denied", "message": "..." } }
gonzo -> page   { "gonzo": 1, "event": "theme" | "locale", "data": { ... } }   after the page said hello
```

Gonzo answers a request only on the port, with `"gonzo": 1`, an `id` that is a text or a number, a
`method` of the list below and `params` that are an object. Anything else is ignored without a reply,
and so is everything posted to the window by anyone, a page of the frame or not: the port is the
proof that the document is the one Gonzo loaded. A load the interface did not start (the page set
`location`, followed a link, or was redirected) closes the port and no new one is made until Gonzo
sets the frame's address again for another page. At most 8 calls of a frame wait for an answer at once
(`limit`). The SDK file
[`gonzo-ui.js`](https://github.com/piwi3910/gonzo/tree/main/sdk/examples/js-hello/ui/gonzo-ui.js)
is the page's side: `gonzoUI.ready()`, `gonzoUI.call(method, params)` and `gonzoUI.on(event, fn)`.

| Method                                        | Needs       | Does                                                                                                                                                                                                |
| --------------------------------------------- | ----------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `hello`, `info`                               | nothing     | The plugin, its capabilities, the methods it may call, `kind` (`page` or `panel`), `page` (the id), `context` (a panel of a job page gets `{ "job": "<id>" }`), `locale`, `theme` and `tokens`.     |
| `theme.get`, `locale.get`                     | nothing     | `{ theme, tokens }` and `{ locale }`.                                                                                                                                                               |
| `resize` `{ height }`                         | nothing     | A panel's height in pixels (40 to 1200). A page fills the space and ignores it.                                                                                                                     |
| `navigate` `{ path }`                         | nothing     | Opens a screen of the interface, for example `downloads` or `job/<id>`; the earlier `queue`, `dashboard` and `search` still work. Never an address outside it.                                      |
| `open` `{ url }`                              | nothing     | Asks the browser to open an `http://` or `https://` address (no credentials, at most 2000 characters) in a new tab with no opener. The browser allows it only as the result of a click in the page. |
| `jobs.get` `{ id }`                           | `job.read`  | `{ id, name, category, state, priority, bytes }`.                                                                                                                                                   |
| `jobs.change` `{ id, change }`                | `job.write` | The `change` of a hook's reply: name, category, priority, pause, fail.                                                                                                                              |
| `storage.get`, `.set`, `.delete`, `.list`     | `kv`        | The plugin's own storage, as `kv.*` of the host API.                                                                                                                                                |
| `http.fetch` `{ url, method, headers, body }` | `http`      | A request made by Gonzo to a host in `hosts`, with the limits of [HTTP](#http); the page has no network.                                                                                            |
| `log` `{ level, msg }`                        | `log`       | A line in the plugin's log.                                                                                                                                                                         |

A method that is not in the table answers `unknown_method`; a method whose capability the plugin did
not declare answers `capability_denied`. The interface checks that first and does not send the call;
a call that is sent goes to `POST /api/v1/plugins/<id>/bridge`, where the server **checks the
capability again** (and that the plugin is on and has `ui`), so a page that was changed in the
browser still cannot do more than its manifest allows. The call runs as the signed-in user's
session: any account that reads may use the bridge to read (`jobs.get`, `storage.get`, `storage.list`,
`log`, and the methods that need nothing), and the methods that change something (`jobs.change`,
`storage.set`, `storage.delete`, `http.fetch`) need an account that writes, an admin. A read-only
account's page runs them as a `403` with the code `read_only`. The settings of the plugin, which can hold secrets, are not reachable from a page.

### Theme and language

`hello` returns `theme` (`light` or `dark`) and `tokens`: the colours of the interface resolved to
values (`bg`, `surface`, `raised`, `hover`, `border`, `text`, `text-2`, `muted`, `accent`, `good`,
`warn`, `bad`, `info`, `primary`, `primary-text`, `focus`). `gonzoUI.ready()` sets them on the page as
CSS variables `--gz-<name>` and `data-theme`, and again when the person switches theme (the `theme`
event) or language (the `locale` event). A page that paints with them matches Gonzo in both themes.

### The settings form

`settings` is a form that Gonzo draws with its own components, so a plugin has no code in the
Settings page. It needs the `kv` capability, because the values are kept in the plugin's storage.

```json
"settings": {
  "fields": [
    { "key": "webhook", "type": "text", "label": { "en": "Webhook address" }, "help": { "en": "Where it goes." },
      "required": true, "pattern": "https://.+" },
    { "key": "token", "type": "secret", "label": { "en": "Token" } },
    { "key": "retries", "type": "number", "label": { "en": "Retries" }, "integer": true, "min": 0, "max": 5, "default": 2 },
    { "key": "loud", "type": "boolean", "label": { "en": "Loud messages" } },
    { "key": "mode", "type": "select", "label": { "en": "Mode" }, "default": "short",
      "options": [ { "value": "short", "label": { "en": "Short" } }, { "value": "long", "label": { "en": "Long" } } ] },
    { "key": "tags", "type": "list", "label": { "en": "Tags" }, "max_items": 10 }
  ]
}
```

| Type      | Value             | Rules                                                                                                              |
| --------- | ----------------- | ------------------------------------------------------------------------------------------------------------------ |
| `text`    | text              | `max_length` (default 1000, at most 8000), `pattern` (a regular expression the whole text matches), `placeholder`. |
| `secret`  | text              | At most 4096 characters. Never returned by the API; no `default`.                                                  |
| `number`  | number            | `min`, `max`, `integer`.                                                                                           |
| `boolean` | `true` or `false` |                                                                                                                    |
| `select`  | one of `options`  | `options`: `value` and `label` for each.                                                                           |
| `list`    | list of texts     | `max_items` (default 50, at most 200); each entry at most 500 characters.                                          |

Every field has a `key` (lower-case letters, digits, underscores), a `label` and optionally a `help`,
both per locale (English required). `required` refuses an empty value, `default` is the value until one is
saved. A form has at most 40 fields. The empty `{}` of earlier manifests is a form without fields.

Settings shows one pane for each plugin that has a form (also while it is off, so it can be filled
in first). The pane checks a value before it sends it and shows the server's refusal next to its
field. `PUT /api/v1/plugins/<id>/settings` takes `{ "values": { ... } }` with only the fields that change:
a missing field stays, `null` returns it to its default, and a secret is sent as text, never empty.
The update is saved whole or not at all. The values are kept as `settings.<key>` in the
plugin's storage. A **secret** is kept apart, in its own table: the API returns only which secrets are
set (`secrets_set`), the pane shows that one is saved and never its value, and backups seal it with the
other secrets. The plugin reads its settings, secrets included, with `settings.get` (`gonzo.settings.get("key")`
in JavaScript, no argument for all of them).
Plain `text` settings and everything a plugin writes to its storage (`kv`) are stored unsealed, in the
clear in the database and in backups, so anything secret, such as a token or a URL that carries one, belongs in a `secret` field.

## Remote plugins and the native API

When a remote plugin is first enabled, Gonzo makes its **credentials** and shows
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
is **skipped and logged**; the job continues. After **5 failures in a row** Gonzo
switches the plugin off and records why: `disabled_reason` in the API, a line in
its log and an entry in Activity. The reason survives a restart. Enabling
the plugin again clears it. One success ends a streak.

| Limit                     | JavaScript                         | WebAssembly                                        | Remote                   |
| ------------------------- | ---------------------------------- | -------------------------------------------------- | ------------------------ |
| Time per call             | Hard for code that runs; see below | Hard: the module is closed at the deadline         | The request is cancelled |
| Memory per call           | Estimated, see below               | Hard: the runtime refuses to grow past `memory_mb` | Not Gonzo's              |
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
JavaScript engine has no heap cap, so Gonzo estimates. A sampler looks at the
process heap every 2 ms; once the heap has grown by half the limit it forces a
collection and stops the call if the live heap is more than `memory_mb` above where
it was when the call began, or where it was lowest during the call if the heap
shrank meanwhile. Garbage that is collected does not count. The
estimate is process-wide: memory that other parts of Gonzo retain during the call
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
- See jobs as `{id, name, category, state, priority, bytes}`, and, when it asks for detail, the host
  its NZB was fetched from and the NZB's meta tags without any that hold a password, key or token.
- With `files`: list and remove files of the job's staged output at `postprocess.before_publish`, and
  nothing else on disk; the folder is enforced by Gonzo, see [Files](#files).
- With `ui`: show a page, a panel and a settings form in the interface, in a frame with no origin
  that can do only what the bridge offers for its other capabilities.

**What it cannot do**

- Read the NZB, the archive password, the address the NZB was fetched from (its host only, when it
  asks for detail), settings, credentials, API keys, users, other plugins or their storage.
- Touch files other than through `files`: JavaScript has no file API and a WebAssembly module has no
  pre-opened directory. It cannot start processes or open sockets of its own.
- Reach a host it did not list, or the local network, loopback or the metadata
  address unless it named that host or address; a redirect cannot add hosts.
- Write to the database other than its own storage, or hold the download pipeline:
  hooks that can change a job have a deadline and default to no change, other events
  go through bounded queues.
- Run before an admin enabled it, or stay running after it failed repeatedly.
- From a page or panel: read Gonzo's session cookie, use Gonzo's `localStorage`, reach the page
  around it (`parent.document`), navigate the interface away, open windows, send a form, or make a
  request of its own (the policy has `connect-src 'none'`); call the API of Gonzo; read its
  settings or secrets; call a bridge method for a capability it did not declare. The
  [end-to-end test](https://github.com/piwi3910/gonzo/blob/main/web/e2e/plugins.e2e.ts) loads a
  plugin page that tries each of these in both themes, and `TestPluginPageSandbox` checks the
  headers, the path confinement and that the cookie is ignored.

**What you are trusting**

- A **remote** plugin is its own process: it can do what that process can do. Gonzo
  only gives it the events you subscribed it to and the API key scoped to its
  capabilities. Declare the hosts it needs and nothing more, serve it over a network
  you trust, and check the signature of each event.
- A JavaScript or WebAssembly plugin runs in Gonzo's process. The engines are
  written in Go (no cgo) and isolate it from the process's memory, but a bug in an
  engine is a bug in Gonzo, and the JavaScript memory limit is an estimate. Install
  plugins from authors you trust, read what they ask for under `capabilities` and
  `hosts`, and keep the engines up to date.
- A plugin that is allowed `job.write` can fail or hold back your jobs. A plugin that
  is allowed `http` can send a job's name and category to the hosts it listed.
- A page or panel runs its own script in your browser, in the sandbox above. The sandbox
  holds as long as the browser's does; it is not a reason to enable a plugin you do not trust.
  What the page can do is what the plugin can do: a plugin with `job.write` and `ui` can
  change your jobs from its page, as an admin's session does the calls. A page can draw
  anything inside its frame, including text that looks like Gonzo's own: Gonzo puts the
  plugin's name beside every panel, and the frame is outlined.
- A page that navigates its own frame to another address keeps the sandbox but also keeps the bridge,
  because the bridge trusts the window it made. Declare as little as the plugin needs.
- The manifest is the declaration, not a review: Gonzo does not verify who wrote a
  plugin.

## Writing a plugin

The [SDK](https://github.com/piwi3910/gonzo/tree/main/sdk) has an example of each kind:

- `sdk/examples/js-hello`: JavaScript, one file for the hooks, plus a page, a panel and a
  settings form (`ui/` and `gonzo-ui.js`, the page's side of the bridge).
- `sdk/examples/wasm-hello`: Go built with `GOOS=wasip1 GOARCH=wasm`, using
  `sdk/go/gonzoplugin`. Gonzo's tests build it and run it in the plugin host.
- `sdk/examples/remote-hello`: a small Go HTTP service that verifies the signature
  and replies.

The Go package also builds on other platforms; set `gonzoplugin.Transport` to
stand in for the host and test the plugin's logic with `go test`.
