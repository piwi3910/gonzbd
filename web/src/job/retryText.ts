import { t, type PlainKey } from "../i18n/index.ts";

// The words of the retry chain (GONZBD-320), looked up by the codes the server sends.

const KINDS: Record<string, PlainKey> = {
  nzb: "job.retry.kind.nzb",
  torrent: "job.retry.kind.torrent",
  debrid: "job.retry.kind.debrid",
  http: "job.retry.kind.http",
  remote: "job.retry.kind.remote",
};

/** The name of a protocol; one this build does not know shows as sent. */
export function retryKindName(k: unknown): string {
  const v = typeof k === "string" ? k : "";
  const key = KINDS[v];
  return key ? t(key) : v;
}

const REASONS: Record<string, PlainKey> = {
  no_indexers: "activity.retry.reason.no_indexers",
  indexers_failed: "activity.retry.reason.indexers_failed",
  no_results: "activity.retry.reason.no_results",
  no_match: "activity.retry.reason.no_match",
  search_failed: "activity.retry.reason.search_failed",
  result_expired: "activity.retry.reason.result_expired",
  torrents_off: "activity.retry.reason.torrents_off",
  fetch_failed: "activity.retry.reason.fetch_failed",
  duplicate: "activity.retry.reason.duplicate",
  route_refused: "activity.retry.reason.route_refused",
  add_refused: "activity.retry.reason.add_refused",
  add_failed: "activity.retry.reason.add_failed",
  interrupted: "activity.retry.reason.interrupted",
  shutting_down: "activity.retry.reason.shutting_down",
  protocol_tried: "activity.retry.reason.protocol_tried",
};

/** Why no other release was added, or undefined for a code this build does not know. */
export function retryReason(code: unknown): string | undefined {
  const key = typeof code === "string" ? REASONS[code] : undefined;
  return key ? t(key) : undefined;
}
