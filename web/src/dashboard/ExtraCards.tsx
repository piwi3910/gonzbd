import { useEffect, useMemo, useState } from "react";
import { api } from "../api/client.ts";
import type { QuotaForecast, ServerEntry } from "../api/types.ts";
import { fetchEffective } from "../scheduler/hooks.ts";
import { actionText, inText, nextRuleParts } from "../scheduler/model.ts";
import type { EffectiveSchedule } from "../scheduler/types.ts";
import type { ActivityPage } from "../activity/model.ts";
import { lookOf } from "../activity/model.ts";
import { Badge, Icon, Meter } from "../ds/index.ts";
import { useLive } from "../events/useEventStream.ts";
import { useVerdict } from "../diagnostics/hooks.ts";
import { limitLabel } from "../diagnostics/model.ts";
import {
  formatBytes,
  formatClock,
  localizeRates,
  useSpeedMode,
} from "../format.ts";
import { hrefFor } from "../router.ts";
import { dayString } from "../statistics/model.ts";
import type { StatsCategories } from "../api/types.ts";

// The cards of the dashboard that the Customize screen adds (GONZBD-140).

function Panel({
  id,
  title,
  link,
  children,
}: {
  id: string;
  title: string;
  link?: { href: string; label: string };
  children: React.ReactNode;
}) {
  return (
    <section className="az-card gz-panel" aria-labelledby={id}>
      <div className="gz-row">
        <h2 id={id} className="gz-panel__title">
          {title}
        </h2>
        {link && <a href={link.href}>{link.label}</a>}
      </div>
      {children}
    </section>
  );
}

/** The rule in force and the next change of the schedule. */
export function ScheduleCard() {
  useSpeedMode();
  const live = useLive();
  const [eff, setEff] = useState<EffectiveSchedule | null | false>(null);
  useEffect(() => {
    let on = true;
    const load = () =>
      fetchEffective().then(
        (e) => on && setEff(e),
        () => on && setEff(false),
      );
    void load();
    const t = setInterval(() => void load(), 30000);
    return () => {
      on = false;
      clearInterval(t);
    };
  }, [live.refetchTick, live.stream.scheduleTick]);
  const now = eff ? new Date(eff.now).getTime() : 0;
  return (
    <Panel
      id="dash-schedule"
      title="Schedule now"
      link={{ href: hrefFor("scheduler"), label: "Scheduler" }}
    >
      {eff === null && <p className="gz-panel__sub">Loading the schedule…</p>}
      {eff === false && (
        <p className="gz-panel__sub">The schedule is not available.</p>
      )}
      {eff && (
        <>
          {eff.in_force.length === 0 ? (
            <p className="gz-panel__sub">No rule in force, full speed.</p>
          ) : (
            <div className="gz-plain">
              {eff.in_force.map((f) => (
                <div key={f.rule_id + f.dimension} className="gz-row">
                  <b>{f.rule_name}</b>
                  <Badge tone={actionText(f.action, f.value, f.percent).tone}>
                    {actionText(f.action, f.value, f.percent).label}
                  </Badge>
                </div>
              ))}
            </div>
          )}
          {eff.next ? (
            <p className="gz-panel__sub">
              Next: {nextRuleParts(eff.next, eff.timezone).name},{" "}
              {nextRuleParts(eff.next, eff.timezone).rest}, in{" "}
              {inText(new Date(eff.next.at).getTime() - now)}
            </p>
          ) : (
            <p className="gz-panel__sub">No change is coming.</p>
          )}
        </>
      )}
    </Panel>
  );
}

/** Bytes and jobs of today per category. */
export function CategoriesCard() {
  const live = useLive();
  const [rows, setRows] = useState<StatsCategories["categories"] | null>(null);
  useEffect(() => {
    let on = true;
    const today = dayString(new Date());
    void api<StatsCategories>(
      `/api/v1/stats/categories?from=${today}&to=${today}`,
    ).then(
      (c) => on && setRows(c.categories ?? []),
      () => on && setRows([]),
    );
    return () => {
      on = false;
    };
  }, [live.refetchTick]);
  const max = Math.max(1, ...(rows ?? []).map((r) => r.bytes));
  return (
    <Panel
      id="dash-categories"
      title="Today by category"
      link={{ href: hrefFor("statistics"), label: "Statistics" }}
    >
      {rows && rows.length === 0 && (
        <p className="gz-panel__sub">Nothing has finished today.</p>
      )}
      {rows === null && <p className="gz-panel__sub">Loading…</p>}
      <div className="gz-servers">
        {(rows ?? []).slice(0, 5).map((r) => (
          <Meter
            key={r.category}
            value={r.bytes}
            max={max}
            tone="mint"
            label={`${r.label || "No category"} · ${r.jobs} ${r.jobs === 1 ? "job" : "jobs"}`}
            valueLabel={formatBytes(r.bytes)}
          />
        ))}
      </div>
    </Panel>
  );
}

