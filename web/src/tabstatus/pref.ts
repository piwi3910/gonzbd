// "Show download status in the browser tab and app icon": on unless the user
// turned it off. Kept in this browser under the signed-in user's name, so each
// user of a shared computer has their own and a change applies at once.

import { useSyncExternalStore } from "react";

const PREFIX = "gonzbd.tabStatus.";

let user = "";
const listeners = new Set<() => void>();

const key = () => PREFIX + user;

/** Whether the status is shown for the current user; on by default. */
export function getTabStatusPref(): boolean {
  try {
    return window.localStorage.getItem(key()) !== "off";
  } catch {
    return true; // storage can be blocked; the default stands
  }
}

/** Tells the preference whose it is; the shell calls it with the signed-in name. */
export function setTabStatusUser(name: string): void {
  if (name === user) return;
  user = name;
  listeners.forEach((l) => l());
}

/** Turns the status on or off for the current user. */
export function setTabStatusPref(on: boolean): void {
  try {
    if (on) window.localStorage.removeItem(key());
    else window.localStorage.setItem(key(), "off");
  } catch {
    // not persisted; the choice is lost with the page
  }
  listeners.forEach((l) => l());
}

const subscribe = (l: () => void) => {
  listeners.add(l);
  return () => {
    listeners.delete(l);
  };
};

export const useTabStatusPref = (): boolean =>
  useSyncExternalStore(subscribe, getTabStatusPref, getTabStatusPref);
