import { describe, expect, it } from "vitest";
import { DEFAULT_PANE, PANES, paneFor } from "./panes.ts";

describe("settings panes after the protocol pages (GONZBD-279)", () => {
  // The indexers have moved to the Usenet and BitTorrent pages: a pane left behind would list them twice.
  it("has no pane of indexers, and an old address of one opens the default pane", () => {
    expect(PANES.map((p) => p.id)).not.toContain("indexers");
    expect(paneFor("settings", "indexers")).toBe(DEFAULT_PANE);
  });

  // v2 names the pane "Protocols"; the old address keeps working and redirects there (router.ts).
  it("keeps the Downloads settings as the Protocols pane", () => {
    expect(PANES.map((p) => p.id)).toContain("protocols");
    expect(paneFor("settings", "downloads")).toBe("protocols");
    expect(paneFor("settings", "protocols")).toBe("protocols");
  });
});
