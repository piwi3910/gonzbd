import { useEffect, useState } from "react";
import { api } from "../api/client.ts";
import type {
  ForecastVolume,
  StorageCleanup,
  StorageForecast,
  StorageInfo,
} from "../api/types.ts";
import {
  Alert,
  Button,
  Checkbox,
  LineChart,
  Meter,
  Modal,
  Spinner,
} from "../ds/index.ts";
import { formatBytes, formatClock, joinText, sentenceGap } from "../format.ts";
import { t } from "../i18n/index.ts";
import { rich } from "./rich.tsx";
import { navigate } from "../router.ts";

const GIB = 1024 ** 3;
const hhmm = formatClock;

/** The forecast of the volume that holds the incomplete directory. */
export function incompleteVolume(
  forecast: StorageForecast | null,
): ForecastVolume | undefined {
  return forecast?.volumes.find((v) => v.roles.includes("incomplete"));
}

export function StorageCard({
  info,
  forecast,
  onChanged,
}: {
  info: StorageInfo | null;
  forecast: StorageForecast | null;
  onChanged: () => void;
}) {
  const [cleaning, setCleaning] = useState(false);
  const vol = incompleteVolume(forecast);
  const series = vol?.free_series ?? [];
  const step = (forecast?.step_seconds ?? 60) * 1000;
  const start = forecast ? new Date(forecast.start).getTime() : Date.now();
  const gib = series.map((v) => Math.max(0, v / GIB));
  const line = vol?.pause_threshold_bytes ?? 0;

  let minI = 0;
  series.forEach((v, i) => {
    if (v < (series[minI] ?? Infinity)) minI = i;
  });
  const minV = series[minI] ?? 0;
  const labels = [
    t("dashboard.storage.now"),
    ...[1, 2, 3].map((q) =>
      hhmm(new Date(start + Math.round(((series.length - 1) * q) / 3) * step)),
    ),
  ];

  return (
    <section className="az-card gz-panel" aria-labelledby="dash-storage">
      <h2 id="dash-storage" className="gz-panel__title">
        {t("dashboard.storage.title")}
      </h2>
      {(info?.dirs ?? []).map((d) => {
        const total = d.total_bytes ?? 0;
        const used = total > 0 ? Math.max(0, total - (d.free_bytes ?? 0)) : 0;
        return total > 0 && d.free_bytes != null ? (
          <Meter
            key={d.role}
            value={used}
            max={total}
            tone="auto"
            size="lg"
            label={d.path}
            valueLabel={`${formatBytes(used)} / ${formatBytes(total)}`}
          />
        ) : (
          <Meter
            key={d.role}
            value={0}
            size="lg"
            label={d.path}
            valueLabel={d.error ?? t("dashboard.storage.sizeUnknown")}
          />
        );
      })}
      {info && info.dirs.length === 0 && (
        <p className="gz-panel__sub">{t("dashboard.storage.noDirs")}</p>
      )}
      {vol && series.length > 1 && (
        <div className="gz-forecast">
          <div className="gz-row">
            <span style={{ fontSize: 12, fontWeight: 500 }}>
              {t("dashboard.storage.forecast")}
            </span>
            <span className="gz-mono gz-panel__sub" style={{ margin: 0 }}>
              {t("dashboard.storage.gibFree")}
            </span>
          </div>
          <LineChart
            label={t("dashboard.storage.chartLabel")}
            series={[
              { data: gib },
              ...(line > 0
                ? [
                    {
                      data: gib.map(() => line / GIB),
                      color: "var(--az-bad)",
                    },
                  ]
                : []),
            ]}
            labels={labels}
            height={90}
            area={false}
          />
          <p className="gz-panel__sub" style={{ lineHeight: 1.5 }}>
            {vol.intake_paused ? (
              rich((p) => t("dashboard.storage.paused", p), {
                line: <b className="gz-warn">{formatBytes(line)}</b>,
              })
            ) : (
              <>
                {rich(
                  (p) =>
                    t(
                      line <= 0
                        ? "dashboard.storage.lowest"
                        : minV >= line
                          ? "dashboard.storage.lowestAbove"
                          : "dashboard.storage.lowestBelow",
                      { ...p, size: formatBytes(Math.abs(minV - line)) },
                    ),
                  {
                    min: <b className="gz-warn">{formatBytes(minV)}</b>,
                    time: hhmm(new Date(start + minI * step)),
                  },
                )}
                {minI === 0 && series.every((v) => v === series[0])
                  ? sentenceGap() + t("dashboard.storage.flat")
                  : ""}
              </>
            )}
          </p>
        </div>
      )}
      <div className="gz-actions gz-topline">
        <Button
          variant="secondary"
          size="sm"
          icon="trash-2"
          onClick={() => setCleaning(true)}
        >
          {t("dashboard.storage.clean")}
        </Button>
        <Button
          variant="ghost"
          size="sm"
          icon="settings"
          onClick={() => navigate("settings-storage")}
        >
          {t("dashboard.storage.thresholds")}
        </Button>
      </div>
      {cleaning && (
        <CleanupDialog
          onClose={() => setCleaning(false)}
          onApplied={onChanged}
        />
      )}
    </section>
  );
}

