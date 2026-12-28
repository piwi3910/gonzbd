import { readFileSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, it } from "vitest";
import { SECTIONS, sectionOfCard } from "../dashboard/sections.ts";
import {
  availableCards,
  CARD_DEFS,
  cardDef,
  knownCards,
  move,
} from "./cards.ts";
import { DEFAULT_CARDS } from "./prefs.tsx";

// The cards of the dashboard preferences (GONZBD-140, GONZBD-281): the catalogue, the default layout and
// the ids the server accepts must agree, and every card of a protocol section must be one the user can
// show, hide, order and add.

/** The card ids the API accepts: the enum of dashboard.cards[].id in the OpenAPI document. */
function serverCardIds(): string[] {
  const yaml = readFileSync(
    join(import.meta.dirname, "..", "..", "..", "api", "openapi.yaml"),
    "utf8",
  );
  const at = yaml.indexOf(
    "                  id:\n                    type: string\n                    enum:",
  );
  const open = yaml.indexOf("[", at);
  const close = yaml.indexOf("]", open);
  return yaml
    .slice(open + 1, close)
    .split(",")
    .map((s) => s.trim())
    .filter(Boolean);
}

describe("dashboard card preferences", () => {
  it("defines every card the server accepts, and no other", () => {
    expect(CARD_DEFS.map((c) => c.id).sort()).toEqual(serverCardIds().sort());
  });

  it("has a name and a description for every card, in the current language", () => {
    for (const c of CARD_DEFS) {
      expect(c.label, c.id).not.toMatch(/^prefs\./);
      expect(c.sub, c.id).not.toMatch(/^prefs\./);
    }
  });

  it("covers the cards of every protocol section", () => {
    for (const s of SECTIONS)
      for (const id of s.cards) {
        expect(cardDef(id), id).toBeTruthy();
        expect(sectionOfCard(id)?.id).toBe(s.id);
      }
    // The protocol-neutral top cards the dashboard starts with.
    for (const id of [
      "speed",
      "remaining",
      "downloads",
      "protocol-volume",
      "storage",
    ])
      expect(sectionOfCard(id), id).toBeUndefined();
  });

  it("lays out the default dashboard with the neutral cards first and every section's cards", () => {
    const ids = DEFAULT_CARDS.map((c) => c.id);
    expect(new Set(ids).size).toBe(ids.length);
    for (const id of ids) expect(cardDef(id), id).toBeTruthy();
    for (const s of SECTIONS)
      for (const id of s.cards.filter((c) => !["health", "quota"].includes(c)))
        expect(ids, id).toContain(id);
    // Cards of the layout that the catalogue knows are kept, one it does not know is dropped.
    expect(knownCards(DEFAULT_CARDS)).toHaveLength(DEFAULT_CARDS.length);
    expect(
      knownCards([...DEFAULT_CARDS, { id: "nope", width: "s", hidden: false }]),
    ).toHaveLength(DEFAULT_CARDS.length);
  });

  it("keeps hidden cards in place and offers the cards the layout lacks under Add cards", () => {
    const hidden = DEFAULT_CARDS.map((c) =>
      c.id === "torrent-peers" ? { ...c, hidden: true } : c,
    );
    expect(availableCards(hidden).map((c) => c.id)).not.toContain(
      "torrent-peers",
    );
    const without = DEFAULT_CARDS.filter((c) => c.id !== "debrid-usage");
    expect(availableCards(without).map((c) => c.id)).toContain("debrid-usage");
    // Order: moving a card of a section keeps the others where they were.
    const moved = move(DEFAULT_CARDS, 12, 13).map((c) => c.id);
    expect(moved[12]).toBe("torrent-upload");
    expect(moved[13]).toBe("torrent-peers");
  });
});
