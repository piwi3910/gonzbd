import { useState } from "react";
import { getSpeedMode, useSpeedMode } from "../format.ts";
import { t } from "../i18n/index.ts";
import { DEFAULT_UNIT, speedExample } from "../settings/units.ts";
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
  actionChoices,
  actionOf,
  choiceOf,
  dayPresets,
  days,
  daysOf,
  limitText,
  parsePercent,
  parseSpeed,
  presetOf,
  targetChoices,
  type ActionChoice,
  type DayPreset,
} from "./model.ts";
import type { ScheduleDay, ScheduleRule, ScheduleTarget } from "./types.ts";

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
  target: ScheduleTarget;
  limit: string;
  categories: string[];
  servers: string[];
  ignoreForce: boolean;
}

/** The limit a bandwidth rule sets; the protocol of a pause rule is not one (GONZBD-321). */
function limitTargetOf(r: ScheduleRule): ScheduleTarget {
  return r.action === "bandwidth"
    ? ((r.target as ScheduleTarget) ?? "global")
    : "global";
}

function draftOf(r: ScheduleRule): Draft {
  return {
    name: r.name,
    preset: presetOf(r.days),
    days: r.days,
    from: r.from,
    until: r.until,
    choice: choiceOf(r),
    target: limitTargetOf(r),
    limit:
      r.percent || r.value
        ? limitText(r.value, r.percent)
        : speedExample(getSpeedMode()),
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
  if (d.days.length === 0) errors.days = t("scheduler.editor.error.days");
  if (!CLOCK.test(d.from)) errors.from = t("scheduler.editor.error.from");
  const ends = d.choice !== "refresh"; // refreshing the lists happens at one time
  if (ends && d.until && !CLOCK.test(d.until))
    errors.until = t("scheduler.editor.error.until");
  else if (ends && d.until && d.until === d.from)
    errors.until = t("scheduler.editor.error.untilSame");
  let value = 0;
  let percent = 0;
  const own = d.target !== "global"; // the limit of one protocol is in bytes, never a percent
  if (d.choice === "limit") {
    const p = own ? null : parsePercent(d.limit);
    const v = p === null ? parseSpeed(d.limit) : null;
    if (p !== null) percent = p;
    else if (v === null || v <= 0)
      errors.value = t("scheduler.editor.error.limit", {
        unit: DEFAULT_UNIT[getSpeedMode()],
        example: getSpeedMode() === "bits" ? 300 : 40,
      });
    else value = v;
  }
  if (d.choice === "disable") {
    if (d.servers.length === 0)
      errors.servers = t("scheduler.editor.error.servers");
    if (!d.until) errors.until = t("scheduler.editor.error.disableUntil");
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
  delete rule.target;
  if (action === "bandwidth" && own) {
    rule.target = d.target;
    rule.categories = [];
  }
  if (
    (action === "pause" || action === "resume") &&
    base.target &&
    base.target !== "global"
  ) {
    // The protocol a rule pauses is set through the API (GONZBD-321); editing the rule keeps it.
    rule.target = base.target;
    rule.categories = [];
  }
  if (action === "alt_speed" || action === "pause_seeding") {
    rule.categories = [];
  }
  if (action === "bandwidth") {
    if (percent > 0) rule.percent = percent;
    else rule.value = value;
  }
  if (action === "disable_server") {
    rule.servers = d.servers;
    rule.categories = [];
  }
  if (action === "refresh_passwords") {
    // An event at one time: no end, no categories, nothing to ignore.
    rule.until = "";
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
  const mode = useSpeedMode();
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
      title={isNew ? t("scheduler.editor.new") : t("scheduler.editor.edit")}
      description={d.name || rule.name || undefined}
      width="100%"
      footer={
        <>
          <Button variant="ghost" size="sm" onClick={onCancel}>
            {t("common.cancel")}
          </Button>
          <Button size="sm" icon="check" onClick={submit} disabled={busy}>
            {t("scheduler.editor.save")}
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
          label={t("common.name")}
          value={d.name}
          error={err("name")}
          onChange={(e) => set({ name: e.target.value })}
        />
        <div className="gz-sc-field">
          <span className="az-field__label gz-sc-label">
            {t("scheduler.editor.days")}
          </span>
          <SegmentedControl
            options={dayPresets()}
            value={d.preset}
            onChange={pickPreset}
            block
            aria-label={t("scheduler.editor.days")}
          />
          {d.preset === "custom" && (
            <div
              className="gz-sc-days"
              role="group"
              aria-label={t("scheduler.editor.pickDays")}
            >
              {days().map((day) => (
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
            label={t("scheduler.editor.from")}
            mono
            value={d.from}
            error={err("from")}
            onChange={(e) => set({ from: e.target.value })}
          />
          {d.choice !== "refresh" && (
            <Input
              label={t("scheduler.editor.until")}
              mono
              value={d.until}
              placeholder={t("scheduler.editor.until.placeholder")}
              error={err("until")}
              hint={
                err("until")
                  ? undefined
                  : d.choice === "disable"
                    ? t("scheduler.editor.until.hintServer")
                    : t("scheduler.editor.until.hint")
              }
              onChange={(e) => set({ until: e.target.value })}
            />
          )}
        </div>
        <Select
          label={t("scheduler.editor.action")}
          options={actionChoices()}
          value={d.choice}
          onChange={(e) => set({ choice: e.target.value as ActionChoice })}
        />
        {(d.choice === "limit" || d.choice === "full") && (
          <Select
            label={t("scheduler.editor.target")}
            options={targetChoices()}
            value={d.target}
            onChange={(e) => set({ target: e.target.value as ScheduleTarget })}
          />
        )}
        {d.choice === "limit" && (
          <Input
            label={t("scheduler.editor.limit")}
            mono
            value={d.limit}
            error={err("value")}
            hint={
              d.target === "global"
                ? t("scheduler.editor.limit.hint")
                : t("scheduler.editor.limit.hintTarget", {
                    example: speedExample(mode),
                  })
            }
            onChange={(e) => set({ limit: e.target.value })}
          />
        )}
        {d.choice === "disable" && (
          <div className="gz-sc-field">
            <span className="az-field__label gz-sc-label">
              {t("scheduler.editor.servers")}
            </span>
            <div
              className="gz-sc-days"
              role="group"
              aria-label={t("scheduler.editor.servers")}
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
              <span className="gz-sc-hint">
                {t("scheduler.editor.servers.none")}
              </span>
            )}
            {err("servers") && (
              <span className="gz-sc-error">{err("servers")}</span>
            )}
            <span className="gz-sc-hint">
              {t("scheduler.editor.servers.hint")}
            </span>
          </div>
        )}
        {d.choice === "altspeed" && (
          <span className="gz-sc-hint">
            {t("scheduler.editor.altspeed.hint")}
          </span>
        )}
        {d.choice === "refresh" && (
          <span className="gz-sc-hint">
            {t("scheduler.editor.refresh.hint")}
          </span>
        )}
        {d.choice !== "disable" &&
          d.choice !== "refresh" &&
          d.choice !== "altspeed" &&
          d.choice !== "pauseseed" &&
          !(
            (d.choice === "limit" || d.choice === "full") &&
            d.target !== "global"
          ) && (
            <TagInput
              label={t("scheduler.editor.categories")}
              mono
              value={d.categories}
              suggestions={categories}
              onChange={(categories) => set({ categories })}
              hint={
                d.categories.length > 0
                  ? t("scheduler.editor.categories.hintSome")
                  : t("scheduler.editor.categories.hintAll")
              }
            />
          )}
        {err("categories") && (
          <span className="gz-sc-error">{err("categories")}</span>
        )}
        {d.choice !== "disable" &&
          d.choice !== "refresh" &&
          d.choice !== "altspeed" &&
          d.choice !== "pauseseed" && (
            <Checkbox
              label={t("scheduler.editor.ignoreForce")}
              checked={d.ignoreForce}
              onChange={(e) => set({ ignoreForce: e.target.checked })}
            />
          )}
      </form>
    </Drawer>
  );
}
