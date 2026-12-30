import AxeBuilder from "@axe-core/playwright";
import { expect, test } from "@playwright/test";
import { mockApi } from "./mock.ts";

// GONZBD-353: Dashboard is Overview, Queue is Downloads, Search is Discover, Activity log is Activity.
// Every old address opens the new page, keeps its query string and fragment and is replaced in the bar,
// and the document title (and so the tab and the app switcher) names the page.

const pages = [
  { old: "#/dashboard", now: "#/overview", name: "Overview" },
  { old: "#/queue", now: "#/downloads", name: "Downloads" },
  { old: "#/search", now: "#/discover", name: "Discover" },
  { old: "#/activity", now: "#/activity", name: "Activity" },
] as const;

for (const p of pages) {
  test(`${p.old} opens ${p.name} and the title says so`, async ({ page }) => {
    await mockApi(page);
    await page.goto(`/${p.old}`);
    await expect(
      page.getByRole("heading", { name: p.name, level: 1, exact: true }),
    ).toBeVisible();
    await expect(page).toHaveURL(new RegExp(`${p.now}$`));
    await expect.poll(() => page.title()).toMatch(new RegExp(`^${p.name} · `));
    const results = await new AxeBuilder({ page }).analyze();
    expect(
      results.violations.filter(
        (v) => v.impact === "serious" || v.impact === "critical",
      ),
    ).toEqual([]);
  });
}

test("an old address keeps its query string and its fragment, and Back does not return to it", async ({
  page,
}) => {
  await mockApi(page);
  await page.goto("/#/start");
  await page.goto("/#/queue?kind=torrent#rows");
  await expect(page).toHaveURL(/#\/downloads\?kind=torrent#rows$/);
  await expect(
    page.getByRole("heading", { name: "Downloads", level: 1, exact: true }),
  ).toBeVisible();
  // Typing an old address while the app is open lands on the new page too.
  await page.evaluate(() => {
    window.location.hash = "#/dashboard";
  });
  await expect(page).toHaveURL(/#\/overview$/);
  await page.evaluate(() => {
    window.location.hash = "#/search?q=a%20b";
  });
  await expect(page).toHaveURL(/#\/discover\?q=a%20b$/);
  await page.goBack();
  await expect(page).not.toHaveURL(/#\/(dashboard|search)/);
});

test("the sidebar links to the new addresses and the old names are gone from it", async ({
  page,
}) => {
  await mockApi(page);
  await page.goto("/#/overview");
  const nav = page.getByRole("navigation", { name: "Primary" });
  for (const [name, href] of [
    ["Overview", "#/overview"],
    ["Downloads", "#/downloads"],
    ["Discover", "#/discover"],
    ["Activity", "#/activity"],
  ] as const)
    await expect(nav.getByRole("link", { name })).toHaveAttribute("href", href);
  for (const old of ["Dashboard", "Queue", "Search", "Activity log"])
    await expect(nav.getByRole("link", { name: old, exact: true })).toHaveCount(
      0,
    );
});
