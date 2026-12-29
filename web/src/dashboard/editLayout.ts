import { CARD_DEFS, cardDef, type CardDef } from "../prefs/cards.ts";
import type { CardPlacement, CardWidth } from "../prefs/prefs.tsx";
import { sectionOfCard } from "./sections.ts";

/**
 * The pure part of the dashboard's edit mode: the layout is a flat list of placements, and a card
 * only moves among the cards of its own grid (the protocol-neutral cards, or the section of one
 * protocol), so every function here works on the visible cards of one group.
 */

/** The grid a card sits in: "neutral" or the id of its protocol section. */
export const groupOf = (id: string): string =>
  sectionOfCard(id)?.id ?? "neutral";

/** The ids of the visible cards of a group, in layout order. */
export const visibleIds = (cards: CardPlacement[], group: string): string[] =>
  cards.filter((c) => !c.hidden && groupOf(c.id) === group).map((c) => c.id);

/**
 * Moves a card to the place of another visible card of its group. The other cards of the group
 * keep their order; cards of other groups and hidden cards keep their slots.
 */
export function reorderWithin(
  cards: CardPlacement[],
  id: string,
  toId: string,
): CardPlacement[] {
  const group = groupOf(id);
  if (id === toId || groupOf(toId) !== group) return cards;
  const ids = visibleIds(cards, group);
  const from = ids.indexOf(id);
  const to = ids.indexOf(toId);
  if (from < 0 || to < 0) return cards;
  const order = [...ids];
  order.splice(to, 0, order.splice(from, 1)[0]!);
  const byId = new Map(cards.map((c) => [c.id, c]));
  let next = 0;
  return cards.map((c) =>
    !c.hidden && groupOf(c.id) === group ? byId.get(order[next++]!)! : c,
  );
}

/** Moves a card one place earlier (-1) or later (+1) among the visible cards of its group. */
export function step(
  cards: CardPlacement[],
  id: string,
  delta: -1 | 1,
): { cards: CardPlacement[]; position: number; total: number } | null {
  const ids = visibleIds(cards, groupOf(id));
  const from = ids.indexOf(id);
  const to = from + delta;
  if (from < 0 || to < 0 || to >= ids.length) return null;
  return {
    cards: reorderWithin(cards, id, ids[to]!),
    position: to + 1,
    total: ids.length,
  };
}

export const setWidth = (
  cards: CardPlacement[],
  id: string,
  width: CardWidth,
): CardPlacement[] => cards.map((c) => (c.id === id ? { ...c, width } : c));

/** Hides a card: it leaves the grid and the Add card list offers it. */
export const hideCard = (cards: CardPlacement[], id: string): CardPlacement[] =>
  cards.map((c) => (c.id === id ? { ...c, hidden: true } : c));

/** The cards that exist but are not on the dashboard: absent from the layout, or hidden. */
export const hiddenCards = (cards: CardPlacement[]): CardDef[] =>
  CARD_DEFS.filter((d) => {
    const c = cards.find((p) => p.id === d.id);
    return !c || c.hidden;
  });

/** Puts a card on the dashboard, after the last card of its group; a hidden card keeps its width. */
export function showCard(cards: CardPlacement[], id: string): CardPlacement[] {
  const def = cardDef(id);
  if (!def) return cards;
  const had = cards.find((c) => c.id === id);
  const placed: CardPlacement = {
    id,
    width: had?.width ?? def.width,
    hidden: false,
  };
  const rest = cards.filter((c) => c.id !== id);
  const group = groupOf(id);
  let last = -1;
  rest.forEach((c, i) => {
    if (groupOf(c.id) === group && !c.hidden) last = i;
  });
  const at = last < 0 ? rest.length : last + 1;
  return [...rest.slice(0, at), placed, ...rest.slice(at)];
}
