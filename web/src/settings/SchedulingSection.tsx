import {
  useCallback,
  useEffect,
  useId,
  useRef,
  useState,
  type SyntheticEvent,
} from "react";
import { api, ApiError } from "../api/client.ts";
import { formatDate } from "../format.ts";
import { errorField, errorText, type Outcome } from "./helpers.ts";
import { Field, OutcomeLine, Section } from "./shared.tsx";
import { joinSpeed, SPEED_UNITS, splitSpeed, type SpeedUnit } from "./units.ts";

const DAYS = [
  { key: "mon", label: "Mon" },
  { key: "tue", label: "Tue" },
  { key: "wed", label: "Wed" },
  { key: "thu", label: "Thu" },
  { key: "fri", label: "Fri" },
  { key: "sat", label: "Sat" },
  { key: "sun", label: "Sun" },
];

const ACTIONS = [
  { value: "pause", label: "Pause downloads" },
  { value: "resume", label: "Resume downloads" },
  { value: "bandwidth", label: "Set the bandwidth limit" },
  { value: "pause_postprocessing", label: "Pause post-processing" },
  { value: "resume_postprocessing", label: "Resume post-processing" },
] as const;

const DIMENSION_LABEL: Record<string, string> = {
  downloads: "pausing and resuming downloads",
  bandwidth: "the bandwidth limit",
  postprocessing: "post-processing",
};

interface RuleDto {
  id?: string;
  days: string[];
  time: string;
  action: string;
  value?: number;
}

interface ScheduleState {
  timezone: string;
  rules: RuleDto[];
  overrides?: string[];
  next?: { at: string; rule_id: string; action: string };
}

interface Row {
  key: number;
  id?: string;
  days: string[];
  time: string;
  action: string;
  amount: string;
  unit: SpeedUnit;
}

let nextKey = 1;

function toRow(r: RuleDto): Row {
  const sp = splitSpeed(r.value ?? 0);
  return {
    key: nextKey++,
    id: r.id,
    days: r.days,
    time: r.time,
    action: r.action,
    amount: sp.amount,
    unit: sp.unit,
  };
}

const newRow = (): Row => ({
  key: nextKey++,
  days: DAYS.map((d) => d.key),
  time: "00:00",
  action: "pause",
  amount: "0",
  unit: "MiB/s",
});

function timeZones(): string[] {
  const supported = (
    Intl as unknown as { supportedValuesOf?: (k: string) => string[] }
  ).supportedValuesOf;
  try {
    return supported ? supported("timeZone") : [];
  } catch {
    return [];
  }
}

