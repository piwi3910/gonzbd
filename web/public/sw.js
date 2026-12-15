/* global self, caches, fetch, URL, Response */
// gonzbd service worker. Two jobs:
//
// 1. Web Push (GONZBD-139): shows notifications and opens the job (or the
//    activity log) when one is clicked. A push carries the JSON
//    {title, body, url, event, tag}; url is a hash route such as "#/job/<id>",
//    relative to the app root.
//    GONZBD-239: a push may carry action buttons (Retry, Resume, Remove, Open).
//    Each button except Open holds a single-use token the server made for it;
//    tapping one posts the token to /api/v1/push/actions (no cookie, works with
//    the app closed) and shows the answer as a follow-up notification. A refusal
//    (expired, used, role changed) opens the job instead.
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

// ---- Push notifications and their action buttons (GONZBD-239) ----

const LABEL_CACHE = "gonzbd-push-labels"; // not the shell cache: it must survive a release
const LABEL_URL = "https://gonzbd.invalid/push-labels";
const ACTIONS = ["retry", "remove", "resume", "open"];
const MAX_TOKEN = 1024;

/**
 * The button and result texts in English. The page sends the texts of its own
 * language (PUSH_LABELS) when it starts, when push is turned on and when the
 * language changes; they are kept in the cache so a worker the browser woke
 * for a push still has them.
 */
const DEFAULT_LABELS = {
  "push.action.open": "Open",
  "push.action.retry": "Retry",
  "push.action.remove": "Remove from history",
  "push.action.resume": "Resume",
  "push.result.retry": "{name} is queued again.",
  "push.result.remove":
    "{name} was removed from the history. Its files are kept.",
  "push.result.resume": "Downloads resumed.",
  "push.result.unreachable":
    "Could not reach gonzbd. Open the app to try again.",
};

async function storedLabels() {
  try {
    if (typeof caches === "undefined") return DEFAULT_LABELS;
    const hit = await (await caches.open(LABEL_CACHE)).match(LABEL_URL);
    const got = hit ? await hit.json() : {};
    const out = { ...DEFAULT_LABELS };
    for (const k of Object.keys(DEFAULT_LABELS))
      if (typeof got[k] === "string" && got[k]) out[k] = got[k].slice(0, 200);
    return out;
  } catch {
    return DEFAULT_LABELS;
  }
}

async function storeLabels(labels) {
  if (!labels || typeof labels !== "object" || typeof caches === "undefined")
    return;
  const clean = {};
  for (const k of Object.keys(DEFAULT_LABELS))
    if (typeof labels[k] === "string" && labels[k])
      clean[k] = labels[k].slice(0, 200);
  const c = await caches.open(LABEL_CACHE);
  await c.put(
    LABEL_URL,
    new Response(JSON.stringify(clean), {
      headers: { "Content-Type": "application/json" },
    }),
  );
}

self.addEventListener("message", (e) => {
  if (e.data && e.data.type === "PUSH_LABELS")
    e.waitUntil(storeLabels(e.data.labels).catch(() => undefined));
});

/**
 * How many buttons this browser shows: Notification.maxActions, which is
 * missing where notification actions are not supported (Safari and iOS);
 * there a push has no buttons and a tap opens the job.
 */
function maxActions() {
  const n = self.Notification;
  return n && Number.isInteger(n.maxActions) && n.maxActions > 0
    ? n.maxActions
    : 0;
}

/** The pushed buttons that are well formed: [{action, token}], at most maxActions. */
function pushedActions(list) {
  if (!Array.isArray(list)) return [];
  const out = [];
  for (const a of list) {
    if (!a || typeof a.action !== "string" || !ACTIONS.includes(a.action))
      continue;
    const token = typeof a.token === "string" ? a.token : "";
    if (a.action !== "open" && (!token || token.length > MAX_TOKEN)) continue;
    out.push({ action: a.action, token });
  }
  return out.slice(0, maxActions());
}

self.addEventListener("push", (e) => {
  let d = {};
  try {
    d = e.data ? e.data.json() : {};
  } catch {
    d = { body: e.data ? e.data.text() : "" };
  }
  const title = typeof d.title === "string" && d.title ? d.title : "gonzbd";
  e.waitUntil(
    (async () => {
      const data = { url: typeof d.url === "string" ? d.url : "#/activity" };
      const opts = {
        body: typeof d.body === "string" ? d.body : "",
        tag: typeof d.tag === "string" && d.tag ? d.tag : undefined,
        data,
      };
      const acts = pushedActions(d.actions);
      if (acts.length > 0) {
        const labels = await storedLabels();
        opts.actions = acts.map((a) => ({
          action: a.action,
          title: labels["push.action." + a.action],
        }));
        // The tokens ride in the notification's data, which only this worker reads.
        data.actions = {};
        for (const a of acts) if (a.token) data.actions[a.action] = a.token;
      }
      await self.registration.showNotification(title, opts);
    })(),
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

/** Focuses the app window and shows href in it, or opens a new one. */
async function openApp(href) {
  const all = await self.clients.matchAll({
    type: "window",
    includeUncontrolled: true,
  });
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
}

/**
 * Posts the token of a button and shows what came of it. Any refusal (a token
 * that expired, was used, or whose user may not do it now; a job that moved on)
 * opens the job; a server that cannot be reached says so.
 */
async function runAction(action, token, href, tag) {
  const labels = await storedLabels();
  let res;
  try {
    res = await self.fetch(
      new URL("api/v1/push/actions", self.registration.scope),
      {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ token }),
        credentials: "omit",
        cache: "no-store",
      },
    );
  } catch {
    await self.registration.showNotification("gonzbd", {
      body: labels["push.result.unreachable"],
      tag,
      data: { url: href },
    });
    return;
  }
  if (!res.ok) {
    await openApp(href);
    return;
  }
  let done = {};
  try {
    done = await res.json();
  } catch {
    // the action was done; the follow-up just has no name
  }
  const text = labels["push.result." + action] || labels["push.result.resume"];
  await self.registration.showNotification("gonzbd", {
    body: text.replace("{name}", done.name || ""),
    tag: tag || undefined, // replaces the notification the button was on
    data: { url: href },
  });
}

self.addEventListener("notificationclick", (e) => {
  e.notification.close();
  const data = e.notification.data || {};
  const href = target(data.url);
  const token =
    e.action && e.action !== "open" && data.actions
      ? data.actions[e.action]
      : "";
  if (typeof token === "string" && token) {
    e.waitUntil(runAction(e.action, token, href, e.notification.tag));
    return;
  }
  e.waitUntil(openApp(href));
});
