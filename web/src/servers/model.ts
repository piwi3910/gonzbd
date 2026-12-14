import type {
  Account,
  ServerCost,
  ServerEntry,
  ServerStats,
  ServerTuning,
  TuningDecision,
} from "../api/types.ts";
import { formatBytes, formatClock, formatDuration } from "../format.ts";

const GIB = 1024 ** 3;

export function money(amount: number, currency: string, digits = 2): string {
  try {
    return new Intl.NumberFormat(undefined, {
      style: "currency",
      currency,
      minimumFractionDigits: digits,
      maximumFractionDigits: digits,
    }).format(amount);
  } catch {
    return `${amount.toFixed(digits)} ${currency}`;
  }
}

/** The cost row of a card: what the server costs and what that comes to per GiB. */
export function costLine(
  s: ServerEntry,
  st: ServerStats | undefined,
): { left: string; right: string } | null {
  // A block quota's cost shows what the used share of the block comes to.
  const c: ServerCost | null | undefined = s.cost;
  if (!c) return null;
  if (c.per === "block") {
    if (s.quota_bytes <= 0) {
      return { left: `Block cost · ${money(c.amount, c.currency)}`, right: "" };
    }
    const perGb = c.amount / (s.quota_bytes / GIB);
    const used = st ? (st.quota_used / GIB) * perGb : 0;
    return {
      left: `Block cost · ${money(c.amount, c.currency)} for ${formatBytes(s.quota_bytes)}`,
      right: `${money(perGb, c.currency, 3)} / GiB · ${money(used, c.currency)} used`,
    };
  }
  return {
    left: `Monthly cost · ${money(c.amount, c.currency)}`,
    right:
      s.quota_bytes > 0
        ? `${money(c.amount / (s.quota_bytes / GIB), c.currency, 3)} / GiB at the full quota`
        : "",
  };
}

const TUNER_WORD: Record<string, string> = {
  starting: "starting",
  probing: "probing",
  holding: "holding",
  settled: "settled",
  idle: "waiting for work",
  pinned: "pinned",
};

/** "holding at 56": what the tuner is doing with the connection count. */
export function tunerWord(t: ServerTuning): string {
  const w = TUNER_WORD[t.state] ?? t.state;
  return t.state === "idle" ? w : `${w} at ${t.tuned}`;
}

/** The badge a tuning decision gets: the design's hold, grow and shrink, or the manual kinds. */
export function decisionBadge(d: TuningDecision): {
  tone: string;
  label: string;
} {
  switch (d.kind) {
    case "start":
      return { tone: "neutral", label: "start" };
    case "ceiling":
      return { tone: "warn", label: "cap" };
    case "override":
      return { tone: "outline", label: "pin" };
    case "override_cleared":
    case "clear":
      return { tone: "neutral", label: "auto" };
  }
  if (d.to > d.from && d.from > 0) return { tone: "good", label: "grow" };
  if (d.to < d.from) return { tone: "warn", label: "shrink" };
  return d.from === d.to && d.from > 0
    ? { tone: "neutral", label: "hold" }
    : { tone: "outline", label: d.kind };
}

/** Title and body of the alert on a card whose server the engine routes around. */
export function downNotice(
  down: NonNullable<ServerStats["down"]>,
  now = Date.now(),
): { title: string; body: string } {
  const secs = Math.ceil((new Date(down.next_retry).getTime() - now) / 1000);
  const retry =
    Number.isNaN(secs) || secs <= 0
      ? "Retrying now."
      : `Next retry in ${formatDuration(secs)}.`;
  const title = down.last_error || "Connection failed";
  const since = formatClock(down.since);
  if (down.skipped) {
    const when =
      Number.isNaN(secs) || secs <= 0
        ? "Asked again now."
        : `Asked again at ${formatClock(down.next_retry)}, in ${formatDuration(secs)}.`;
    return {
      title,
      body: `Optional server, skipped since ${since} after ${down.consecutive_failures} ${down.consecutive_failures === 1 ? "failure" : "failures"}. ${when}`,
    };
  }
  return {
    title,
    body: `Down since ${since} after ${down.consecutive_failures} ${down.consecutive_failures === 1 ? "failure" : "failures"}. ${retry} Check the username and password, or the account's expiry.`,
  };
}

/** What the quota meter's label says about the period. */
export function quotaLabel(s: ServerEntry, nextReset: string | undefined) {
  switch (s.quota_period) {
    case "block":
      return "Block quota · no reset";
    case "daily":
    case "weekly":
    case "monthly": {
      const d = nextReset ? new Date(nextReset) : null;
      const when =
        d && !Number.isNaN(d.getTime()) && d.getFullYear() > 2000
          ? ` · resets ${d.toLocaleDateString()}`
          : "";
      return `${s.quota_period[0]!.toUpperCase()}${s.quota_period.slice(1)} quota${when}`;
    }
    default:
      return "Quota";
  }
}

/** Connections the enabled servers may use: entries of one account count the account's allowance once. */
export function allowedConnections(
  servers: ServerEntry[],
  accounts: Account[],
): number {
  let total = 0;
  const seen = new Set<string>();
  for (const s of servers) {
    if (!s.enabled) continue;
    const acc = s.account_id
      ? accounts.find((a) => a.id === s.account_id)
      : undefined;
    if (!acc) {
      total += s.max_conns;
      continue;
    }
    if (seen.has(acc.id ?? "")) continue;
    seen.add(acc.id ?? "");
    const sum = servers
      .filter((x) => x.enabled && x.account_id === acc.id)
      .reduce((n, x) => n + x.max_conns, 0);
    total += Math.min(sum, acc.max_conns);
  }
  return total;
}
