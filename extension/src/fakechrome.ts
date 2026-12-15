// A small stand-in for the extension API, for the unit tests only (it is not
// part of any build: no entry imports it).

import { vi } from "vitest";

type Listener = (...args: never[]) => unknown;

function event() {
  const listeners: Listener[] = [];
  return {
    addListener: vi.fn((l: Listener) => void listeners.push(l)),
    emit: async (...args: unknown[]) => {
      for (const l of listeners)
        await (l as (...a: unknown[]) => unknown)(...args);
    },
  };
}

export interface Granted {
  permissions: Set<string>;
  origins: Set<string>;
}

export function installFakeChrome(
  opts: {
    granted?: { permissions?: string[]; origins?: string[] };
    allow?: boolean;
  } = {},
) {
  const granted: Granted = {
    permissions: new Set(opts.granted?.permissions ?? []),
    origins: new Set(opts.granted?.origins ?? []),
  };
  const store: Record<string, unknown> = {};
  const allow = opts.allow ?? true;
  const created: chrome.contextMenus.CreateProperties[] = [];
  const notifications: { title: string; message: string }[] = [];
  const downloads = {
    cancel: vi.fn(async () => undefined),
    erase: vi.fn(async () => []),
    download: vi.fn(async () => 1),
    search: vi.fn(async () => [] as unknown[]),
    onCreated: event(),
    onChanged: event(),
  };
  const fake = {
    runtime: {
      id: "test-extension",
      getURL: (p: string) => `chrome-extension://test-extension/${p}`,
      onInstalled: event(),
      onStartup: event(),
      onMessage: event(),
      sendMessage: vi.fn(async () => undefined),
    },
    i18n: {
      getMessage: (k: string, subs?: string[]) =>
        [k, ...(subs ?? [])].join("|"),
    },
    storage: {
      local: {
        get: vi.fn(async (keys: string[]) =>
          Object.fromEntries(
            keys.filter((k) => k in store).map((k) => [k, store[k]]),
          ),
        ),
        set: vi.fn(
          async (v: Record<string, unknown>) => void Object.assign(store, v),
        ),
      },
      onChanged: event(),
    },
    permissions: {
      contains: vi.fn(
        async (q: { permissions?: string[]; origins?: string[] }) =>
          (q.permissions ?? []).every((p) => granted.permissions.has(p)) &&
          (q.origins ?? []).every((o) => granted.origins.has(o)),
      ),
      request: vi.fn(
        async (q: { permissions?: string[]; origins?: string[] }) => {
          if (!allow) return false;
          for (const p of q.permissions ?? []) granted.permissions.add(p);
          for (const o of q.origins ?? []) granted.origins.add(o);
          return true;
        },
      ),
      remove: vi.fn(
        async (q: { permissions?: string[]; origins?: string[] }) => {
          for (const p of q.permissions ?? []) granted.permissions.delete(p);
          for (const o of q.origins ?? []) granted.origins.delete(o);
          return true;
        },
      ),
      onAdded: event(),
      onRemoved: event(),
    },
    contextMenus: {
      removeAll: vi.fn(async () => void (created.length = 0)),
      create: vi.fn(
        (p: chrome.contextMenus.CreateProperties) => void created.push(p),
      ),
      onClicked: event(),
    },
    notifications: {
      create: vi.fn(
        (o: { title: string; message: string }) => void notifications.push(o),
      ),
    },
    downloads,
    scripting: {
      getRegisteredContentScripts: vi.fn(async () => [] as unknown[]),
      registerContentScripts: vi.fn(async () => undefined),
      unregisterContentScripts: vi.fn(async () => undefined),
    },
  };
  vi.stubGlobal("chrome", fake);
  vi.stubGlobal("browser", undefined);
  return { fake, granted, store, created, notifications, downloads };
}
