# Clean up the output

`cleanup` is a first-party plugin written in Go and built to WebAssembly. Just before a job's
output is published it removes the files your rules name: samples, `.nfo` files, tiny preview
images, anything you can describe by name, extension and size. It works on the staged output only.

| Plugin       | Value                                                                           |
| ------------ | ------------------------------------------------------------------------------- |
| Id           | `cleanup`                                                                       |
| Kind         | `wasm`                                                                          |
| Capabilities | `events`, `files`, `kv`, `log`                                                  |
| Hook         | `postprocess.before_publish`                                                    |
| Limits       | 5000 ms and 64 MB per call (the manifest raises the default limits)             |
| Package size | about 1.3 MB (the Go runtime is in the module); it runs in gonzbd's own process |

It shows what a plugin can do that a setting cannot: it looks at the files of the finished job and
decides, by your rules, which of them are published. It uses the [`files` capability](#the-files-capability).

## Rules

Each entry of _Remove files that match_ is one rule: words separated by spaces. A file is removed
when it matches **every** word of **some** rule.

| Word            | Matches                                                                                                                      |
| --------------- | ---------------------------------------------------------------------------------------------------------------------------- |
| `*.nfo`         | A name pattern (`*`, `?`, `[a-z]`), without regard to case. Without a `/` it is matched against the file's name.             |
| `sample/*`      | With a `/` it is matched against the path in the output, or any tail of it that starts after a folder: `x/Sample/a.mkv` too. |
| `ext:txt,url`   | The file's extension is one of these.                                                                                        |
| `smaller:100KB` | The file is smaller than this.                                                                                               |
| `larger:20GB`   | The file is larger than this.                                                                                                |

A size is a number and `B`, `KB`, `MB` or `GB`; a kilobyte is 1024 bytes. A rule with no word, or
with a word that cannot be read, is ignored and reported in the plugin's log: a typo never turns
into a rule that removes files. Names with spaces are matched with `?`.

Examples:

```text
*.nfo
sample/*
*.jpg smaller:100KB
ext:txt,url,sfv
larger:50GB
```

_Never remove files that match_ takes rules in the same form. A file that matches one of them stays,
whatever the rules above say, so `ext:mkv,mp4` protects your video files from a rule that is too wide.

Two switches complete the form: _Remove folders that end up empty_ (on by default) and _Only log what
would be removed_, a dry run that writes the files the rules name to the plugin's log and removes
nothing. Use it to try a new rule.

Each list holds at most 50 rules. At most the first 5000 files of an output are checked: past
that the plugin logs a warning. The plugin logs a line with what it removed (the first ten names).

If the rules name **every** file of the output nothing is removed and the plugin logs an error: an
empty output cannot be published, and a rule that wide is a mistake.

## Where it works

The plugin sees and changes the **staged output**: the folder gonzbd has built the output in and is
about to publish. It is made of hard links to the job's downloaded files (copies where linking is
not possible), so removing a file from it never removes the downloaded file. The source files of the
job stay until the output is published, and a retry still has everything.

## The `files` capability

The plugin was the reason for a new capability, `files`, which any JavaScript or WebAssembly plugin
can ask for. It adds two operations to the [host API](../plugins.md#the-host-api) and exists at
`postprocess.before_publish` only (a manifest that asks for it without that hook is refused, and so is
a remote plugin, which runs elsewhere):

| Operation      | Arguments           | Result                                                                    |
| -------------- | ------------------- | ------------------------------------------------------------------------- |
| `files.list`   |                     | `{files: [{path, size, kind}], truncated}`: files and links, at most 5000 |
| `files.remove` | `paths` (1 to 1000) | `{removed, missing, kept}`                                                |

A `path` is relative to the staged output, with `/` between folders. The folder is enforced by
gonzbd, the way archive extraction guards its paths, and not by the plugin:

- A path that is absolute, has `..`, a backslash or a control character, or is not already in its
  plain form (`./a`, `a//b`, `a/`) is refused with `bad_request`, and the **whole call** is refused
  before anything is removed.
- A path that goes through a link (a folder that is a link) is refused. A link to a folder outside is
  never entered when listing either.
- A link that is the last element of the path is removed itself and never followed, so a link to a
  file outside removes the link and leaves the file.
- The removal goes through a handle on the staged folder, so a link that appears between the check and
  the removal cannot lead out of it.
- A folder is removed only when it is empty; one that still holds files is counted as `kept`.
- If a plugin removes every file of the output, the job fails with that reason instead of publishing
  nothing.

In Go: `plugin.ListFiles()` and `plugin.RemoveFiles(paths)` of
`github.com/piwi3910/gonzbd/sdk/go/gonzbdplugin`. In JavaScript: `gonzbd.files.list()` and
`gonzbd.files.remove(paths)`.

`TestPluginFilesScope` proves the folder against `..`, absolute paths and links, and `TestPluginCleanup`
runs this plugin against an output that holds links to files and a folder outside it.

## Source

The plugin is in [`plugins/cleanup`](https://github.com/piwi3910/gonzbd/tree/main/plugins/cleanup);
`make plugins` builds the package with `GOOS=wasip1 GOARCH=wasm`.
