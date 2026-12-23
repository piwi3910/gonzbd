import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import type { Category } from "../api/types.ts";
import {
  Alert,
  Badge,
  Button,
  ChartLegend,
  IconButton,
  Modal,
  Switch,
} from "../ds/index.ts";
import { useSpeedMode } from "../format.ts";
import { t } from "../i18n/index.ts";
import { PageHead } from "../shell/PageHead.tsx";
import { ErrorAlert, LoadingBlock } from "../states/States.tsx";
import { useToasts } from "../ui/toasts.tsx";
import { useScheduler } from "./hooks.ts";
import {
  actionText,
  cellColor,
  cellText,
  DAY_KEYS,
  days,
  emptyRule,
  headline,
  limitShades,
  localParts,
  ruleName,
  serverList,
  whenLabel,
} from "./model.ts";
import { Overrides } from "./Overrides.tsx";
import { RuleEditor, type FieldErrors } from "./RuleEditor.tsx";
import type {
  Schedule,
  ScheduleDay,
  ScheduleOverrides,
  ScheduleRule,
} from "./types.ts";
import "./scheduler.css";

const HOURS = Array.from({ length: 24 }, (_, h) => h);
const legend = () => [
  { label: t("scheduler.page.legend.full"), color: "var(--az-brand-mint)" },
  { label: t("scheduler.page.legend.limited"), color: "var(--az-brand-sky)" },
  { label: t("scheduler.page.legend.ppPaused"), color: "var(--az-warn)" },
  { label: t("scheduler.page.legend.paused"), color: "var(--az-track)" },
  {
    label: t("scheduler.page.legend.serverOff"),
    color: "oklch(0.46 0.15 300)",
  },
];

const pad = (n: number) => String(n).padStart(2, "0");

interface Editing {
  /** Index in the rule list; null for a rule not saved yet. */
  index: number | null;
  rule: ScheduleRule;
}

interface Paint {
  d0: number;
  h0: number;
  d1: number;
  h1: number;
}

function message(e: unknown): string {
  return e instanceof Error ? e.message : t("scheduler.page.requestFailed");
}

