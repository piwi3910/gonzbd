import { useState } from "react";
import type { Status } from "../api/types.ts";
import { Button, Input, Modal, type MenuItem } from "../ds/index.ts";
import { formatSpeed, getSpeedMode, useSpeedMode } from "../format.ts";
import { t } from "../i18n/index.ts";
import {
  DEFAULT_UNIT,
  defaultFactor,
  type SpeedMode,
} from "../settings/units.ts";
import { parseLimit } from "../queue/order.ts";

/** The fixed limits of the header menu and the Queue page, as numbers of the mode's unit (MiB/s or Mbit/s). */
export const LIMIT_PRESETS: Record<SpeedMode, number[]> = {
  bytes: [25, 50, 100],
  bits: [100, 250, 500, 1000],
};

/** The presets of a mode with their label and bytes per second. */
export function limitPresets(mode: SpeedMode = getSpeedMode()) {
  return LIMIT_PRESETS[mode].map((n) => ({
    amount: n,
    label: `${n} ${DEFAULT_UNIT[mode]}`,
    bytes: Math.round(n * defaultFactor(mode)),
  }));
}

/** What a status update for the header's limit menu sets. */
export type LimitUpdate =
  Pick<Status, "bandwidth_limit"> | { bandwidth_percent: number };

/** The header badge text for the limit in force. */
export function limitLabel(s: Status): string {
  if (s.bandwidth_percent && s.bandwidth_percent > 0) {
    return s.bandwidth_limit > 0
      ? t("shell.limit.percentAndSpeed", {
          percent: s.bandwidth_percent,
          speed: formatSpeed(s.bandwidth_limit),
        })
      : t("shell.limit.percent", { percent: s.bandwidth_percent });
  }
  return s.bandwidth_limit > 0
    ? t("shell.limit.speed", { speed: formatSpeed(s.bandwidth_limit) })
    : t("shell.limit.none");
}

/** Menu items of the header's limit badge: none, the presets and a custom limit. */
export function limitMenuItems(
  s: Status,
  h: { set: (u: LimitUpdate) => void; custom: () => void },
): MenuItem[] {
  const pct = s.bandwidth_percent ?? 0;
  const current = (bytes: number) => pct === 0 && s.bandwidth_limit === bytes;
  return [
    { heading: t("shell.limit.heading") },
    {
      label: t("shell.limit.none"),
      icon: current(0) ? "check" : "gauge",
      onSelect: () => h.set({ bandwidth_limit: 0 }),
    },
    ...limitPresets().map((p) => ({
      label: p.label,
      icon: current(p.bytes) ? "check" : "gauge",
      onSelect: () => h.set({ bandwidth_limit: p.bytes }),
    })),
    { divider: true },
    { label: t("shell.limit.custom"), icon: "pencil", onSelect: h.custom },
  ];
}

/** Asks for a speed in the chosen unit (MiB/s or Mbit/s) or a percent of the line speed and sets it as the limit. */
export function CustomLimitDialog({
  open,
  onClose,
  onSet,
}: {
  open: boolean;
  onClose: () => void;
  onSet: (u: LimitUpdate) => void;
}) {
  const [text, setText] = useState("");
  const mode = useSpeedMode();
  const unit = DEFAULT_UNIT[mode];
  const example = mode === "bits" ? "300" : "75";
  const parsed = parseLimit(text, mode);
  const valid = parsed !== null && ("percent" in parsed || parsed.bytes > 0);
  const submit = () => {
    if (!parsed || !valid) return;
    onSet(
      "percent" in parsed
        ? { bandwidth_percent: parsed.percent }
        : { bandwidth_limit: parsed.bytes },
    );
    onClose();
  };
  return (
    <Modal
      open={open}
      title={t("shell.limit.dialogTitle")}
      description={t("shell.limit.dialogDescription", { unit, example })}
      onClose={onClose}
      width={420}
      actions={
        <>
          <Button variant="secondary" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button size="sm" icon="gauge" disabled={!valid} onClick={submit}>
            {t("shell.limit.set")}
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
          label={t("shell.limit.label")}
          placeholder={t("shell.limit.placeholder", { example })}
          value={text}
          error={
            text === "" || valid
              ? undefined
              : t("shell.limit.invalid", { unit })
          }
          onChange={(e) => setText(e.target.value)}
        />
      </form>
    </Modal>
  );
}