export function SchedulingSection() {
  const [loaded, setLoaded] = useState(false);
  const [unavailable, setUnavailable] = useState(false);
  const [timezone, setTimezone] = useState("");
  const [rows, setRows] = useState<Row[]>([]);
  const [info, setInfo] = useState<Pick<ScheduleState, "overrides" | "next">>(
    {},
  );
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [outcome, setOutcome] = useState<Outcome>(null);
  const [busy, setBusy] = useState(false);
  const uid = useId();
  const zoneListId = `${uid}-zones`;
  const addButton = useRef<HTMLButtonElement>(null);

  const apply = useCallback((s: ScheduleState) => {
    setTimezone(s.timezone);
    setRows((s.rules ?? []).map(toRow));
    setInfo({ overrides: s.overrides, next: s.next });
  }, []);

  useEffect(() => {
    api<ScheduleState>("/api/v1/schedules").then(
      (s) => {
        apply(s);
        setLoaded(true);
      },
      (e: unknown) => {
        if (e instanceof ApiError && (e.status === 404 || e.status === 501))
          setUnavailable(true);
        else setOutcome({ kind: "error", text: errorText(e) });
      },
    );
  }, [apply]);

  const patch = (key: number, p: Partial<Row>) =>
    setRows((rs) => rs.map((r) => (r.key === key ? { ...r, ...p } : r)));

  function toggleDay(row: Row, day: string) {
    patch(row.key, {
      days: row.days.includes(day)
        ? row.days.filter((d) => d !== day)
        : [...row.days, day],
    });
  }

  function validate(): Record<string, string> {
    const errs: Record<string, string> = {};
    if (!timezone.trim())
      errs.timezone = "Enter a time zone such as Europe/Brussels.";
    rows.forEach((r, i) => {
      if (r.days.length === 0)
        errs[`rules[${i}].days`] = "Pick at least one day.";
      if (!/^([01]\d|2[0-3]):[0-5]\d$/.test(r.time))
        errs[`rules[${i}].time`] = "Enter a time as HH:MM, for example 07:30.";
      if (r.action === "bandwidth" && joinSpeed(r.amount, r.unit) === null)
        errs[`rules[${i}].value`] =
          "Enter a number, 0 or more. 0 means no limit.";
    });
    return errs;
  }

  async function save(e: SyntheticEvent) {
    e.preventDefault();
    setOutcome(null);
    const errs = validate();
    setErrors(errs);
    if (Object.keys(errs).length > 0) {
      setOutcome({
        kind: "error",
        text: "The schedule was not saved. Fix the marked fields.",
      });
      return;
    }
    setBusy(true);
    try {
      const body = {
        timezone: timezone.trim(),
        rules: rows.map((r) => ({
          id: r.id,
          days: r.days,
          time: r.time,
          action: r.action,
          ...(r.action === "bandwidth"
            ? { value: joinSpeed(r.amount, r.unit) }
            : {}),
        })),
      };
      apply(
        await api<ScheduleState>("/api/v1/schedules", { method: "PUT", body }),
      );
      setOutcome({ kind: "ok", text: "Schedule saved and applied." });
    } catch (err) {
      const f = errorField(err);
      if (f) {
        setErrors({ [f]: errorText(err) });
        setOutcome({
          kind: "error",
          text: "The schedule was not saved. Fix the marked fields.",
        });
      } else {
        setOutcome({ kind: "error", text: errorText(err) });
      }
    } finally {
      setBusy(false);
    }
  }

  if (unavailable) {
    return (
      <Section id="scheduling" title="Scheduling">
        <p className="empty">This server does not support schedules yet.</p>
      </Section>
    );
  }

  const zones = timeZones();
  const next = info.next;
  const held = info.overrides ?? [];

  return (
    <Section id="scheduling" title="Scheduling">
      <p className="hint">
        Rules pause or resume downloads, change the bandwidth limit or pause
        post-processing at a time of day. Times follow the time zone below,
        including daylight saving. Pausing or resuming by hand wins until the
        schedule reaches its next rule for the same setting.
      </p>
      {held.length > 0 && (
        <p className="notice" role="status">
          Held by hand until the next schedule time:{" "}
          {held.map((h) => DIMENSION_LABEL[h] ?? h).join(", ")}.
        </p>
      )}
      {next && (
        <p className="muted">
          Next schedule change: {formatDate(next.at)} (
          {ACTIONS.find((a) => a.value === next.action)?.label ?? next.action}).
        </p>
      )}
      {!loaded && !outcome && <p role="status">Loading schedule...</p>}
      {loaded && (
        <form
          className="settings-form"
          onSubmit={(e) => void save(e)}
          aria-label="Schedule"
          noValidate
        >
          <div className="form-grid">
            <Field
              label="Time zone"
              error={errors.timezone}
              hint="An IANA name such as Europe/Brussels or America/New_York."
            >
              {(p) => (
                <input
                  {...p}
                  type="text"
                  list={zoneListId}
                  value={timezone}
                  onChange={(e) => setTimezone(e.target.value)}
                />
              )}
            </Field>
          </div>
          {zones.length > 0 && (
            <datalist id={zoneListId}>
              {zones.map((z) => (
                <option key={z} value={z} />
              ))}
            </datalist>
          )}
          {rows.length === 0 && (
            <p className="empty">
              No rules yet. Without rules nothing is paused or limited on a
              schedule.
            </p>
          )}
          <ol className="rule-list">
            {rows.map((r, i) => (
              <li key={r.key}>
                <fieldset className="rule">
                  <legend>Rule {i + 1}</legend>
                  <div className="rule-days">
                    <span id={`${uid}-d${r.key}`} className="rule-days-label">
                      Days
                    </span>
                    <div
                      role="group"
                      aria-labelledby={`${uid}-d${r.key}`}
                      className="day-picker"
                    >
                      {DAYS.map((d) => (
                        <label key={d.key} className="check day">
                          <input
                            type="checkbox"
                            checked={r.days.includes(d.key)}
                            aria-invalid={!!errors[`rules[${i}].days`]}
                            onChange={() => toggleDay(r, d.key)}
                          />
                          {d.label}
                        </label>
                      ))}
                    </div>
                    {errors[`rules[${i}].days`] && (
                      <p className="field-error">
                        {errors[`rules[${i}].days`]}
                      </p>
                    )}
                  </div>
                  <div className="form-grid">
                    <Field
                      label={`Time for rule ${i + 1}`}
                      error={errors[`rules[${i}].time`]}
                    >
                      {(p) => (
                        <input
                          {...p}
                          type="time"
                          value={r.time}
                          onChange={(e) =>
                            patch(r.key, { time: e.target.value })
                          }
                        />
                      )}
                    </Field>
                    <Field
                      label={`Action for rule ${i + 1}`}
                      error={errors[`rules[${i}].action`]}
                    >
                      {(p) => (
                        <select
                          {...p}
                          value={r.action}
                          onChange={(e) =>
                            patch(r.key, { action: e.target.value })
                          }
                        >
                          {ACTIONS.map((a) => (
                            <option key={a.value} value={a.value}>
                              {a.label}
                            </option>
                          ))}
                        </select>
                      )}
                    </Field>
                    {r.action === "bandwidth" && (
                      <>
                        <Field
                          label={`Limit for rule ${i + 1}`}
                          error={errors[`rules[${i}].value`]}
                          hint="0 means no limit."
                        >
                          {(p) => (
                            <input
                              {...p}
                              type="text"
                              inputMode="decimal"
                              value={r.amount}
                              onChange={(e) =>
                                patch(r.key, { amount: e.target.value })
                              }
                            />
                          )}
                        </Field>
                        <Field label={`Unit for rule ${i + 1}`}>
                          {(p) => (
                            <select
                              {...p}
                              value={r.unit}
                              onChange={(e) =>
                                patch(r.key, {
                                  unit: e.target.value as SpeedUnit,
                                })
                              }
                            >
                              {SPEED_UNITS.map((u) => (
                                <option key={u.label}>{u.label}</option>
                              ))}
                            </select>
                          )}
                        </Field>
                      </>
                    )}
                  </div>
                  <button
                    type="button"
                    aria-label={`Remove rule ${i + 1}`}
                    onClick={() => {
                      setRows((rs) => rs.filter((x) => x.key !== r.key));
                      setErrors({});
                      setTimeout(() => addButton.current?.focus(), 0);
                    }}
                  >
                    Remove rule
                  </button>
                </fieldset>
              </li>
            ))}
          </ol>
          <div className="form-actions">
            <button
              ref={addButton}
              type="button"
              onClick={() => setRows((rs) => [...rs, newRow()])}
            >
              Add rule
            </button>
            <button type="submit" className="primary" disabled={busy}>
              Save schedule
            </button>
          </div>
        </form>
      )}
      <OutcomeLine outcome={outcome} />
    </Section>
  );
}
