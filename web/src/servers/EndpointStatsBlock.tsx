import type { EndpointMode, EndpointStats } from "../api/types.ts";
import { Badge } from "../ds/index.ts";
import {
  formatBytes,
  formatClock,
  formatNumber,
  formatPercent,
} from "../format.ts";
import { t } from "../i18n/index.ts";
import { replyLine } from "./replies.ts";

/** What the endpoint is called: its label, else its address. */
export const endpointName = (e: {
  label?: string;
  host: string;
  port: number;
}) => (e.label?.trim() ? e.label : `${e.host}:${e.port}`);

/** In use, standing by or down: the state a card shows for an endpoint. */
export function endpointState(
  e: EndpointStats,
  mode: EndpointMode | undefined,
): { tone: string; label: string } {
  if (!e.healthy)
    return { tone: "bad", label: t("servers.endpoints.state.down") };
  if (e.using)
    return {
      tone: "good",
      label:
        mode === "balance"
          ? t("servers.endpoints.state.balancing")
          : t("servers.endpoints.state.using"),
    };
  return { tone: "neutral", label: t("servers.endpoints.state.standby") };
}

/**
 * Which endpoint of a server served what: for each address its state, open
 * connections, data, article answers, latency and replies. Shown on the card
 * of a server with more than one address.
 */
export function EndpointStatsBlock({
  endpoints,
  mode,
  name,
}: {
  endpoints: EndpointStats[] | undefined;
  mode: EndpointMode | undefined;
  name: string;
}) {
  if (!endpoints || endpoints.length < 2) return null;
  const total = endpoints.reduce((n, e) => n + e.bytes, 0);
  return (
    <div
      className="gz-epstats"
      role="group"
      aria-label={t("servers.endpoints.stats.aria", { name })}
      data-testid="endpoint-stats"
    >
      <span className="az-eyebrow">
        {mode === "balance"
          ? t("servers.endpoints.stats.balance")
          : t("servers.endpoints.stats.failover")}
      </span>
      {endpoints.map((e) => {
        const st = endpointState(e, mode);
        const answered = e.articles_ok + e.articles_missing;
        const line = replyLine(e.replies);
        return (
          <div
            key={e.id}
            className="gz-epstats__row"
            data-endpoint={e.id}
            data-using={e.using ? "yes" : "no"}
          >
            <div className="gz-epstats__id">
              <span className="gz-epstats__name">
                <b>{endpointName(e)}</b>
                <Badge tone={st.tone}>{st.label}</Badge>
                {mode === "balance" && e.healthy && (
                  <Badge tone="outline">
                    {t("servers.endpoints.weight", {
                      pct: formatPercent(e.weight, 0),
                    })}
                  </Badge>
                )}
              </span>
              <span className="gz-mono gz-epstats__host">
                {e.host}:{e.port}{" "}
                {e.tls ? "TLS" : t("servers.serverCard.noTls")}
              </span>
              {e.down && (
                <span className="gz-epstats__host">
                  {t("servers.endpoints.downSince", {
                    since: formatClock(e.down.since),
                    error: e.down.last_error || t("servers.model.down.failed"),
                    next: formatClock(e.down.next_probe),
                    ok: e.down.probes_ok,
                  })}
                </span>
              )}
              {line && <span className="gz-epstats__host">{line}</span>}
              {e.pipeline && (
                <span
                  className="gz-epstats__host"
                  data-testid="endpoint-pipeline"
                >
                  {e.pipeline.supported
                    ? t("servers.endpoints.pipeline.ok", {
                        depth: e.pipeline.effective,
                      })
                    : t("servers.endpoints.pipeline.lowered", {
                        depth: e.pipeline.effective,
                        configured: e.pipeline.configured,
                        reason: e.pipeline.reason ?? "",
                      })}
                </span>
              )}
            </div>
            <Fig
              label={t("servers.endpoints.fig.connections")}
              value={formatNumber(e.connections)}
            />
            <Fig
              label={t("servers.endpoints.fig.data")}
              value={
                total > 0
                  ? `${formatBytes(e.bytes)} · ${formatPercent(e.bytes / total, 0)}`
                  : formatBytes(e.bytes)
              }
            />
            <Fig
              label={t("servers.endpoints.fig.articles")}
              value={t("servers.endpoints.fig.answers", {
                ok: formatNumber(e.articles_ok),
                missing: formatNumber(e.articles_missing),
                failed: formatNumber(e.articles_failed),
              })}
              title={
                answered > 0
                  ? t("servers.endpoints.fig.articles.title", {
                      pct: formatPercent(e.articles_missing / answered, 2),
                    })
                  : undefined
              }
            />
            <Fig
              label={t("servers.endpoints.fig.latency")}
              value={
                e.latency_p95_ms > 0
                  ? t("servers.serverCard.ms", {
                      n: Math.round(e.latency_p95_ms),
                    })
                  : "—"
              }
            />
          </div>
        );
      })}
    </div>
  );
}

function Fig({
  label,
  value,
  title,
}: {
  label: string;
  value: string;
  title?: string;
}) {
  return (
    <div className="gz-epstats__fig" title={title}>
      <span className="az-eyebrow">{label}</span>
      <span className="gz-mono">{value}</span>
    </div>
  );
}
