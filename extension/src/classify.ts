// What a link is. Pure string work: nothing here touches a page or the browser.

export type LinkKind = "nzb" | "torrent" | "magnet" | "http" | "unsupported";

export interface Classified {
  kind: LinkKind;
  /** The link as it is sent (trimmed). */
  url: string;
}

const NZB_MIME = new Set(["application/x-nzb", "text/x-nzb"]);
const TORRENT_MIME = new Set(["application/x-bittorrent"]);

function pathOf(u: URL): string {
  try {
    return decodeURIComponent(u.pathname).toLowerCase();
  } catch {
    return u.pathname.toLowerCase();
  }
}

/**
 * classifyLink names what a link points at. http(s) links ending in .nzb are
 * "nzb", ending in .torrent "torrent", other http(s) links "http" (an indexer's
 * download endpoint has no extension; gonzbd validates what it fetches).
 * magnet: links are "magnet". Anything else (mailto:, javascript:, file:, data:,
 * blob:, ...) is "unsupported" and never sent.
 */
export function classifyLink(raw: string): Classified {
  const url = raw.trim();
  if (/^magnet:\?/i.test(url)) return { kind: "magnet", url };
  let u: URL;
  try {
    u = new URL(url);
  } catch {
    return { kind: "unsupported", url };
  }
  if (u.protocol !== "http:" && u.protocol !== "https:") {
    return { kind: "unsupported", url };
  }
  const p = pathOf(u);
  if (p.endsWith(".nzb")) return { kind: "nzb", url };
  if (p.endsWith(".torrent")) return { kind: "torrent", url };
  return { kind: "http", url };
}

/** A download the browser started, as far as the downloads API tells. */
export interface DownloadInfo {
  url?: string;
  finalUrl?: string;
  filename?: string;
  mime?: string;
}

function baseName(path: string): string {
  return path.split(/[\\/]/).pop()?.toLowerCase() ?? "";
}

/**
 * classifyDownload says whether a download is an NZB or a torrent file, by
 * its file name, its MIME type or the path of its address. Only http(s)
 * downloads qualify: gonzbd fetches the address itself, so blob: and data:
 * downloads stay with the browser.
 */
export function classifyDownload(d: DownloadInfo): "nzb" | "torrent" | null {
  const url = d.finalUrl || d.url || "";
  let u: URL;
  try {
    u = new URL(url);
  } catch {
    return null;
  }
  if (u.protocol !== "http:" && u.protocol !== "https:") return null;
  const name = baseName(d.filename ?? "");
  const mime = (d.mime ?? "").split(";")[0]?.trim().toLowerCase() ?? "";
  if (name.endsWith(".nzb") || NZB_MIME.has(mime) || pathOf(u).endsWith(".nzb"))
    return "nzb";
  if (
    name.endsWith(".torrent") ||
    TORRENT_MIME.has(mime) ||
    pathOf(u).endsWith(".torrent")
  )
    return "torrent";
  return null;
}

/**
 * linksInText picks the http(s) and magnet links out of selected text, in
 * order and without repeats. It reads only the text the user selected.
 */
export function linksInText(text: string): string[] {
  const found = text.match(/(?:https?:\/\/|magnet:\?)[^\s<>"']+/gi) ?? [];
  const seen = new Set<string>();
  const out: string[] = [];
  for (const f of found) {
    const link = f.replace(/[),.;]+$/, "");
    if (classifyLink(link).kind === "unsupported" || seen.has(link)) continue;
    seen.add(link);
    out.push(link);
  }
  return out;
}
