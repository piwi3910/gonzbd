import type { PluginInfo } from "./model.ts";

// The bridge between the interface and a plugin's sandboxed page or panel (GONZBD-198).
//
// A page runs in an iframe with sandbox="allow-scripts": no origin, no cookies, no way to reach the page
// around it or the API. It speaks to the interface with postMessage, one JSON object per message:
//
//   interface -> page   (window message, once) { gonzbd: "gonzbd:init", version: 1 } + the port
//   page -> interface   (on the port) { gonzbd: 1, id, method, params }
//   interface -> page   (on the port) { gonzbd: 1, id, result }  or  { gonzbd: 1, id, error: { code, message } }
//   interface -> page   (on the port) { gonzbd: 1, event: "theme" | "locale", data }   (after the page said hello)
//
// The messages travel on a MessageChannel, not on the window. After the load event of the document the
// interface asked the frame for, it posts one { gonzbd: "gonzbd:init" } message to the frame with the channel's
// port2 transferred, and from then on answers requests that arrive on port1 and nothing that arrives on
// the window. A document the frame navigated to by itself never gets a port (the load of it is one the
// interface did not start), so it has no way to speak to the bridge. Only a method of the list below is
// answered, and only when the plugin declared the capability that method needs. A method that reaches
// gonzbd goes to POST /api/v1/plugins/<id>/bridge, where the server checks the capability again.

export const PROTOCOL = 1;

/** The one message the interface posts to the window of a frame, with the port the bridge talks on. */
export const INIT = "gonzbd:init";

/** A method of the bridge that is a host operation: the operation, and the capability that guards it. */
export const OPERATIONS: Record<string, { op: string; cap: string }> = {
  "jobs.get": { op: "job.get", cap: "job.read" },
  "jobs.change": { op: "job.change", cap: "job.write" },
  "storage.get": { op: "kv.get", cap: "kv" },
  "storage.set": { op: "kv.set", cap: "kv" },
  "storage.delete": { op: "kv.delete", cap: "kv" },
  "storage.list": { op: "kv.list", cap: "kv" },
  "http.fetch": { op: "http.fetch", cap: "http" },
  log: { op: "log", cap: "log" },
};

/** Methods the interface answers by itself: they give nothing the page could not know from its own frame. */
const LOCAL = new Set([
  "hello",
  "info",
  "theme.get",
  "locale.get",
  "resize",
  "navigate",
  "open",
]);

/**
 * A web address a page may ask the interface to open: http or https, no credentials, no more than 2000
 * characters. The tab it opens in has no opener, so the page it leads to cannot reach back.
 */
export function safeWebAddress(url: unknown): string | null {
  if (typeof url !== "string" || url.length > 2000) return null;
  let u: URL;
  try {
    u = new URL(url);
  } catch {
    return null;
  }
  if (
    (u.protocol !== "http:" && u.protocol !== "https:") ||
    u.username ||
    u.password ||
    !u.hostname
  )
    return null;
  return u.toString();
}

/** The methods a plugin may call, for the documentation and the tests. */
export const METHODS = [...LOCAL, ...Object.keys(OPERATIONS)];

/** The tokens handed to a page so it can match light and dark: names are the page's CSS variables (--gz-<name>). */
export const THEME_TOKENS: Record<string, string> = {
  bg: "--az-bg",
  surface: "--az-surface",
  raised: "--az-raised",
  hover: "--az-hover",
  border: "--az-border",
  text: "--az-text",
  "text-2": "--az-text-2",
  muted: "--az-muted",
  accent: "--az-accent-text",
  good: "--az-good",
  warn: "--az-warn",
  bad: "--az-bad",
  info: "--az-info",
  primary: "--az-primary-bg",
  "primary-text": "--az-primary-fg",
  focus: "--az-focus-ring",
};

export interface ThemeInfo {
  theme: "light" | "dark";
  tokens: Record<string, string>;
}

/** The colours in force, resolved to values a page can use as they are. */
export function readTheme(doc: Document = document): ThemeInfo {
  const root = doc.documentElement;
  const theme = root.dataset.theme === "light" ? "light" : "dark";
  const probe = doc.createElement("span");
  probe.style.display = "none";
  doc.body.appendChild(probe);
  const tokens: Record<string, string> = {};
  try {
    for (const [name, v] of Object.entries(THEME_TOKENS)) {
      probe.style.color = "";
      probe.style.color = `var(${v})`;
      const c = getComputedStyle(probe).color;
      if (c) tokens[name] = c;
    }
  } finally {
    probe.remove();
  }
  return { theme, tokens };
}

export interface BridgeError {
  code: string;
  message: string;
}

/** What the bridge needs of the interface; the frame component provides it. */
export interface BridgeEnv {
  plugin: Pick<PluginInfo, "id" | "name" | "version" | "capabilities">;
  kind: "page" | "panel";
  /** Reaches gonzbd: POST /api/v1/plugins/<id>/bridge. Rejects with a BridgeError-like object. */
  call: (op: string, args: unknown) => Promise<unknown>;
  theme: () => ThemeInfo;
  locale: () => string;
  /** Opens a screen of the interface (a hash route); false when the path is not one. */
  navigate: (path: string) => boolean;
  /** Sets the height of a panel in pixels. */
  resize: (height: number) => void;
  /** Asks the browser to open a web address in a new tab with no way back to the interface. */
  open: (url: string) => boolean;
  /** The page it shows: its id. */
  page: string;
  /** What the panel is about, for example { job: "<id>" }. */
  context?: Record<string, string>;
}

/** At most this many calls of one frame wait for an answer at once. */
export const MAX_PENDING = 8;
const MAX_ID = 64;

