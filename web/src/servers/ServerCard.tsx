import type {
  QuotaForecast,
  ServerEntry,
  ServerStats,
  ServerTuning,
  TestResult,
} from "../api/types.ts";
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
import { formatBytes, formatSpeed, useSpeedMode } from "../format.ts";
import { costLine, downNotice, quotaLabel, tunerWord } from "./model.ts";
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
  series?: number[];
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
              {primary ? "Primary" : "Fallback"}
            </Badge>
            <Badge tone="outline" icon={s.tls ? "lock" : undefined}>
              {s.tls ? "TLS" : "No TLS"}
            </Badge>
            <Badge tone="outline">Priority {s.priority}</Badge>
            {s.required && <Badge tone="info">Required</Badge>}
            {s.optional && <Badge tone="outline">Optional</Badge>}
            {s.provider_group && (
              <Badge tone="outline">Group {s.provider_group}</Badge>
            )}
          </span>
          <span className="gz-mono gz-srv__host">
            {s.host}:{s.port}
          </span>
        </div>
        <div className="gz-srv__state">
          {!s.enabled ? (
            <Badge>Disabled</Badge>
          ) : down?.skipped ? (
            <Badge tone="warn">Skipped</Badge>
          ) : down ? (
            <Badge tone="bad">Down</Badge>
          ) : st ? (
            <Badge tone="good" dot>
              Healthy
            </Badge>
          ) : null}
          <Switch
            aria-label={`Enable ${name}`}
            checked={s.enabled}
            onChange={(e) => onToggle(e.target.checked)}
          />
        </div>
      </div>

      <div className="gz-srv__stats">
        <Stat
          label="Speed"
          value={st && !idle ? formatSpeed(st.throughput_bytes_per_sec) : dash}
        />
        <Stat
          label="Latency p95"
          value={
            st?.latency_p95_ms && !idle
              ? `${Math.round(st.latency_p95_ms)} ms`
              : dash
          }
        />
        {primary ? (
          <Stat
            label="Missing"
            value={answered !== null ? `${(answered * 100).toFixed(2)}%` : dash}
          />
        ) : (
          <Stat
            label="Recovered"
            value={
              st?.recovered_articles !== undefined && !down
                ? `${st.recovered_articles} art.`
                : dash
            }
          />
        )}
        <Stat label="Today" value={formatBytes(st?.bytes_today ?? 0)} />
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
                ? `Connections · tuner: ${tunerWord(tuning)}`
                : primary
                  ? "Connections"
                  : "Connections · used only for missing articles"
            }
            valueLabel={`${tuned ? tuning.tuned : active} / ${ceiling}`}
          />
        </>
      )}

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
                ? "The quota is used up."
                : `${forecast.resets_before_run_out ? "Renews before it runs out" : `Runs out ${forecast.run_out_date ?? ""}`} · ${days < 10 ? days.toFixed(1) : Math.round(days)} days left at ${formatBytes(forecast.daily_rate_bytes)} a day`}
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
          aria-label={`Test ${name}`}
        >
          Test
        </Button>
        <Button
          variant="secondary"
          size="sm"
          icon="sliders-horizontal"
          onClick={onEdit}
          aria-label={`Edit ${name}`}
        >
          Edit
        </Button>
        <Button
          variant="ghost"
          size="sm"
          icon="chart-line"
          onClick={onTuningLog}
          aria-label={`Tuning log of ${name}`}
        >
          Tuning log
        </Button>
        <span className="gz-grow" />
        <DropdownMenu
          align="end"
          trigger={<IconButton icon="ellipsis" label={`More for ${name}`} />}
          items={[
            {
              label: "Delete server",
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
      {required && " It is required: downloads are paused until it answers."}
    </Alert>
  );
}
