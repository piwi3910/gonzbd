import { api } from "../api/client.ts";
import type { Forecast } from "../forecast/model.ts";
import type { Category, Protocol, SubmitResult } from "../api/types.ts";
import { formatBytes, formatClock, formatNumber, locale } from "../format.ts";
import { en } from "../i18n/en/index.ts";
import { t, type MessageKey } from "../i18n/index.ts";

/** Most files and URLs one request takes (the server refuses more). */
export const MAX_ITEMS = 100;

/** Priorities as the API numbers them. */
export const priorityOptions = () => [
  { value: "2", label: t("add.priority.force") },
  { value: "1", label: t("add.priority.high") },
  { value: "0", label: t("add.priority.normal") },
  { value: "-1", label: t("add.priority.low") },
];

/** Post-processing levels, SABnzbd's numbering (categories use the same). */
export const postProcessOptions = () => [
  { value: "0", label: t("add.pp.downloadOnly") },
  { value: "1", label: t("add.pp.repairOnly") },
  { value: "2", label: t("add.pp.repairExtract") },
  { value: "3", label: t("add.pp.repairExtractDelete") },
];

const PP_WORDS = [
  "add.ppWords.downloadOnly",
  "add.ppWords.repair",
  "add.ppWords.repairExtract",
  "add.ppWords.repairExtractDelete",
] as const;
export const ppWords = (level: number) =>
  PP_WORDS[level] ? t(PP_WORDS[level]!) : "";

export interface DupJob {
  id: string;
  name: string;
  category: string;
  state: string;
  bytes: number;
  where: "queue" | "history";
  finished_at?: string;
}

export interface DupMatch {
  /** How the job was matched: the same NZB, torrent (info hash), address, or name. */
  by: "hash" | "info_hash" | "url" | "name";
  job: DupJob;
}

/** The same movie or episode as an existing job, under another name or quality. */
export interface DupSmart {
  reason: "smart";
  /** What matched ("Some Show S02E05"). */
  detail: string;
  job: DupJob;
}

/** What happens to a job that duplicates another one, as the API names it. */
export type DupAction = "refuse" | "allow" | "pause" | "fail" | "backup";

/** One item of the answer of POST /api/v1/jobs/check-duplicates. */
export interface CheckItem {
  index: number;
  filename?: string;
  url?: string;
  name: string;
  bytes: number;
  hash: string;
  category_guess: string;
  matches: DupMatch[];
  /** Set when no exact match is listed but the release is the same movie or episode. */
  smart?: DupSmart | null;
  duplicate_of?: number;
  error?: string;
  /** Set for an archive of several NZBs: one item per NZB it holds. */
  entries?: CheckItem[];
}

/** One answer of POST /api/v1/jobs/check-health: the sampled health of one NZB. */
export interface HealthItem {
  index: number;
  filename?: string;
  /** False when no server could be asked or the file was not reached. */
  checked: boolean;
  /** Predicted share of the NZB's articles the servers have, in percent. */
  health: number | null;
  verdict: "healthy" | "repairable" | "likely_to_fail" | "unknown";
  detail?: string;
  error?: string;
  sampled: number;
  par2_blocks: number;
  /** Whether the NZB is likely to complete, with the reasons; null when it could not be made. */
  forecast?: Forecast | null;
}

/** What the user put into the dialog: a file or a URL, to be checked and sent. */
export type Source =
  | { kind: "file"; file: File }
  | { kind: "url"; url: string }
  /** A file or folder of a saved remote source (GONZBD-226); the label is what the row shows. */
  | { kind: "remote"; sourceId: string; path: string; label: string };

/** The source kinds of a job (GONZBD-ADR-19), as the API names them. */
export type SourceKind = "nzb" | "http" | "torrent" | "remote" | "debrid";

/** What a file or a link is, worked out in the browser before anything is sent. */
export interface Detected {
  kind: "nzb" | "http" | "torrent" | "remote";
  /** NZBs, web files, remote files and torrents have a downloader. */
  supported: boolean;
  /** An http(s) link is fetched by the server: as an NZB, or downloaded as a web file. */
  viaUrl?: boolean;
  /** A Metalink (.meta4, .metalink): a web file job per file of it, with its mirrors and hashes. */
  metalink?: boolean;
}

