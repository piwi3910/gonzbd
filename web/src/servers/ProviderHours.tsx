import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type KeyboardEvent,
} from "react";
import { api } from "../api/client.ts";
import type {
  HoursCell,
  HoursMode,
  ServerEntry,
  ServerHours,
} from "../api/types.ts";
import {
  Badge,
  Button,
  SegmentedControl,
  Select,
  Switch,
} from "../ds/index.ts";
import { formatPercent, formatSpeed, locale, useSpeedMode } from "../format.ts";
import { t } from "../i18n/index.ts";

const POLL_MS = 15000;
const SHOWN = 5;
const DAYS = [0, 1, 2, 3, 4, 5, 6];
const HOURS = Array.from({ length: 24 }, (_, i) => i);
const MAX_RULE_HOURS = 12;

const message = (e: unknown) =>
  e instanceof Error ? e.message : t("common.somethingWentWrong");

const clock = (h: number) => `${String(h % 24).padStart(2, "0")}:00`;

/** The localised name of weekday wd, 0 being Monday (1 January 2024 was one). */
const dayName = (wd: number, style: "long" | "short" = "long") =>
  new Date(Date.UTC(2024, 0, 1 + wd)).toLocaleDateString(locale(), {
    weekday: style,
    timeZone: "UTC",
  });

const when = (iso: string) =>
  new Date(iso).toLocaleString(locale(), {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  });

type Look = "none" | "ok" | "slow" | "failing" | "both";

const lookOf = (c: HoursCell | undefined): Look => {
  if (!c) return "none";
  if (!c.bad) return "ok";
  return c.kind === "slow" ? "slow" : c.kind === "failing" ? "failing" : "both";
};

const kindLabel = (l: Look) =>
  l === "slow"
    ? t("servers.hours.kind.slow")
    : l === "failing"
      ? t("servers.hours.kind.failing")
      : l === "both"
        ? t("servers.hours.kind.both")
        : l === "ok"
          ? t("servers.hours.kind.ok")
          : t("servers.hours.kind.none");

const glyph = (l: Look) =>
  l === "slow"
    ? t("servers.hours.glyph.slow")
    : l === "failing"
      ? t("servers.hours.glyph.failing")
      : l === "both"
        ? t("servers.hours.glyph.both")
        : "";

/** Polls a server's provider hours while the page is visible. */
export function useServerHours(id: string) {
  const [hours, setHours] = useState<ServerHours>();
  const load = useCallback(async () => {
    try {
      setHours(
        await api<ServerHours>(
          `/api/v1/servers/${encodeURIComponent(id)}/hours`,
        ),
      );
    } catch {
      setHours(undefined);
    }
  }, [id]);
  useEffect(() => {
    if (!id) return;
    void load();
    const timer = setInterval(() => {
      if (document.visibilityState !== "hidden") void load();
    }, POLL_MS);
    return () => clearInterval(timer);
  }, [id, load]);
  return { hours, apply: setHours, reload: load };
}

/**
 * A server's learned bad hours (GONZBD-243): the weekday-by-hour map with the
 * numbers and the reason behind every marked hour, the server's switch (off,
 * suggest only, apply), what tuning changed with Undo, and a button that turns
 * a marked hour into a scheduler rule. The map is a grid of buttons that says
 * what an hour is in words and in a letter, never in colour alone.
 */
