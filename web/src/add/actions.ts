import { api } from "../api/client.ts";
import type { Category, SubmitResult } from "../api/types.ts";
import { formatBytes, formatClock } from "../format.ts";

/** Most files and URLs one request takes (the server refuses more). */
export const MAX_ITEMS = 100;

/** Priorities as the API numbers them. */
export const PRIORITY_OPTIONS = [
  { value: "2", label: "Force" },
  { value: "1", label: "High" },
  { value: "0", label: "Normal" },
  { value: "-1", label: "Low" },
];

/** Post-processing levels, SABnzbd's numbering (categories use the same). */
export const POST_PROCESS = [
  { value: "0", label: "Download only" },
  { value: "1", label: "Repair only" },
  { value: "2", label: "Repair and extract" },
  { value: "3", label: "Repair, extract and delete archives" },
];

const PP_WORDS = [
  "download only",
  "repair",
  "repair, extract",
  "repair, extract, delete",
];
export const ppWords = (level: number) => PP_WORDS[level] ?? "";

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
  by: "hash" | "name";
  job: DupJob;
}

/** One answer of POST /api/v1/jobs/check-duplicates. */
export interface CheckItem {
  index: number;
  filename?: string;
  url?: string;
  name: string;
  bytes: number;
  hash: string;
  category_guess: string;
  matches: DupMatch[];
  duplicate_of?: number;
  error?: string;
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
}

/** What the user put into the dialog: a file or a URL, to be checked and sent. */
export type Source =
  { kind: "file"; file: File } | { kind: "url"; url: string };

// The API answers {categories: [...]}.
export const fetchCategories = () =>
  api<{ categories: Category[] }>("/api/v1/categories").then(
    (r) => r.categories ?? [],
  );

function sourceForm(sources: Source[]): FormData {
  const form = new FormData();
  // The server numbers files first, then URLs.
  for (const s of sources)
    if (s.kind === "file") form.append("nzb", s.file, s.file.name);
  for (const s of sources) if (s.kind === "url") form.append("url", s.url);
  return form;
}

/** Orders sources the way the server numbers them: files, then URLs. */
export const serverOrder = <T extends { source: Source }>(xs: T[]): T[] => [
  ...xs.filter((x) => x.source.kind === "file"),
  ...xs.filter((x) => x.source.kind === "url"),
];

/** Checks the sources for duplicates and category guesses; answers in server order. */
export const checkDuplicates = (sources: Source[]) =>
  api<{ items: CheckItem[] }>("/api/v1/jobs/check-duplicates", {
    method: "POST",
    body: sourceForm(sources),
  }).then((r) => r.items ?? []);

/**
 * Samples the NZB files on the servers before they are jobs (a few STAT per
 * file). Answers in file order; sources that are URLs are not sent. Pass a
 * signal to stop the check when the dialog closes.
 */
export const checkHealth = (files: File[], signal?: AbortSignal) => {
  const form = new FormData();
  for (const f of files) form.append("nzb", f, f.name);
  return api<{ items: HealthItem[] }>("/api/v1/jobs/check-health", {
    method: "POST",
    body: form,
    signal,
  }).then((r) => r.items ?? []);
};

/** "99.8%" for a predicted health; whole numbers stay whole. */
export const healthText = (pct: number) =>
  `${pct >= 100 ? "100" : pct.toFixed(1).replace(/\.0$/, "")}%`;

/** Options of one item, as the API's "items" array takes them. */
export interface ItemOptions {
  name?: string;
  category?: string;
  priority?: number;
  force_duplicate?: boolean;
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
  if (o.start_paused) form.append("start_paused", "true");
  form.append("items", JSON.stringify(items));
  return api<SubmitResult>("/api/v1/jobs", { method: "POST", body: form });
}

/** "412 KB" style size of a file. */
export const sizeOf = (bytes: number) => formatBytes(bytes);

/** "13:57" for today, "12 Dec" for another day. */
export function whenText(iso: string, now = new Date()): string {
  const d = new Date(iso);
  return d.toDateString() === now.toDateString()
    ? formatClock(d)
    : d.toLocaleDateString([], { day: "numeric", month: "short" });
}

/** What an existing job is, in the words of the duplicate badge. */
export function dupBadge(m: DupMatch): string {
  if (
    m.job.where === "history" &&
    m.job.state === "completed" &&
    m.job.finished_at
  )
    return `Already downloaded ${whenText(m.job.finished_at)}`;
  return "Already in the queue";
}

/** One sentence about the duplicate, for the warning. */
export function dupSentence(
  name: string,
  m: DupMatch,
  now = new Date(),
): string {
  const how = m.by === "hash" ? "by NZB hash" : "by name";
  if (m.job.where === "history" && m.job.finished_at) {
    const d = new Date(m.job.finished_at);
    const when =
      d.toDateString() === now.toDateString()
        ? `today at ${formatClock(d)}`
        : `on ${whenText(m.job.finished_at)}`;
    return `${name} matches a job completed ${when} ${how}.`;
  }
  return `${name} matches ${m.job.name}, which is in the queue (${how}).`;
}