/** An http(s) link as an NZB (fetched and checked) or as a web file (downloaded as it is). */
export const asNzbLink: Detected = {
  kind: "nzb",
  supported: true,
  viaUrl: true,
};
export const asWebFile: Detected = {
  kind: "http",
  supported: true,
  viaUrl: true,
};

/** A Metalink file or a link to one (GONZBD-225): sent with kind http, which the server reads as a Metalink. */
export const asMetalink: Detected = {
  kind: "http",
  supported: true,
  metalink: true,
};
const METALINK = /\.(meta4|metalink)$/i;

// A path that names a file, not an NZB. It only sets the first choice of the "web file" switch of a link.
const WEB_FILE =
  /\.(zip|7z|rar|r\d\d|iso|img|mkv|mp4|avi|mov|m4v|mp3|flac|pdf|epub|exe|dmg|msi|deb|rpm|apk|tar|tgz|gz|bz2|xz|zst|bin|jpe?g|png|gif)$/i;
const NZB_NAME = /\.nzb(\.\w+)?$/i;

const REMOTE_SCHEME = /^(ftps?|sftp|webdavs?|s3):\/\//i;
const LINK = /^(https?|ftps?|sftp|webdavs?|s3):\/\/\S+$/i;
const MAGNET = /^magnet:\?\S+$/i;

/** A line the URL tab takes: an http(s), remote or magnet link. */
export const isLink = (u: string) => LINK.test(u) || MAGNET.test(u);

/**
 * The kind of a file or link, as the server tells it (internal/intake/kind.go): a magnet
 * link, a .torrent file or a link to one is a torrent, an ftp, sftp, webdav or s3 link a
 * remote file (the server matches it to a saved remote source), and everything else an NZB. An http(s) link whose path names a file (an
 * archive, a disk image, a video) starts as a web file; the switch of its row changes it.
 */
export function detectKind(s: Source): Detected {
  if (s.kind === "remote") return { kind: "remote", supported: true };
  if (s.kind === "file") {
    if (METALINK.test(s.file.name)) return asMetalink;
    return /\.torrent$/i.test(s.file.name)
      ? { kind: "torrent", supported: true }
      : { kind: "nzb", supported: true };
  }
  const raw = s.url.trim();
  if (/^magnet:/i.test(raw)) return { kind: "torrent", supported: true };
  // The server maps the address onto the saved source of that server, or refuses it with the reason.
  if (REMOTE_SCHEME.test(raw))
    return { kind: "remote", supported: true, viaUrl: true };
  let path = raw;
  try {
    path = new URL(raw).pathname;
  } catch {
    // Not parseable: the server reports it.
  }
  if (/\.torrent$/i.test(path)) return { kind: "torrent", supported: true };
  if (METALINK.test(path)) return { ...asMetalink, viaUrl: true };
  if (WEB_FILE.test(path) && !NZB_NAME.test(path)) return asWebFile;
  return asNzbLink;
}

/**
 * The protocol that fetches a row: the kind it was recognised as, or debrid when the row is sent to a
 * debrid account. This is the protocol the badge of the row names.
 */
export const protocolOf = (d: Detected, viaDebrid = false): Protocol =>
  viaDebrid ? "debrid" : d.kind;

const ARCHIVE_NAME = /\.(zip|7z|rar|r\d\d|gz|bz2|xz|zst|tar|tgz|001)$/i;

/**
 * Whether a password can apply to a row: an NZB (its files may be archives) or a web or remote file
 * that is itself an archive. A torrent, a magnet link or a row sent to debrid has none: the
 * password is not sent for it.
 */
export function takesPassword(
  d: Detected,
  name: string,
  viaDebrid = false,
): boolean {
  if (viaDebrid || !d.supported) return false;
  if (d.kind === "nzb") return true;
  if (d.kind === "http" || d.kind === "remote") return ARCHIVE_NAME.test(name);
  return false;
}

/** What the kind is called in the dialog. */
export function kindLabel(d: Detected): string {
  if (d.kind === "torrent") return t("add.kind.torrent");
  if (d.kind === "remote") return t("add.kind.remote");
  if (d.metalink) return t("add.kind.metalink");
  if (d.kind === "http") return t("add.kind.http");
  return d.viaUrl ? t("add.kind.nzbUrl") : t("add.kind.nzb");
}

