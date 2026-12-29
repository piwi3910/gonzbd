import { describe, expect, it } from "vitest";
import type { CardPlacement } from "../prefs/prefs.tsx";
import {
  groupOf,
  hiddenCards,
  hideCard,
  reorderWithin,
  setWidth,
  showCard,
  step,
  visibleIds,
} from "./editLayout.ts";

const p = (id: string, hidden = false, width: "s" | "m" | "l" = "s") =>
  ({ id, width, hidden }) as CardPlacement;
const ids = (l: CardPlacement[]) => l.map((c) => c.id);

describe("edit layout", () => {
  const layout = [
    p("speed"),
    p("remaining"),
    p("connections"),
    p("queue", false, "l"),
    p("servers"),
    p("torrent-peers"),
    p("throughput", true, "m"),
    p("recent"),
  ];

  it("sorts the cards into the neutral grid and the grid of their section", () => {
    expect(groupOf("speed")).toBe("neutral");
    expect(groupOf("connections")).toBe("usenet");
    expect(groupOf("torrent-peers")).toBe("torrent");
    expect(visibleIds(layout, "usenet")).toEqual(["connections", "servers"]);
  });

  it("moves a card to the place of another and keeps hidden cards and other grids in their slots", () => {
    const next = reorderWithin(layout, "recent", "speed");
    // The neutral cards fill slots 0, 1, 3 and 7; the rest stays where it was.
    expect(ids(next)).toEqual([
      "recent",
      "speed",
      "connections",
      "remaining",
      "servers",
      "torrent-peers",
      "throughput",
      "queue",
    ]);
  });

  it("does not move a card into another grid", () => {
    expect(reorderWithin(layout, "speed", "connections")).toBe(layout);
  });

  it("steps one place and reports the new position", () => {
    const r = step(layout, "remaining", 1)!;
    expect(visibleIds(r.cards, "neutral")).toEqual([
      "speed",
      "queue",
      "remaining",
      "recent",
    ]);
    expect(r.position).toBe(3);
    expect(r.total).toBe(4);
    expect(step(layout, "speed", -1)).toBeNull();
    expect(step(layout, "recent", 1)).toBeNull();
  });

  it("hides a card and offers it again, after the last card of its grid", () => {
    const hid = hideCard(layout, "speed");
    expect(hiddenCards(hid).map((d) => d.id)).toContain("speed");
    const back = showCard(hid, "speed");
    expect(visibleIds(back, "neutral")).toEqual([
      "remaining",
      "queue",
      "recent",
      "speed",
    ]);
    expect(back.find((c) => c.id === "speed")!.hidden).toBe(false);
  });

  it("lists the cards the layout lacks and adds one with its default width", () => {
    expect(hiddenCards(layout).map((d) => d.id)).toContain("storage");
    expect(hiddenCards(layout).map((d) => d.id)).toContain("throughput");
    const next = showCard(layout, "storage");
    expect(next.find((c) => c.id === "storage")).toEqual(
      p("storage", false, "s"),
    );
    expect(
      showCard(layout, "throughput").find((c) => c.id === "throughput"),
    ).toEqual(p("throughput", false, "m"));
  });

  it("changes a width", () => {
    expect(setWidth(layout, "speed", "l")[0]!.width).toBe("l");
  });
});
