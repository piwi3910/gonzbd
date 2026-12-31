import type { JobState } from "../api/types.ts";
import { Badge } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { stateBadge } from "../queue/model.ts";

/** The states of a source (a server, an account, the torrent network, a remote source, a site). */
export type SourceState = "healthy" | "slow" | "down" | "idle" | "disabled";

/**
 * The closed set of states a pill can show: the thirteen job states, "seeding" (a torrent after it
 * finished) and the five source states. "Fetching metadata" and "at service" are stages, not states.
 */
export type PillState = JobState | "seeding" | SourceState;

export const SOURCE_STATES: SourceState[] = [
  "healthy",
  "slow",
  "down",
  "idle",
  "disabled",
];

export const isSourceState = (s: PillState): s is SourceState =>
  (SOURCE_STATES as string[]).includes(s);

interface Look {
  tone: string;
  icon?: string;
  dot?: boolean;
  label: string;
}

/** The look of a state: tone, icon and word. Colour means status only and the word is always there. */
export function pillLook(s: PillState): Look {
  switch (s) {
    case "seeding":
      return {
        tone: "good",
        icon: "arrow-up",
        label: t("shell.v2.state.seeding"),
      };
    case "healthy":
      return { tone: "good", dot: true, label: t("shell.v2.state.healthy") };
    case "slow":
      return { tone: "warn", dot: true, label: t("shell.v2.state.slow") };
    case "down":
      return { tone: "bad", dot: true, label: t("shell.v2.state.down") };
    case "idle":
      return { tone: "neutral", dot: true, label: t("shell.v2.state.idle") };
    case "disabled":
      return { tone: "outline", icon: "ban", label: t("common.disabled") };
    case "cancelled":
      return {
        tone: "outline",
        icon: "circle-slash",
        label: t("queue.state.cancelled"),
      };
    default:
      return stateBadge(s);
  }
}

/** One state as a badge. */
export function StatePill({ state }: { state: PillState }) {
  const l = pillLook(state);
  return (
    <span className="gz2-pill" data-state={state}>
      <Badge tone={l.tone} icon={l.icon} dot={l.dot}>
        {l.label}
      </Badge>
    </span>
  );
}
