import { useState } from "react";
import { Badge, Button, Select } from "../ds/index.ts";
import {
  formatFixed,
  formatSpeed,
  localizeRates,
  useSpeedMode,
} from "../format.ts";
import { t } from "../i18n/index.ts";
import type { BenchmarkControl } from "./hooks.ts";
import { ago, secs } from "./model.ts";
import type { BenchMode, BenchmarkStatus, Evidence } from "./types.ts";

/** "network_limited" becomes "network limited". */
const words = (s: string) => s.replace(/[_-]+/g, " ");

function confidence(c: number | string): string {
  return typeof c === "number"
    ? `${Math.round(c <= 1 ? c * 100 : c)}%`
    : words(c);
}

function evidenceValue(e: Evidence): string {
  const v =
    typeof e.value === "number"
      ? Number.isInteger(e.value)
        ? String(e.value)
        : formatFixed(e.value, 2)
      : e.value;
  if (e.unit === "bytes/s" && typeof e.value === "number")
    return formatSpeed(e.value);
  return e.unit ? localizeRates(`${v} ${e.unit}`) : v;
}

/**
 * The modes, with what each costs a running download. The full run measures
 * three parts one after the other; the others measure one part and name no
 * bottleneck. The 1 GB repair is a mode of its own because it writes about
 * 2.5 GB and keeps half of the cores busy for as long as it takes.
 */
const modes = (): { value: BenchMode; label: string; cost: string }[] => [
  {
    value: "full",
    label: t("diagnostics.benchmark.mode.full"),
    cost: t("diagnostics.benchmark.mode.full.cost"),
  },
  {
    value: "provider",
    label: t("diagnostics.benchmark.mode.provider"),
    cost: t("diagnostics.benchmark.mode.provider.cost"),
  },
  {
    value: "disk",
    label: t("diagnostics.benchmark.mode.disk"),
    cost: t("diagnostics.benchmark.mode.disk.cost"),
  },
  {
    value: "repair",
    label: t("diagnostics.benchmark.mode.repair"),
    cost: t("diagnostics.benchmark.mode.repair.cost"),
  },
];

/** Seconds as "9.4 s" below a minute, otherwise as minutes. */
function took(n: number): string {
  return n < 60
    ? t("diagnostics.benchmark.took", { n: formatFixed(n, 1) })
    : secs(n);
}

function Kv({ label, value }: { label: string; value: string }) {
  return (
    <div className="gz-kv">
      <span>{label}</span>
      <span className="gz-mono">{value}</span>
    </div>
  );
}

/** The measured capacities of the last run, as rows. */
function Measured({ status }: { status: BenchmarkStatus }) {
  useSpeedMode();
  const m = status.measurements;
  if (!m) return null;
  const servers = m.network?.servers ?? [];
  const conns = servers.reduce((a, s) => a + s.connections, 0);
  const provider =
    servers.length === 1
      ? t("diagnostics.benchmark.provider.one", {
          name: servers[0]!.name,
          conns,
        })
      : t("diagnostics.benchmark.provider.many", {
          count: servers.length,
          conns,
        });
  return (
    <div>
      {m.network?.raw && (
        <Kv label={provider} value={formatSpeed(m.network.raw.bytes_per_sec)} />
      )}
      {m.decode?.multi_core && (
        <Kv
          label={t("diagnostics.benchmark.decode", {
            cores: m.decode.cores ?? 1,
          })}
          value={formatSpeed(m.decode.multi_core.bytes_per_sec)}
        />
      )}
      {m.storage?.write_sync && (
        <Kv
          label={
            m.storage.dir
              ? t("diagnostics.benchmark.diskWriteIn", { dir: m.storage.dir })
              : t("diagnostics.benchmark.diskWrite")
          }
          value={formatSpeed(m.storage.write_sync.bytes_per_sec)}
        />
      )}
      {m.repair && (
        <Kv
          label={t("diagnostics.benchmark.repair", {
            gb: Math.round((m.repair.data_bytes / 2 ** 30) * 10) / 10,
          })}
          value={took(m.repair.verify_sec + m.repair.repair_sec)}
        />
      )}
    </div>
  );
}