const isObject = (v: unknown): v is Record<string, unknown> =>
  typeof v === "object" && v !== null && !Array.isArray(v);

/** A path the page may open: a screen of the interface, nothing outside it. */
export function safeRoute(path: unknown): string | null {
  if (typeof path !== "string") return null;
  const p = path.replace(/^#?\/?/, "");
  if (
    !/^[A-Za-z0-9][A-Za-z0-9/_.%-]{0,199}$/.test(p) ||
    p.includes("..") ||
    p.includes("//")
  )
    return null;
  return p;
}

function fail(code: string, message: string): { error: BridgeError } {
  return { error: { code, message } };
}

/**
 * Creates the handler of the window's "message" events for one frame. Everything that is not an
 * answer to the checks above is ignored without a reply: a page that does not follow the protocol learns nothing.
 */
/** What the page was told on its port: it lives as long as the document the interface loaded. */
export interface BridgeSession {
  greeted: boolean;
  /** What the page was last told, so a change that is none (the theme set again to its value) is not pushed. */
  told: Record<string, string>;
}

export const newSession = (): BridgeSession => ({ greeted: false, told: {} });

export function createBridge(
  env: BridgeEnv,
  session: BridgeSession = newSession(),
) {
  let pending = 0;
  let port: MessagePort | null = null;
  const told = session.told;

  const post = (msg: Record<string, unknown>) => {
    port?.postMessage({ gonzbd: PROTOCOL, ...msg });
  };

  const init = () => ({
    plugin: {
      id: env.plugin.id,
      name: env.plugin.name,
      version: env.plugin.version,
    },
    capabilities: env.plugin.capabilities.filter((c) => c !== "events"),
    kind: env.kind,
    page: env.page,
    context: env.context ?? {},
    methods: METHODS.filter(
      (m) =>
        !OPERATIONS[m] || env.plugin.capabilities.includes(OPERATIONS[m]!.cap),
    ),
    locale: env.locale(),
    ...env.theme(),
  });

  async function run(
    method: string,
    params: Record<string, unknown>,
  ): Promise<{ result?: unknown; error?: BridgeError }> {
    switch (method) {
      case "hello": {
        session.greeted = true;
        const i = init();
        told.theme = JSON.stringify({ theme: i.theme, tokens: i.tokens });
        told.locale = i.locale;
        return { result: i };
      }
      case "info":
        return { result: init() };
      case "theme.get":
        return { result: env.theme() };
      case "locale.get":
        return { result: { locale: env.locale() } };
      case "resize": {
        const h = Number(params.height);
        if (!Number.isFinite(h) || h < 0)
          return fail("bad_request", "height must be a number of pixels");
        if (env.kind === "panel")
          env.resize(Math.min(1200, Math.max(40, Math.round(h))));
        return { result: { applied: env.kind === "panel" } };
      }
      case "navigate": {
        const to = safeRoute(params.path);
        if (!to || !env.navigate(to))
          return fail("bad_request", "path must be a screen of the interface");
        return { result: { navigated: true } };
      }
      case "open": {
        // Only the person's own click lets a tab open: the browser refuses it without one.
        const to = safeWebAddress(params.url);
        if (!to)
          return fail(
            "bad_request",
            "url must be an http:// or https:// address",
          );
        return { result: { opened: env.open(to) } };
      }
    }
    const spec = Object.hasOwn(OPERATIONS, method)
      ? OPERATIONS[method]
      : undefined;
    if (!spec)
      return fail("unknown_method", `${method} is not a method of the bridge`);
    if (!env.plugin.capabilities.includes(spec.cap))
      return fail(
        "capability_denied",
        `${method} needs the "${spec.cap}" capability, which this plugin did not declare`,
      );
    try {
      return { result: await env.call(spec.op, params) };
    } catch (e) {
      const err = e as { reason?: string; message?: string };
      return fail(err.reason || "failed", err.message || "the call failed");
    }
  }

  /** Handles one request that arrived on the port. */
  async function onRequest(d: unknown): Promise<void> {
    if (!isObject(d) || d.gonzbd !== PROTOCOL) return;
    const id = d.id;
    if (
      (typeof id !== "string" && typeof id !== "number") ||
      String(id).length > MAX_ID
    )
      return;
    const method = d.method;
    if (typeof method !== "string" || method.length > 40) {
      post({ id, ...fail("bad_request", "method must be a text") });
      return;
    }
    const params = d.params === undefined ? {} : d.params;
    if (!isObject(params)) {
      post({ id, ...fail("bad_request", "params must be an object") });
      return;
    }
    if (pending >= MAX_PENDING) {
      post({
        id,
        ...fail("limit", `more than ${MAX_PENDING} calls wait for an answer`),
      });
      return;
    }
    pending++;
    try {
      post({ id, ...(await run(method, params)) });
    } finally {
      pending--;
    }
  }

  return {
    onRequest,
    /** Answers on this port from now on (the one the interface made for the document it loaded). */
    attach(p: MessagePort) {
      port = p;
      p.onmessage = (ev: MessageEvent) => void onRequest(ev.data);
    },
    /** Stops listening on the port; the port itself is closed by whoever made it. */
    detach() {
      if (port) port.onmessage = null;
      port = null;
    },
    /** Tells a page that said hello that the theme or the language changed. */
    push(event: "theme" | "locale") {
      if (!session.greeted || !port) return;
      const data = event === "theme" ? env.theme() : { locale: env.locale() };
      const key = event === "theme" ? JSON.stringify(data) : env.locale();
      if (told[event] === key) return;
      told[event] = key;
      post({ event, data });
    },
  };
}
