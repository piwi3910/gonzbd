/* global self, caches, fetch, URL, Response */
// gonzbd service worker. Two jobs:
//
// 1. Web Push (GONZBD-139): shows notifications and opens the job (or the
//    activity log) when one is clicked. A push carries the JSON
//    {title, body, url, event, tag}; url is a hash route such as "#/job/<id>",
//    relative to the app root.
// 2. The app shell (GONZBD-193): the built files are cached so an installed app
//    opens without the network. The cache is named after the build
//    (vite.config.ts replaces BUILD and PRECACHE below), so a new release gets a
//    new cache and the old one is deleted on activation.
//
// It is served from the root of the app, so its scope is the app, whatever base
// path it is mounted under; every address below is relative to that scope.
//
// What it caches: the app shell (index.html, under the scope address) and the
// built files under assets/ and icons/ plus the manifest. What it never
// caches: anything else, so no /api, /sabnzbd, /metrics or health response, any
// non-GET request, any other origin, any request that carries an Authorization
// header, and any response the server marks private or no-store or that sets a
// cookie. The index is fetched network-first (a release shows up at once, the
// cached copy only serves when offline); built files are content-hashed and
// served cache-first.
//
// A new worker waits until the page says SKIP_WAITING (the "update available,
// reload" toast), so a release never swaps files under an open page.

const BUILD = "dev";
const PRECACHE = [];
const PREFIX = "gonzbd-shell-";
const CACHE = PREFIX + BUILD;

/** The address of the app root: the scope with no query. */
const root = () => self.registration.scope;

self.addEventListener("install", (e) => {
  e.waitUntil(
    caches
      .open(CACHE)
      .then((c) =>
        Promise.all(
          PRECACHE.map((p) =>
            fetch(new URL(p, root()), { cache: "reload" }).then((r) =>
              r.ok && cacheable(r) ? c.put(new URL(p, root()), r) : undefined,
            ),
          ),
        ),
      )
      // A failed precache is not fatal: the files are cached as they are used.
      .catch(() => undefined),
  );
});

self.addEventListener("activate", (e) =>
  e.waitUntil(
    caches
      .keys()
      .then((keys) =>
        Promise.all(
          keys
            .filter((k) => k.startsWith(PREFIX) && k !== CACHE)
            .map((k) => caches.delete(k)),
        ),
      )
      .then(() => self.clients.claim()),
  ),
);

self.addEventListener("message", (e) => {
  if (e.data && e.data.type === "SKIP_WAITING") self.skipWaiting();
});

/** Whether a response may be stored: never one that is private or sets a cookie. */
function cacheable(res) {
  if (!res || !res.ok || res.type === "opaque") return false;
  if (res.headers.has("set-cookie")) return false;
  const cc = (res.headers.get("cache-control") || "").toLowerCase();
  return !/no-store|private/.test(cc);
}

/** What the shell cache serves: "index" for the app page, "file" for built files, "" otherwise. */
function kind(req, url) {
  if (req.method !== "GET" || url.origin !== self.location.origin) return "";
  if (req.headers.has("authorization")) return "";
  const scope = new URL(root());
  if (!url.pathname.startsWith(scope.pathname)) return "";
  const rel = url.pathname.slice(scope.pathname.length);
  if (req.mode === "navigate")
    return rel === "" || rel === "index.html" ? "index" : "";
  if (
    rel === "manifest.webmanifest" ||
    rel.startsWith("assets/") ||
    rel.startsWith("icons/")
  )
    return "file";
  return "";
}

self.addEventListener("fetch", (e) => {
  const req = e.request;
  const url = new URL(req.url);
  const k = kind(req, url);
  if (!k) return; // the browser handles it: nothing else is ever cached
  if (k === "index") {
    e.respondWith(
      fetch(req)
        .then(async (res) => {
          if (cacheable(res)) {
            const c = await caches.open(CACHE);
            await c.put(root(), res.clone());
          }
          return res;
        })
        .catch(async () => {
          const hit = await caches.match(root(), { cacheName: CACHE });
          return hit || Response.error();
        }),
    );
    return;
  }
  e.respondWith(
    caches.open(CACHE).then(async (c) => {
      const hit = await c.match(url.href);
      if (hit) return hit;
      const res = await fetch(req);
      if (cacheable(res)) await c.put(url.href, res.clone());
      return res;
    }),
  );
});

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
