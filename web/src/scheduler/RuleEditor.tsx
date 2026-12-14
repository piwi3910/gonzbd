import { useState } from "react";
import { getSpeedMode, useSpeedMode } from "../format.ts";
import { DEFAULT_UNIT } from "../settings/units.ts";
import {
  Button,
  Checkbox,
  Drawer,
  Input,
  SegmentedControl,
  Select,
  TagInput,
} from "../ds/index.ts";
import {
  ACTION_CHOICES,
  actionOf,
  choiceOf,
  DAY_PRESETS,
  DAYS,
  daysOf,
  limitText,
  parsePercent,
  parseSpeed,
  presetOf,
  type ActionChoice,
  type DayPreset,
} from "./model.ts";
import type { ScheduleDay, ScheduleRule } from "./types.ts";

const CLOCK = /^([01]\d|2[0-3]):[0-5]\d$/;

export type FieldErrors = Partial<
  Record<
    | "name"
    | "days"
    | "from"
    | "until"
    | "value"
    | "categories"
    | "servers"
    | "percent",
    string
  >
>;

interface Draft {
  name: string;
  preset: DayPreset;
  days: ScheduleDay[];
  from: string;
  until: string;
  choice: ActionChoice;
  limit: string;
  categories: string[];
  servers: string[];
  ignoreForce: boolean;
}

function draftOf(r: ScheduleRule): Draft {
  return {
    name: r.name,
    preset: presetOf(r.days),
    days: r.days,
    from: r.from,
    until: r.until,
    choice: choiceOf(r),
    limit:
      r.percent || r.value
        ? limitText(r.value, r.percent)
        : getSpeedMode() === "bits"
          ? "300 Mbit/s"
          : "40 MiB/s",
    categories: r.categories,
    servers: r.servers ?? [],
    ignoreForce: r.ignore_force,
  };
}

/** The rule a draft describes, or the fields that are wrong. */
function ruleOf(
  d: Draft,
  base: ScheduleRule,
): { rule: ScheduleRule } | { errors: FieldErrors } {
  const errors: FieldErrors = {};
  if (d.days.length === 0) errors.days = "Pick at least one day.";
  if (!CLOCK.test(d.from))
    errors.from = "Enter a time as HH:MM, for example 18:00.";
  if (d.until && !CLOCK.test(d.until))
    errors.until = "Enter a time as HH:MM, or leave it empty.";
  else if (d.until && d.until === d.from)
    errors.until = "Until must differ from From.";
  let value = 0;
  let percent = 0;
  if (d.choice === "limit") {
    const p = parsePercent(d.limit);
    const v = p === null ? parseSpeed(d.limit) : null;
    if (p !== null) percent = p;
    else if (v === null || v <= 0)
      errors.value = `Enter a speed above 0 in ${DEFAULT_UNIT[getSpeedMode()]}, for example ${getSpeedMode() === "bits" ? 300 : 40}, or a percentage of the line speed, for example 40%.`;
    else value = v;
  }
  if (d.choice === "disable") {
    if (d.servers.length === 0) errors.servers = "Pick at least one server.";
    if (!d.until)
      errors.until =
        "A disabled server needs an end time, so it can be switched back on.";
  }
  if (Object.keys(errors).length > 0) return { errors };
  const action = actionOf(d.choice);
  const rule: ScheduleRule = {
    ...base,
    name: d.name.trim(),
    days: d.days,
    from: d.from,
    until: d.until,
    action,
    categories: d.categories,
    ignore_force: d.ignoreForce,
  };
  delete rule.value;
  delete rule.percent;
  delete rule.servers;
  if (action === "bandwidth") {
    if (percent > 0) rule.percent = percent;
    else rule.value = value;
  }
  if (action === "disable_server") {
    rule.servers = d.servers;
    rule.categories = [];
  }
  return { rule };
}

