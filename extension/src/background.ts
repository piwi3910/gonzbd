// The background script: a service worker in Chrome and Edge, an event page in
// Firefox. It builds the context menu, sends links, catches downloads and
// registers the magnet click script. It reads nothing from pages.

import { GonzbdClient } from "./api.ts";
import { api, t } from "./browser.ts";
import { classifyDownload, classifyLink, linksInText } from "./classify.ts";
import {
  hasDownloadsPermission,
  hasMagnetPermission,
  MAGNET_PATTERNS,
} from "./permissions.ts";
import { fromError, submitLinks, type Outcome } from "./send.ts";
import { isConfigured, loadSettings, type Settings } from "./settings.ts";

const MENU_LINK = "gonzbd-link";
const MENU_SELECTION = "gonzbd-selection";
const DEFAULT_CATEGORY = "";
const CONTENT_SCRIPT_ID = "gonzbd-magnet";

export function notify(o: Outcome): void {
  api().notifications.create({
    type: "basic",
    iconUrl: api().runtime.getURL("icons/icon-128.png"),
    title: t(o.ok ? "notifyTitleOk" : "notifyTitleError"),
    message: t(o.key, ...o.subs),
  });
}

// ---- context menu ---------------------------------------------------------

/** The category names for the submenu; empty when the key cannot list them. */
async function categoriesFor(s: Settings): Promise<string[]> {
  if (!isConfigured(s)) return [];
  try {
    return await new GonzbdClient(s.address, s.key).listCategories();
  } catch {
    return [];
  }
}

function createMenu(
  id: string,
  title: string,
  context: "link" | "selection",
  categories: string[],
): void {
  const menus = api().contextMenus;
  menus.create({ id, title, contexts: [context] });
  if (categories.length === 0) return;
  menus.create({
    id: `${id}:${DEFAULT_CATEGORY}`,
    parentId: id,
    title: t("menuDefaultCategory"),
    contexts: [context],
  });
  for (const c of categories) {
    menus.create({
      id: `${id}:${c}`,
      parentId: id,
      title: c,
      contexts: [context],
    });
  }
}

export async function rebuildMenus(): Promise<void> {
  const settings = await loadSettings();
  const categories = await categoriesFor(settings);
  await api().contextMenus.removeAll();
  createMenu(MENU_LINK, t("menuLink"), "link", categories);
  createMenu(MENU_SELECTION, t("menuSelection"), "selection", categories);
}

/** Split a menu id into its menu and the category it stands for. */
export function parseMenuId(
  id: string,
): { menu: string; category: string } | null {
  for (const menu of [MENU_LINK, MENU_SELECTION]) {
    if (id === menu) return { menu, category: DEFAULT_CATEGORY };
    if (id.startsWith(menu + ":"))
      return { menu, category: id.slice(menu.length + 1) };
  }
  return null;
}

async function onMenuClick(
  info: chrome.contextMenus.OnClickData,
): Promise<void> {
  const parsed = parseMenuId(String(info.menuItemId));
  if (!parsed) return;
  const links =
    parsed.menu === MENU_LINK
      ? info.linkUrl
        ? [info.linkUrl]
        : []
      : linksInText(info.selectionText ?? "");
  notify(
    await submitLinks(
      links,
      parsed.category || undefined,
      await loadSettings(),
    ),
  );
}

// ---- downloads ------------------------------------------------------------

// Downloads the user gets back after a failed hand-over, so they are not caught twice.
const letThrough = new Set<string>();
const handled = new Set<number>();