/** The benchmark card: last measurements, the verdict with its uncertainty and evidence, and the run button. */
export function Benchmark({ bench }: { bench: BenchmarkControl }) {
  useSpeedMode();
  const { status, available, running, starting, error } = bench;
  const [mode, setMode] = useState<BenchMode>("full");
  const all = modes();
  const picked = all.find((m) => m.value === mode) ?? all[0]!;
  const done =
    !!status && status.state !== "idle" && status.state !== "running";
  const when = status?.finished_at ?? status?.started_at;
  return (
    <section className="az-card gz-dg-panel" aria-labelledby="dg-bench">
      <div className="gz-dg-head">
        <div>
          <h2 id="dg-bench" className="gz-dg-title">
            {t("diagnostics.benchmark.title")}
          </h2>
          <p className="gz-dg-sub">{t("diagnostics.benchmark.sub")}</p>
        </div>
        <div className="gz-dg-actions">
          {running ? (
            <Badge tone="info" icon="loader">
              {t("diagnostics.benchmark.running")}
            </Badge>
          ) : when ? (
            <Badge tone="outline" icon="clock">
              {t("diagnostics.benchmark.lastRun", { when: ago(when) })}
            </Badge>
          ) : (
            <Badge tone="outline" icon="clock">
              {t("diagnostics.benchmark.neverRun")}
            </Badge>
          )}
        </div>
      </div>

      {!available ? (
        <p className="gz-dg-note">{t("diagnostics.benchmark.unavailable")}</p>
      ) : (
        <>
          {done && status && <Measured status={status} />}
          {!done && !running && (
            <p className="gz-dg-note">{t("diagnostics.benchmark.intro")}</p>
          )}
          <div role="status" aria-live="polite">
            {running && (
              <p className="gz-dg-note">
                {t("diagnostics.benchmark.runningNote")}
              </p>
            )}
            {status?.state === "failed" && (
              <p className="gz-dg-bad">
                {status.error
                  ? t("diagnostics.benchmark.failedWith", {
                      error: status.error,
                    })
                  : t("diagnostics.benchmark.failed")}
              </p>
            )}
          </div>
          {error && (
            <p role="alert" className="gz-dg-bad">
              {error}
            </p>
          )}
          {done && status?.verdict && (
            <div className="gz-dg-verdict">
              <p>
                {t("diagnostics.benchmark.mostLikely")}{" "}
                <strong>{words(status.verdict.cause)}</strong>
                <span className="gz-dg-muted">
                  {" "}
                  {t("diagnostics.benchmark.confidence", {
                    value: confidence(status.verdict.confidence),
                  })}
                </span>
              </p>
              <p className="gz-dg-muted">
                <strong>{t("diagnostics.benchmark.uncertainty")}</strong>{" "}
                {status.verdict.uncertainty}
              </p>
            </div>
          )}
          {done && status?.evidence && status.evidence.length > 0 && (
            <details className="gz-dg-details">
              <summary>
                {t("diagnostics.benchmark.evidence", {
                  count: status.evidence.length,
                })}
              </summary>
              <div
                role="region"
                aria-label={t("diagnostics.benchmark.evidence.aria")}
                tabIndex={0}
              >
                {status.evidence.map((e) => (
                  <div key={e.name} className="gz-kv gz-dg-ev">
                    <span>
                      {words(e.name)}
                      {e.note && <small>{localizeRates(e.note)}</small>}
                    </span>
                    <span className="gz-mono">{evidenceValue(e)}</span>
                  </div>
                ))}
              </div>
            </details>
          )}
          <Select
            label={t("diagnostics.benchmark.nextRun")}
            options={all.map((m) => ({ value: m.value, label: m.label }))}
            value={mode}
            disabled={running}
            hint={picked.cost}
            onChange={(e) => setMode(e.target.value as BenchMode)}
          />
          <Button
            variant="secondary"
            size="sm"
            icon="gauge"
            disabled={starting || running}
            onClick={() => void bench.start(mode)}
          >
            {running
              ? t("diagnostics.benchmark.runningButton")
              : t("diagnostics.benchmark.run")}
          </Button>
        </>
      )}
    </section>
  );
}
