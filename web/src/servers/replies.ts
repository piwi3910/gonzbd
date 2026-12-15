import type { ServerReply } from "../api/types.ts";
import { formatNumber } from "../format.ts";
import { t, type PlainKey } from "../i18n/index.ts";

const EXPLAIN: Record<string, PlainKey> = {
  "400": "servers.replies.explain.400",
  "411": "servers.replies.explain.411",
  "423": "servers.replies.explain.423",
  "430": "servers.replies.explain.430",
  "451": "servers.replies.explain.451",
  "480": "servers.replies.explain.480",
  "481": "servers.replies.explain.481",
  "482": "servers.replies.explain.482",
  "502": "servers.replies.explain.502",
  "503": "servers.replies.explain.503",
  timeout: "servers.replies.explain.timeout",
  reset: "servers.replies.explain.reset",
  refused: "servers.replies.explain.refused",
  tls: "servers.replies.explain.tls",
  dns: "servers.replies.explain.dns",
  eof: "servers.replies.explain.eof",
};

const KIND: Record<ServerReply["kind"], PlainKey> = {
  not_found: "servers.replies.kind.not_found",
  removed: "servers.replies.kind.removed",
  error: "servers.replies.kind.error",
  connection: "servers.replies.kind.connection",
};

/** The code, or for a failure of the connection its class: "451", "timeout". */
export function replyHead(r: ServerReply): string {
  return r.code ? String(r.code) : (r.class ?? "other");
}

/** Plain-language meaning of a reply, from its code or class. */
export function explainReply(r: ServerReply): string {
  return t(EXPLAIN[replyHead(r)] ?? "servers.replies.explain.other");
}

/** "451 removed" or "timeout connection": the reply and what kind of reply it is. */
export function replyLabel(r: ServerReply): string {
  return `${replyHead(r)} ${t(KIND[r.kind])}`;
}

/** Replies worth a status line: takedowns, errors and connection failures of the last hour (not-found alone is normal). */
export function noisy(replies: ServerReply[] | undefined): ServerReply[] {
  return (replies ?? []).filter(
    (r) => r.kind !== "not_found" && r.count_hour > 0,
  );
}

/** The status line of a server, "Errors: 451 removed ×3,263 in the last hour", or null when it has nothing to say. */
export function replyLine(replies: ServerReply[] | undefined): string | null {
  const list = noisy(replies).sort((a, b) => b.count_hour - a.count_hour);
  if (list.length === 0) return null;
  const top = list[0];
  const args = {
    top: replyLabel(top),
    count: formatNumber(top.count_hour),
  };
  return list.length > 1
    ? t("servers.replies.lineMore", { ...args, more: list.length - 1 })
    : t("servers.replies.line", args);
}
