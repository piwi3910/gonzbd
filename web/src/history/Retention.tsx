import { useEffect, useState } from "react";
import type { Retention as RetentionLimits } from "../api/types.ts";
import {
  Input,
  Select,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { fetchRetention, saveRetention } from "./actions.ts";

const days = (count: number) => t("history.retention.days", { count });

const DAYS = () => [
  { value: "30", label: days(30) },
  { value: "90", label: days(90) },
  { value: "365", label: t("history.retention.year") },
  { value: "0", label: t("history.retention.forever") },
];

const ARCHIVE_DAYS = () => [
  { value: "0", label: t("history.retention.never") },
  { value: "30", label: days(30) },
  { value: "90", label: days(90) },
  { value: "365", label: t("history.retention.year") },
];

const message = (e: unknown) =>
  e instanceof Error ? e.message : t("common.somethingWentWrong");

/** How long and how many finished jobs history keeps. Changes apply as they are made. */
export function Retention({
  onChange,
}: {
  /** Tells the page the limits as loaded and as saved. */
  onChange?: (r: RetentionLimits) => void;
}) {
  const [limits, setLimits] = useState<RetentionLimits | null>(null);
  const [count, setCount] = useState("");
  const [note, setNote] = useState("");
  const [err, setErr] = useState("");

  useEffect(() => {
    fetchRetention().then(
      (r) => {
        setLimits(r);
        onChange?.(r);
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
      const saved = await saveRetention(next);
      setLimits(saved);
      onChange?.(saved);
      setNote(t("history.retention.saved"));
    } catch (e) {
      setErr(message(e));
    }
  }

  const keepDays = String(limits.history_retention_days);
  const archiveDays = String(limits.history_archive_days ?? 0);
  const archiveChoices = ARCHIVE_DAYS();
  const archiveOptions = archiveChoices.some((o) => o.value === archiveDays)
    ? archiveChoices
    : [
        ...archiveChoices,
        { value: archiveDays, label: days(Number(archiveDays)) },
      ];
  const keepChoices = DAYS();
  const options = keepChoices.some((o) => o.value === keepDays)
    ? keepChoices
    : [...keepChoices, { value: keepDays, label: days(Number(keepDays)) }];

  function commitCount() {
    const n = Number(count);
    if (!limits) return;
    if (!/^\d+$/.test(count.trim()) || !Number.isInteger(n)) {
      setErr(t("history.retention.enterWhole"));
      return;
    }
    if (n !== limits.history_retention_count)
      void save({ ...limits, history_retention_count: n });
  }

  return (
    <SettingsSection
      title={t("history.retention.title")}
      description={t("history.retention.description")}
    >
      <SettingsRow
        label={t("history.retention.keepFor")}
        description={t("history.retention.keepFor.hint")}
      >
        <div style={{ width: 140 }}>
          <Select
            size="sm"
            options={options}
            value={keepDays}
            aria-label={t("history.retention.keepFor")}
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
        label={t("history.retention.keepAtMost")}
        description={t("history.retention.keepAtMost.hint")}
      >
        <div style={{ width: 140 }}>
          <Input
            size="sm"
            mono
            inputMode="numeric"
            value={count}
            aria-label={t("history.retention.maxRows.aria")}
            error={err || undefined}
            onChange={(e) => setCount(e.target.value)}
            onBlur={commitCount}
            onKeyDown={(e) => {
              if (e.key === "Enter") commitCount();
            }}
          />
        </div>
      </SettingsRow>
      <SettingsRow
        label={t("history.retention.archiveAfter")}
        description={t("history.retention.archiveAfter.hint")}
      >
        <div style={{ width: 140 }}>
          <Select
            size="sm"
            options={archiveOptions}
            value={archiveDays}
            aria-label={t("history.retention.archiveAfter")}
            onChange={(e) =>
              void save({
                ...limits,
                history_archive_days: Number(e.target.value),
              })
            }
          />
        </div>
      </SettingsRow>
      <SettingsRow
        label={t("history.retention.keepDeleted")}
        description={t("history.retention.keepDeleted.hint")}
      >
        <Switch
          aria-label={t("history.retention.keepDeleted")}
          checked={limits.history_keep_deleted ?? true}
          onChange={(e) =>
            void save({ ...limits, history_keep_deleted: e.target.checked })
          }
        />
      </SettingsRow>
      <SettingsRow label={t("history.retention.keepFailed")}>
        <Switch
          aria-label={t("history.retention.keepFailed")}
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