/** Finds orphans with a dry run, lists them, and removes the ones the user keeps ticked. */
export function CleanupDialog({
  onClose,
  onApplied,
}: {
  onClose: () => void;
  onApplied: () => void;
}) {
  const [scan, setScan] = useState<StorageCleanup | null>(null);
  const [picked, setPicked] = useState<Set<string>>(new Set());
  const [result, setResult] = useState<StorageCleanup | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    let alive = true;
    api<StorageCleanup>("/api/v1/storage/cleanup", {
      method: "POST",
      body: { dry_run: true },
    }).then(
      (s) => {
        if (!alive) return;
        setScan(s);
        setPicked(new Set(s.orphans.map((o) => o.path)));
      },
      (e: unknown) =>
        alive &&
        setError(
          e instanceof Error ? e.message : t("dashboard.storage.scanFailed"),
        ),
    );
    return () => {
      alive = false;
    };
  }, []);

  async function apply() {
    setBusy(true);
    setError("");
    try {
      const r = await api<StorageCleanup>("/api/v1/storage/cleanup", {
        method: "POST",
        body: { dry_run: false, paths: [...picked] },
      });
      setResult(r);
      onApplied();
    } catch (e) {
      setError(
        e instanceof Error ? e.message : t("dashboard.storage.cleanupFailed"),
      );
    } finally {
      setBusy(false);
    }
  }

  const orphans = scan?.orphans ?? [];
  const bytes = orphans
    .filter((o) => picked.has(o.path))
    .reduce((a, o) => a + o.bytes, 0);

  return (
    <Modal
      title={t("dashboard.storage.clean")}
      description={t("dashboard.storage.cleanHint")}
      onClose={onClose}
      width={640}
      actions={
        result ? (
          <Button size="sm" onClick={onClose}>
            {t("common.done")}
          </Button>
        ) : (
          <>
            <Button variant="secondary" size="sm" onClick={onClose}>
              {t("common.cancel")}
            </Button>
            <Button
              variant="danger"
              size="sm"
              icon="trash-2"
              disabled={busy || picked.size === 0}
              onClick={() => void apply()}
            >
              {bytes > 0
                ? t("dashboard.storage.removeSized", {
                    count: picked.size,
                    size: formatBytes(bytes),
                  })
                : t("dashboard.storage.remove", { count: picked.size })}
            </Button>
          </>
        )
      }
    >
      {error && (
        <Alert tone="bad" title={t("common.somethingWentWrong")}>
          {error}
        </Alert>
      )}
      {!scan && !error && <Spinner label={t("dashboard.storage.looking")} />}
      {scan && !result && orphans.length === 0 && (
        <p className="gz-panel__sub">{t("dashboard.storage.noOrphans")}</p>
      )}
      {scan && !result && orphans.length > 0 && (
        <div className="gz-orphans">
          <Checkbox
            label={t("dashboard.storage.selectAll", {
              count: orphans.length,
            })}
            checked={picked.size === orphans.length}
            indeterminate={picked.size > 0 && picked.size < orphans.length}
            onChange={() =>
              setPicked(
                picked.size === orphans.length
                  ? new Set()
                  : new Set(orphans.map((o) => o.path)),
              )
            }
          />
          <ul className="gz-orphans__list">
            {orphans.map((o) => (
              <li key={o.path}>
                <Checkbox
                  aria-label={t("dashboard.storage.removePath", {
                    path: o.path,
                  })}
                  checked={picked.has(o.path)}
                  onChange={() => {
                    const n = new Set(picked);
                    if (!n.delete(o.path)) n.add(o.path);
                    setPicked(n);
                  }}
                />
                <div>
                  <div className="gz-mono gz-orphans__path">{o.path}</div>
                  <div className="gz-panel__sub" style={{ margin: 0 }}>
                    {t("dashboard.storage.orphanRow", {
                      kind: o.kind,
                      role: o.role,
                      size: formatBytes(o.bytes),
                      reason: o.reason,
                    })}
                  </div>
                </div>
              </li>
            ))}
          </ul>
        </div>
      )}
      {result && (
        <div role="status">
          <Alert
            tone={result.errors?.length ? "warn" : "good"}
            title={t("dashboard.storage.removed", {
              count: result.removed?.length ?? 0,
              size: formatBytes(result.freed_bytes ?? 0),
            })}
          >
            {joinText(
              result.skipped?.length
                ? t("dashboard.storage.skipped", {
                    count: result.skipped.length,
                    reason: result.skipped[0]?.reason ?? "",
                  })
                : "",
              result.errors?.join(" "),
            )}
          </Alert>
        </div>
      )}
    </Modal>
  );
}
