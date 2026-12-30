import { describe, expect, it } from "vitest";
import {
  crumbsFor,
  formerPaths,
  hrefFor,
  infoFor,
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

describe("the page renames (GONZBD-353)", () => {
  // The menu, the title and the crumbs of the four renamed pages, and the address each one has now.
  it("names the pages Overview, Downloads, Discover and Activity and gives them new addresses", () => {
    expect(NAV.map((n) => n.label)).toEqual([
      "Overview",
      "Downloads",
      "Discover",
      "History",
      "Sources",
      "Statistics",
      "Scheduler",
      "Diagnostics",
      "Activity",
      "Settings",
    ]);
    expect(hrefFor("dashboard")).toBe("#/overview");
    expect(hrefFor("queue")).toBe("#/downloads");
    expect(hrefFor("search")).toBe("#/discover");
    expect(hrefFor("activity")).toBe("#/activity");
    expect(parseHash("#/overview").route).toBe("dashboard");
    expect(parseHash("#/downloads").route).toBe("queue");
    expect(parseHash("#/discover").route).toBe("search");
    expect(crumbsFor("queue", "")).toEqual(["Downloads"]);
    expect(crumbsFor("job", "j1")).toEqual(["Downloads", "Job"]);
    expect(crumbsFor("add", "")).toEqual(["Downloads", "Add download"]);
    expect(crumbsFor("customize", "")).toEqual(["Overview", "Customize"]);
    for (const r of ROUTE_TABLE)
      for (const old of ["Dashboard", "Queue", "Search", "Activity log"]) {
        expect(r.label).not.toBe(old);
        expect(r.crumbs).not.toContain(old);
      }
  });

  // A bookmark, a notification of an earlier version, a plugin and the web app manifest of an installed app
  // hold the old address: each one lands on the new page with its query string and its fragment.
  it("redirects every old address to its new one and keeps the query string and the fragment", () => {
    const moved: [string, string][] = [
      ["#/dashboard", "#/overview"],
      ["#/queue", "#/downloads"],
      ["#/search", "#/discover"],
    ];
    for (const [from, to] of moved) {
      expect(redirectFor(from)).toBe(to);
      expect(redirectFor(`${from}?kind=torrent`)).toBe(`${to}?kind=torrent`);
      expect(redirectFor(`${from}#top`)).toBe(`${to}#top`);
      expect(redirectFor(`${from}?q=a%20b&kind=nzb#rows`)).toBe(
        `${to}?q=a%20b&kind=nzb#rows`,
      );
      expect(redirectFor(`${from}/`)).toBe(`${to}/`);
      // The new address is current: no redirect, and no loop.
      expect(redirectFor(to)).toBeNull();
      expect(redirectFor(`${to}?x=1#y`)).toBeNull();
    }
    // The page that kept its address, and the names that only look alike.
    expect(redirectFor("#/activity")).toBeNull();
    expect(redirectFor("#/queued")).toBeNull();
    expect(redirectFor("#/searching")).toBeNull();
    expect(redirectFor("#/settings/downloads")).toBeNull();
    expect(parseHash("#/queue?kind=torrent#x")).toEqual({
      route: "queue",
      param: "",
    });
    expect(parseHash("#/discover?q=a#x").route).toBe("search");
    expect(parseHash("#/job/abc")).toEqual({ route: "job", param: "abc" });
  });

  it("replaces an old address in the bar with the new one, query string and fragment kept", async () => {
    const { useLocation } = await import("./router.ts");
    const { renderHook } = await import("@testing-library/react");
    window.history.replaceState(null, "", "#/start");
    window.location.hash = "#/queue?kind=torrent#rows";
    const { result } = renderHook(() => useLocation());
    expect(result.current.route).toBe("queue");
    expect(window.location.hash).toBe("#/downloads?kind=torrent#rows");
    window.location.hash = "";
  });

  it("finds a page by its old address in the command palette, though the name is gone", () => {
    expect(formerPaths(infoFor("queue").path)).toEqual(["queue"]);
    expect(formerPaths(infoFor("dashboard").path)).toEqual(["dashboard"]);
    expect(formerPaths(infoFor("search").path)).toEqual(["search"]);
    expect(formerPaths(infoFor("history").path)).toEqual([]);
  });
});
