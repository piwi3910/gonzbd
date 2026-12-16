import { useState } from "react";
import { Button, Input, Modal, type MenuItem } from "../ds/index.ts";
import { formatSpeed, useSpeedMode } from "../format.ts";
import { t } from "../i18n/index.ts";
import { limitPresets } from "../shell/limit.tsx";
import { DEFAULT_UNIT } from "../settings/units.ts";
import { parseLimit } from "./order.ts";

/** What the queue row and the job page say about a job's own limit; "" when it has none. */
export const jobLimitText = (bps: number | undefined) =>
  bps && bps > 0
    ? t("queue.jobLimit.limitedTo", { speed: formatSpeed(bps) })
    : "";

/**
 * Menu items of one job's speed limit: none, the presets of the header limit
 * menu and a value of its own. They are the same presets, so a user knows the
 * choices from the header.
 */
export function jobLimitItems(
  current: number | undefined,
  h: { set: (bytes: number) => void; custom: () => void },
): MenuItem[] {
  const now = current ?? 0;
  return [
    { heading: t("queue.jobLimit.heading") },
    {
      label: t("queue.jobLimit.none"),
      icon: now === 0 ? "check" : "gauge",
      onSelect: () => h.set(0),
    },
    ...limitPresets().map((p) => ({
      label: p.label,
      icon: now === p.bytes ? "check" : "gauge",
      onSelect: () => h.set(p.bytes),
    })),
    { label: t("queue.jobLimit.custom"), icon: "pencil", onSelect: h.custom },
  ];
}

/** Asks for a speed in the chosen unit and sets it as the limit of one job. */
export function JobLimitDialog({
  name,
  onClose,
  onSet,
}: {
  name: string;
  onClose: () => void;
  onSet: (bytes: number) => void;
}) {
  const [text, setText] = useState("");
  const mode = useSpeedMode();
  const unit = DEFAULT_UNIT[mode];
  const example = mode === "bits" ? "100" : "10";
  const parsed = parseLimit(text, mode);
  // A share of the line speed has no meaning for one job: only a speed counts.
  const bytes =
    parsed && "bytes" in parsed && parsed.bytes > 0 ? parsed.bytes : null;
  const submit = () => {
    if (bytes === null) return;
    onSet(bytes);
    onClose();
  };
  return (
    <Modal
      title={t("queue.jobLimit.dialogTitle")}
      description={t("queue.jobLimit.dialogDescription", { name, unit })}
      onClose={onClose}
      width={420}
      actions={
        <>
          <Button variant="secondary" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button
            size="sm"
            icon="gauge"
            disabled={bytes === null}
            onClick={submit}
          >
            {t("queue.jobLimit.set")}
          </Button>
        </>
      }
    >
      <form
        onSubmit={(e) => {
          e.preventDefault();
          submit();
        }}
      >
        <Input
          label={t("queue.jobLimit.label")}
          placeholder={t("queue.jobLimit.placeholder", { example })}
          value={text}
          error={
            text === "" || bytes !== null
              ? undefined
              : t("queue.jobLimit.invalid", { unit })
          }
          onChange={(e) => setText(e.target.value)}
        />
      </form>
    </Modal>
  );
}
