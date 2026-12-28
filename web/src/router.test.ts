import { describe, expect, it } from "vitest";
import {
  crumbsFor,
  NAV,
  parseHash,
  redirectFor,
  ROUTE_TABLE,
  SOURCE_TABS,
  sourcesHref,
} from "./router.ts";

describe("the Sources page (GONZBD-288)", () => {
  // One item in the menu and one route: a protocol page back in the table would bring its item back.
  it("has one route and one navigation item for all the protocols, and the tabs in a fixed order", () => {
    expect(parseHash("#/sources").route).toBe("sources");
    expect(parseHash("#/sources/debrid")).toEqual({
      route: "sources",
      param: "debrid",
    });
    expect(ROUTE_TABLE.find((r) => r.route === "sources")?.label).toBe(
      "Sources",
    );
    expect(SOURCE_TABS).toEqual([
      "usenet",
      "bittorrent",
      "debrid",
      "remote-sources",
      "web-sites",
    ]);
    const labels = NAV.map((n) => n.label);
    expect(labels).toContain("Sources");
    for (const gone of [
      "Usenet",
      "BitTorrent",
      "Debrid",
      "Remote sources",
      "Web sites",
      "Servers",
    ])
      expect(labels).not.toContain(gone);
    expect(crumbsFor("sources", "bittorrent")).toEqual([
      "Sources",
      "BitTorrent",
    ]);
  });

  // An old bookmark, the health fix link or a sidebar link of an earlier version must still land on a tab.
  it("redirects every old address of a protocol to its tab", () => {
    for (const tab of SOURCE_TABS) {
      expect(redirectFor(`#/${tab}`)).toBe(sourcesHref(tab));
      expect(parseHash(`#/${tab}`)).toEqual({ route: "sources", param: tab });
    }
    expect(redirectFor("#/servers")).toBe("#/sources/usenet");
    expect(redirectFor("#/settings/indexers")).toBe("#/sources/usenet");
    expect(redirectFor("#/servers?x=1")).toBe("#/sources/usenet?x=1");
    expect(redirectFor("#/serversX")).toBeNull();
    expect(redirectFor("#/settings/downloads")).toBeNull();
    expect(redirectFor("#/sources/usenet")).toBeNull();
    expect(redirectFor("#/sources")).toBeNull();
    expect(parseHash("#/servers")).toEqual({
      route: "sources",
      param: "usenet",
    });
    expect(parseHash("#/settings/indexers").param).toBe("usenet");
    // The pane of the settings keeps its own address.
    expect(parseHash("#/settings/downloads")).toEqual({
      route: "settings",
      param: "downloads",
    });
  });

  it("replaces the address in the bar, so Back does not return to the old one", async () => {
    window.history.replaceState(null, "", "#/queue");
    window.location.hash = "#/bittorrent";
    const { useLocation } = await import("./router.ts");
    const { renderHook } = await import("@testing-library/react");
    const { result } = renderHook(() => useLocation());
    expect(result.current).toEqual({ route: "sources", param: "bittorrent" });
    expect(window.location.hash).toBe("#/sources/bittorrent");
    window.location.hash = "";
  });
});