// The API answers {categories: [...]}.
export const fetchCategories = () =>
  api<{ categories: Category[] }>("/api/v1/categories").then(
    (r) => r.categories ?? [],
  );

function sourceForm(sources: Source[]): FormData {
  const form = new FormData();
  // The server numbers files first, then URLs, then remote files.
  for (const s of sources)
    if (s.kind === "file") form.append("nzb", s.file, s.file.name);
  for (const s of sources) if (s.kind === "url") form.append("url", s.url);
  for (const s of sources)
    if (s.kind === "remote")
      form.append(
        "remote",
        JSON.stringify({ source_id: s.sourceId, path: s.path }),
      );
  return form;
}

/** Orders sources the way the server numbers them: files, then URLs. */
export const serverOrder = <T extends { source: Source }>(xs: T[]): T[] => [
  ...xs.filter((x) => x.source.kind === "file"),
  ...xs.filter((x) => x.source.kind === "url"),
  ...xs.filter((x) => x.source.kind === "remote"),
];

/** The answer of the duplicate check: the items, in server order, and the duplicate action of each category. */
export interface CheckResult {
  items: CheckItem[];
  /** Per category name; "" is the global default. */
  duplicate_actions: Record<string, DupAction>;
}

/** Checks the sources for duplicates and category guesses; answers in server order. */
export const checkDuplicates = (sources: Source[]) =>
  api<Partial<CheckResult>>("/api/v1/jobs/check-duplicates", {
    method: "POST",
    body: sourceForm(sources),
  }).then((r): CheckResult => ({
    items: r.items ?? [],
    duplicate_actions: r.duplicate_actions ?? {},
  }));

/** The routes of an inspected item, in the order they are tried (GONZBD-315). */
export type RouteName =
  | "usenet"
  | "torbox_usenet"
  | "debrid_cached"
  | "torrent"
  | "debrid_uncached"
  | "refuse"
  | "debrid"
  | "http"
  | "remote";

export interface InspectRoute {
  route: RouteName;
  available: boolean;
  selected: boolean;
  cached?: "cached" | "not_cached" | "unknown";
  reason: { code: string; params?: Record<string, string> };
}

/** One item of the answer of POST /api/v1/jobs/inspect (GONZBD-314): what an item is, before it is added. */
export interface InspectItem {
  index: number;
  source: "file" | "link" | "text";
  status: "ok" | "pending" | "metadata_pending" | "refused" | "error";
  kind?: "nzb" | "torrent" | "http" | "remote";
  name?: string;
  size?: number;
  info_hash?: string;
  routes?: InspectRoute[];
  reason?: { code: string; params?: Record<string, string | number> };
}

/**
 * Asks the server what the files and links are, without adding them: kind, name, size and the routes each could
 * take. Answers in server order (files, then links). A saved remote source is not inspected.
 */
export const inspectSources = (sources: Source[], signal?: AbortSignal) => {
  const form = new FormData();
  for (const s of sources)
    if (s.kind === "file") form.append("nzb", s.file, s.file.name);
  for (const s of sources) if (s.kind === "url") form.append("url", s.url);
  return api<{ items?: InspectItem[] }>("/api/v1/jobs/inspect", {
    method: "POST",
    body: form,
    signal,
  }).then((r) => r.items ?? []);
};

/** What the kind of an inspected item is, in the browser's terms; a Metalink stays as it was detected. */
export function detectedFromInspect(
  kind: NonNullable<InspectItem["kind"]>,
  was: Detected,
): Detected {
  if (kind === was.kind) return was;
  if (kind === "nzb") return { ...asNzbLink, viaUrl: was.viaUrl };
  if (kind === "http") return { ...asWebFile, viaUrl: was.viaUrl };
  return { kind, supported: true, viaUrl: was.viaUrl };
}

/**
 * Samples the NZBs on the servers before they are jobs (a few STAT per NZB).
 * The server fetches a URL itself. Answers in server order (files, then
 * URLs). Pass a signal to stop the check when the dialog closes.
 */
export const checkHealth = (sources: Source[], signal?: AbortSignal) => {
  const form = sourceForm(sources);
  return api<{ items: HealthItem[] }>("/api/v1/jobs/check-health", {
    method: "POST",
    body: form,
    signal,
  }).then((r) => r.items ?? []);
};

