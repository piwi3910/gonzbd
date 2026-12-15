// The service worker and its updates (GONZBD-193). The page registers the
// worker at start; when a new release installs, the new worker waits and the
// page offers "Update available, reload". The reload tells it to take over, so
// a release never swaps files under an open page.
import { useSyncExternalStore } from "react";
import { keepPushLabels } from "./pushLabels.ts";

type Listener = () => void;

let waiting: ServiceWorker | null = null;
const listeners = new Set<Listener>();

function setWaiting(w: ServiceWorker | null) {
  waiting = w;
  listeners.forEach((l) => l());
}

/** The new worker waiting to take over, or null. */
export function waitingWorker(): ServiceWorker | null {
  return waiting;
}

export function subscribeUpdate(l: Listener): () => void {
  listeners.add(l);
  return () => listeners.delete(l);
}

/** Whether a release is waiting for a reload. */
export function useUpdateAvailable(): boolean {
  return useSyncExternalStore(subscribeUpdate, () => waiting !== null);
}

/**
 * Watches a registration for a worker that installs while another one controls
 * the page: that is an update (a first install has no controller and needs no
 * reload).
 */
export function watchForUpdate(reg: ServiceWorkerRegistration): void {
  const controlled = () => !!navigator.serviceWorker.controller;
  if (reg.waiting && controlled()) setWaiting(reg.waiting);
  reg.addEventListener("updatefound", () => {
    const w = reg.installing;
    if (!w) return;
    w.addEventListener("statechange", () => {
      if (w.state === "installed" && controlled()) setWaiting(w);
    });
  });
}

/**
 * Lets the waiting worker take over and reloads once it has. Returns false
 * when there is nothing waiting.
 */
export function applyUpdate(reload: () => void = () => location.reload()) {
  const w = waiting;
  if (!w) return false;
  let done = false;
  navigator.serviceWorker.addEventListener("controllerchange", () => {
    if (done) return;
    done = true;
    reload();
  });
  w.postMessage({ type: "SKIP_WAITING" });
  return true;
}

/** How often a long-open page asks the server whether there is a new release. */
const CHECK_MS = 60 * 60 * 1000;

/**
 * Registers the worker served at the app root (its scope is the app, whatever
 * base path it is mounted under) and starts watching for releases. Does
 * nothing where service workers are unavailable (plain HTTP, old browsers).
 */
export async function registerServiceWorker(): Promise<void> {
  if (typeof navigator === "undefined" || !("serviceWorker" in navigator))
    return;
  if (typeof window !== "undefined" && !window.isSecureContext) return;
  try {
    const reg = await navigator.serviceWorker.register(
      new URL("sw.js", document.baseURI),
    );
    watchForUpdate(reg);
    // The buttons of push notifications are named in the language of the page.
    void navigator.serviceWorker.ready.then(keepPushLabels);
    const check = () => void reg.update().catch(() => undefined);
    setInterval(check, CHECK_MS);
    document.addEventListener("visibilitychange", () => {
      if (document.visibilityState === "visible") check();
    });
  } catch {
    // The app works without a worker; installing and push then are unavailable.
  }
}

/** Forgets any waiting worker (tests). */
export function resetUpdateState(): void {
  setWaiting(null);
}
