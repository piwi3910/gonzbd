// Translations of the interface (GONZBD-192). English is the source: its
// catalogue (./en) defines the keys, and t() only accepts those. Another
// language is a catalogue of the same keys loaded when it is chosen; a key it
// lacks shows the English text. docs/translations.md says how to add one.

import { useSyncExternalStore } from "react";
import { en, type MessageKey } from "./en/index.ts";
import { formatMessage, type Params } from "./message.ts";
import type { ArgNames, ArgsOf } from "./types.ts";

export type { MessageKey } from "./en/index.ts";
export type { Params } from "./message.ts";

/** The keys whose message takes no arguments: what a variable holding "a key" can be typed as. */
export type PlainKey = {
  [K in MessageKey]: [ArgNames<(typeof en)[K]>] extends [never] ? K : never;
}[MessageKey];

/** A language the interface is available in; names are written in the language itself. */
export interface Language {
  code: string;
  name: string;
  /**
   * True once a native speaker has reviewed the catalogue and a pull request
   * flipped this flag. Until then the picker labels the language "machine
   * draft" (docs/translations.md, "How review works").
   */
  reviewed: boolean;
}

/** The languages, English first. Add a catalogue to LOADERS and a line here. */
export const LANGUAGES: readonly Language[] = [
  { code: "en", name: "English", reviewed: true },
  { code: "nl", name: "Nederlands", reviewed: true },
  { code: "de", name: "Deutsch", reviewed: false },
  { code: "fr", name: "Français", reviewed: false },
  { code: "es", name: "Español", reviewed: false },
  { code: "it", name: "Italiano", reviewed: false },
  { code: "pt-BR", name: "Português (Brasil)", reviewed: false },
  { code: "pl", name: "Polski", reviewed: false },
  { code: "sv", name: "Svenska", reviewed: false },
  { code: "cs", name: "Čeština", reviewed: false },
  { code: "zh-CN", name: "简体中文", reviewed: false },
  { code: "ja", name: "日本語", reviewed: false },
  { code: "ru", name: "Русский", reviewed: false },
];

export type Catalogue = Partial<Record<MessageKey, string>>;

/** A language other than English is loaded on demand, so the main bundle carries English only. */
const LOADERS: Record<string, () => Promise<{ default: Catalogue }>> = {
  nl: () => import("./nl/index.ts"),
  de: () => import("./de/index.ts"),
  fr: () => import("./fr/index.ts"),
  es: () => import("./es/index.ts"),
  it: () => import("./it/index.ts"),
  "pt-BR": () => import("./pt-BR/index.ts"),
  pl: () => import("./pl/index.ts"),
  sv: () => import("./sv/index.ts"),
  cs: () => import("./cs/index.ts"),
  "zh-CN": () => import("./zh-CN/index.ts"),
  ja: () => import("./ja/index.ts"),
  ru: () => import("./ru/index.ts"),
};

/** The preference value that follows the browser. */
export const AUTO = "auto";

const STORE_KEY = "gonzbd.language";

let lang = "en";
let messages: Catalogue = en;
const listeners = new Set<() => void>();

/** The language in force: a code from LANGUAGES. */
export const getLanguage = (): string => lang;

/**
 * The language of a BCP 47 tag, or undefined when we have none: the whole tag
 * first ("pt-BR"), then the primary subtag ("nl-BE" is Dutch). Portuguese is
 * Brazilian Portuguese whatever the region, Chinese is Simplified unless the
 * tag says Traditional (Hant, TW, HK, MO), which we do not have, so it falls
 * through to English rather than showing the wrong script.
 */
export function languageOfTag(tag: string): string | undefined {
  const parts = tag.toLowerCase().split(/[-_]/);
  const primary = parts[0]!;
  const rest = parts.slice(1);
  if (primary === "pt") return "pt-BR";
  if (primary === "zh") {
    const traditional = rest.some((p) =>
      ["hant", "tw", "hk", "mo"].includes(p),
    );
    return traditional ? undefined : "zh-CN";
  }
  return LANGUAGES.some((l) => l.code === primary) ? primary : undefined;
}

/**
 * The language a preference and the browser's languages lead to: the
 * preference when it is a language we have, else the first browser language
 * we have, else English.
 */
export function resolveLanguage(
  pref: string | undefined,
  browser: readonly string[] = typeof navigator === "undefined"
    ? []
    : navigator.languages?.length
      ? navigator.languages
      : [navigator.language],
): string {
  if (pref && pref !== AUTO) {
    const p = languageOfTag(pref);
    if (p) return p;
  }
  for (const b of browser) {
    const p = languageOfTag(b);
    if (p) return p;
  }
  return "en";
}

/** Loads a language's catalogue; English is already there. */
async function catalogueOf(code: string): Promise<Catalogue> {
  const load = LOADERS[code];
  return load ? (await load()).default : en;
}

/**
 * Switches the interface to the language `pref` (a code or "auto") leads to
 * and remembers the preference on this device so the next start opens in it.
 * Resolves once the catalogue is in.
 */
export async function setLanguagePref(pref: string): Promise<void> {
  try {
    localStorage.setItem(STORE_KEY, pref);
  } catch {
    // Private mode: the language is simply not remembered.
  }
  await applyLanguage(resolveLanguage(pref));
}

async function applyLanguage(code: string): Promise<void> {
  if (code === lang) return;
  let next: Catalogue;
  try {
    next = await catalogueOf(code);
  } catch {
    return; // the catalogue did not load: stay as we are
  }
  lang = code;
  messages = next;
  if (typeof document !== "undefined") document.documentElement.lang = code;
  listeners.forEach((l) => l());
}

/** The preference cached on this device ("auto" before the user chose). */
export function storedLanguagePref(): string {
  try {
    return localStorage.getItem(STORE_KEY) || AUTO;
  } catch {
    return AUTO;
  }
}

/** Sets the language from the cached preference and the browser, before the first render. */
export const initLanguage = (): Promise<void> =>
  applyLanguage(resolveLanguage(storedLanguagePref()));

/**
 * The text of `key` in the language in force, with `params` filled in. A key
 * the language does not have shows the English text. A message with
 * arguments ("{n, plural, one {# file} other {# files}}") takes them as the
 * second argument, and tsc checks their names.
 */
export function t<K extends MessageKey>(
  key: K,
  ...args: ArgsOf<(typeof en)[K]>
): string {
  const src = messages[key] ?? en[key];
  if (!src.includes("{")) return src;
  return formatMessage(src, lang, args[0] as Params | undefined);
}

const subscribe = (l: () => void) => {
  listeners.add(l);
  return () => {
    listeners.delete(l);
  };
};

/** Calls l whenever the language in force changes; returns the way to stop. */
export const onLanguageChange = (l: () => void): (() => void) => subscribe(l);

/** The language in force, and a redraw of the component when it changes. */
export const useLanguage = (): string =>
  useSyncExternalStore(subscribe, getLanguage, getLanguage);

/** Test seam: forces a language with a catalogue, without loading or storing anything. */
export function setCatalogueForTest(code: string, cat: Catalogue): void {
  lang = code;
  messages = cat;
  listeners.forEach((l) => l());
}
