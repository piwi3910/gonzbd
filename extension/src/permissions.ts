// Runtime permissions. Only the three permissions the extension always needs
// (contextMenus, storage, notifications) are granted at install. Everything
// else is asked for when the user switches the feature on:
//
//   - the gonzbd origin (and only that origin) when the address is saved,
//   - "downloads" when catching .nzb or .torrent downloads is switched on,
//   - "scripting" and all http(s) pages when catching magnet clicks is
//     switched on (a click can only be seen from inside a page).

import { api } from "./browser.ts";
import { normalizeBase } from "./api.ts";

export const MAGNET_PATTERNS = ["http://*/*", "https://*/*"];

/** The match pattern for the origin of the configured address. */
export function originPattern(address: string): string {
  return normalizeBase(address).origin + "/*";
}

/** Whether two addresses share an origin; null when either is not an address. */
export function sameOrigin(a: string, b: string): boolean | null {
  try {
    return normalizeBase(a).origin === normalizeBase(b).origin;
  } catch {
    return null;
  }
}

async function contains(
  p: chrome.runtime.ManifestPermission[],
  origins: string[],
): Promise<boolean> {
  return api().permissions.contains({ permissions: p, origins });
}

async function request(
  p: chrome.runtime.ManifestPermission[],
  origins: string[],
): Promise<boolean> {
  if (await contains(p, origins)) return true;
  try {
    return await api().permissions.request({ permissions: p, origins });
  } catch {
    return false;
  }
}

export function hasHostPermission(address: string): Promise<boolean> {
  return contains([], [originPattern(address)]);
}

/** Ask for access to the gonzbd origin only. Call it from a click. */
export function requestHostPermission(address: string): Promise<boolean> {
  return request([], [originPattern(address)]);
}

/** Give back the access to an origin that is no longer used. */
export async function dropHostPermission(address: string): Promise<void> {
  if (!address.trim()) return;
  try {
    await api().permissions.remove({ origins: [originPattern(address)] });
  } catch {
    // an address that does not parse holds no permission
  }
}

export function hasDownloadsPermission(): Promise<boolean> {
  return contains(["downloads"], []);
}

/** Ask for "downloads". Call it from a click. */
export function requestDownloadsPermission(): Promise<boolean> {
  return request(["downloads"], []);
}

export async function hasMagnetPermission(): Promise<boolean> {
  return contains(["scripting"], MAGNET_PATTERNS);
}

/** Ask for "scripting" and the pages a magnet click can happen on. Call it from a click. */
export function requestMagnetPermission(): Promise<boolean> {
  return request(["scripting"], MAGNET_PATTERNS);
}

export async function dropMagnetPermission(): Promise<void> {
  try {
    await api().permissions.remove({
      permissions: ["scripting"],
      origins: MAGNET_PATTERNS,
    });
  } catch {
    // nothing granted
  }
}