/** "99.8%" for a predicted health; whole numbers stay whole. */
export const healthText = (pct: number) =>
  `${pct >= 100 ? "100" : formatNumber(pct, { maximumFractionDigits: 1 })}%`;

/** Options of one item, as the API's "items" array takes them. */
export interface ItemOptions {
  name?: string;
  category?: string;
  priority?: number;
  force_duplicate?: boolean;
  /** "http" downloads the URL as a web file (the checksum is verified before it is published); "remote" takes it as the address of a saved remote source. */
  kind?: "http" | "remote";
  checksum?: string;
  /** For a torrent: download the pieces in order (GONZBD-228). */
  sequential?: boolean;
  /** For a torrent: the indexes of the files to download (GONZBD-250); left out takes every file the rules allow. */
  files?: number[];
  /** The debrid account that fetches a torrent, a magnet link or a hoster link (GONZBD-227). */
  debrid?: string;
}

export interface SubmitOptions {
  /** A folder under the complete folder for every file; "" uses the category's. */
  output_dir?: string;
  post_process?: number;
  password?: string;
  start_paused?: boolean;
}

/** One request for every source, with per-item options in server order. */
export function submitAll(
  sources: Source[],
  items: ItemOptions[],
  o: SubmitOptions,
) {
  const form = sourceForm(sources);
  if (o.post_process !== undefined)
    form.append("post_process", String(o.post_process));
  if (o.password) form.append("password", o.password);
  if (o.output_dir) form.append("output_dir", o.output_dir);
  if (o.start_paused !== undefined)
    form.append("start_paused", String(o.start_paused));
  form.append("items", JSON.stringify(items));
  return api<SubmitResult>("/api/v1/jobs", { method: "POST", body: form });
}

/** One file of a torrent, as POST /api/v1/torrents/preview lists it (GONZBD-250). */
export interface TorrentPreviewFile {
  index: number;
  /** Slash-separated, below the job's folder. */
  path: string;
  size: number;
  /** The unwanted-extension rules would leave this file out. */
  unwanted: boolean;
}

export interface TorrentPreview {
  source: "file" | "magnet";
  info_hash: string;
  name: string;
  total: number;
  files: TorrentPreviewFile[];
  /** The rules that marked files unwanted; absent when none is on. */
  rules?: { mode: "block" | "allow"; extensions: string[] };
}

/**
 * The file list of a torrent, read by the server before a job exists. A magnet link waits for its metadata
 * from the swarm, up to three minutes; the signal stops the wait and lets the swarm go.
 */
export const previewTorrent = (s: Source, signal?: AbortSignal) =>
  api<TorrentPreview>("/api/v1/torrents/preview", {
    method: "POST",
    body: sourceForm([s]),
    signal,
  });

/** What the dialog knows of the files of one torrent. */
export type FilesState =
  | { state: "idle" }
  | { state: "loading"; magnet: boolean }
  /** The tree; selected are the file indexes that will be downloaded. */
  | { state: "ready"; preview: TorrentPreview; selected: number[] }
  | { state: "failed"; message: string; down: boolean; refused: boolean }
  /** The person went on without the list: the server takes every file the rules allow. */
  | { state: "skipped" };

/** "412 KB" style size of a file. */
export const sizeOf = (bytes: number) => formatBytes(bytes);

/** "13:57" for today, "12 Dec" for another day. */
export function whenText(iso: string, now = new Date()): string {
  const d = new Date(iso);
  return d.toDateString() === now.toDateString()
    ? formatClock(d)
    : d.toLocaleDateString(locale(), { day: "numeric", month: "short" });
}

/** What an existing job is, in the words of the duplicate badge. */
export function dupBadge(m: DupMatch): string {
  if (
    m.job.where === "history" &&
    m.job.state === "completed" &&
    m.job.finished_at
  )
    return t("add.dup.alreadyDownloaded", {
      when: whenText(m.job.finished_at),
    });
  return t("add.dup.alreadyQueued");
}

/** What happens to a similar release, in the words of the row under its name. */
const SMART_ACTION = {
  refuse: "add.smart.action.refuse",
  allow: "add.smart.action.allow",
  pause: "add.smart.action.pause",
  fail: "add.smart.action.fail",
  backup: "add.smart.action.backup",
} as const satisfies Record<DupAction, string>;

