import { Badge, Callout, ChartLegend, LineChart } from "../ds/index.ts";
import { formatNumber, formatPercent } from "../format.ts";
import { en } from "../i18n/en/index.ts";
import { t, type MessageKey } from "../i18n/index.ts";
import { axisLabels } from "../statistics/model.ts";
import { classShort, type ForecastClass } from "./model.ts";
import type {
  Accuracy,
  ProviderBand,
  ProvidersResult,
  ProviderStat,
} from "./statsApi.ts";
import "./forecast.css";

type BandKey = Extract<MessageKey, `forecast.band.${string}`>;

/** The label of an age band; a band this version does not know shows its code. */
function bandLabel(band: string): string {
  // i18n: forecast.band.*
  const key = `forecast.band.${band}`;
  return key in en ? t(key as BandKey) : band;
}

const pct = (share: number) => formatPercent(share, 1);

/** A small share keeps enough digits to be told from zero: "1.2%", "0.004%". */
const sharePct = (share: number) =>
  formatPercent(share, share >= 0.1 ? 1 : share >= 0.01 ? 2 : 3);

/** Per server: the success by article age and what only that server supplied (GONZBD-204). */
export function ProviderPanel({ data }: { data: ProvidersResult }) {
  const servers = data.servers.filter(
    (s) => s.total.found + s.total.missing + s.total.fill_lookups > 0,
  );
  const drops = servers.filter((s) => s.suggest_drop);
  return (
    <section className="az-card gz-st-panel" aria-labelledby="stats-providers">
      <div className="gz-st-head">
        <div>
          <h2 id="stats-providers" className="gz-st-title">
            {t("forecast.providers.title")}
          </h2>
          <p className="gz-st-sub">{t("forecast.providers.sub")}</p>
        </div>
      </div>
      {servers.length === 0 ? (
        <p className="gz-st-empty">{t("forecast.providers.empty")}</p>
      ) : (
        <div className="gz-fc-stats">
          <div style={{ overflowX: "auto" }}>
            <table
              className="az-table gz-fc-table"
              aria-label={t("forecast.providers.table")}
            >
              <thead>
                <tr>
                  <th scope="col">{t("forecast.providers.col.server")}</th>
                  {data.bands.map((b) => (
                    <th key={b} scope="col" style={{ textAlign: "right" }}>
                      {bandLabel(b)}
                    </th>
                  ))}
                  <th scope="col" style={{ textAlign: "right" }}>
                    {t("forecast.providers.col.unique")}
                  </th>
                  <th scope="col" style={{ textAlign: "right" }}>
                    {t("forecast.providers.col.backup")}
                  </th>
                </tr>
              </thead>
              <tbody>
                {servers.map((s) => (
                  <tr key={s.server_id}>
                    <th scope="row">
                      <ServerName s={s} />
                    </th>
                    {s.bands.map((b) => (
                      <td key={b.band} className="gz-fc-num">
                        <BandCell b={b} />
                      </td>
                    ))}
                    <td className="gz-fc-num">
                      <span className="gz-fc-cell">
                        {formatNumber(s.total.unique)}
                        <small>{sharePct(s.unique_share)}</small>
                      </span>
                    </td>
                    <td className="gz-fc-num">
                      {formatNumber(s.total.fill_lookups)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {drops.map((s) => (
            <Callout
              key={s.server_id}
              kind="tip"
              title={t("forecast.providers.drop.title", { name: s.name })}
            >
              {t("forecast.providers.drop.body", {
                unique: formatNumber(s.total.unique),
                articles: formatNumber(data.articles),
                share: sharePct(s.unique_share),
                lookups: formatNumber(s.total.fill_lookups),
              })}
            </Callout>
          ))}
          <p className="gz-fc-foot">{t("forecast.providers.footnote")}</p>
          <p className="gz-fc-foot">
            {t("forecast.providers.drop.rule", {
              lookups: formatNumber(data.thresholds.min_fill_lookups),
              articles: formatNumber(data.thresholds.min_articles),
              share: pct(data.thresholds.share_below),
            })}
          </p>
        </div>
      )}
    </section>
  );
}

function ServerName({ s }: { s: ProviderStat }) {
  return (
    <span>
      {s.name} {s.fallback && <Badge>{t("forecast.providers.fallback")}</Badge>}
      {!s.configured ? (
        <Badge tone="outline">{t("forecast.providers.removed")}</Badge>
      ) : (
        !s.enabled && (
          <Badge tone="outline">{t("forecast.providers.off")}</Badge>
        )
      )}
    </span>
  );
}

function BandCell({ b }: { b: ProviderBand }) {
  if (b.success_rate == null && b.unique === 0)
    return <span>{t("forecast.providers.noRate")}</span>;
  return (
    <span className="gz-fc-cell">
      {b.success_rate == null
        ? t("forecast.providers.noRate")
        : t("forecast.providers.rate", {
            rate: formatNumber(b.success_rate * 100, {
              maximumFractionDigits: 1,
            }),
          })}
      {b.unique > 0 && (
        <small>
          {t("forecast.providers.cellUnique", {
            count: formatNumber(b.unique),
          })}
        </small>
      )}
    </span>
  );
}

const CLASSES: ForecastClass[] = ["likely", "doubtful", "unlikely", "unknown"];

/** A series with its gaps filled from the nearest known day, so a line can be drawn. */
function fillBoth(v: (number | null)[]): number[] {
  const first = v.find((x) => x != null) ?? 0;
  let last = first;
  return v.map((x) => (last = x ?? last));
}

/** Forecast against outcome: a confusion table and the share that held, over time (GONZBD-203). */
export function AccuracyPanel({ data }: { data: Accuracy }) {
  const cell = (c: ForecastClass) => data.confusion.find((x) => x.class === c);
  const likely = cell("likely");
  const unlikely = cell("unlikely");
  const lTotal = (likely?.completed ?? 0) + (likely?.failed ?? 0);
  const uTotal = (unlikely?.completed ?? 0) + (unlikely?.failed ?? 0);
  const days = data.series.map((p) => p.day);
  const share = (num: number, den: number) => (den ? (num / den) * 100 : null);
  const likelySeries = data.series.map((p) =>
    share(
      p.completed.likely ?? 0,
      (p.completed.likely ?? 0) + (p.failed.likely ?? 0),
    ),
  );
  const unlikelySeries = data.series.map((p) =>
    share(
      p.failed.unlikely ?? 0,
      (p.completed.unlikely ?? 0) + (p.failed.unlikely ?? 0),
    ),
  );
  const chart = days.length >= 2 && data.ended > 0;
  return (
    <section className="az-card gz-st-panel" aria-labelledby="stats-forecast">
      <div className="gz-st-head">
        <div>
          <h2 id="stats-forecast" className="gz-st-title">
            {t("forecast.stats.title")}
          </h2>
          <p className="gz-st-sub">{t("forecast.stats.sub")}</p>
        </div>
      </div>
      <div className="gz-fc-stats">
        <div style={{ overflowX: "auto" }}>
          <table
            className="az-table gz-fc-table"
            aria-label={t("forecast.stats.table")}
          >
            <thead>
              <tr>
                <th scope="col">{t("forecast.stats.col.forecast")}</th>
                <th scope="col" style={{ textAlign: "right" }}>
                  {t("forecast.stats.col.completed")}
                </th>
                <th scope="col" style={{ textAlign: "right" }}>
                  {t("forecast.stats.col.failed")}
                </th>
                <th scope="col" style={{ textAlign: "right" }}>
                  {t("forecast.stats.col.cancelled")}
                </th>
                <th scope="col" style={{ textAlign: "right" }}>
                  {t("forecast.stats.col.pending")}
                </th>
              </tr>
            </thead>
            <tbody>
              {CLASSES.map((c) => {
                const x = cell(c);
                return (
                  <tr key={c}>
                    <th scope="row">{classShort(c)}</th>
                    <td className="gz-fc-num">
                      {formatNumber(x?.completed ?? 0)}
                    </td>
                    <td className="gz-fc-num">
                      {formatNumber(x?.failed ?? 0)}
                    </td>
                    <td className="gz-fc-num">
                      {formatNumber(x?.cancelled ?? 0)}
                    </td>
                    <td className="gz-fc-num">
                      {formatNumber(x?.pending ?? 0)}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
        {data.likely_completed == null && data.unlikely_failed == null ? (
          <p className="gz-st-empty">{t("forecast.stats.noneEnded")}</p>
        ) : (
          <>
            {data.likely_completed != null && (
              <p className="gz-st-text">
                {t("forecast.stats.likelyCompleted", {
                  pct: pct(data.likely_completed),
                  done: formatNumber(likely?.completed ?? 0),
                  total: formatNumber(lTotal),
                })}
              </p>
            )}
            {data.unlikely_failed != null && (
              <p className="gz-st-text">
                {t("forecast.stats.unlikelyFailed", {
                  pct: pct(data.unlikely_failed),
                  done: formatNumber(unlikely?.failed ?? 0),
                  total: formatNumber(uTotal),
                })}
              </p>
            )}
          </>
        )}
        {chart && (
          <>
            <h3 className="gz-st-sub">{t("forecast.stats.overTime")}</h3>
            <LineChart
              series={[
                {
                  data: fillBoth(likelySeries),
                  color: "var(--az-chart-1)",
                },
                {
                  data: fillBoth(unlikelySeries),
                  color: "var(--az-chart-5)",
                },
              ]}
              labels={axisLabels(days, "day")}
              height={140}
              area={false}
              format={(v) => `${Math.round(v)}%`}
              label={t("forecast.stats.chartAria")}
            />
            <ChartLegend
              items={[
                {
                  label: t("forecast.stats.legend.likely"),
                  color: "var(--az-chart-1)",
                },
                {
                  label: t("forecast.stats.legend.unlikely"),
                  color: "var(--az-chart-5)",
                },
              ]}
            />
          </>
        )}
        <p className="gz-fc-foot">{t("forecast.note")}</p>
      </div>
    </section>
  );
}
