import { useEffect, useState } from "react";
import type { Retention as RetentionLimits } from "../api/types.ts";
import {
  Input,
  Select,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { fetchRetention, saveRetention } from "./actions.ts";

const DAYS = [
  { value: "30", label: "30 days" },
  { value: "90", label: "90 days" },
  { value: "365", label: "1 year" },
  { value: "0", label: "Forever" },
];

const message = (e: unknown) =>
  e instanceof Error ? e.message : "Something went wrong";

/** How long and how many finished jobs history keeps. Changes apply as they are made. */
export function Retention() {
  const [limits, setLimits] = useState<RetentionLimits | null>(null);
  const [count, setCount] = useState("");
  const [note, setNote] = useState("");
  const [err, setErr] = useState("");

  useEffect(() => {
    fetchRetention().then(
      (r) => {
        setLimits(r);
        setCount(String(r.history_retention_count));
      },
      () => undefined, // an older server has no retention settings; hide the card
    );
  }, []);
  if (!limits) return null;

  async function save(next: RetentionLimits) {
    setNote("");
    setErr("");
    try {
      setLimits(await saveRetention(next));
      setNote("Retention saved.");
    } catch (e) {
      setErr(message(e));
    }
  }

  const days = String(limits.history_retention_days);
  const options = DAYS.some((o) => o.value === days)
    ? DAYS
    : [...DAYS, { value: days, label: `${days} days` }];

  function commitCount() {
    const n = Number(count);
    if (!limits) return;
    if (!/^\d+$/.test(count.trim()) || !Number.isInteger(n)) {
      setErr("Enter a whole number, 0 or more.");
      return;
    }
    if (n !== limits.history_retention_count)
      void save({ ...limits, history_retention_count: n });
  }

  return (
    <SettingsSection
      title="Retention"
      description="History rows are removed; files on disk are not."
    >
      <SettingsRow
        label="Keep history for"
        description="Older rows are pruned nightly"
      >
        <div style={{ width: 140 }}>
          <Select
            size="sm"
            options={options}
            value={days}
            aria-label="Keep history for"
            onChange={(e) =>
              void save({
                ...limits,
                history_retention_days: Number(e.target.value),
              })
            }
          />
        </div>
      </SettingsRow>
      <SettingsRow
        label="Keep at most"
        description="Whichever limit is hit first; 0 keeps every row"
      >
        <div style={{ width: 140 }}>
          <Input
            size="sm"
            mono
            inputMode="numeric"
            value={count}
            aria-label="Maximum rows"
            error={err || undefined}
            onChange={(e) => setCount(e.target.value)}
            onBlur={commitCount}
            onKeyDown={(e) => {
              if (e.key === "Enter") commitCount();
            }}
          />
        </div>
      </SettingsRow>
      <SettingsRow label="Keep failed jobs until handled">
        <Switch
          aria-label="Keep failed jobs until handled"
          checked={limits.history_keep_failed ?? false}
          onChange={(e) =>
            void save({ ...limits, history_keep_failed: e.target.checked })
          }
        />
      </SettingsRow>
      {note && (
        <p
          role="status"
          className="gz-drawer-note"
          style={{ padding: "0 20px 14px" }}
        >
          {note}
        </p>
      )}
    </SettingsSection>
  );
}