/** The Scheduler screen: the week the rules resolve to, the rules, and the rule editor. */
export function Scheduler() {
  useSpeedMode();
  const data = useScheduler();
  const {
    schedule,
    overrides,
    effective,
    status,
    loaded,
    unavailable,
    error,
    save,
  } = data;
  const toasts = useToasts();
  const [editing, setEditing] = useState<Editing | null>(null);
  const [fieldErrors, setFieldErrors] = useState<FieldErrors>({});
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState("");
  const [deleting, setDeleting] = useState<number | null>(null);
  const [categories, setCategories] = useState<string[]>([]);
  const [servers, setServers] = useState<{ id: string; name: string }[]>([]);
  const [paint, setPaint] = useState<Paint | null>(null);
  const paintRef = useRef<Paint | null>(null);
  paintRef.current = paint;

  useEffect(() => {
    api<{ categories: Category[] }>("/api/v1/categories").then(
      (c) => setCategories((c.categories ?? []).map((x) => x.name)),
      () => undefined,
    );
  }, []);
  useEffect(() => {
    api<{ id?: string; name: string }[]>("/api/v1/servers").then(
      (s) =>
        setServers(
          (Array.isArray(s) ? s : []).flatMap((x) =>
            x.id ? [{ id: x.id, name: x.name }] : [],
          ),
        ),
      () => undefined,
    );
  }, []);

  const rules = useMemo(() => schedule?.rules ?? [], [schedule]);
  const serverName = useCallback(
    (id: string) =>
      servers.find((s) => s.id === id)?.name ?? t("scheduler.page.aServer"),
    [servers],
  );
  const body = useCallback(
    (over: Partial<Schedule>) => ({
      timezone: schedule?.timezone ?? "",
      paused: schedule?.paused ?? false,
      rules,
      ...over,
    }),
    [schedule, rules],
  );

  /** Saves the schedule; returns false and shows the server's complaint when it is refused. */
  async function store(over: Partial<Schedule>): Promise<boolean> {
    setBusy(true);
    setFailure("");
    try {
      await save(body(over));
      return true;
    } catch (e) {
      if (e instanceof ApiError && e.field) {
        const m = /^rules\[(\d+)\]\.(\w+)$/.exec(e.field);
        if (m) setFieldErrors({ [m[2]!]: e.detail || e.message });
        else setFailure(`${e.message}${e.detail ? `: ${e.detail}` : ""}`);
      } else setFailure(message(e));
      return false;
    } finally {
      setBusy(false);
    }
  }

  /** Stores the overrides; returns the server's complaint, or "" when they were stored. */
  async function storeOverrides(next: ScheduleOverrides): Promise<string> {
    setBusy(true);
    try {
      await data.saveOverrides(next);
      return "";
    } catch (e) {
      return e instanceof ApiError && e.detail
        ? `${e.message}: ${e.detail}`
        : message(e);
    } finally {
      setBusy(false);
    }
  }

  async function saveRule(r: ScheduleRule) {
    if (!editing) return;
    const next =
      editing.index === null
        ? [...rules, r]
        : rules.map((x, i) => (i === editing.index ? r : x));
    setFieldErrors({});
    if (await store({ rules: next })) {
      toasts.push({
        tone: "good",
        title: t("scheduler.page.toast.saved"),
        body: r.name || undefined,
      });
      setEditing(null);
    }
  }

  const toggle = (i: number, enabled: boolean) =>
    void store({
      rules: rules.map((r, j) => (j === i ? { ...r, enabled } : r)),
    });

  async function duplicate(i: number) {
    const src = rules[i]!;
    const copy: ScheduleRule = {
      ...src,
      id: undefined,
      name: t("scheduler.page.copyName", { name: ruleName(src, i) }),
    };
    const next = [...rules.slice(0, i + 1), copy, ...rules.slice(i + 1)];
    if (await store({ rules: next }))
      toasts.push({
        tone: "good",
        title: t("scheduler.page.toast.duplicated"),
        body: copy.name,
      });
  }

  async function remove(i: number) {
    const r = rules[i]!;
    setDeleting(null);
    if (await store({ rules: rules.filter((_, j) => j !== i) })) {
      if (editing?.index === i) setEditing(null);
      toasts.push({
        tone: "good",
        title: t("scheduler.page.toast.deleted"),
        body: ruleName(r, i),
      });
    }
  }

  function open(index: number | null, rule: ScheduleRule) {
    setFieldErrors({});
    setFailure("");
    setEditing({ index, rule });
  }

  // Painting: press on an hour, drag over others, release to start a rule for the rectangle.
  useEffect(() => {
    if (!paint) return;
    const up = () => {
      const p = paintRef.current;
      setPaint(null);
      if (!p) return;
      const picked: ScheduleDay[] = DAY_KEYS.slice(
        Math.min(p.d0, p.d1),
        Math.max(p.d0, p.d1) + 1,
      );
      const first = Math.min(p.h0, p.h1);
      const last = Math.max(p.h0, p.h1) + 1;
      open(
        null,
        emptyRule({
          days: picked,
          from: `${pad(first)}:00`,
          until: `${pad(last % 24)}:00`,
        }),
      );
    };
    window.addEventListener("mouseup", up, { once: true });
    return () => window.removeEventListener("mouseup", up);
  }, [paint]);

  const inPaint = (d: number, h: number) =>
    !!paint &&
    d >= Math.min(paint.d0, paint.d1) &&
    d <= Math.max(paint.d0, paint.d1) &&
    h >= Math.min(paint.h0, paint.h1) &&
    h <= Math.max(paint.h0, paint.h1);

  const addRule = () => open(null, emptyRule());

  const now = useMemo(
    () => (effective ? localParts(effective.now, effective.timezone) : null),
    [effective],
  );
  const shades = useMemo(
    () => limitShades((effective?.grid ?? []).flatMap((d) => d.hours)),
    [effective],
  );
  const head =
    effective && schedule ? headline(status, effective, schedule) : null;
  const dayLabels = days().map((d) => d.label);

  return (
    <>
      <PageHead
        eyebrow={t("scheduler.page.eyebrow")}
        title={t("scheduler.page.title")}
        sub={t("scheduler.page.sub")}
        actions={
          <>
            <Button
              variant="secondary"
              size="sm"
              icon={schedule?.paused ? "play" : "pause"}
              disabled={!schedule || busy}
              onClick={() => void store({ paused: !schedule?.paused })}
            >
              {schedule?.paused
                ? t("scheduler.page.resume")
                : t("scheduler.page.pause")}
            </Button>
            <Button
              size="sm"
              icon="plus"
              onClick={addRule}
              disabled={!schedule}
            >
              {t("scheduler.page.addRule")}
            </Button>
          </>
        }
      />
      {unavailable && (
        <Alert tone="warn" title={t("scheduler.page.unavailable")} />
      )}
      {error && !schedule && (
        <ErrorAlert
          title={t("scheduler.hooks.loadError")}
          action={
            <Button
              size="sm"
              variant="secondary"
              onClick={() => void data.reload()}
            >
              {t("common.retry")}
            </Button>
          }
        >
          {error}
        </ErrorAlert>
      )}
      {failure && (
        <Alert tone="bad" title={t("scheduler.page.notSaved")}>
          {failure}
        </Alert>
      )}
      {!loaded && (
        <LoadingBlock label={t("scheduler.page.loading")} cards={1} rows={5} />
      )}
      {head && (
        <Alert tone={head.tone} title={head.title} icon="clock">
          {head.body}
        </Alert>
      )}

      {effective && schedule && (
        <section className="az-card gz-sc-week" aria-labelledby="sc-week">
          <div className="gz-sc-head">
            <div>
              <h2 id="sc-week" className="gz-sc-title">
                {t("scheduler.page.week")}
              </h2>
              <p className="gz-sc-sub">{t("scheduler.page.week.hint")}</p>
            </div>
            <ChartLegend items={legend()} />
          </div>
          <div
            className="gz-sc-grid"
            role="grid"
            aria-label={t("scheduler.page.week.aria")}
          >
            <div role="row" className="gz-sc-row">
              <span />
              {HOURS.map((h) => (
                <span
                  key={h}
                  role="columnheader"
                  className="gz-sc-hour"
                  aria-label={`${pad(h)}:00`}
                >
                  {h % 3 === 0 ? pad(h) : ""}
                </span>
              ))}
            </div>
            {effective.grid.map((row, d) => (
              <div role="row" className="gz-sc-row" key={row.day}>
                <span role="rowheader" className="gz-sc-day">
                  {dayLabels[d]}
                </span>
                {row.hours.map((c, h) => {
                  const isNow = now?.date === row.date && now.hour === h;
                  const off = c.disabled_servers ?? [];
                  const offKey = (x: typeof off) =>
                    x.map((s) => `${s.rule_id}:${s.servers.join("+")}`).join();
                  const runStart =
                    off.length > 0 &&
                    offKey(off) !==
                      offKey(row.hours[h - 1]?.disabled_servers ?? []);
                  let run = 1;
                  while (
                    runStart &&
                    h + run < 24 &&
                    offKey(row.hours[h + run]?.disabled_servers ?? []) ===
                      offKey(off)
                  )
                    run++;
                  return (
                    <div
                      key={h}
                      role="gridcell"
                      className={
                        "gz-sc-cell" +
                        (inPaint(d, h) ? " gz-sc-cell--paint" : "") +
                        (c.mixed ? " gz-sc-cell--mixed" : "") +
                        (c.scoped?.length ? " gz-sc-cell--scoped" : "")
                      }
                      data-day={row.day}
                      data-hour={h}
                      data-state={c.state}
                      aria-current={isNow ? "time" : undefined}
                      aria-label={`${dayLabels[d]} ${pad(h)}:00, ${cellText(c, serverName)}`}
                      title={cellText(c, serverName)}
                      style={{
                        background: cellColor(c, shades),
                        outline: isNow ? "2px solid var(--az-text)" : undefined,
                      }}
                      onMouseDown={(e) => {
                        e.preventDefault();
                        setPaint({ d0: d, h0: h, d1: d, h1: h });
                      }}
                      onMouseEnter={() =>
                        setPaint((p) => (p ? { ...p, d1: d, h1: h } : p))
                      }
                    >
                      {off.length > 0 && (
                        <button
                          type="button"
                          className="gz-sc-srv"
                          tabIndex={runStart ? 0 : -1}
                          aria-label={t("scheduler.page.serverOff.aria", {
                            rule: off[0]!.rule_name,
                            servers: serverList(
                              off.flatMap((s) => s.servers),
                              serverName,
                            ),
                            day: dayLabels[d]!,
                            time: `${pad(h)}:00`,
                          })}
                          onMouseDown={(e) => {
                            e.preventDefault();
                            e.stopPropagation();
                          }}
                          onClick={() => {
                            const i = rules.findIndex(
                              (r) => r.id === off[0]!.rule_id,
                            );
                            if (i >= 0) open(i, rules[i]!);
                          }}
                        />
                      )}
                      {runStart && (
                        <span
                          className="gz-sc-srv__name"
                          aria-hidden="true"
                          style={{
                            width: `calc(${run} * 100% + ${(run - 1) * 3}px - 6px)`,
                          }}
                        >
                          {serverList(
                            off.flatMap((s) => s.servers),
                            serverName,
                          )}
                        </span>
                      )}
                    </div>
                  );
                })}
              </div>
            ))}
          </div>
        </section>
      )}

      {schedule && (
        <div className="gz-sc-split">
          <div className="gz-sc-main">
            <section className="az-card gz-sc-rules" aria-labelledby="sc-rules">
              <div className="gz-sc-rules__head">
                <div>
                  <h2 id="sc-rules" className="gz-sc-title">
                    {t("scheduler.page.rules")}
                  </h2>
                  <p className="gz-sc-sub">
                    {t("scheduler.page.rules.sub", {
                      count: rules.length,
                      zone: schedule.timezone,
                    })}
                  </p>
                </div>
              </div>
              {rules.length === 0 ? (
                <p className="gz-sc-none">{t("scheduler.page.rules.none")}</p>
              ) : (
                <div className="gz-sc-scroll">
                  <table className="az-table gz-sc-table">
                    <caption className="sr-only">
                      {t("scheduler.page.rules.caption")}
                    </caption>
                    <thead>
                      <tr>
                        <th scope="col" style={{ width: "22%" }}>
                          {t("scheduler.page.col.rule")}
                        </th>
                        <th scope="col" style={{ width: "30%" }}>
                          {t("scheduler.page.col.when")}
                        </th>
                        <th scope="col" style={{ width: "24%" }}>
                          {t("scheduler.page.col.action")}
                        </th>
                        <th scope="col" style={{ width: "8%" }}>
                          {t("common.on")}
                        </th>
                        <th
                          scope="col"
                          style={{ width: "16%", textAlign: "right" }}
                        >
                          <span className="sr-only">
                            {t("scheduler.page.col.actions")}
                          </span>
                        </th>
                      </tr>
                    </thead>
                    <tbody>
                      {rules.map((r, i) => {
                        const a = actionText(
                          r.action,
                          r.value,
                          r.percent,
                          r.target,
                        );
                        const name = ruleName(r, i);
                        return (
                          <tr
                            key={r.id ?? i}
                            className={
                              "az-table__row--click" +
                              (r.enabled ? "" : " gz-sc-off") +
                              (editing?.index === i ? " gz-sc-open" : "")
                            }
                            onClick={(e) => {
                              if (
                                (e.target as HTMLElement).closest(
                                  "button, a, label, input",
                                )
                              )
                                return;
                              open(i, r);
                            }}
                          >
                            <td>
                              <span className="az-table__primary">{name}</span>
                              {r.categories.length > 0 && (
                                <small className="gz-sc-cats">
                                  {r.categories.join(", ")}
                                </small>
                              )}
                            </td>
                            <td>
                              <span className="gz-sc-mono">{whenLabel(r)}</span>
                            </td>
                            <td>
                              <Badge tone={a.tone}>{a.label}</Badge>
                            </td>
                            <td>
                              <Switch
                                aria-label={t("scheduler.page.enable", {
                                  name,
                                })}
                                checked={r.enabled}
                                disabled={busy}
                                onChange={(e) => toggle(i, e.target.checked)}
                              />
                            </td>
                            <td style={{ textAlign: "right" }}>
                              <span className="gz-sc-actions">
                                <IconButton
                                  icon="sliders-horizontal"
                                  label={t("scheduler.page.edit", { name })}
                                  onClick={() => open(i, r)}
                                />
                                <IconButton
                                  icon="copy"
                                  label={t("scheduler.page.duplicate", {
                                    name,
                                  })}
                                  onClick={() => void duplicate(i)}
                                />
                                <IconButton
                                  icon="trash-2"
                                  label={t("scheduler.page.delete", { name })}
                                  onClick={() => setDeleting(i)}
                                />
                              </span>
                            </td>
                          </tr>
                        );
                      })}
                    </tbody>
                  </table>
                </div>
              )}
            </section>
            {overrides && (
              <Overrides
                overrides={overrides}
                timezone={schedule.timezone}
                busy={busy}
                onSave={storeOverrides}
              />
            )}
          </div>
          {editing && (
            <div className="gz-sc-editor">
              <RuleEditor
                key={editing.index ?? "new"}
                rule={editing.rule}
                isNew={editing.index === null}
                categories={categories}
                servers={servers}
                serverErrors={fieldErrors}
                busy={busy}
                onSave={(r) => void saveRule(r)}
                onCancel={() => setEditing(null)}
              />
            </div>
          )}
        </div>
      )}

      {deleting !== null && rules[deleting] && (
        <Modal
          title={t("scheduler.page.delete.title", {
            name: ruleName(rules[deleting], deleting),
          })}
          description={t("scheduler.page.delete.description")}
          onClose={() => setDeleting(null)}
          actions={
            <>
              <Button
                variant="ghost"
                size="sm"
                onClick={() => setDeleting(null)}
              >
                {t("common.cancel")}
              </Button>
              <Button
                variant="danger"
                size="sm"
                onClick={() => void remove(deleting)}
              >
                {t("scheduler.page.delete.confirm")}
              </Button>
            </>
          }
        />
      )}
      {toasts.node}
    </>
  );
}
