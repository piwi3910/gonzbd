import { useState } from "react";
import type { Status } from "../api/types.ts";
import { Button, Input, Modal, type MenuItem } from "../ds/index.ts";
import { t, type PlainKey } from "../i18n/index.ts";
import { protocolName } from "../statistics/model.ts";

/** The timed pauses of the design's menu: label, minutes and the P-chord. */
const preset = (
  key: Extract<PlainKey, `shell.pause.${string}`>,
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

export type PausableProtocol = NonNullable<Status["paused_protocols"]>[number];

/**
 * What the pause menu offers besides pausing everything (PUT /api/v1/status): each protocol in use
 * (and any that is paused now, so it can be resumed) and the seeding.
 */
export interface ProtocolPause {
  /** The protocols the menu lists, in order. */
  protocols: PausableProtocol[];
  /** The protocols paused one by one now. */
  paused: PausableProtocol[];
  seedingPaused: boolean;
  /** Whether uploading exists at all (BitTorrent is in use). */
  seeding: boolean;
  toggleProtocol: (p: PausableProtocol) => void;
  toggleSeeding: () => void;
}

/** Menu items of "Pause all": until resumed, the presets and a custom length, then protocols and seeding. */
export function pauseMenuItems(h: {
  pauseFor: (minutes: number) => void;
  custom: () => void;
  protocols?: ProtocolPause;
}): MenuItem[] {
  const pp = h.protocols;
  const more: MenuItem[] = [];
  if (pp && (pp.protocols.length > 0 || pp.seeding)) {
    more.push({ divider: true }, { heading: t("shell.pause.protocols") });
    for (const p of pp.protocols) {
      const off = pp.paused.includes(p);
      more.push({
        label: t(
          off ? "shell.pause.resumeProtocol" : "shell.pause.pauseProtocol",
          {
            name: protocolName(p),
          },
        ),
        icon: off ? "play" : "pause",
        kbd: p === "torrent" ? "Shift P" : undefined,
        onSelect: () => pp.toggleProtocol(p),
      });
    }
    if (pp.seeding)
      more.push({
        label: t(
          pp.seedingPaused
            ? "shell.pause.resumeSeeding"
            : "shell.pause.pauseSeeding",
        ),
        icon: pp.seedingPaused ? "play" : "arrow-up",
        onSelect: pp.toggleSeeding,
      });
  }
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
    ...more,
  ];
}

/** The protocols of the pause menu, from the state of each protocol in use (the health summary). */
export function usedProtocols(
  h: {
    usenet?: unknown;
    bittorrent?: unknown;
    debrid?: unknown;
    remote_sources?: unknown;
    web_sites?: unknown;
  } | null,
  paused: PausableProtocol[] = [],
): PausableProtocol[] {
  const out: PausableProtocol[] = [];
  if (h?.usenet) out.push("nzb");
  if (h?.bittorrent) out.push("torrent");
  if (h?.debrid) out.push("debrid");
  if (h?.remote_sources) out.push("remote");
  if (h?.web_sites) out.push("http");
  // A protocol paused but no longer in use stays in the list, so it can be resumed.
  for (const p of paused) if (!out.includes(p)) out.push(p);
  return out;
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
