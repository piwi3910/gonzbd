import type {
  Account,
  ServerCost,
  ServerEntry,
  ServerStats,
  ServerTuning,
  TuningDecision,
} from "../api/types.ts";
import {
  formatBytes,
  formatClock,
  formatDuration,
  formatFixed,
  locale,
} from "../format.ts";
import { t } from "../i18n/index.ts";

const GIB = 1024 ** 3;

export function money(amount: number, currency: string, digits = 2): string {
  try {
    return new Intl.NumberFormat(locale(), {
      style: "currency",
      currency,
      minimumFractionDigits: digits,
      maximumFractionDigits: digits,
    }).format(amount);
  } catch {
    return `${formatFixed(amount, digits)} ${currency}`;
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
      return {
        left: t("servers.model.cost.block", {
          amount: money(c.amount, c.currency),
        }),
        right: "",
      };
    }
    const perGb = c.amount / (s.quota_bytes / GIB);
    const used = st ? (st.quota_used / GIB) * perGb : 0;
    return {
      left: t("servers.model.cost.blockFor", {
        amount: money(c.amount, c.currency),
        size: formatBytes(s.quota_bytes),
      }),
      right: t("servers.model.cost.blockUsed", {
        perGb: money(perGb, c.currency, 3),
        used: money(used, c.currency),
      }),
    };
  }
  return {
    left: t("servers.model.cost.monthly", {
      amount: money(c.amount, c.currency),
    }),
    right:
      s.quota_bytes > 0
        ? t("servers.model.cost.fullQuota", {
            perGb: money(c.amount / (s.quota_bytes / GIB), c.currency, 3),
          })
        : "",
  };
}

/** The tuner states the interface names; another state is shown as the server wrote it. */
const tunerWords = (): Record<string, string> => ({
  starting: t("servers.model.tuner.starting"),
  probing: t("servers.model.tuner.probing"),
  holding: t("servers.model.tuner.holding"),
  settled: t("servers.model.tuner.settled"),
  idle: t("servers.model.tuner.idle"),
  pinned: t("servers.model.tuner.pinned"),
});

/** "holding at 56": what the tuner is doing with the connection count. */
export function tunerWord(tuning: ServerTuning): string {
  const words = tunerWords();
  const w = Object.hasOwn(words, tuning.state)
    ? words[tuning.state]!
    : tuning.state;
  return tuning.state === "idle"
    ? w
    : t("servers.model.tuner.at", { word: w, n: tuning.tuned });
}

/** The badge a tuning decision gets: the design's hold, grow and shrink, or the manual kinds. */
export function decisionBadge(d: TuningDecision): {
  tone: string;
  label: string;
} {
  switch (d.kind) {
    case "start":
      return { tone: "neutral", label: t("servers.model.decision.start") };
    case "ceiling":
      return { tone: "warn", label: t("servers.model.decision.cap") };
    case "override":
      return { tone: "outline", label: t("servers.model.decision.pin") };
    case "override_cleared":
    case "clear":
      return { tone: "neutral", label: t("servers.model.decision.auto") };
  }
  if (d.to > d.from && d.from > 0)
    return { tone: "good", label: t("servers.model.decision.grow") };
  if (d.to < d.from)
    return { tone: "warn", label: t("servers.model.decision.shrink") };
  return d.from === d.to && d.from > 0
    ? { tone: "neutral", label: t("servers.model.decision.hold") }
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
      ? t("servers.model.down.retryNow")
      : t("servers.model.down.retryIn", { time: formatDuration(secs) });
  const title = down.last_error || t("servers.model.down.failed");
  const since = formatClock(down.since);
  if (down.skipped) {
    const when =
      Number.isNaN(secs) || secs <= 0
        ? t("servers.model.down.askedNow")
        : t("servers.model.down.askedAt", {
            at: formatClock(down.next_retry),
            time: formatDuration(secs),
          });
    return {
      title,
      body: t("servers.model.down.skipped", {
        since,
        failures: down.consecutive_failures,
        when,
      }),
    };
  }
  return {
    title,
    body: t("servers.model.down.body", {
      since,
      failures: down.consecutive_failures,
      retry,
    }),
  };
}

/** What the quota meter's label says about the period. */
export function quotaLabel(s: ServerEntry, nextReset: string | undefined) {
  switch (s.quota_period) {
    case "block":
      return t("servers.model.quota.block");
    case "daily":
    case "weekly":
    case "monthly": {
      const d = nextReset ? new Date(nextReset) : null;
      const reset =
        d && !Number.isNaN(d.getTime()) && d.getFullYear() > 2000
          ? d.toLocaleDateString(locale())
          : "";
      return reset
        ? t("servers.model.quota.periodReset", {
            period: s.quota_period,
            reset,
          })
        : t("servers.model.quota.period", { period: s.quota_period });
    }
    default:
      return t("servers.model.quota");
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
