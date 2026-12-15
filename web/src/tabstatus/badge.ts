// The number on the taskbar or dock icon of the installed app (Badging API).
// Chromium browsers (Chrome, Edge, Brave) show it for an installed app on
// Windows (taskbar), macOS (dock) and Linux; Firefox and a Safari tab have no
// such API, where every call here does nothing.

interface BadgeNavigator {
  setAppBadge?: (n?: number) => Promise<void>;
  clearAppBadge?: () => Promise<void>;
}

let last = 0;

/** Shows the count on the app icon, or clears it at zero; a repeated count is not resent. */
export function setBadge(
  n: number,
  nav: BadgeNavigator = typeof navigator === "undefined" ? {} : navigator,
): void {
  const count = Math.max(0, Math.floor(n));
  if (count === last) return;
  last = count;
  try {
    const done = count > 0 ? nav.setAppBadge?.(count) : nav.clearAppBadge?.();
    // The browser refuses outside an installed app; that is not an error here.
    done?.catch(() => undefined);
  } catch {
    // an unsupported or locked-down browser: the tab title still has the status
  }
}

/** Forgets the shown count, so the next call sends it again (tests). */
export function resetBadge(): void {
  last = 0;
}
