import { isNzbFile, nextIncomingId, type Incoming } from "../shell/incoming.ts";

// Web Share Target (GONZBD-240). The service worker (public/sw.js) keeps what
// the system share sheet sent in a cache and redirects to "?share=<id>#/add";
// this file takes the share out of the cache and works out where it goes in
// Add download. Nothing here sends anything: the user confirms in the dialog.

/** The cache, key prefix and age limit the service worker uses. */
export const SHARE_CACHE = "gonzbd-share";
export const SHARE_KEY = "https://gonzbd.invalid/share/";
export const SHARE_TTL_MS = 10 * 60 * 1000;

const ID = /^[0-9a-f-]{16,64}$/i;

/** What the share sheet sent. */
export interface SharedItem {
  title: string;
  text: string;
  url: string;
  files: File[];
}

/** Where each part of a share goes, and what gonzbd cannot take. */
export interface SharePlan {
  /** NZB files: they go into the upload list. */
  files: File[];
  /** Exactly one link: it is put in the URL tab. */
  urlText: string;
  /** Several links: they are put in the Link list tab. */
  linkText: string;
  /** Magnet links and torrent files, which are not supported yet. */
  unsupported: number;
  /** Nothing in the share is usable. */
  empty: boolean;
}

const HTTP = /^https?:\/\/\S+$/i;
const TRAILING = /[.,;:!?)\]>"']+$/;

const torrentFile = (f: File) =>
  /\.torrent$/i.test(f.name) || f.type === "application/x-bittorrent";
const torrentUrl = (u: string) => {
  try {
    return /\.torrent$/i.test(new URL(u).pathname);
  } catch {
    return false;
  }
};

/**
 * Sorts a share. Links are found in the url and the text (an app that shares a
 * page often puts the link at the end of the text); the title is only a title.
 * One link goes to the URL tab, several to the Link list tab, an NZB file to
 * the upload list. A magnet link or a .torrent file is counted as unsupported.
 */
export function planShare(item: SharedItem): SharePlan {
  const seen = new Set<string>();
  const links: string[] = [];
  let unsupported = 0;
  const tokens = `${item.url}\n${item.text}`.split(/\s+/).filter(Boolean);
  for (const raw of tokens) {
    const tok = raw.replace(TRAILING, "");
    if (/^magnet:\?/i.test(raw)) {
      if (!seen.has(raw)) unsupported++;
      seen.add(raw);
      continue;
    }
    if (!HTTP.test(tok) || seen.has(tok)) continue;
    seen.add(tok);
    if (torrentUrl(tok)) unsupported++;
    else links.push(tok);
  }
  const files: File[] = [];
  for (const f of item.files) {
    if (torrentFile(f)) unsupported++;
    else if (isNzbFile(f)) files.push(f);
  }
  return {
    files,
    urlText: links.length === 1 ? links[0]! : "",
    linkText: links.length > 1 ? links.join("\n") : "",
    unsupported,
    empty: files.length === 0 && links.length === 0 && unsupported === 0,
  };
}

/** The incoming item Add download opens with. */
export function shareIncoming(plan: SharePlan): Incoming {
  return {
    id: nextIncomingId(),
    files: plan.files,
    urls: [],
    shared: {
      urlText: plan.urlText,
      linkText: plan.linkText,
      unsupported: plan.unsupported,
      empty: plan.empty,
    },
  };
}

/** The share id in the address, or "". */
export function shareIdOf(search: string): string {
  const id = new URLSearchParams(search).get("share") ?? "";
  return ID.test(id) ? id : "";
}

interface Meta {
  at?: number;
  title?: string;
  text?: string;
  url?: string;
  files?: { name?: string; type?: string }[];
}

/**
 * Reads a share out of the cache and deletes it: a share opens once. Returns
 * null when it is gone, too old or unreadable. Old shares nobody opened are
 * dropped on the way.
 */
export async function takeShare(
  id: string,
  now = Date.now(),
): Promise<SharedItem | null> {
  if (!ID.test(id) || typeof caches === "undefined") return null;
  const cache = await caches.open(SHARE_CACHE);
  try {
    const res = await cache.match(SHARE_KEY + id);
    if (!res) return null;
    const meta = (await res.json()) as Meta;
    if (typeof meta.at !== "number" || now - meta.at > SHARE_TTL_MS)
      return null;
    const files: File[] = [];
    for (const [i, f] of (meta.files ?? []).entries()) {
      const r = await cache.match(`${SHARE_KEY}${id}/${i}`);
      if (!r) continue;
      files.push(
        new File([await r.blob()], f.name || `shared-${i}`, {
          type: f.type || "",
        }),
      );
    }
    return {
      title: String(meta.title ?? ""),
      text: String(meta.text ?? ""),
      url: String(meta.url ?? ""),
      files,
    };
  } catch {
    return null;
  } finally {
    await removeShare(cache, id).catch(() => undefined);
    await dropOld(cache, now).catch(() => undefined);
  }
}

async function removeShare(cache: Cache, id: string) {
  for (const k of await cache.keys())
    if (k.url === SHARE_KEY + id || k.url.startsWith(`${SHARE_KEY}${id}/`))
      await cache.delete(k);
}

async function dropOld(cache: Cache, now: number) {
  for (const k of await cache.keys()) {
    const m = /\/share\/([^/]+)$/.exec(k.url);
    if (!m) continue;
    const meta = await cache
      .match(k)
      .then((r) => r?.json() as Promise<Meta>)
      .catch(() => null);
    if (!meta || typeof meta.at !== "number" || now - meta.at > SHARE_TTL_MS)
      await removeShare(cache, m[1]!);
  }
}
