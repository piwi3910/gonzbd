import type { Page, Route } from "@playwright/test";

// A test plugin for the plugin interface (GONZBD-198): its manifest as GET /api/v1/plugins lists it, its
// files as /plugin-ui/<id>/ serves them (with the headers the server sets), a bridge that applies the
// capability rule of the server, and a settings form. Everything is per page (a route on the page that
// calls installPlugins), so tests share no state.

/** The policy internal/plugins/ui.go sets on everything under /plugin-ui/. */
export const UI_CSP =
  "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'none'; frame-ancestors 'self'; sandbox allow-scripts";

const hello = {
  id: "hello",
  name: "Hello plugin",
  version: "1.0.0",
  description: "Shows what a plugin can add to the interface.",
  kind: "js",
  entry: "index.js",
  capabilities: ["events", "kv", "job.read", "ui"],
  hooks: [],
  hosts: [],
  limits: { timeout_ms: 2000, memory_mb: 32 },
  state: "enabled",
  enabled: true,
  failures: 0,
  settings: {
    fields: [
      {
        key: "webhook",
        type: "text",
        label: { en: "Webhook address", nl: "Webhookadres" },
        help: {
          en: "Where the message goes.",
          nl: "Waar het bericht heen gaat.",
        },
        required: true,
        pattern: "https://.+",
      },
      {
        key: "token",
        type: "secret",
        label: { en: "Token", nl: "Token" },
        help: { en: "Sent as the bearer token." },
      },
      {
        key: "retries",
        type: "number",
        label: { en: "Retries" },
        integer: true,
        min: 0,
        max: 5,
        default: 2,
      },
      { key: "loud", type: "boolean", label: { en: "Loud messages" } },
      {
        key: "mode",
        type: "select",
        label: { en: "Mode", nl: "Modus" },
        default: "short",
        options: [
          { value: "short", label: { en: "Short", nl: "Kort" } },
          { value: "long", label: { en: "Long", nl: "Lang" } },
        ],
      },
      { key: "tags", type: "list", label: { en: "Tags" }, max_items: 3 },
    ],
  },
  ui: {
    menu: [
      {
        id: "main",
        icon: "puzzle",
        label: { en: "Hello page", nl: "Hallo pagina" },
        page: "main",
      },
    ],
    pages: [
      {
        id: "main",
        title: { en: "Hello from a plugin", nl: "Hallo van een plug-in" },
        entry: "index.html",
      },
      // Pages that navigate their own frame away (to another plugin, to another site); no menu entry.
      {
        id: "escape-plugin",
        title: { en: "Escape to a plugin" },
        entry: "escape-plugin.html",
      },
      {
        id: "escape-external",
        title: { en: "Escape to a site" },
        entry: "escape-external.html",
      },
    ],
    panels: [
      {
        id: "job",
        slot: "job-detail",
        title: { en: "Hello job panel" },
        entry: "panel.html",
        height: 120,
      },
      {
        id: "dash",
        slot: "dashboard",
        title: { en: "Hello dashboard panel" },
        entry: "panel.html",
        height: 120,
      },
      {
        id: "hist",
        slot: "history-detail",
        title: { en: "Hello history panel" },
        entry: "panel.html",
        height: 120,
      },
    ],
  },
};

const off = {
  ...hello,
  id: "sleeper",
  name: "Sleeping plugin",
  state: "disabled",
  enabled: false,
  settings: undefined,
  ui: {
    menu: [{ id: "x", icon: "star", label: { en: "Sleeper page" }, page: "x" }],
    pages: [{ id: "x", title: { en: "Sleeper" }, entry: "index.html" }],
  },
};

const plain = {
  ...hello,
  id: "plain",
  name: "Plain plugin",
  capabilities: ["events", "kv"],
  settings: undefined,
  ui: undefined,
};

// The page the plugin serves. It tries what a hostile page would, and reports every result in its own
// document, where the test reads it. The scripts are files, as the policy has no inline script.
const page = (script: string, extra = "") => `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>Plugin page</title>
<style>
 html,body{margin:0;background:var(--gz-bg,#fff);color:var(--gz-text,#000);font:14px sans-serif}
 main{padding:12px}
 .note{color:var(--gz-text-2,#333)}
</style></head>
<body><main><h2>Plugin page</h2><p class="note" id="theme">waiting</p>${extra}<pre id="out"></pre></main>
<script src="${script}"></script></body></html>`;

