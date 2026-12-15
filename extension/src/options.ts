// The options page: address, key, the optional catching, and the connection test.

import { ApiError, GonzbdClient, normalizeBase } from "./api.ts";
import { api, t } from "./browser.ts";
import {
  dropHostPermission,
  dropMagnetPermission,
  sameOrigin,
  requestDownloadsPermission,
  requestHostPermission,
  requestMagnetPermission,
} from "./permissions.ts";
import { fromError, type Outcome } from "./send.ts";
import { loadSettings, saveSettings, type Settings } from "./settings.ts";

const $ = <T extends HTMLElement>(id: string): T => {
  const el = document.getElementById(id);
  if (!el) throw new Error(`missing #${id}`);
  return el as T;
};

function say(text: string, kind: "ok" | "error" | ""): void {
  const s = $("status");
  s.textContent = text;
  s.className = kind;
}

function sayOutcome(o: Outcome): void {
  say(t(o.key, ...o.subs), o.ok ? "ok" : "error");
}

function notifyOutcome(o: Outcome): void {
  api().notifications.create({
    type: "basic",
    iconUrl: api().runtime.getURL("icons/icon-128.png"),
    title: t(o.ok ? "notifyTitleOk" : "notifyTitleError"),
    message: t(o.key, ...o.subs),
  });
}

function translate(): void {
  for (const el of document.querySelectorAll<HTMLElement>("[data-i18n]")) {
    const key = el.dataset.i18n;
    if (key) el.textContent = t(key);
  }
  document.title = t("optionsTitle");
}

function fill(s: Settings): void {
  $<HTMLInputElement>("address").value = s.address;
  $<HTMLInputElement>("key").value = s.key;
  $<HTMLInputElement>("catchNzb").checked = s.catchNzb;
  $<HTMLInputElement>("catchTorrent").checked = s.catchTorrent;
  $<HTMLInputElement>("catchMagnet").checked = s.catchMagnet;
}

/**
 * The catch switches ask for their permission the moment they are switched on
 * (a click is the only time the browser shows the prompt) and fall back to off
 * when the user says no.
 */
function wireCatchSwitch(
  id: "catchNzb" | "catchTorrent" | "catchMagnet",
  request: () => Promise<boolean>,
  drop?: () => Promise<void>,
): void {
  const box = $<HTMLInputElement>(id);
  box.addEventListener("change", () => {
    void (async () => {
      if (box.checked && !(await request())) {
        box.checked = false;
        say(t("permissionDenied"), "error");
        return;
      }
      await saveSettings({ [id]: box.checked });
      if (!box.checked) await drop?.();
      say(t("savedSwitch"), "ok");
    })();
  });
}

async function onSubmit(ev: SubmitEvent): Promise<void> {
  ev.preventDefault();
  const address = $<HTMLInputElement>("address").value.trim();
  const key = $<HTMLInputElement>("key").value.trim();
  say(t("testing"), "");
  try {
    normalizeBase(address);
  } catch (e) {
    const o = fromError(e);
    sayOutcome(o);
    notifyOutcome(o);
    return;
  }
  // First thing, while the click still counts: ask for this origin and no other.
  const granted = await requestHostPermission(address);
  const before = await loadSettings();
  if (!granted) {
    const o: Outcome = { ok: false, key: "noPermission", subs: [] };
    sayOutcome(o);
    notifyOutcome(o);
    return;
  }
  await saveSettings({ address, key });
  // Only the address in use keeps its permission.
  if (before.address && sameOrigin(before.address, address) === false) {
    await dropHostPermission(before.address);
  }
  let o: Outcome;
  try {
    const info = await new GonzbdClient(address, key).test();
    o = info.canListCategories
      ? { ok: true, key: "connected", subs: [String(info.categories.length)] }
      : { ok: true, key: "connectedNoCategories", subs: [] };
  } catch (e) {
    o = e instanceof ApiError ? fromError(e) : fromError(null);
  }
  sayOutcome(o);
  notifyOutcome(o);
}

async function main(): Promise<void> {
  translate();
  fill(await loadSettings());
  $("form").addEventListener(
    "submit",
    (ev) => void onSubmit(ev as SubmitEvent),
  );
  wireCatchSwitch("catchNzb", requestDownloadsPermission);
  wireCatchSwitch("catchTorrent", requestDownloadsPermission);
  wireCatchSwitch("catchMagnet", requestMagnetPermission, dropMagnetPermission);
}

void main();
