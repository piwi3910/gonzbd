/* global gonzbd, console */
// A gonzbd plugin in JavaScript: no build step, no Node.js. gonzbd runs this
// file in an in-process engine (ES2015 and most later features, no `require`,
// no timers, no network except gonzbd.http.fetch to the hosts in the manifest).
//
// onEvent runs for each hook the manifest lists. What it returns decides what
// happens to the job: nothing (no change) or {change: {...}}.
//
// This one starts jobs named PROPER or REPACK with high priority and, when a
// job completes, posts a line to a chat webhook.

// eslint-disable-next-line no-unused-vars
function onEvent(event) {
  if (event.type === "job.added") {
    const seen = Number(gonzbd.kv.get("seen") || 0) + 1;
    gonzbd.kv.set("seen", String(seen));
    // The settings form of the manifest: the values come from Settings > Plugin settings.
    console.info(
      gonzbd.settings.get("greeting") + " " + seen + ": " + event.job.name,
    );

    const name = event.job.name.toUpperCase();
    if (
      event.job.priority < 1 &&
      (name.indexOf("PROPER") >= 0 || name.indexOf("REPACK") >= 0)
    ) {
      return { change: { priority: 1 } };
    }
    return;
  }

  if (
    event.type === "job.completed" &&
    event.job &&
    gonzbd.settings.get("post_completed") !== false
  ) {
    // Needs the "http" capability and hooks.example.org in "hosts".
    try {
      gonzbd.http.fetch({
        url: "https://hooks.example.org/gonzbd",
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          // A secret field: only the plugin can read it, the interface never shows it again.
          Authorization: "Bearer " + (gonzbd.settings.get("token") || ""),
        },
        body: JSON.stringify({ text: event.job.name + " is done" }),
      });
    } catch (e) {
      // e.code is "host_denied", "capability_denied", "failed" ...
      console.warn("could not post: " + e.message);
    }
  }
}