export function ProviderHoursCard({
  server,
  servers,
  onSelect,
}: {
  server: ServerEntry;
  servers: ServerEntry[];
  onSelect: (id: string) => void;
}) {
  useSpeedMode();
  const id = server.id ?? "";
  const name = server.name || server.host;
  const { hours, apply, reload } = useServerHours(id);
  const [sel, setSel] = useState<{ wd: number; hour: number } | null>(null);
  const [pos, setPos] = useState({ r: 0, c: 0 });
  const [error, setError] = useState("");
  const [note, setNote] = useState("");
  const [busy, setBusy] = useState(false);
  const [all, setAll] = useState(false);
  const cellRefs = useRef<Record<string, HTMLButtonElement | null>>({});

  const cells = useMemo(() => {
    const m = new Map<string, HoursCell>();
    for (const c of hours?.cells ?? []) m.set(`${c.weekday}:${c.hour}`, c);
    return m;
  }, [hours]);

  // A new server starts without a selection.
  useEffect(() => {
    setSel(null);
    setNote("");
    setError("");
  }, [id]);

  if (!hours) return null;
  const marked = (hours.cells ?? []).filter((c) => c.bad);
  const cellOf = (wd: number, h: number) => cells.get(`${wd}:${h}`);
  const picked = sel ? cellOf(sel.wd, sel.hour) : undefined;
  const decisions = hours.decisions ?? [];
  const rows = all ? decisions : decisions.slice(0, SHOWN);

  /** How many consecutive marked hours the rule for the picked hour covers. */
  const span = (() => {
    if (!sel || !picked?.bad) return 1;
    let n = 1;
    while (
      n < MAX_RULE_HOURS &&
      sel.hour + n < 24 &&
      cellOf(sel.wd, sel.hour + n)?.bad
    )
      n++;
    return n;
  })();

  const cellLabel = (wd: number, h: number) => {
    const c = cellOf(wd, h);
    const look = lookOf(c);
    const detail = c
      ? t("servers.hours.cell.detail", {
          speed: c.speed_bps > 0 ? formatSpeed(c.speed_bps) : "—",
          typical:
            c.typical_speed_bps > 0 ? formatSpeed(c.typical_speed_bps) : "—",
          failed: formatPercent(c.fail_rate, 1),
          n: c.observations,
        })
      : "";
    return t("servers.hours.cell.aria", {
      day: dayName(wd),
      hour: clock(h),
      state: kindLabel(look),
      detail,
    });
  };

  function focusCell(r: number, c: number) {
    const rr = Math.min(6, Math.max(0, r));
    const cc = Math.min(23, Math.max(0, c));
    setPos({ r: rr, c: cc });
    cellRefs.current[`${rr}:${cc}`]?.focus();
  }

  function onKey(e: KeyboardEvent<HTMLButtonElement>, r: number, c: number) {
    const to: Record<string, [number, number]> = {
      ArrowRight: [r, c + 1],
      ArrowLeft: [r, c - 1],
      ArrowDown: [r + 1, c],
      ArrowUp: [r - 1, c],
      Home: [r, 0],
      End: [r, 23],
      PageUp: [0, c],
      PageDown: [6, c],
    };
    const next = to[e.key];
    if (!next) return;
    e.preventDefault();
    focusCell(next[0], next[1]);
  }

  async function run(f: () => Promise<void>) {
    setBusy(true);
    setError("");
    try {
      await f();
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }

  const put = (mode: HoursMode, allowHold: boolean) =>
    run(async () => {
      apply(
        await api<ServerHours>(
          `/api/v1/servers/${encodeURIComponent(id)}/hours`,
          {
            method: "PUT",
            body: { mode, allow_hold: allowHold },
          },
        ),
      );
    });

  const undo = () =>
    run(async () => {
      apply(
        await api<ServerHours>(
          `/api/v1/servers/${encodeURIComponent(id)}/hours/undo`,
          { method: "POST" },
        ),
      );
    });

  const makeRule = () =>
    run(async () => {
      if (!sel) return;
      const rule = await api<{ name: string }>(
        `/api/v1/servers/${encodeURIComponent(id)}/hours/schedule-rule`,
        {
          method: "POST",
          body: { weekday: sel.wd, hour: sel.hour, hours: span },
        },
      );
      setNote(t("servers.hours.rule.added", { name: rule.name }));
      await reload();
    });

  const nowText = (() => {
    const n = hours.now;
    const day = dayName(n.weekday);
    const hour = clock(n.hour);
    if (!n.bad) return t("servers.hours.now.none", { day, hour });
    if (n.blocked) return t("servers.hours.now.blocked", { day, hour });
    if (n.applied)
      return n.action === "hold"
        ? t("servers.hours.now.held", { day, hour })
        : t("servers.hours.now.lowered", { day, hour });
    return n.action === "hold"
      ? t("servers.hours.now.wouldHold", { day, hour })
      : t("servers.hours.now.wouldLower", { day, hour });
  })();

  const modeHint =
    hours.mode === "off"
      ? t("servers.hours.mode.hint.off")
      : hours.mode === "apply"
        ? t("servers.hours.mode.hint.apply")
        : t("servers.hours.mode.hint.suggest");

  return (
    <section
      className="az-card gz-tablecard"
      aria-labelledby="hours-h"
      data-testid="provider-hours"
    >
      <div className="gz-cardhead">
        <div className="gz-row gz-row--wrap">
          <div>
            <h2 id="hours-h" className="gz-h2">
              {t("servers.hours.title", { name })}
            </h2>
            <p className="gz-h2sub">
              {t("servers.hours.sub", { zone: hours.zone })}
            </p>
          </div>
          {servers.length > 1 && (
            <Select
              size="sm"
              label={t("servers.hours.server")}
              value={id}
              options={servers.map((s) => ({
                value: s.id ?? "",
                label: s.name || s.host,
              }))}
              onChange={(e) => onSelect(e.target.value)}
            />
          )}
        </div>
        <div className="gz-hm__controls">
          <SegmentedControl
            aria-label={t("servers.hours.mode.label", { name })}
            value={hours.mode}
            options={[
              { value: "off", label: t("servers.hours.mode.off") },
              { value: "suggest", label: t("servers.hours.mode.suggest") },
              { value: "apply", label: t("servers.hours.mode.apply") },
            ]}
            onChange={(v) => {
              if (!busy) void put(v as HoursMode, hours.allow_hold);
            }}
          />
          <Switch
            label={t("servers.hours.hold")}
            hint={t("servers.hours.hold.hint")}
            labelPosition="end"
            checked={hours.allow_hold}
            disabled={busy || hours.mode !== "apply"}
            onChange={(e) => void put(hours.mode, e.target.checked)}
          />
        </div>
        <p className="gz-h2sub">{modeHint}</p>
        {error && (
          <p role="alert" className="gz-form__err">
            {error}
          </p>
        )}
      </div>

      {!hours.enough_data && (
        <p className="gz-empty" data-testid="hours-not-enough">
          <b>{t("servers.hours.notEnough.title")}</b>
          <span>
            {t("servers.hours.notEnough.body", {
              days: Math.floor(hours.data_days),
            })}
          </span>
        </p>
      )}

      {hours.mode !== "off" && (
        <p className="gz-hm__now" role="status" data-testid="hours-now">
          {nowText}
        </p>
      )}

      <div
        className="gz-hm__scroll gz-scroll"
        role="region"
        aria-label={t("servers.hours.grid.region", { name })}
        tabIndex={0}
      >
        <div
          className="gz-hm"
          role="grid"
          aria-label={t("servers.hours.grid.aria", {
            name,
            zone: hours.zone,
          })}
          aria-rowcount={8}
          aria-colcount={25}
        >
          <div role="row" className="gz-hm__row gz-hm__row--head">
            <span role="columnheader" className="gz-hm__corner">
              <span className="sr-only">{t("servers.hours.corner")}</span>
            </span>
            {HOURS.map((h) => (
              <span
                key={h}
                role="columnheader"
                className="gz-hm__hour"
                aria-label={clock(h)}
              >
                <span aria-hidden="true">{h % 3 === 0 ? h : ""}</span>
              </span>
            ))}
          </div>
          {DAYS.map((wd) => (
            <div role="row" className="gz-hm__row" key={wd}>
              <span
                role="rowheader"
                className="gz-hm__day"
                aria-label={dayName(wd)}
              >
                {dayName(wd, "short")}
              </span>
              {HOURS.map((h) => {
                const c = cellOf(wd, h);
                const look = lookOf(c);
                const on = sel?.wd === wd && sel.hour === h;
                const ratio =
                  c && c.typical_speed_bps > 0 && c.speed_bps > 0
                    ? Math.min(1.5, c.speed_bps / c.typical_speed_bps)
                    : 0.5;
                return (
                  <span role="gridcell" key={h} className="gz-hm__gc">
                    <button
                      type="button"
                      ref={(el) => {
                        cellRefs.current[`${wd}:${h}`] = el;
                      }}
                      tabIndex={pos.r === wd && pos.c === h ? 0 : -1}
                      className={
                        `gz-hm__cell gz-hm__cell--${look}` +
                        (on ? " gz-hm__cell--sel" : "")
                      }
                      style={
                        look === "ok"
                          ? ({
                              "--hm": (0.18 + ratio * 0.3).toFixed(2),
                            } as object)
                          : undefined
                      }
                      aria-label={cellLabel(wd, h)}
                      aria-pressed={on}
                      onFocus={() => setPos({ r: wd, c: h })}
                      onKeyDown={(e) => onKey(e, wd, h)}
                      onClick={() => {
                        setSel({ wd, hour: h });
                        setNote("");
                      }}
                    >
                      <span aria-hidden="true">{glyph(look)}</span>
                    </button>
                  </span>
                );
              })}
            </div>
          ))}
        </div>
      </div>

      <ul className="gz-hm__legend" aria-label={t("servers.hours.legend.aria")}>
        {(["none", "ok", "slow", "failing"] as Look[]).map((l) => (
          <li key={l}>
            <span
              className={`gz-hm__cell gz-hm__cell--${l} gz-hm__swatch`}
              aria-hidden="true"
              style={l === "ok" ? ({ "--hm": 0.34 } as object) : undefined}
            >
              {glyph(l)}
            </span>
            {kindLabel(l)}
          </li>
        ))}
      </ul>

      <div className="gz-hm__detail" data-testid="hours-detail">
        {!sel ? (
          <p className="gz-h2sub">{t("servers.hours.detail.none")}</p>
        ) : (
          <>
            <h3 className="gz-hm__h3">
              {t("servers.hours.detail.title", {
                day: dayName(sel.wd),
                from: clock(sel.hour),
                to: clock(sel.hour + 1),
              })}
            </h3>
            {!picked ? (
              <p className="gz-h2sub">{t("servers.hours.detail.noData")}</p>
            ) : (
              <>
                <dl className="gz-hm__dl">
                  <dt>{t("servers.hours.detail.speed")}</dt>
                  <dd className="gz-mono">
                    {t("servers.hours.detail.vs", {
                      value:
                        picked.speed_bps > 0
                          ? formatSpeed(picked.speed_bps)
                          : "—",
                      typical:
                        picked.typical_speed_bps > 0
                          ? formatSpeed(picked.typical_speed_bps)
                          : "—",
                    })}
                  </dd>
                  <dt>{t("servers.hours.detail.fail")}</dt>
                  <dd className="gz-mono">
                    {t("servers.hours.detail.vs", {
                      value: formatPercent(picked.fail_rate, 1),
                      typical: formatPercent(picked.typical_fail_rate, 1),
                    })}
                  </dd>
                  <dt>{t("servers.hours.detail.obs")}</dt>
                  <dd className="gz-mono">
                    {t("servers.hours.detail.obsValue", {
                      n: picked.observations,
                    })}
                  </dd>
                </dl>
                <p>
                  {picked.bad ? picked.reason : t("servers.hours.detail.fine")}
                </p>
              </>
            )}
            {picked?.bad && (
              <div className="gz-row gz-row--wrap">
                <Button
                  variant="secondary"
                  size="sm"
                  icon="calendar-clock"
                  disabled={busy}
                  onClick={() => void makeRule()}
                  aria-label={t("servers.hours.rule.aria", {
                    name,
                    day: dayName(sel.wd),
                    from: clock(sel.hour),
                    to: clock(sel.hour + span),
                  })}
                >
                  {t("servers.hours.rule.button")}
                </Button>
                <span className="gz-h2sub">
                  {t("servers.hours.rule.hint", {
                    day: dayName(sel.wd),
                    from: clock(sel.hour),
                    to: clock(sel.hour + span),
                  })}
                </span>
              </div>
            )}
          </>
        )}
        {note && (
          <p role="status" className="gz-hm__note">
            {note}
          </p>
        )}
      </div>

      <div className="gz-hm__marked">
        <h3 className="gz-hm__h3">{t("servers.hours.marked.title")}</h3>
        {marked.length === 0 ? (
          <p className="gz-h2sub">{t("servers.hours.marked.none")}</p>
        ) : (
          <div
            className="gz-scroll"
            role="region"
            aria-label={t("servers.hours.marked.aria", { name })}
            tabIndex={0}
          >
            <table className="az-table gz-srvt gz-eptable">
              <thead>
                <tr>
                  <th scope="col" style={{ width: "22%" }}>
                    {t("servers.hours.col.when")}
                  </th>
                  <th scope="col" style={{ width: "16%" }}>
                    {t("servers.hours.col.kind")}
                  </th>
                  <th scope="col">{t("servers.tunerCard.col.reason")}</th>
                </tr>
              </thead>
              <tbody>
                {marked.map((c) => (
                  <tr key={`${c.weekday}:${c.hour}`}>
                    <td>
                      <button
                        type="button"
                        className="gz-hm__link"
                        onClick={() => {
                          setSel({ wd: c.weekday, hour: c.hour });
                          setPos({ r: c.weekday, c: c.hour });
                          setNote("");
                        }}
                      >
                        {dayName(c.weekday, "short")} {clock(c.hour)}
                      </button>
                    </td>
                    <td>
                      <Badge tone="warn">{kindLabel(lookOf(c))}</Badge>
                    </td>
                    <td>{c.reason}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      <div className="gz-hm__log">
        <h3 className="gz-hm__h3">{t("servers.hours.log.title")}</h3>
        {decisions.length === 0 ? (
          <p className="gz-h2sub">{t("servers.hours.log.none")}</p>
        ) : (
          <div
            className="gz-scroll"
            role="region"
            aria-label={t("servers.hours.log.aria", { name })}
            tabIndex={0}
          >
            <table className="az-table gz-srvt gz-eptable">
              <thead>
                <tr>
                  <th scope="col" style={{ width: "16%" }}>
                    {t("servers.tunerCard.col.time")}
                  </th>
                  <th scope="col" style={{ width: "20%" }}>
                    {t("servers.hours.col.change")}
                  </th>
                  <th scope="col">{t("servers.tunerCard.col.reason")}</th>
                  <th scope="col" style={{ width: "14%" }} />
                </tr>
              </thead>
              <tbody>
                {rows.map((d, i) => (
                  <tr key={d.id || d.at}>
                    <td>
                      <span className="gz-mono gz-t__sm">{when(d.at)}</span>
                    </td>
                    <td>
                      <Badge
                        tone={
                          d.kind === "hour_hold"
                            ? "warn"
                            : d.kind === "hour_restore"
                              ? "neutral"
                              : "info"
                        }
                      >
                        {d.kind === "hour_hold"
                          ? t("servers.hours.change.hold")
                          : d.kind === "hour_restore"
                            ? t("servers.hours.change.restore")
                            : t("servers.hours.change.lower")}
                      </Badge>
                    </td>
                    <td>{d.reason}</td>
                    <td style={{ textAlign: "right" }}>
                      {d.undone ? (
                        <Badge tone="neutral">
                          {t("servers.hours.undone")}
                        </Badge>
                      ) : (
                        i === 0 &&
                        hours.can_undo && (
                          <Button
                            variant="secondary"
                            size="sm"
                            disabled={busy}
                            onClick={() => void undo()}
                            aria-label={t("servers.hours.undo.aria", { name })}
                          >
                            {t("servers.hours.undo")}
                          </Button>
                        )
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
            {decisions.length > SHOWN && (
              <div className="gz-foot">
                <Button
                  variant="ghost"
                  size="sm"
                  aria-expanded={all}
                  onClick={() => setAll((a) => !a)}
                >
                  {all
                    ? t("servers.tunerCard.fewer")
                    : t("servers.tunerCard.older", {
                        count: decisions.length - SHOWN,
                      })}
                </Button>
              </div>
            )}
          </div>
        )}
      </div>
    </section>
  );
}