/** The last five events of the activity log. */
export function ActivityCard() {
  const live = useLive();
  const [events, setEvents] = useState<ActivityPage["events"] | null>(null);
  useEffect(() => {
    let on = true;
    void api<ActivityPage>("/api/v1/activity?limit=5").then(
      (p) => on && setEvents(p.events ?? []),
      () => on && setEvents([]),
    );
    return () => {
      on = false;
    };
  }, [live.refetchTick]);
  return (
    <Panel
      id="dash-activity"
      title="Activity"
      link={{ href: hrefFor("activity"), label: "Activity log" }}
    >
      {events && events.length === 0 && (
        <p className="gz-panel__sub">Nothing has happened yet.</p>
      )}
      {events === null && <p className="gz-panel__sub">Loading…</p>}
      <div>
        {(events ?? []).slice(0, 5).map((e) => {
          const look = lookOf(e);
          return (
            <div key={e.id} className="gz-row gz-recent">
              <span className="gz-ellipsis" title={e.detail}>
                <Icon name={look.icon} size={13} /> {e.title}
              </span>
              <span className="gz-mono gz-panel__sub">{formatClock(e.at)}</span>
            </div>
          );
        })}
      </div>
    </Panel>
  );
}

/** The diagnostics verdict: what limits the speed right now. */
export function BottleneckCard() {
  useSpeedMode();
  const { data } = useVerdict("5m");
  return (
    <Panel
      id="dash-bottleneck"
      title="Bottleneck"
      link={{ href: hrefFor("diagnostics"), label: "Diagnostics" }}
    >
      {!data ? (
        <p className="gz-panel__sub">Loading the verdict…</p>
      ) : (
        <>
          <p className="gz-bigtext">{limitLabel(data)}</p>
          <p className="gz-panel__sub">
            {data.cause === "unknown"
              ? localizeRates(data.summary)
              : `${data.confidence_label} confidence. ${localizeRates(data.summary)}`}
          </p>
        </>
      )}
    </Panel>
  );
}

/** Block quotas: days left at the current rate, and what they cost. */
export function QuotaCard() {
  const live = useLive();
  const [servers, setServers] = useState<ServerEntry[] | null>(null);
  const [forecast, setForecast] = useState<Record<string, QuotaForecast>>({});
  useEffect(() => {
    api<ServerEntry[]>("/api/v1/servers").then(
      (s) => setServers(Array.isArray(s) ? s : []),
      () => setServers([]),
    );
  }, [live.refetchTick]);
  const quota = useMemo(
    () => (servers ?? []).filter((s) => s.id && s.quota_bytes > 0),
    [servers],
  );
  useEffect(() => {
    let on = true;
    for (const s of quota)
      void api<QuotaForecast>(
        `/api/v1/servers/${encodeURIComponent(s.id!)}/quota/forecast`,
      ).then(
        (f) => on && setForecast((m) => ({ ...m, [s.id!]: f })),
        () => undefined,
      );
    return () => {
      on = false;
    };
  }, [quota]);
  return (
    <Panel
      id="dash-quota"
      title="Block quota"
      link={{ href: hrefFor("servers"), label: "Servers" }}
    >
      {servers && quota.length === 0 && (
        <p className="gz-panel__sub">No server has a quota.</p>
      )}
      {servers === null && <p className="gz-panel__sub">Loading…</p>}
      <div className="gz-servers">
        {quota.map((s) => {
          const f = forecast[s.id!];
          const used = f?.used_bytes ?? 0;
          const cost = s.cost;
          return (
            <div key={s.id} className="gz-server">
              <div className="gz-row">
                <span className="gz-server__name">{s.name}</span>
                <span className="gz-mono gz-panel__sub">
                  {f?.days_left != null
                    ? `${Math.round(f.days_left)} days left`
                    : "no run-out date"}
                </span>
              </div>
              <Meter
                value={used}
                max={s.quota_bytes}
                tone="auto"
                label={
                  cost
                    ? `Cost ${cost.amount} ${cost.currency} per ${cost.per}`
                    : "Used"
                }
                valueLabel={`${formatBytes(used)} / ${formatBytes(s.quota_bytes)}`}
              />
              {f?.run_out_date && (
                <p className="gz-panel__sub">
                  Runs out{" "}
                  {new Date(f.run_out_date).toLocaleDateString("en-GB")}
                </p>
              )}
            </div>
          );
        })}
      </div>
    </Panel>
  );
}
