import { describe, expect, it } from "vitest";
import { NAV, parseHash, redirectFor, ROUTE_TABLE } from "./router.ts";

describe("protocol pages (GONZBD-279)", () => {
  // A protocol without a navigation item or a route would be unreachable.
  it("has a route and a navigation item for every protocol, in order", () => {
    const pages = [
      ["usenet", "Usenet"],
      ["bittorrent", "BitTorrent"],
      ["debrid", "Debrid"],
      ["remote-sources", "Remote sources"],
      ["web-sites", "Web sites"],
    ] as const;
    for (const [route, label] of pages) {
      expect(parseHash(`#/${route}`).route).toBe(route);
      expect(ROUTE_TABLE.find((r) => r.route === route)?.label).toBe(label);
    }
    const labels = NAV.map((n) => n.label);
    expect(
      labels.slice(labels.indexOf("Usenet"), labels.indexOf("Usenet") + 5),
    ).toEqual(pages.map(([, l]) => l));
    expect(labels).not.toContain("Servers");
  });

  // An old bookmark, the health fix link or a sidebar link of an earlier version must still land somewhere.
  it("redirects the addresses that moved to the page of their protocol", () => {
    expect(redirectFor("#/servers")).toBe("#/usenet");
    expect(redirectFor("#/settings/indexers")).toBe("#/usenet");
    expect(redirectFor("#/servers?x=1")).toBe("#/usenet?x=1");
    expect(redirectFor("#/serversX")).toBeNull();
    expect(redirectFor("#/settings/downloads")).toBeNull();
    expect(redirectFor("#/usenet")).toBeNull();
    expect(parseHash("#/servers").route).toBe("usenet");
    expect(parseHash("#/settings/indexers").route).toBe("usenet");
    // The pane of the settings keeps its own address.
    expect(parseHash("#/settings/downloads")).toEqual({
      route: "settings",
      param: "downloads",
    });
  });

  it("replaces the address in the bar, so Back does not return to the old one", async () => {
    window.history.replaceState(null, "", "#/queue");
    window.location.hash = "#/servers";
    const { useLocation } = await import("./router.ts");
    const { renderHook } = await import("@testing-library/react");
    const { result } = renderHook(() => useLocation());
    expect(result.current.route).toBe("usenet");
    expect(window.location.hash).toBe("#/usenet");
    window.location.hash = "";
  });
});
