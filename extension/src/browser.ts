// One handle on the extension API for Chrome, Edge and Firefox. Firefox offers
// `browser` (promises); Chrome offers `chrome`, whose MV3 calls also return
// promises. No polyfill is needed.

type Api = typeof chrome;

export function api(): Api {
  const g = globalThis as unknown as { browser?: Api; chrome?: Api };
  const a = g.browser ?? g.chrome;
  if (!a) throw new Error("no extension API in this context");
  return a;
}

/** The text of a message of _locales, with substitutions. */
export function t(key: string, ...subs: string[]): string {
  return api().i18n.getMessage(key, subs) || key;
}
