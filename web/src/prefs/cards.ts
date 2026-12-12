import type { CardPlacement, CardWidth } from "./prefs.tsx";

/** The dashboard cards that exist: how the customize screen names them and where they go by default. */
export interface CardDef {
  id: string;
  label: string;
  /** The line under the name in the "Add cards" list. */
  sub: string;
  icon: string;
  width: CardWidth;
}

export const CARD_DEFS: CardDef[] = [
  {
    id: "speed",
    label: "Download speed",
    sub: "Decoded speed and trend",
    icon: "arrow-down",
    width: "s",
  },
  {
    id: "remaining",
    label: "Remaining and ETA",
    sub: "Bytes left and the ETA",
    icon: "hourglass",
    width: "s",
  },
  {
    id: "connections",
    label: "Connections",
    sub: "In use against the ceiling",
    icon: "network",
    width: "s",
  },
  {
    id: "throughput",
    label: "Throughput chart",
    sub: "Network and decoded speed",
    icon: "chart-line",
    width: "m",
  },
  {
    id: "servers",
    label: "Servers",
    sub: "Speed, connections and quota",
    icon: "server",
    width: "s",
  },
  {
    id: "queue",
    label: "Queue",
    sub: "Jobs in the queue",
    icon: "download",
    width: "l",
  },
  {
    id: "postprocessing",
    label: "Post-processing",
    sub: "Verify, repair and extract",
    icon: "wrench",
    width: "s",
  },
  {
    id: "recent",
    label: "Recently finished",
    sub: "The last five jobs",
    icon: "history",
    width: "s",
  },
  {
    id: "storage",
    label: "Storage forecast",
    sub: "Free space on the volumes",
    icon: "hard-drive",
    width: "s",
  },
  {
    id: "schedule",
    label: "Schedule now",
    sub: "Active rule and next change",
    icon: "calendar-clock",
    width: "s",
  },
  {
    id: "categories",
    label: "Today by category",
    sub: "Bytes and jobs",
    icon: "chart-column",
    width: "s",
  },
  {
    id: "activity",
    label: "Activity",
    sub: "Last 5 events",
    icon: "scroll-text",
    width: "s",
  },
  {
    id: "bottleneck",
    label: "Bottleneck",
    sub: "Diagnostics verdict",
    icon: "gauge",
    width: "s",
  },
  {
    id: "quota",
    label: "Block quota",
    sub: "Days left and cost",
    icon: "layers",
    width: "s",
  },
  {
    id: "running",
    label: "Post-processing running",
    sub: "Jobs in verify, repair, extract",
    icon: "wrench",
    width: "s",
  },
  {
    id: "completed",
    label: "Completed today",
    sub: "Jobs and bytes against yesterday",
    icon: "circle-check",
    width: "s",
  },
  {
    id: "health",
    label: "Article health",
    sub: "Share of articles found",
    icon: "shield-check",
    width: "s",
  },
];

export const cardDef = (id: string): CardDef | undefined =>
  CARD_DEFS.find((c) => c.id === id);

/** The cards a layout does not hold, in catalogue order: what "Add cards" offers. */
export const availableCards = (cards: CardPlacement[]): CardDef[] =>
  CARD_DEFS.filter((d) => !cards.some((c) => c.id === d.id));

/** Layout cards that the catalogue knows; anything else (a card of a newer version) is dropped. */
export const knownCards = (cards: CardPlacement[]): CardPlacement[] =>
  cards.filter((c) => cardDef(c.id));

export const SPAN: Record<CardWidth, number> = { s: 2, m: 4, l: 6 };

/** Moves the card at index from to index to. */
export function move<T>(list: T[], from: number, to: number): T[] {
  if (
    from === to ||
    from < 0 ||
    to < 0 ||
    from >= list.length ||
    to >= list.length
  )
    return list;
  const next = [...list];
  const [item] = next.splice(from, 1);
  next.splice(to, 0, item!);
  return next;
}
