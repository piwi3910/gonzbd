import type {
  QuotaForecast,
  ServerEntry,
  ServerStats,
  ServerTuning,
  TestResult,
} from "../api/types.ts";
import { useRates } from "../metrics/rates.ts";
import {
  Alert,
  Badge,
  Button,
  DropdownMenu,
  IconButton,
  Meter,
  Sparkline,
  Switch,
} from "../ds/index.ts";
import {
  formatBytes,
  formatFixed,
  formatNumber,
  formatPercent,
  formatSpeed,
  useSpeedMode,
} from "../format.ts";
import { t } from "../i18n/index.ts";
import { costLine, downNotice, quotaLabel, tunerWord } from "./model.ts";
import { EndpointStatsBlock } from "./EndpointStatsBlock.tsx";
import { RepliesBlock } from "./RepliesBlock.tsx";
import { TestAlert } from "./TestAlert.tsx";

/** Sparkline colours in card order: the design's mint, sky, light sky, then the chart palette. */
const SPARK = [
  "var(--az-brand-mint)",
  "var(--az-brand-sky)",
  "var(--az-sky-light)",
  "var(--az-chart-4)",
  "var(--az-chart-6)",
  "var(--az-chart-5)",
];

export type TestState = TestResult | "pending" | string | undefined;

interface Props {
  server: ServerEntry;
  index: number;
  stats?: ServerStats;
  tuning?: ServerTuning;
  series?: (number | null)[];
  forecast?: QuotaForecast;
  test: TestState;
  onTest: () => void;
  onEdit: () => void;
  onTuningLog: () => void;
  onToggle: (enabled: boolean) => void;
  onDelete: () => void;
}

const dash = "—";

function Stat({ label, value }: { label: string; value: string }) {
  return (
    <div className="gz-stat">
      <span className="az-eyebrow">{label}</span>
      <span className="gz-mono gz-stat__v">{value}</span>
    </div>
  );
}

