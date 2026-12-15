// The extension's settings. They live in storage.local, which stays on this
// device. storage.sync would copy the key to the browser vendor's cloud, so it
// is never used (a test checks that).

import { api } from "./browser.ts";

export interface Settings {
  /** The address of gonzbd, e.g. https://gonzbd.example.org */
  address: string;
  /** An NZB-only key or a per-app key with the add scope. */
  key: string;
  catchNzb: boolean;
  catchTorrent: boolean;
  catchMagnet: boolean;
}

export const DEFAULTS: Settings = {
  address: "",
  key: "",
  catchNzb: false,
  catchTorrent: false,
  catchMagnet: false,
};

const KEYS = Object.keys(DEFAULTS) as (keyof Settings)[];

export async function loadSettings(): Promise<Settings> {
  const got = (await api().storage.local.get(KEYS)) as Partial<Settings>;
  return {
    address: typeof got.address === "string" ? got.address : DEFAULTS.address,
    key: typeof got.key === "string" ? got.key : DEFAULTS.key,
    catchNzb: got.catchNzb === true,
    catchTorrent: got.catchTorrent === true,
    catchMagnet: got.catchMagnet === true,
  };
}

export async function saveSettings(s: Partial<Settings>): Promise<void> {
  await api().storage.local.set(s);
}

export function isConfigured(s: Settings): boolean {
  return s.address.trim() !== "" && s.key.trim() !== "";
}
