import { render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { BottomNav } from "../mobile/BottomNav.tsx";
import { NAV, ROUTE_TABLE } from "../router.ts";
import { buildItems } from "./CommandMenu.tsx";
import { SHORTCUT_GROUPS } from "./Shortcuts.tsx";
import { cleanup } from "@testing-library/react";

// GONZBD-353: Dashboard is Overview, Queue is Downloads, Search is Discover, Activity log is Activity,
// in the menu, the command palette, the shortcut help and the phone navigation.

afterEach(cleanup);

const actions = {
  paused: false,
  togglePause: () => {},
  addNzb: () => {},
  toggleTheme: () => {},
  showShortcuts: () => {},
};

const FORMER = ["Dashboard", "Queue", "Search", "Activity log"];

describe("the page names in the navigation", () => {
  it("shows the new names in the menu and none of the old ones", () => {
    const labels = NAV.map((n) => n.label);
    for (const now of ["Overview", "Downloads", "Discover", "Activity"])
      expect(labels).toContain(now);
    for (const old of FORMER) expect(labels).not.toContain(old);
  });

  it("lists the pages in the command palette under the new names, and finds them by the old address", () => {
    const pages = buildItems(actions, []).filter((i) =>
      i.id?.startsWith("page:"),
    );
    const label = (route: string) =>
      pages.find((p) => p.id === `page:${route}`)!;
    expect(label("dashboard").label).toBe("Overview");
    expect(label("queue").label).toBe("Downloads");
    expect(label("search").label).toBe("Discover");
    expect(label("activity").label).toBe("Activity");
    const labels = pages.map((p) => p.label);
    for (const old of FORMER) expect(labels).not.toContain(old);
    // The words behind a page: the new address and, unseen, the old one.
    expect(label("queue").keywords).toContain("go to downloads");
    expect(label("queue").keywords).toContain("queue");
    expect(label("dashboard").keywords).toContain("dashboard");
    expect(label("search").keywords).toContain("discover");
    expect(label("history").keywords).toBe("go to history");
    expect(ROUTE_TABLE.length).toBeGreaterThan(0);
  });

  it("names the pages in the shortcut help", () => {
    const rows = SHORTCUT_GROUPS.flatMap((g) => g.rows.map((r) => r.label));
    const titles = SHORTCUT_GROUPS.map((g) => g.title);
    expect(titles).toContain("Downloads and history");
    expect(rows).toContain("Overview");
    expect(rows).toContain("Downloads");
    expect(rows).toContain("Downloads: pause or resume selected");
    for (const old of FORMER) {
      expect(rows).not.toContain(old);
      expect(titles).not.toContain(old);
    }
  });

  it("links the phone navigation to the new addresses and names", () => {
    render(<BottomNav route="queue" />);
    const nav = screen.getByRole("navigation", { name: "Main" });
    expect(
      within(nav).getByRole("link", { name: "Downloads" }).getAttribute("href"),
    ).toBe("#/downloads");
    expect(
      within(nav).getByRole("link", { name: "Overview" }).getAttribute("href"),
    ).toBe("#/overview");
  });
});