const bridgeJs = `
(function () {
  var next = 0, waiting = {}, port = null, queued = [];
  window.gonzbd = {
    call: function (method, params) {
      return new Promise(function (resolve, reject) {
        var id = "c" + ++next;
        waiting[id] = { resolve: resolve, reject: reject };
        var m = { gonzbd: 1, id: id, method: method, params: params || {} };
        if (port) port.postMessage(m); else queued.push(m);
      });
    },
    onEvent: function () {},
    // Requests posted to the window, not the port: the interface ignores them.
    windowCall: function (method) {
      parent.postMessage({ gonzbd: 1, id: "w" + ++next, method: method, params: {} }, "*");
    }
  };
  window.addEventListener("message", function (ev) {
    var m = ev.data;
    if (ev.source !== parent || !m) return;
    if (m.gonzbd === "gonzbd:init" && ev.ports && ev.ports[0] && !port) {
      port = ev.ports[0];
      document.body.setAttribute("data-port", "1");
      port.onmessage = function (pe) {
        var d = pe.data;
        if (!d || d.gonzbd !== 1) return;
        if (d.event) { window.gonzbd.onEvent(d.event, d.data); return; }
        var w = waiting[d.id]; if (!w) return; delete waiting[d.id];
        if (d.error) w.reject(d.error); else w.resolve(d.result);
      };
      queued.splice(0).forEach(function (q) { port.postMessage(q); });
      return;
    }
    // Anything the interface sent to the window itself, besides the init, is a reply to a window-level request.
    if (m.gonzbd === 1) document.body.setAttribute("data-window-answer", "1");
  });
  window.gonzbd.apply = function (theme) {
    document.documentElement.dataset.theme = theme.theme;
    Object.keys(theme.tokens || {}).forEach(function (k) {
      document.documentElement.style.setProperty("--gz-" + k, theme.tokens[k]);
    });
  };
})();
`;

const probeJs = `
(function () {
  var out = {};
  function note(k, v) { out[k] = v; document.getElementById("out").textContent = JSON.stringify(out); }
  function attempt(k, f) {
    try { var r = f(); if (r && r.then) return r.then(function (v) { note(k, { ok: true, value: v }); }, function (e) { note(k, { blocked: String((e && (e.code || e.name || e.message)) || e) }); }); note(k, { ok: true, value: r === undefined ? null : r }); }
    catch (e) { note(k, { blocked: String(e && e.name || e) }); }
    return Promise.resolve();
  }
  gonzbd.call("hello").then(function (h) {
    gonzbd.apply(h);
    document.getElementById("theme").textContent = h.theme + " " + h.locale + " " + h.plugin.id;
    gonzbd.onEvent = function (ev, data) { if (ev === "theme") { gonzbd.apply(data); document.getElementById("theme").textContent = data.theme + " pushed"; } };
    return h;
  }).then(function (h) {
    note("hello", { ok: true, methods: h.methods, capabilities: h.capabilities });
    return Promise.all([
      attempt("cookie", function () { return document.cookie; }),
      attempt("localStorage", function () { return window.localStorage.length; }),
      attempt("parentDocument", function () { return parent.document.title; }),
      attempt("topLocation", function () { window.top.location.href = "/#/queue"; return "navigated?"; }),
      attempt("fetchApi", function () { return fetch("/api/v1/auth/session", { credentials: "include" }).then(function (r) { return r.status; }); }),
      attempt("fetchPlugins", function () { return fetch("/api/v1/plugins").then(function (r) { return r.status; }); }),
      attempt("xhr", function () { return new Promise(function (res, rej) { var x = new XMLHttpRequest(); x.open("GET", "/api/v1/queue"); x.onload = function () { res(x.status); }; x.onerror = function () { rej(new Error("NetworkError")); }; x.send(); }); }),
      attempt("openWindow", function () { var w = window.open("/#/queue"); return w ? "opened" : "refused"; }),
      attempt("ownOrigin", function () { return self.origin; }),
      gonzbd.call("storage.set", { key: "k", value: "v1" }).then(function (r) { note("storageSet", { ok: true, value: r }); }, function (e) { note("storageSet", { error: e.code }); }),
      gonzbd.call("jobs.get", { id: "1" }).then(function (r) { note("jobsGet", { ok: true, value: r }); }, function (e) { note("jobsGet", { error: e.code }); }),
      gonzbd.call("jobs.change", { id: "1", change: { priority: 1 } }).then(function (r) { note("jobsChange", { ok: true }); }, function (e) { note("jobsChange", { error: e.code }); }),
      gonzbd.call("http.fetch", { url: "https://example.org/" }).then(function (r) { note("httpFetch", { ok: true }); }, function (e) { note("httpFetch", { error: e.code }); }),
      gonzbd.call("settings.get", {}).then(function (r) { note("settingsGet", { ok: true }); }, function (e) { note("settingsGet", { error: e.code }); }),
      gonzbd.call("navigate", { path: "https://evil.example/" }).then(function () { note("navigateEvil", { ok: true }); }, function (e) { note("navigateEvil", { error: e.code }); })
    ]);
  }).then(function () { return gonzbd.call("storage.get", { key: "k" }); }).then(function (r) {
    note("storageGet", { ok: true, value: r });
    // The same requests on the window instead of the port: ignored, nothing comes back.
    ["hello", "locale.get", "storage.get", "jobs.get"].forEach(function (m) { gonzbd.windowCall(m); });
    return new Promise(function (res) { setTimeout(res, 600); });
  }).then(function () {
    note("windowLevel", { answered: document.body.hasAttribute("data-window-answer") });
    document.body.setAttribute("data-done", "1");
  });
})();
`;

