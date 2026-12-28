import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { mockApi } from "./mock.ts";

// GONZBD-288: one Sources item with a tab per protocol. A protocol page that is back in the menu,
// an old address that lands nowhere, a health link to the wrong tab or an axe violation fails here.
// Set DESIGN_SHOTS to a directory to also save screenshots.

async function audit(page: Page) {
  const results = await new AxeBuilder({ page }).analyze();
  const bad = results.violations.filter(
    (v) => v.impact === "serious" || v.impact === "critical",
  );
  expect(
    bad.map((v) => ({
      id: v.id,
      nodes: v.nodes.map((n) => n.target.join(" ")),
    })),
  ).toEqual([]);
}

async function shot(page: Page, name: string) {
  const dir = process.env.DESIGN_SHOTS;
  if (dir)
    await page.screenshot({ path: `${dir}/${name}.png`, fullPage: true });
}

const TABS = [
  "Usenet",
  "BitTorrent",
  "Debrid",
  "Remote sources",
  "Web sites",
] as const;

test("sources / one menu item, a tab per protocol in a fixed order, the mark on the tab", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  await mockApi(page);
  await page.goto("/#/sources/bittorrent");
  const nav = page.getByRole("navigation", { name: "Primary" });
  await expect(nav.getByRole("link", { name: /^Sources/ })).toBeVisible();
  for (const name of TABS)
    await expect(nav.getByRole("link", { name })).toHaveCount(0);
  const tabs = page
    .getByRole("tablist", { name: "Protocols" })
    .getByRole("tab");
  await expect(tabs).toHaveCount(5);
  for (const [i, name] of TABS.entries())
    await expect(tabs.nth(i)).toContainText(name);
  await expect(tabs.nth(1)).toHaveAttribute("aria-selected", "true");
  await expect(
    page.getByRole("tab", { name: /BitTorrent.*Not set up/ }),
  ).toBeVisible();
  await expect(
    page.getByRole("tabpanel", { name: /BitTorrent/ }).getByRole("heading", {
      name: "Torrent network",
    }),
  ).toBeVisible();
  await shot(page, "sources-desktop");
  await audit(page);
});

test("sources / the old addresses open the tab of their protocol", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  await mockApi(page);
  const old: [string, string, string][] = [
    ["#/usenet", "#/sources/usenet", "Usenet"],
    ["#/servers", "#/sources/usenet", "Usenet"],
    ["#/settings/indexers", "#/sources/usenet", "Usenet"],
    ["#/bittorrent", "#/sources/bittorrent", "BitTorrent"],
    ["#/debrid", "#/sources/debrid", "Debrid"],
    ["#/remote-sources", "#/sources/remote-sources", "Remote sources"],
    ["#/web-sites", "#/sources/web-sites", "Web sites"],
  ];
  for (const [from, to, tab] of old) {
    await page.goto(`/${from}`);
    await expect(
      page.getByRole("tab", { name: new RegExp(`^${tab}`) }),
    ).toHaveAttribute("aria-selected", "true");
    expect(new URL(page.url()).hash).toBe(to);
  }
});

test("sources / the sidebar health links open the tab of the protocol in trouble", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  await mockApi(page);
  await page.goto("/#/dashboard");
  const health = page.getByRole("list", { name: "Protocol health" });
  await expect(
    health.getByRole("link", { name: /BitTorrent: network down/ }),
  ).toHaveAttribute("href", "#/sources/bittorrent");
  await health.getByRole("link", { name: /Debrid: 1 of 2 valid/ }).click();
  await expect(page.getByRole("tab", { name: /^Debrid/ })).toHaveAttribute(
    "aria-selected",
    "true",
  );
  // A protocol in trouble puts one warning on the Sources item.
  await expect(
    page
      .getByRole("navigation", { name: "Primary" })
      .getByRole("link", { name: /^Sources/ })
      .getByText("A protocol needs attention"),
  ).toHaveCount(1);
});

test("sources / the arrow keys move between the tabs", async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  await mockApi(page);
  await page.goto("/#/sources/usenet");
  await page.getByRole("tab", { name: "Usenet" }).focus();
  await page.keyboard.press("ArrowRight");
  await expect(page.getByRole("tab", { name: /^BitTorrent/ })).toBeFocused();
  await expect(page).toHaveURL(/#\/sources\/bittorrent$/);
  await page.keyboard.press("End");
  await expect(page.getByRole("tab", { name: /^Web sites/ })).toBeFocused();
  await page.keyboard.press("ArrowRight");
  await expect(page.getByRole("tab", { name: "Usenet" })).toBeFocused();
});

test("sources / the phone has the same tabs, scrollable, and one Sources item in More", async ({
  page,
}) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await mockApi(page);
  await page.goto("/#/sources/web-sites");
  const list = page.getByRole("tablist", { name: "Protocols" });
  await expect(list.getByRole("tab")).toHaveCount(5);
  await expect(page.getByRole("tab", { name: /^Web sites/ })).toHaveAttribute(
    "aria-selected",
    "true",
  );
  expect(await list.evaluate((el) => getComputedStyle(el).overflowX)).toBe(
    "auto",
  );
  await shot(page, "sources-phone");
  await page
    .getByRole("navigation", { name: "Main" })
    .getByRole("button", { name: "More" })
    .click();
  const sheet = page.getByRole("dialog", { name: "More" });
  await expect(sheet.getByRole("link", { name: /^Sources/ })).toBeVisible();
  for (const name of TABS)
    await expect(sheet.getByRole("link", { name })).toHaveCount(0);
  await shot(page, "sources-phone-more");
  await audit(page);
});

test("sources / the command palette opens the tab of a protocol", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  await mockApi(page);
  await page.goto("/#/dashboard");
  await expect(
    page.getByRole("heading", { name: "Dashboard", level: 1 }),
  ).toBeVisible();
  await page.keyboard.press("Control+k");
  const dlg = page.getByRole("dialog", { name: "Command palette" });
  await dlg.getByRole("textbox").fill("Debrid");
  await dlg
    .getByRole("option", { name: /Debrid/ })
    .first()
    .click();
  await expect(page).toHaveURL(/#\/sources\/debrid$/);
});
