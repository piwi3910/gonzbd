# js-hello: a JavaScript plugin

Starts jobs whose name says PROPER or REPACK with high priority, counts the jobs it
has seen, and posts finished jobs to a chat webhook.

- `gonzbd-plugin.json` declares what it needs: `events` (to get `job.added` and
  `job.completed`), `job.write` (to change the priority), `kv` (the counter), `log`
  and `http` with the one host it may call.
- `ui/` is what the plugin adds to the interface (the `ui` capability and the `ui`
  section of the manifest): a menu entry that opens a page, and a panel in the job
  page. They run in a sandboxed frame and reach gonzbd only through the bridge, with
  `ui/gonzbd-ui.js`; copy that file into your own plugin. See
  [the interface of a plugin](../../../docs/plugins.md#the-interface-of-a-plugin).
- `settings` in the manifest is a form (a text, a switch and a secret): gonzbd draws it
  in Settings > Plugin settings and `index.js` reads the values with
  `gonzbd.settings.get("greeting")`.
- `index.js` defines `onEvent(event)`. What it returns is the reply: nothing for no
  change, or `{ change: { priority: 1 } }`.

JavaScript runs inside gonzbd in a pure-Go engine: no build step and no Node.js, so
the folder is the plugin. The host API is the global `gonzbd` (`gonzbd.kv`,
`gonzbd.job`, `gonzbd.http`, `gonzbd.log`); a refused call throws an `Error` with a
`code`. Each call gets a fresh engine, so keep state in `gonzbd.kv`. A call is
stopped at its time limit and its memory estimate, see
[the limits](../../../docs/plugins.md#failures-and-limits).

Install: copy this folder to `plugins/js-hello/` in gonzbd's state directory and
enable it (see [the SDK README](../../README.md)). Change `hooks.example.org` in the
manifest and in `index.js` to a host you own, or remove the `job.completed` part and
the `http` capability.
