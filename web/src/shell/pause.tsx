import { useState } from "react";
import { Button, Input, Modal, type MenuItem } from "../ds/index.ts";
import { t, type MessageKey } from "../i18n/index.ts";

/** The timed pauses of the design's menu: label, minutes and the P-chord. */
const preset = (
  key: Extract<MessageKey, `shell.pause.${string}`>,
  minutes: number,
  kbd: string,
) => ({
  get label() {
    return t(key);
  },
  minutes,
  kbd,
});

export const PAUSE_PRESETS = [
  preset("shell.pause.minutes15", 15, "P 1"),
  preset("shell.pause.hour1", 60, "P 2"),
  preset("shell.pause.hours3", 180, "P 3"),
];

/** A year: the longest pause the API accepts. */
export const MAX_PAUSE_MINUTES = 365 * 24 * 60;

/** Menu items of "Pause all": until resumed, the presets and a custom length. */
export function pauseMenuItems(h: {
  pauseFor: (minutes: number) => void;
  custom: () => void;
}): MenuItem[] {
  return [
    { heading: t("shell.pause.heading") },
    {
      label: t("shell.pause.untilResumed"),
      icon: "pause",
      onSelect: () => h.pauseFor(0),
    },
    { divider: true },
    { heading: t("shell.pause.for") },
    ...PAUSE_PRESETS.map((p) => ({
      label: p.label,
      icon: "timer",
      kbd: p.kbd,
      onSelect: () => h.pauseFor(p.minutes),
    })),
    { label: t("shell.pause.custom"), icon: "clock", onSelect: h.custom },
  ];
}

/** Asks for a number of minutes and pauses downloads for that long. */
export function CustomPauseDialog({
  open,
  onClose,
  onPause,
}: {
  open: boolean;
  onClose: () => void;
  onPause: (minutes: number) => void;
}) {
  const [text, setText] = useState("30");
  const minutes = Number(text);
  const valid =
    Number.isInteger(minutes) && minutes >= 1 && minutes <= MAX_PAUSE_MINUTES;
  const submit = () => {
    if (!valid) return;
    onPause(minutes);
    onClose();
  };
  return (
    <Modal
      open={open}
      title={t("shell.pause.dialogTitle")}
      description={t("shell.pause.dialogDescription")}
      onClose={onClose}
      width={420}
      actions={
        <>
          <Button variant="secondary" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button size="sm" icon="pause" disabled={!valid} onClick={submit}>
            {t("common.pause")}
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
          label={t("shell.pause.minutes")}
          type="number"
          min={1}
          max={MAX_PAUSE_MINUTES}
          value={text}
          error={valid ? undefined : t("shell.pause.invalid")}
          onChange={(e) => setText(e.target.value)}
        />
      </form>
    </Modal>
  );
}
