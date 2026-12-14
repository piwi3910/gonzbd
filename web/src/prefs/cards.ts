import { t, type MessageKey } from "../i18n/index.ts";

type CardKey = Extract<MessageKey, `prefs.cards.${string}`>;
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

/** A card definition whose label and sub line are looked up when read, so they follow the language. */
function card(
  id: string,
  label: CardKey,
  sub: CardKey,
  icon: string,
  width: CardWidth,
): CardDef {
  return {
    id,
    icon,
    width,
    get label() {
      return t(label);
    },
    get sub() {
      return t(sub);
    },
  };
}

export const CARD_DEFS: CardDef[] = [
  card(
    "speed",
    "prefs.cards.speed.label",
    "prefs.cards.speed.sub",
    "arrow-down",
    "s",
  ),
  card(
    "remaining",
    "prefs.cards.remaining.label",
    "prefs.cards.remaining.sub",
    "hourglass",
    "s",
  ),
  card(
    "connections",
    "prefs.cards.connections.label",
    "prefs.cards.connections.sub",
    "network",
    "s",
  ),
  card(
    "throughput",
    "prefs.cards.throughput.label",
    "prefs.cards.throughput.sub",
    "chart-line",
    "m",
  ),
  card(
    "servers",
    "prefs.cards.servers.label",
    "prefs.cards.servers.sub",
    "server",
    "s",
  ),
  card(
    "queue",
    "prefs.cards.queue.label",
    "prefs.cards.queue.sub",
    "download",
    "l",
  ),
  card(
    "postprocessing",
    "prefs.cards.postprocessing.label",
    "prefs.cards.postprocessing.sub",
    "wrench",
    "s",
  ),
  card(
    "recent",
    "prefs.cards.recent.label",
    "prefs.cards.recent.sub",
    "history",
    "s",
  ),
  card(
    "storage",
    "prefs.cards.storage.label",
    "prefs.cards.storage.sub",
    "hard-drive",
    "s",
  ),
  card(
    "schedule",
    "prefs.cards.schedule.label",
    "prefs.cards.schedule.sub",
    "calendar-clock",
    "s",
  ),
  card(
    "categories",
    "prefs.cards.categories.label",
    "prefs.cards.categories.sub",
    "chart-column",
    "s",
  ),
  card(
    "activity",
    "prefs.cards.activity.label",
    "prefs.cards.activity.sub",
    "scroll-text",
    "s",
  ),
  card(
    "bottleneck",
    "prefs.cards.bottleneck.label",
    "prefs.cards.bottleneck.sub",
    "gauge",
    "s",
  ),
  card(
    "quota",
    "prefs.cards.quota.label",
    "prefs.cards.quota.sub",
    "layers",
    "s",
  ),
  card(
    "running",
    "prefs.cards.running.label",
    "prefs.cards.running.sub",
    "wrench",
    "s",
  ),
  card(
    "completed",
    "prefs.cards.completed.label",
    "prefs.cards.completed.sub",
    "circle-check",
    "s",
  ),
  card(
    "health",
    "prefs.cards.health.label",
    "prefs.cards.health.sub",
    "shield-check",
    "s",
  ),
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
