# Job tags

`tagging` is a first-party **remote** plugin: a small Go service that you run yourself. Gonzo
posts each new job to it; the service decides, from rules you write in Gonzo's settings, which
tags the job gets; Gonzo stores them and shows them in a panel in the job's details.

| Plugin       | Value                                           |
| ------------ | ----------------------------------------------- |
| Id           | `tagging`                                       |
| Kind         | `remote`                                        |
| Capabilities | `events`, `kv`, `ui`                            |
| Hook         | `job.added`                                     |
| Interface    | a panel in `job-detail` and in `history-detail` |
| Service      | `plugins/tagging` (Go, standard library only)   |
| Limits       | 2000 ms per call; at most 100 rules             |

It shows what a remote plugin can do: it runs in its own process, anywhere Gonzo can reach, and
still has a settings form in Gonzo and a panel in its screens.

## Running the service

Enable the plugin first (Settings > Plugins). Gonzo shows its **signing secret** once; the service
needs it to check that an event comes from your Gonzo.

```sh
go install github.com/piwi3910/gonzo/plugins/tagging@latest   # installs the binary `tagging`; or: make tagging, which writes bin/gonzo-tagging
GONZO_PLUGIN_SECRET=<the signing secret> tagging
```

| Variable              | Meaning                                                         |
| --------------------- | --------------------------------------------------------------- |
| `GONZO_PLUGIN_SECRET` | The signing secret shown when the plugin was enabled. Required. |
| `LISTEN`              | The address to listen on. Default `127.0.0.1:8098`.             |

The package's manifest points Gonzo at `http://127.0.0.1:8098/events`, which is right when the
service runs on the same machine as Gonzo. For another machine or a container, edit `entry` and
`hosts` in the plugin's `gonzo-plugin.json` in Gonzo's plugins folder and rescan; Gonzo shows the
changed manifest for approval again.

The service checks the HMAC-SHA256 signature of every event (`X-Gonzo-Signature`) and answers
`401` to anything else. If it is not running, the job is added all the same: Gonzo skips a plugin
that does not answer (see [Failures and limits](../plugins.md#failures-and-limits)).

## Rules

The rules are in Gonzo's settings, not in the service: Gonzo sends the saved values of the plugin's
form (secrets left out) with each event, so you change the rules in the interface and the running
service uses them from the next job on.

Each entry of _Tag rules_ is `tag: condition; condition`. A job gets the tag when **every** condition
holds.

| Condition       | Holds when                                                                                                             |
| --------------- | ---------------------------------------------------------------------------------------------------------------------- |
| `name~REGEX`    | The job's name matches the regular expression ([Go syntax](https://pkg.go.dev/regexp/syntax)), without regard to case. |
| `category=NAME` | The job's category is `NAME`, without regard to case. `category=` is the default category.                             |
| `size>5GB`      | The job is larger than this.                                                                                           |
| `size<500MB`    | The job is smaller than this.                                                                                          |

A size is a number and `B`, `KB`, `MB` or `GB` (a kilobyte is 1024 bytes). A tag is 1 to 31 characters:
letters, digits, spaces and `_ . + -`. A condition cannot hold a semicolon; write `\x3b` in a regular
expression. A rule that cannot be read is skipped and logged by the service; the other rules still
apply. A tag is given once however many rules name it, in the order of the rules, and _Most tags for one
job_ (default 8, from 1 to 20) bounds how many.

```text
4K: name~2160p|uhd; size>8GB
Anime: category=anime
Repack: name~\b(proper|repack)\b
Small: size<10MB
```

## Where the tags are kept

The service answers with the tags of the job; Gonzo stores the answer in the plugin's own key-value
storage as `tags.<job id>` (a `store` entry in the reply, see
[The reply](../plugins.md#the-reply)). A job with no tags leaves nothing. The storage keeps the tags of
the **200 most recent** jobs and drops the oldest, so it does not grow with the number of jobs. The
panel reads `tags.<job id>` for the job it is shown in, through the bridge, in both the job's own page
and the details of a finished job.

Jobs added before the plugin was switched on, or whose tags were dropped, show the panel's
text saying that the job has no tags.

## Source

The service is in [`plugins/tagging`](https://github.com/piwi3910/gonzo/tree/main/plugins/tagging),
its logic in `plugins/tagging/tagger`. `TestPluginTagging` runs it in-process with `httptest` and has
Gonzo's plugin host deliver events to it.
