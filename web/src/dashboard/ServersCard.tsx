import { useRates } from "../metrics/rates.ts";
import { useEffect, useMemo, useState } from "react";
import { api } from "../api/client.ts";
import type { ServerEntry } from "../api/types.ts";
import { Badge, Meter } from "../ds/index.ts";
import { useLive } from "../events/useEventStream.ts";
import {
  formatBytes,
  formatFixed,
  formatNumber,
  formatSpeed,
  useSpeedMode,
} from "../format.ts";
import { t } from "../i18n/index.ts";
import { sourcesHref } from "../router.ts";
import { useServerStats } from "../servers/useServerStats.ts";
import { useServerTuning } from "../servers/useServerTuning.ts";

/** Per server: speed, tuned connections, latency, missing share and block quota. */
export function ServersCard() {
  useSpeedMode();
  const live = useLive();
  const [servers, setServers] = useState<ServerEntry[] | null>(null);
  useEffect(() => {
    api<ServerEntry[]>("/api/v1/servers").then(
      (s) => setServers(Array.isArray(s) ? s : []),
      () => setServers([]),
    );
  }, [live.refetchTick]);
  const ids = useMemo(
    () => (servers ?? []).filter((s) => s.enabled && s.id).map((s) => s.id!),
    [servers],
  );
  const stats = useServerStats(ids);
  const { tuning } = useServerTuning(ids);
  const digest = live.stream.metrics?.servers ?? [];
  const rates = useRates();

  return (
    <section className="az-card gz-panel" aria-labelledby="dash-servers">
      <div className="gz-row">
        <h2 id="dash-servers" className="gz-panel__title">
          {t("dashboard.servers.title")}
        </h2>
        <a href={sourcesHref("usenet")}>{t("dashboard.servers.manage")}</a>
      </div>
      {servers && servers.length === 0 && (
        <p className="gz-panel__sub">{t("dashboard.servers.none")}</p>
      )}
      <div className="gz-servers">
        {(servers ?? []).map((s) => {
          const id = s.id ?? s.name;
          const st = stats[id];
          const d = digest.find((x) => x.id === id);
          const tn = tuning[id];
          const primary = s.role === "primary";
          const ceiling = tn?.ceiling ?? d?.connection_ceiling ?? s.max_conns;
          const active = d?.active_connections ?? st?.active_connections ?? 0;
          const speed = rates.server(id, st?.throughput_bytes_per_sec);
          const p95 = st?.latency_p95_ms ?? d?.latency_p95_ms ?? 0;
          const missing = st?.missing_rate;
          const tuned = primary && tn && s.enabled;
          const detail = [
            p95 > 0
              ? t("dashboard.servers.p95", {
                  ms: formatNumber(Math.round(p95)),
                })
              : null,
            missing != null
              ? t("dashboard.servers.missing", {
                  rate: formatFixed(missing * 100, 2),
                })
              : null,
          ]
            .filter(Boolean)
            .join(" · ");
          return (
            <div key={id} className="gz-server">
              <div className="gz-row">
                <span className="gz-server__name">
                  {s.name}
                  {!s.enabled ? (
                    <Badge>{t("common.disabled")}</Badge>
                  ) : st?.down ? (
                    <Badge tone="bad">{t("dashboard.servers.down")}</Badge>
                  ) : st?.erroring ? (
                    <Badge tone="warn">{t("servers.replies.erroring")}</Badge>
                  ) : primary ? (
                    <Badge tone="good" dot>
                      {t("dashboard.servers.primary")}
                    </Badge>
                  ) : (
                    <Badge>{t("dashboard.servers.fallback")}</Badge>
                  )}
                </span>
                <span className="gz-mono gz-strong" style={{ fontSize: 12 }}>
                  {formatSpeed(speed)}
                </span>
              </div>
              <Meter
                value={tuned ? tn.tuned : active}
                max={Math.max(1, ceiling)}
                tone={primary ? "mint" : "sky"}
                label={
                  tuned
                    ? t("dashboard.servers.connTuned", {
                        tuned: tn.tuned,
                        ceiling,
                      })
                    : t(
                        primary
                          ? "dashboard.servers.conn"
                          : "dashboard.servers.connFill",
                        { active, ceiling },
                      )
                }
                valueLabel={detail || undefined}
              />
              {s.quota_bytes > 0 && st && (
                <Meter
                  value={st.quota_used}
                  max={st.quota_bytes || s.quota_bytes}
                  tone="auto"
                  label={
                    s.role === "fallback"
                      ? t("dashboard.servers.blockQuota")
                      : t("dashboard.servers.quota")
                  }
                  valueLabel={`${formatBytes(st.quota_used)} / ${formatBytes(st.quota_bytes || s.quota_bytes)}`}
                />
              )}
            </div>
          );
        })}
      </div>
    </section>
  );
}