async function maybeCatch(item: chrome.downloads.DownloadItem): Promise<void> {
  if (handled.has(item.id)) return;
  const kind = classifyDownload(item);
  if (!kind) return;
  const url = item.finalUrl || item.url;
  if (letThrough.delete(url)) {
    handled.add(item.id);
    return;
  }
  const s = await loadSettings();
  if (
    (kind === "nzb" && !s.catchNzb) ||
    (kind === "torrent" && !s.catchTorrent)
  )
    return;
  handled.add(item.id);
  const dl = api().downloads;
  await dl.cancel(item.id).catch(() => undefined);
  await dl.erase({ id: item.id }).catch(() => undefined);
  const out = await submitLinks([url], undefined, s);
  notify(out);
  if (!out.ok) {
    // Hand the file back to the browser, as the user would have had it.
    letThrough.add(url);
    await dl.download({ url }).catch(() => undefined);
  }
}

function onDownloadCreated(item: chrome.downloads.DownloadItem): void {
  void maybeCatch(item);
}

function onDownloadChanged(delta: chrome.downloads.DownloadDelta): void {
  // The file name is often known only after the download started.
  if (!delta.filename?.current && !delta.mime?.current) return;
  void api()
    .downloads.search({ id: delta.id })
    .then(([item]) => (item ? maybeCatch(item) : undefined));
}

let downloadsWired = false;

/** Listen for downloads when the permission is there; safe to call again. */
export async function wireDownloads(): Promise<void> {
  if (downloadsWired || !api().downloads || !(await hasDownloadsPermission()))
    return;
  downloadsWired = true;
  api().downloads.onCreated.addListener(onDownloadCreated);
  api().downloads.onChanged.addListener(onDownloadChanged);
}

// ---- magnet clicks --------------------------------------------------------

/** Register or remove the click script to match the setting and the permission. */
export async function syncMagnetScript(): Promise<void> {
  const scripting = api().scripting;
  if (!scripting) return;
  const s = await loadSettings();
  const want = s.catchMagnet && (await hasMagnetPermission());
  const existing = await scripting.getRegisteredContentScripts({
    ids: [CONTENT_SCRIPT_ID],
  });
  if (want && existing.length === 0) {
    await scripting.registerContentScripts([
      {
        id: CONTENT_SCRIPT_ID,
        js: ["content.js"],
        matches: MAGNET_PATTERNS,
        runAt: "document_start",
        allFrames: true,
      },
    ]);
  } else if (!want && existing.length > 0) {
    await scripting.unregisterContentScripts({ ids: [CONTENT_SCRIPT_ID] });
  }
}

// ---- wiring ---------------------------------------------------------------

async function refresh(): Promise<void> {
  await rebuildMenus();
  await wireDownloads();
  await syncMagnetScript();
}

function guard(p: Promise<unknown>): void {
  p.catch((e: unknown) => console.warn("gonzbd extension:", e));
}

api().runtime.onInstalled.addListener(() => guard(refresh()));
api().runtime.onStartup.addListener(() => guard(refresh()));
api().contextMenus.onClicked.addListener((info) => guard(onMenuClick(info)));
api().storage.onChanged.addListener((_changes, area) => {
  if (area === "local") guard(refresh());
});
api().permissions.onAdded?.addListener(() => guard(refresh()));
api().permissions.onRemoved?.addListener(() => guard(syncMagnetScript()));
guard(wireDownloads());

// Messages come from this extension only: the magnet script, the options page.
//   {type: "add", links}   send links (a magnet click)
api().runtime.onMessage.addListener((msg: unknown, sender, respond) => {
  if (sender.id !== api().runtime.id || typeof msg !== "object" || msg === null)
    return false;
  const m = msg as { type?: string; links?: unknown; category?: unknown };
  if (m.type === "add" && Array.isArray(m.links)) {
    const links = m.links.filter(
      (l): l is string =>
        typeof l === "string" && classifyLink(l).kind !== "unsupported",
    );
    const category =
      typeof m.category === "string" && m.category !== ""
        ? m.category
        : undefined;
    void loadSettings()
      .then((s) => submitLinks(links, category, s))
      .catch(fromError)
      .then((o) => {
        notify(o);
        respond(o);
      });
    return true;
  }
  return false;
});
