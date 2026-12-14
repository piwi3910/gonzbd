import { useState } from "react";
import type { Status } from "../api/types.ts";
import { Button, Input, Modal, type MenuItem } from "../ds/index.ts";
import { formatSpeed } from "../format.ts";
import { parseLimit } from "../queue/order.ts";

const MIB = 1024 * 1024;

/** The fixed limits of the header menu, in MiB/s: the Queue page's presets. */
export const LIMIT_PRESETS = [25, 50, 100];

/** What a status update for the header's limit menu sets. */
export type LimitUpdate =
  Pick<Status, "bandwidth_limit"> | { bandwidth_percent: number };

/** The header badge text for the limit in force. */
export function limitLabel(s: Status): string {
  if (s.bandwidth_percent && s.bandwidth_percent > 0) {
    return s.bandwidth_limit > 0
      ? `Limit ${s.bandwidth_percent}% · ${formatSpeed(s.bandwidth_limit)}`
      : `Limit ${s.bandwidth_percent}%`;
  }
  return s.bandwidth_limit > 0
    ? `Limit ${formatSpeed(s.bandwidth_limit)}`
    : "No limit";
}

/** Menu items of the header's limit badge: none, the presets and a custom limit. */
export function limitMenuItems(
  s: Status,
  h: { set: (u: LimitUpdate) => void; custom: () => void },
): MenuItem[] {
  const pct = s.bandwidth_percent ?? 0;
  const current = (bytes: number) => pct === 0 && s.bandwidth_limit === bytes;
  return [
    { heading: "Download limit" },
    {
      label: "No limit",
      icon: current(0) ? "check" : "gauge",
      onSelect: () => h.set({ bandwidth_limit: 0 }),
    },
    ...LIMIT_PRESETS.map((m) => ({
      label: `${m} MiB/s`,
      icon: current(m * MIB) ? "check" : "gauge",
      onSelect: () => h.set({ bandwidth_limit: m * MIB }),
    })),
    { divider: true },
    { label: "Custom…", icon: "pencil", onSelect: h.custom },
  ];
}

/** Asks for a speed in MiB/s or a percent of the line speed and sets it as the limit. */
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
  const parsed = parseLimit(text);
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
      title="Custom download limit"
      description="A speed in MiB/s, for example 75, or a percentage of the measured line speed, for example 60%"
      onClose={onClose}
      width={420}
      actions={
        <>
          <Button variant="secondary" size="sm" onClick={onClose}>
            Cancel
          </Button>
          <Button size="sm" icon="gauge" disabled={!valid} onClick={submit}>
            Set limit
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
          label="Limit"
          placeholder="75 or 60%"
          value={text}
          error={
            text === "" || valid
              ? undefined
              : "Enter a speed above 0 in MiB/s, or a percentage from 1 to 100"
          }
          onChange={(e) => setText(e.target.value)}
        />
      </form>
    </Modal>
  );
}
