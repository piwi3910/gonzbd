// Installing gonzbd as an app (GONZBD-193). Chromium browsers fire
// beforeinstallprompt once the manifest and the service worker qualify; the
// event is kept so the "Install app" button in Settings can show the browser's
// own install dialog. Safari on iOS has no such event: it gets instructions.
import { useSyncExternalStore } from "react";

/** The event Chromium fires; it is not in the DOM typings. */
interface InstallPromptEvent extends Event {
  prompt(): Promise<void>;
  userChoice: Promise<{ outcome: "accepted" | "dismissed" }>;
}

let deferred: InstallPromptEvent | null = null;
let installed = false;
let snapshot = { canPrompt: false, installed: false };
const listeners = new Set<() => void>();

function publish() {
  snapshot = {
    canPrompt: deferred !== null,
    installed: installed || standalone(),
  };
  listeners.forEach((l) => l());
}

/** Whether this page runs as an installed app rather than in a browser tab. */
export function standalone(): boolean {
  if (typeof window === "undefined") return false;
  const nav = navigator as Navigator & { standalone?: boolean };
  return (
    nav.standalone === true ||
    (typeof window.matchMedia === "function" &&
      window.matchMedia("(display-mode: standalone)").matches)
  );
}

/** Whether this is an iPhone or iPad, where the install is Share, Add to Home Screen. */
export function isIos(
  ua: string = navigator.userAgent,
  touchPoints: number = navigator.maxTouchPoints,
): boolean {
  // iPadOS reports itself as a Mac with a touch screen.
  return (
    /iPhone|iPad|iPod/.test(ua) || (/Macintosh/.test(ua) && touchPoints > 1)
  );
}

/** Listens for the install prompt from page load on; it can fire before Settings is open. */
export function listenForInstallPrompt(): void {
  window.addEventListener("beforeinstallprompt", (e) => {
    e.preventDefault(); // keep it for the button instead of the browser's mini bar
    deferred = e as InstallPromptEvent;
    publish();
  });
  window.addEventListener("appinstalled", () => {
    deferred = null;
    installed = true;
    publish();
  });
  publish();
}

/** Shows the browser's install dialog. Resolves whether the user accepted. */
export async function promptInstall(): Promise<boolean> {
  const e = deferred;
  if (!e) return false;
  deferred = null; // an event can be used once
  publish();
  await e.prompt();
  const { outcome } = await e.userChoice;
  return outcome === "accepted";
}

/** The install state of this browser: a prompt to offer, or already installed. */
export function useInstallState(): { canPrompt: boolean; installed: boolean } {
  return useSyncExternalStore(
    (l) => {
      listeners.add(l);
      return () => listeners.delete(l);
    },
    () => snapshot,
  );
}