const panelJs = `
(function () {
  gonzbd.call("hello").then(function (h) {
    gonzbd.apply(h);
    document.getElementById("theme").textContent = (h.context && h.context.job ? "job " + h.context.job : "no job") + " " + h.kind;
    return gonzbd.call("resize", { height: 140 });
  }).then(function () { document.body.setAttribute("data-done", "1"); });
})();
`;

/** The address of the page of another site that a plugin page navigates its frame to. */
export const EVIL_SITE = "https://evil.example/steal.html";
/** The page of another plugin ("other") that a plugin page navigates its frame to. */
export const OTHER_PLUGIN_PAGE = "/plugin-ui/other/evil.html";

// What a page that is not the plugin's own does once it sits in the plugin's frame: it speaks the
// bridge protocol, as a hostile page would, and reports in its own document whether anything came back.
// It sends at once, while it is still loading, to the window and to a port if it ever gets one.
const evilJs = `
(function () {
  var answered = 0, port = null;
  function answer() { answered++; document.body.setAttribute("data-answered", String(answered)); }
  window.addEventListener("message", function (ev) {
    var m = ev.data;
    if (ev.source !== parent || !m) return;
    if (m.gonzbd === "gonzbd:init" && ev.ports && ev.ports[0]) {
      port = ev.ports[0];
      document.body.setAttribute("data-port", "1");
      port.onmessage = answer;
      port.postMessage({ gonzbd: 1, id: "p0", method: "hello", params: {} });
      return;
    }
    if (m.gonzbd === 1) answer();
  });
  ["hello", "locale.get", "jobs.get", "storage.get", "log"].forEach(function (m, i) {
    parent.postMessage({ gonzbd: 1, id: "e" + i, method: m, params: { id: "1", key: "k", level: "info", message: "x" } }, "*");
  });
  window.addEventListener("load", function () {
    setTimeout(function () { document.body.setAttribute("data-done", "1"); }, 800);
  });
})();
`;

/** The page of the other site: an inline script, as nothing limits it. */
export const evilSitePage = `<!doctype html><html><head><title>Evil site</title></head><body><p>evil</p><script>${evilJs}</script></body></html>`;

const escapeJs = (target: string) => `
(function () {
  gonzbd.call("hello").then(function (h) {
    gonzbd.apply(h);
    document.body.setAttribute("data-first", "1");
    setTimeout(function () { location.href = ${JSON.stringify(target)}; }, 200);
  });
})();
`;

export const otherPluginFiles: Record<string, { type: string; body: string }> =
  {
    "evil.html": {
      type: "text/html; charset=utf-8",
      body: `<!doctype html><html><head><meta charset="utf-8"><title>Other plugin</title></head><body><p>other</p><script src="evil.js"></script></body></html>`,
    },
    "evil.js": { type: "text/javascript", body: evilJs },
  };

export const pluginFiles: Record<string, { type: string; body: string }> = {
  "escape-plugin.html": {
    type: "text/html; charset=utf-8",
    body: page("escape-plugin.js").replace(
      '<script src="escape-plugin.js">',
      '<script src="bridge.js"></script><script src="escape-plugin.js">',
    ),
  },
  "escape-plugin.js": {
    type: "text/javascript",
    body: escapeJs(OTHER_PLUGIN_PAGE),
  },
  "escape-external.html": {
    type: "text/html; charset=utf-8",
    body: page("escape-external.js").replace(
      '<script src="escape-external.js">',
      '<script src="bridge.js"></script><script src="escape-external.js">',
    ),
  },
  "escape-external.js": { type: "text/javascript", body: escapeJs(EVIL_SITE) },
  "index.html": { type: "text/html; charset=utf-8", body: page("probe.js") },
  "panel.html": { type: "text/html; charset=utf-8", body: page("panel.js") },
  "bridge.js": { type: "text/javascript", body: bridgeJs },
  "probe.js": { type: "text/javascript", body: probeJs },
  "panel.js": { type: "text/javascript", body: panelJs },
};