/** One server: health, live figures, speed history, connections, quota and cost. */
export function ServerCard({
  server: s,
  index,
  stats: st,
  tuning,
  series,
  forecast,
  test,
  onTest,
  onEdit,
  onTuningLog,
  onToggle,
  onDelete,
}: Props) {
  useSpeedMode();
  const rates = useRates();
  const name = s.name || s.host;
  const primary = s.role === "primary";
  const down = st?.down;
  const idle = !s.enabled || !!down;
  const answered =
    st && st.articles_ok + st.articles_missing > 0
      ? (st.missing_rate ??
        st.articles_missing / (st.articles_ok + st.articles_missing))
      : null;
  const cost = costLine(s, st);
  const tuned = primary && s.enabled && tuning && !down;
  const ceiling = Math.max(1, tuning?.ceiling ?? s.max_conns);
  const active = st?.active_connections ?? 0;
  const days = forecast?.days_left;

  return (
    <section className="az-card gz-srv" aria-label={name} data-server={s.id}>
      <div className="gz-row gz-srv__head">
        <div className="gz-srv__id">
          <span className="gz-srv__name">
            <b>{name}</b>
            <Badge tone={primary ? "good" : "neutral"}>
              {primary
                ? t("servers.serverCard.primary")
                : t("servers.serverCard.fallback")}
            </Badge>
            <Badge tone="outline" icon={s.tls ? "lock" : undefined}>
              {s.tls ? "TLS" : t("servers.serverCard.noTls")}
            </Badge>
            <Badge tone="outline">
              {t("servers.serverCard.priority", { n: s.priority })}
            </Badge>
            {s.required && (
              <Badge tone="info">{t("servers.serverCard.required")}</Badge>
            )}
            {s.optional && (
              <Badge tone="outline">{t("servers.serverCard.optional")}</Badge>
            )}
            {s.provider_group && (
              <Badge tone="outline">
                {t("servers.serverCard.group", { name: s.provider_group })}
              </Badge>
            )}
            {(s.endpoints?.length ?? 0) > 1 && (
              <Badge tone="info">
                {s.endpoint_mode === "balance"
                  ? t("servers.serverCard.endpoints.balance", {
                      n: s.endpoints?.length ?? 0,
                    })
                  : t("servers.serverCard.endpoints.failover", {
                      n: s.endpoints?.length ?? 0,
                    })}
              </Badge>
            )}
          </span>
          <span className="gz-mono gz-srv__host">
            {s.host}:{s.port}
          </span>
        </div>
        <div className="gz-srv__state">
          {!s.enabled ? (
            <Badge>{t("common.disabled")}</Badge>
          ) : down?.skipped ? (
            <Badge tone="warn">{t("servers.serverCard.skipped")}</Badge>
          ) : down ? (
            <Badge tone="bad">{t("servers.serverCard.down")}</Badge>
          ) : st ? (
            <Badge tone="good" dot>
              {t("servers.serverCard.healthy")}
            </Badge>
          ) : null}
          <Switch
            aria-label={t("servers.serverCard.enable", { name })}
            checked={s.enabled}
            onChange={(e) => onToggle(e.target.checked)}
          />
        </div>
      </div>

      <div className="gz-srv__stats">
        <Stat
          label={t("servers.serverCard.speed")}
          value={
            st && !idle
              ? formatSpeed(
                  rates.server(s.id ?? s.name, st.throughput_bytes_per_sec),
                )
              : dash
          }
        />
        <Stat
          label={t("servers.serverCard.latency")}
          value={
            st?.latency_p95_ms && !idle
              ? t("servers.serverCard.ms", { n: Math.round(st.latency_p95_ms) })
              : dash
          }
        />
        {primary ? (
          <Stat
            label={t("servers.serverCard.missing")}
            value={answered !== null ? formatPercent(answered, 2) : dash}
          />
        ) : (
          <Stat
            label={t("servers.serverCard.recovered")}
            value={
              st?.recovered_articles !== undefined && !down
                ? t("servers.serverCard.articles", { n: st.recovered_articles })
                : dash
            }
          />
        )}
        <Stat
          label={t("servers.serverCard.today")}
          value={formatBytes(st?.bytes_today ?? 0)}
        />
      </div>

      {down ? (
        <DownAlert down={down} required={!!s.required} />
      ) : (
        <>
          <Sparkline
            data={series}
            color={SPARK[index % SPARK.length]}
            height={36}
          />
          <Meter
            value={tuned ? tuning.tuned : active}
            max={ceiling}
            tone={primary ? "mint" : "sky"}
            label={
              tuned
                ? t("servers.serverCard.connections.tuner", {
                    word: tunerWord(tuning),
                  })
                : primary
                  ? t("servers.serverCard.connections")
                  : t("servers.serverCard.connections.fallback")
            }
            valueLabel={`${formatNumber(tuned ? tuning.tuned : active)} / ${formatNumber(ceiling)}`}
          />
        </>
      )}

      <EndpointStatsBlock
        endpoints={st?.endpoints}
        mode={st?.endpoint_mode ?? s.endpoint_mode}
        name={name}
      />
      <RepliesBlock
        replies={st?.replies}
        name={name}
        endpoints={s.endpoints?.map((e) => ({
          id: e.id ?? "",
          label: e.label || `${e.host}:${e.port}`,
        }))}
      />

      {s.quota_bytes > 0 && st && (
        <>
          <Meter
            value={st.quota_used}
            max={st.quota_bytes || s.quota_bytes}
            tone="auto"
            label={quotaLabel(s, st.next_reset)}
            valueLabel={`${formatBytes(st.quota_used)} / ${formatBytes(st.quota_bytes || s.quota_bytes)}`}
          />
          {forecast && days != null && (
            <p className="gz-srv__fc">
              {days <= 0
                ? t("servers.serverCard.quotaUsed")
                : t("servers.serverCard.forecast", {
                    when: forecast.resets_before_run_out
                      ? t("servers.serverCard.forecast.renews")
                      : t("servers.serverCard.forecast.runsOut", {
                          date: forecast.run_out_date ?? "",
                        }),
                    days:
                      days < 10
                        ? formatFixed(days, 1)
                        : formatNumber(Math.round(days)),
                    rate: formatBytes(forecast.daily_rate_bytes),
                  })}
            </p>
          )}
        </>
      )}
      {cost && (
        <div className="gz-row gz-srv__cost">
          <span>{cost.left}</span>
          {cost.right && <span className="gz-mono">{cost.right}</span>}
        </div>
      )}

      {test !== undefined && (
        <TestAlert
          pending={test === "pending"}
          error={
            typeof test === "string" && test !== "pending" ? test : undefined
          }
          result={typeof test === "object" ? test : undefined}
        />
      )}

      <div className="gz-srv__actions">
        <Button
          variant="secondary"
          size="sm"
          icon="plug"
          onClick={onTest}
          disabled={test === "pending"}
          aria-label={t("servers.serverCard.test.aria", { name })}
        >
          {t("common.test")}
        </Button>
        <Button
          variant="secondary"
          size="sm"
          icon="sliders-horizontal"
          onClick={onEdit}
          aria-label={t("servers.serverCard.edit.aria", { name })}
        >
          {t("common.edit")}
        </Button>
        <Button
          variant="ghost"
          size="sm"
          icon="chart-line"
          onClick={onTuningLog}
          aria-label={t("servers.serverCard.tuningLog.aria", { name })}
        >
          {t("servers.serverCard.tuningLog")}
        </Button>
        <span className="gz-grow" />
        <DropdownMenu
          align="end"
          trigger={
            <IconButton
              icon="ellipsis"
              label={t("servers.serverCard.more", { name })}
            />
          }
          items={[
            {
              label: t("servers.page.delete.server.confirm"),
              icon: "trash-2",
              danger: true,
              onSelect: onDelete,
            },
          ]}
        />
      </div>
    </section>
  );
}

function DownAlert({
  down,
  required,
}: {
  down: NonNullable<ServerStats["down"]>;
  required: boolean;
}) {
  const n = downNotice(down);
  return (
    <Alert tone={down.skipped ? "warn" : "bad"} title={n.title}>
      {n.body}
      {required && ` ${t("servers.serverCard.requiredNote")}`}
    </Alert>
  );
}