/**
 * The note for a smart match: what matched, which job it is and what will
 * happen to the new job. `action` is the duplicate action of the category the
 * job will be filed under.
 */
export function smartNote(
  s: DupSmart,
  action: DupAction | undefined,
): { where: string; action: DupAction; actionText: string; detail: string } {
  const act = action ?? "refuse";
  const where =
    s.job.where === "history"
      ? t("add.smart.inHistory")
      : t("add.smart.inQueue");
  return {
    where,
    detail: s.detail,
    actionText: t(SMART_ACTION[act]),
    action: act,
  };
}

/** One sentence about the duplicate, for the warning. */
export function dupSentence(
  name: string,
  m: DupMatch,
  now = new Date(),
): string {
  const how = {
    hash: t("add.dup.byHash"),
    info_hash: t("add.dup.byInfoHash"),
    url: t("add.dup.byUrl"),
    name: t("add.dup.byName"),
  }[m.by];
  if (m.job.where === "history" && m.job.finished_at) {
    const d = new Date(m.job.finished_at);
    const when =
      d.toDateString() === now.toDateString()
        ? t("add.dup.whenToday", { time: formatClock(d) })
        : t("add.dup.whenOn", { date: whenText(m.job.finished_at) });
    return t("add.dup.matchesHistory", { name, when, how });
  }
  return t("add.dup.matchesQueue", { name, job: m.job.name, how });
}

/** Most links one list takes (the server refuses more). */
export const MAX_LINKS = 100;

/** Largest .txt file read into the list; a list of 100 links is a few KiB. */
export const MAX_LINK_FILE_BYTES = 256 * 1024;

/** The links of a list text: one per line, blank and # lines left out. */
export function linkLines(text: string): string[] {
  return text
    .replace(/^﻿/, "")
    .split(/\r?\n/)
    .map((l) => l.trim())
    .filter((l) => l !== "" && !l.startsWith("#"));
}

export type LinkStatus = "added" | "duplicate" | "invalid" | "unsupported";

/** What happened to one link of a list, as POST /api/v1/jobs/links answers it. */
export interface LinkItem {
  line: number;
  url: string;
  status: LinkStatus;
  id?: string;
  name?: string;
  category?: string;
  reason?: string;
  existing_id?: string;
  existing_name?: string;
  duplicate_action?: DupAction;
}

export interface LinkListResult {
  items: LinkItem[];
  added: number;
  duplicates: number;
  invalid: number;
  unsupported: number;
  ids: string[];
  max: number;
}

export interface LinkListOptions {
  category?: string;
  priority?: number;
  post_process?: number;
  password?: string;
  output_dir?: string;
  start_paused?: boolean;
}

/** One request for the whole list; each link becomes its own job. */
export function submitLinks(text: string, o: LinkListOptions) {
  const body: Record<string, unknown> = { text };
  if (o.category) body.category = o.category;
  if (o.priority !== undefined) body.priority = o.priority;
  if (o.post_process !== undefined) body.post_process = o.post_process;
  if (o.password) body.password = o.password;
  if (o.output_dir) body.output_dir = o.output_dir;
  if (o.start_paused !== undefined) body.start_paused = o.start_paused;
  return api<LinkListResult>("/api/v1/jobs/links", { method: "POST", body });
}

const say = t as unknown as (
  key: string,
  params?: Record<string, string | number>,
) => string;

/** A route in words: "Usenet", "Real-Debrid cache"; a cached answer follows it. Never the server's text. */
export function routeText(r: InspectRoute): string {
  // i18n: add.route.*
  const key = `add.route.${r.route}`;
  const name = key in en ? say(key as MessageKey) : r.route;
  // i18n: add.routeCached.*
  const c = r.cached ? `add.routeCached.${r.cached}` : "";
  return c && c in en ? `${name} · ${say(c as MessageKey)}` : name;
}

/** Why a route is open or closed, from its code and params; "" for a code this version does not know. */
export function routeReasonText(r: InspectRoute | undefined): string {
  if (!r) return "";
  // i18n: add.routeReason.*
  const key = `add.routeReason.${r.reason.code}`;
  if (!(key in en)) return "";
  const p: Record<string, string> = {};
  for (const [k, v] of Object.entries(r.reason.params ?? {})) p[k] = String(v);
  p.service ??= "";
  p.rule ??= "";
  return say(key as MessageKey, p);
}
