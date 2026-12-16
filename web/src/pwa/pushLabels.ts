// The texts of the buttons on push notifications and of the answers they get
// (GONZBD-239). The service worker shows them while the app may be closed, and
// it cannot load the catalogues, so the page sends it the texts of its own
// language: at start, when push is turned on, and when the language changes.
// The worker keeps them in the cache and uses English until it has any.
import { getLanguage, onLanguageChange, t } from "../i18n/index.ts";

/** What the worker needs, by the keys it looks up; {name} is filled in there. */
export function pushLabels(): Record<string, string> {
  const name = { name: "{name}" };
  return {
    "push.action.open": t("push.action.open"),
    "push.action.remove": t("push.action.remove"),
    "push.action.resume": t("push.action.resume"),
    "push.action.retry": t("push.action.retry"),
    "push.result.remove": t("push.result.remove", name),
    "push.result.resume": t("push.result.resume"),
    "push.result.resumeJob": t("push.result.resumeJob", name),
    "push.result.retry": t("push.result.retry", name),
    "push.result.unreachable": t("push.result.unreachable"),
  };
}

let sentFor = "";

/** Sends the current texts to the active worker, when there is one. */
export async function syncPushLabels(): Promise<void> {
  if (typeof navigator === "undefined" || !("serviceWorker" in navigator))
    return;
  try {
    const reg = await navigator.serviceWorker.getRegistration();
    reg?.active?.postMessage({ type: "PUSH_LABELS", labels: pushLabels() });
    sentFor = getLanguage();
  } catch {
    // no worker, no buttons to name
  }
}

let watching = false;

/** Syncs now and again whenever the interface language changes. */
export function keepPushLabels(): void {
  void syncPushLabels();
  if (watching) return;
  watching = true;
  onLanguageChange(() => {
    if (getLanguage() !== sentFor) void syncPushLabels();
  });
}
