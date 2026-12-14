import { useState } from "react";
import { Button, Input, SettingsRow, Switch } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import {
  dateIn,
  dayText,
  parseSize,
  sizeText,
  workerPriorityText,
} from "./model.ts";
import type { ScheduleOverrides } from "./types.ts";
import { WorkerPriorityDialog } from "./WorkerPriorityDialog.tsx";

/** Days a freshly switched-on vacation lasts until the date is changed. */
const DEFAULT_DAYS = 7;

interface Props {
  overrides: ScheduleOverrides;
  /** The schedule's time zone: vacation dates are days in it. */
  timezone: string;
  busy: boolean;
  /** Stores the overrides; resolves with the server's complaint, or "" when it was stored. */
  onSave: (next: ScheduleOverrides) => Promise<string>;
}

/**
 * The Overrides section of the Scheduler page: vacation mode, the free-space
 * threshold below which no new job starts, and the worker-priority window.
 * Each change is stored at once.
 */
export function Overrides({ overrides, timezone, busy, onSave }: Props) {
  const [size, setSize] = useState<string | null>(null);
  const [problem, setProblem] = useState("");
  const [editing, setEditing] = useState(false);
  const { vacation, low_disk: disk, worker_priority: worker } = overrides;
  const today = dateIn(timezone);

  async function save(next: ScheduleOverrides) {
    setProblem(await onSave(next));
  }

  async function threshold(text: string) {
    const bytes = parseSize(text);
    setSize(null);
    if (bytes === null) {
      setProblem(t("scheduler.overrides.error.size", { text: text.trim() }));
      return;
    }
    if (bytes === disk.min_free_bytes) {
      setProblem("");
      return;
    }
    await save({ ...overrides, low_disk: { ...disk, min_free_bytes: bytes } });
  }

  return (
    <section className="az-card gz-sc-overrides" aria-labelledby="sc-overrides">
      <div className="gz-sc-head">
        <h2 id="sc-overrides" className="gz-sc-title">
          {t("scheduler.overrides.title")}
        </h2>
      </div>
      <SettingsRow
        label={t("scheduler.overrides.vacation")}
        description={
          vacation.enabled && vacation.until
            ? t("scheduler.overrides.vacation.until", {
                day: dayText(vacation.until),
              })
            : t("scheduler.overrides.vacation.hint")
        }
      >
        <span className="gz-sc-ctl">
          {vacation.enabled && (
            <Input
              size="sm"
              mono
              type="date"
              aria-label={t("scheduler.overrides.vacation.ends")}
              min={today}
              value={vacation.until}
              disabled={busy}
              onChange={(e) => {
                if (e.target.value)
                  void save({
                    ...overrides,
                    vacation: { ...vacation, until: e.target.value },
                  });
              }}
            />
          )}
          <Switch
            aria-label={t("scheduler.overrides.vacation")}
            checked={vacation.enabled}
            disabled={busy}
            onChange={(e) =>
              void save({
                ...overrides,
                vacation: {
                  enabled: e.target.checked,
                  until: e.target.checked
                    ? vacation.until || dateIn(timezone, DEFAULT_DAYS)
                    : "",
                },
              })
            }
          />
        </span>
      </SettingsRow>
      <SettingsRow
        label={t("scheduler.overrides.disk")}
        description={
          disk.held && disk.reason ? (
            <span className="gz-warn">{disk.reason}</span>
          ) : (
            t("scheduler.overrides.disk.hint")
          )
        }
      >
        <div className="gz-sc-size">
          <Input
            size="sm"
            mono
            aria-label={t("scheduler.overrides.disk.aria")}
            placeholder={t("common.off")}
            value={size ?? sizeText(disk.min_free_bytes)}
            disabled={busy}
            onChange={(e) => setSize(e.target.value)}
            onBlur={(e) => {
              if (size !== null) void threshold(e.target.value);
            }}
            onKeyDown={(e) => {
              if (e.key === "Enter") void threshold(e.currentTarget.value);
            }}
          />
        </div>
      </SettingsRow>
      <SettingsRow
        label={t("scheduler.overrides.worker")}
        description={workerPriorityText(worker)}
      >
        <span className="gz-sc-ctl">
          <Button
            variant="ghost"
            size="sm"
            aria-label={t("scheduler.overrides.worker.edit.aria")}
            disabled={busy}
            onClick={() => setEditing(true)}
          >
            {t("scheduler.overrides.worker.edit")}
          </Button>
          <Switch
            aria-label={t("scheduler.overrides.worker.switch")}
            checked={worker.enabled}
            disabled={busy}
            onChange={(e) =>
              void save({
                ...overrides,
                worker_priority: { ...worker, enabled: e.target.checked },
              })
            }
          />
        </span>
      </SettingsRow>
      {editing && (
        <WorkerPriorityDialog
          worker={worker}
          busy={busy}
          onClose={() => setEditing(false)}
          onSave={async (next) => {
            const said = await onSave({
              ...overrides,
              worker_priority: { ...worker, ...next },
            });
            if (!said) setProblem("");
            return said;
          }}
        />
      )}
      {problem && (
        <span className="gz-sc-error" role="alert">
          {problem}
        </span>
      )}
    </section>
  );
}
