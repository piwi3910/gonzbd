/* global self */
// gonzbd service worker (GONZBD-139): shows Web Push notifications and opens
// the job (or the activity log) when one is clicked. It is served from the
// root of the app, so its scope is the app, whatever base path it is mounted
// under. It has no fetch handler and caches nothing.
//
// A push carries the JSON {title, body, url, event, tag}; url is a hash route
// such as "#/job/<id>", relative to the app root.

self.addEventListener("install", () => self.skipWaiting());
self.addEventListener("activate", (e) => e.waitUntil(self.clients.claim()));

self.addEventListener("push", (e) => {
  let d = {};
  try {
    d = e.data ? e.data.json() : {};
  } catch {
    d = { body: e.data ? e.data.text() : "" };
  }
  const title = typeof d.title === "string" && d.title ? d.title : "gonzbd";
  e.waitUntil(
    self.registration.showNotification(title, {
      body: typeof d.body === "string" ? d.body : "",
      tag: typeof d.tag === "string" && d.tag ? d.tag : undefined,
      data: { url: typeof d.url === "string" ? d.url : "#/activity" },
    }),
  );
});

/** The address a notification opens, never outside the app. */
function target(url) {
  const scope = self.registration.scope;
  try {
    const u = new URL(url, scope);
    if (u.href.startsWith(scope)) return u.href;
  } catch {
    // fall through to the app root
  }
  return scope;
}

self.addEventListener("notificationclick", (e) => {
  e.notification.close();
  const href = target(e.notification.data && e.notification.data.url);
  e.waitUntil(
    self.clients
      .matchAll({ type: "window", includeUncontrolled: true })
      .then(async (all) => {
        const open = all.find((c) => c.url.startsWith(self.registration.scope));
        if (open) {
          try {
            const focused = await open.focus();
            await (focused || open).navigate(href);
            return;
          } catch {
            // a window that cannot be navigated is replaced by a new one
          }
        }
        await self.clients.openWindow(href);
      }),
  );
});
