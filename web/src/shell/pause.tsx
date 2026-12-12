import { useState } from "react";
import { Button, Input, Modal, type MenuItem } from "../ds/index.ts";

/** The timed pauses of the design's menu: label, minutes and the P-chord. */
export const PAUSE_PRESETS = [
  { label: "15 minutes", minutes: 15, kbd: "P 1" },
  { label: "1 hour", minutes: 60, kbd: "P 2" },
  { label: "3 hours", minutes: 180, kbd: "P 3" },
];

/** A year: the longest pause the API accepts. */
export const MAX_PAUSE_MINUTES = 365 * 24 * 60;

/** Menu items of "Pause all": until resumed, the presets and a custom length. */
export function pauseMenuItems(h: {
  pauseFor: (minutes: number) => void;
  custom: () => void;
}): MenuItem[] {
  return [
    { heading: "Pause" },
    { label: "Until resumed", icon: "pause", onSelect: () => h.pauseFor(0) },
    { divider: true },
    { heading: "For" },
    ...PAUSE_PRESETS.map((p) => ({
      label: p.label,
      icon: "timer",
      kbd: p.kbd,
      onSelect: () => h.pauseFor(p.minutes),
    })),
    { label: "Custom…", icon: "clock", onSelect: h.custom },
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
      title="Pause for a custom time"
      description="Downloads resume by themselves when the time is up"
      onClose={onClose}
      width={420}
      actions={
        <>
          <Button variant="secondary" size="sm" onClick={onClose}>
            Cancel
          </Button>
          <Button size="sm" icon="pause" disabled={!valid} onClick={submit}>
            Pause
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
          label="Minutes"
          type="number"
          min={1}
          max={MAX_PAUSE_MINUTES}
          value={text}
          error={valid ? undefined : "Enter a whole number of minutes"}
          onChange={(e) => setText(e.target.value)}
        />
      </form>
    </Modal>
  );
}
