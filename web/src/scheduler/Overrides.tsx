import { useState } from "react";
import { Button, Input, SettingsRow, Switch } from "../ds/index.ts";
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
      setProblem(
        `"${text.trim()}" is not a size; use a number with MB, GB or TB, for example 50 GB`,
      );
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
          Overrides
        </h2>
      </div>
      <SettingsRow
        label="Vacation mode"
        description={
          vacation.enabled && vacation.until
            ? `Full speed day and night until the end of ${dayText(vacation.until)}`
            : "Full speed day and night until a date"
        }
      >
        <span className="gz-sc-ctl">
          {vacation.enabled && (
            <Input
              size="sm"
              mono
              type="date"
              aria-label="Vacation ends after"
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
            aria-label="Vacation mode"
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
        label="Pause when disk is below"
        description={
          disk.held && disk.reason ? (
            <span className="gz-warn">{disk.reason}</span>
          ) : (
            "Checked before each job starts"
          )
        }
      >
        <div className="gz-sc-size">
          <Input
            size="sm"
            mono
            aria-label="Free space threshold"
            placeholder="Off"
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
        label="Lower worker priority while you use the NAS"
        description={workerPriorityText(worker)}
      >
        <span className="gz-sc-ctl">
          <Button
            variant="ghost"
            size="sm"
            aria-label="Edit rule for worker priority"
            disabled={busy}
            onClick={() => setEditing(true)}
          >
            Edit rule
          </Button>
          <Switch
            aria-label="Lower worker priority"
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