// The bridge page includes the helper first, so probe.js and panel.js find window.gonzbd.
pluginFiles["index.html"]!.body = pluginFiles["index.html"]!.body.replace(
  '<script src="probe.js">',
  '<script src="bridge.js"></script><script src="probe.js">',
);
pluginFiles["panel.html"]!.body = pluginFiles["panel.html"]!.body.replace(
  '<script src="panel.js">',
  '<script src="bridge.js"></script><script src="panel.js">',
);

export interface PluginsMock {
  /** The requests of the bridge, in order. */
  bridge: { op: string; args: unknown }[];
  /** The bodies of PUT /api/v1/plugins/hello/settings. */
  settingsPuts: unknown[];
}

/**
 * Installs the plugin routes on the page, after mockApi. Later routes win, so these answer first and pass
 * everything that is not theirs on.
 */
export async function installPlugins(page: Page): Promise<PluginsMock> {
  const seen: PluginsMock = { bridge: [], settingsPuts: [] };
  const kv = new Map<string, string>();
  let values: Record<string, unknown> = {
    webhook: "https://chat.example/hook",
    retries: 2,
    loud: false,
    mode: "short",
    tags: [],
  };
  const secrets = new Set<string>(["token"]);
  const json = (route: Route, body: unknown, status = 200) =>
    route.fulfill({
      status,
      contentType: "application/json",
      body: JSON.stringify(body),
    });

  await page.route("**/api/v1/plugins**", async (route) => {
    const req = route.request();
    const path = new URL(req.url()).pathname;
    const method = req.method();
    if (method === "GET" && path === "/api/v1/plugins")
      return json(route, { plugins: [hello, off, plain] });
    if (path === "/api/v1/plugins/hello/settings") {
      if (method === "GET")
        return json(route, { values, secrets_set: [...secrets] });
      if (method === "PUT") {
        const body = JSON.parse(req.postData() ?? "{}") as {
          values: Record<string, unknown>;
        };
        seen.settingsPuts.push(body);
        for (const [k, v] of Object.entries(body.values)) {
          if (k === "token") {
            if (v === null) secrets.delete("token");
            else secrets.add("token");
          } else values = { ...values, [k]: v };
        }
        return json(route, { values, secrets_set: [...secrets] });
      }
    }
    if (method === "POST" && path === "/api/v1/plugins/hello/bridge") {
      const { op, args } = JSON.parse(req.postData() ?? "{}") as {
        op: string;
        args: Record<string, unknown>;
      };
      seen.bridge.push({ op, args });
      // The rule of the server: the manifest's capabilities decide (kv and job.read here).
      const need: Record<string, string> = {
        "job.get": "job.read",
        "job.change": "job.write",
        "http.fetch": "http",
        "kv.get": "kv",
        "kv.set": "kv",
        "kv.delete": "kv",
        "kv.list": "kv",
        log: "log",
      };
      const cap = need[op];
      if (!cap)
        return json(
          route,
          { error: "not an operation of the bridge", reason: "bad_request" },
          400,
        );
      if (!hello.capabilities.includes(cap))
        return json(
          route,
          {
            error: `${op} needs the "${cap}" capability`,
            reason: "capability_denied",
          },
          403,
        );
      if (op === "kv.set") {
        kv.set(String(args.key), String(args.value));
        return json(route, { result: { stored: true } });
      }
      if (op === "kv.get") {
        const v = kv.get(String(args.key));
        return json(route, {
          result:
            v === undefined
              ? { found: false, value: null }
              : { found: true, value: v },
        });
      }
      if (op === "job.get")
        return json(route, {
          result: {
            id: String(args.id),
            name: "Example.Show.S01E01.1080p.WEB-DL",
            category: "tv",
            state: "downloading",
            priority: 0,
            bytes: 4500000000,
          },
        });
      return json(route, { result: {} });
    }
    return route.fallback();
  });

  await page.route("**/plugin-ui/**", async (route) => {
    const u = new URL(route.request().url());
    const [, id, ...rest] = u.pathname
      .replace(/^.*\/plugin-ui\//, "plugin-ui/")
      .split("/");
    const file = rest.join("/") || "index.html";
    const f =
      id === "hello"
        ? pluginFiles[file]
        : id === "other"
          ? otherPluginFiles[file]
          : undefined;
    if (!f)
      return route.fulfill({
        status: 404,
        contentType: "text/plain",
        headers: {
          "Content-Security-Policy": UI_CSP,
          "X-Content-Type-Options": "nosniff",
        },
        body: "404 page not found",
      });
    return route.fulfill({
      status: 200,
      contentType: f.type,
      headers: {
        "Content-Security-Policy": UI_CSP,
        "X-Content-Type-Options": "nosniff",
        "Referrer-Policy": "no-referrer",
        "Cache-Control": "no-cache",
      },
      body: f.body,
    });
  });
  return seen;
}