/** The editor drawer for one rule, beside the rule list. */
export function RuleEditor({
  rule,
  isNew,
  categories,
  servers = [],
  serverErrors,
  busy,
  onSave,
  onCancel,
}: {
  rule: ScheduleRule;
  isNew: boolean;
  categories: string[];
  /** The servers a "Disable a server" rule can pick from. */
  servers?: { id: string; name: string }[];
  /** Field errors the server returned for the last save. */
  serverErrors: FieldErrors;
  busy: boolean;
  onSave: (r: ScheduleRule) => void;
  onCancel: () => void;
}) {
  useSpeedMode();
  const [d, setD] = useState<Draft>(() => draftOf(rule));
  const [errors, setErrors] = useState<FieldErrors>({});
  const set = (p: Partial<Draft>) => setD((x) => ({ ...x, ...p }));
  const err = (k: keyof FieldErrors) => errors[k] ?? serverErrors[k];

  function submit() {
    const out = ruleOf(d, rule);
    if ("errors" in out) {
      setErrors(out.errors);
      return;
    }
    setErrors({});
    onSave(out.rule);
  }

  function pickPreset(v: string) {
    const p = v as DayPreset;
    set({ preset: p, days: p === "custom" ? d.days : daysOf(p) });
  }

  function toggleDay(day: ScheduleDay) {
    set({
      preset: "custom",
      days: d.days.includes(day)
        ? d.days.filter((x) => x !== day)
        : [...d.days, day],
    });
  }

  return (
    <Drawer
      inline
      title={isNew ? "New rule" : "Edit rule"}
      description={d.name || rule.name || undefined}
      width="100%"
      footer={
        <>
          <Button variant="ghost" size="sm" onClick={onCancel}>
            Cancel
          </Button>
          <Button size="sm" icon="check" onClick={submit} disabled={busy}>
            Save rule
          </Button>
        </>
      }
    >
      <form
        className="gz-sc-form"
        noValidate
        onSubmit={(e) => {
          e.preventDefault();
          submit();
        }}
      >
        <Input
          label="Name"
          value={d.name}
          error={err("name")}
          onChange={(e) => set({ name: e.target.value })}
        />
        <div className="gz-sc-field">
          <span className="az-field__label gz-sc-label">Days</span>
          <SegmentedControl
            options={DAY_PRESETS}
            value={d.preset}
            onChange={pickPreset}
            block
            aria-label="Days"
          />
          {d.preset === "custom" && (
            <div className="gz-sc-days" role="group" aria-label="Pick days">
              {DAYS.map((day) => (
                <Checkbox
                  key={day.key}
                  label={day.label}
                  checked={d.days.includes(day.key)}
                  onChange={() => toggleDay(day.key)}
                />
              ))}
            </div>
          )}
          {err("days") && <span className="gz-sc-error">{err("days")}</span>}
        </div>
        <div className="gz-sc-two">
          <Input
            label="From"
            mono
            value={d.from}
            error={err("from")}
            onChange={(e) => set({ from: e.target.value })}
          />
          <Input
            label="Until"
            mono
            value={d.until}
            placeholder="next rule"
            error={err("until")}
            hint={
              err("until")
                ? undefined
                : d.choice === "disable"
                  ? "The server is switched back on then"
                  : "Empty holds until the next rule"
            }
            onChange={(e) => set({ until: e.target.value })}
          />
        </div>
        <Select
          label="Action"
          options={ACTION_CHOICES}
          value={d.choice}
          onChange={(e) => set({ choice: e.target.value as ActionChoice })}
        />
        {d.choice === "limit" && (
          <Input
            label="Speed limit"
            mono
            value={d.limit}
            error={err("value")}
            hint="Or a % of the measured line speed, e.g. 40%"
            onChange={(e) => set({ limit: e.target.value })}
          />
        )}
        {d.choice === "disable" && (
          <div className="gz-sc-field">
            <span className="az-field__label gz-sc-label">
              Servers to disable
            </span>
            <div
              className="gz-sc-days"
              role="group"
              aria-label="Servers to disable"
            >
              {servers.map((sv) => (
                <Checkbox
                  key={sv.id}
                  label={sv.name}
                  checked={d.servers.includes(sv.id)}
                  onChange={() =>
                    set({
                      servers: d.servers.includes(sv.id)
                        ? d.servers.filter((x) => x !== sv.id)
                        : [...d.servers, sv.id],
                    })
                  }
                />
              ))}
            </div>
            {servers.length === 0 && (
              <span className="gz-sc-hint">No servers are set up yet.</span>
            )}
            {err("servers") && (
              <span className="gz-sc-error">{err("servers")}</span>
            )}
            <span className="gz-sc-hint">
              Each goes back to how it was when the window ends.
            </span>
          </div>
        )}
        {d.choice !== "disable" && (
          <TagInput
            label="Only for categories"
            mono
            value={d.categories}
            suggestions={categories}
            onChange={(categories) => set({ categories })}
            hint={
              d.categories.length > 0
                ? "Applies to jobs of these categories only; other jobs are not held or limited by it"
                : "Empty applies to every job"
            }
          />
        )}
        {err("categories") && (
          <span className="gz-sc-error">{err("categories")}</span>
        )}
        {d.choice !== "disable" && (
          <Checkbox
            label="Let Force-priority jobs ignore this rule"
            checked={d.ignoreForce}
            onChange={(e) => set({ ignoreForce: e.target.checked })}
          />
        )}
      </form>
    </Drawer>
  );
}
