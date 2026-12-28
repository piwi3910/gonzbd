import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { mockApi } from "./mock.ts";

// GONZBD-285: the first-run wizard asks which protocols will be used and walks through the ones
// chosen. A Usenet-only, a BitTorrent-only and a mixed setup each finish, the apps step offers the
// SABnzbd API and, with BitTorrent, the qBittorrent API, and every step is axe clean. Set
// DESIGN_SHOTS to a directory to also save screenshots.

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

async function start(page: Page) {
  await page.setViewportSize({ width: 1440, height: 900 });
  const writes = await mockApi(page);
  await page.goto("/#/setup");
  await expect(
    page.getByRole("heading", { name: "Choose what you will download" }),
  ).toBeVisible();
  return writes;
}

const box = (page: Page, name: string) =>
  page.getByRole("checkbox", { name: new RegExp(`^${name}`) });
const next = (page: Page) =>
  page.getByRole("button", { name: "Continue" }).click();
const heading = (page: Page, name: string) =>
  expect(page.getByRole("heading", { name, level: 2 })).toBeVisible();

const posted = (writes: { method: string; path: string }[]) =>
  writes.filter(
    (w) => w.method === "POST" && w.path.startsWith("/api/v1/servers"),
  );

test("setup / Usenet only asks for a server and shows the SABnzbd API only", async ({
  page,
}) => {
  const writes = await start(page);
  // A server exists in the mock, as after a SABnzbd import: Usenet is preselected.
  await expect(box(page, "Usenet")).toBeChecked();
  await expect(box(page, "BitTorrent")).not.toBeChecked();
  await audit(page);
  await shot(page, "setup-protocols");
  await next(page);
  await heading(page, "Add your first Usenet server");
  await expect(page.getByText("Step 3 of 6")).toBeVisible();
  await page.getByLabel("Host", { exact: true }).fill("news.alpha.example");
  await page.getByRole("button", { name: "Test and continue" }).click();
  await expect(page.getByText("Connected in 212 ms")).toBeVisible();
  expect(posted(writes).map((w) => w.path)).toContain("/api/v1/servers");
  await page.getByRole("button", { name: "Continue" }).click();
  await heading(page, "Check the folders and add categories");
  await next(page);
  await heading(page, "Connect an app");
  await expect(
    page.getByRole("heading", { name: "SABnzbd API" }),
  ).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "qBittorrent API" }),
  ).toHaveCount(0);
  await audit(page);
});

test("setup / BitTorrent only finishes without a Usenet server", async ({
  page,
}) => {
  const writes = await start(page);
  await expect(box(page, "Usenet")).toBeChecked();
  await box(page, "Usenet").uncheck({ force: true });
  await box(page, "BitTorrent").check({ force: true });
  await next(page);
  await heading(page, "Set up BitTorrent");
  await expect(page.getByText("Step 3 of 6")).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Add your first Usenet server" }),
  ).toHaveCount(0);
  await audit(page);
  await shot(page, "setup-bittorrent");
  await next(page);
  await heading(page, "Check the folders and add categories");
  await next(page);
  await heading(page, "Connect an app");
  const qbit = page.getByRole("region", { name: "qBittorrent API" });
  await expect(qbit).toBeVisible();
  await expect(qbit.getByTestId("setup-qbit-host")).toBeVisible();
  await expect(qbit.getByTestId("setup-qbit-port")).toBeVisible();
  await expect(qbit.getByRole("button", { name: "Copy Host" })).toBeVisible();
  await expect(page.getByRole("region", { name: "SABnzbd API" })).toBeVisible();
  await audit(page);
  await shot(page, "setup-apps-qbittorrent");
  await next(page);
  await heading(page, "You are all set");
  await page.getByRole("button", { name: "Open the dashboard" }).click();
  await expect(page).toHaveURL(/#\/dashboard$/);
  expect(posted(writes)).toEqual([]);
});

test("setup / Usenet and BitTorrent give each its own step and the apps step both APIs", async ({
  page,
}) => {
  await start(page);
  await box(page, "BitTorrent").check({ force: true });
  await next(page);
  await heading(page, "Add your first Usenet server");
  await expect(page.getByText("Step 3 of 7")).toBeVisible();
  await page.getByRole("button", { name: "Skip for now" }).click();
  await heading(page, "Set up BitTorrent");
  await expect(page.getByText("Step 4 of 7")).toBeVisible();
  await next(page);
  await heading(page, "Check the folders and add categories");
  await next(page);
  await heading(page, "Connect an app");
  await expect(
    page.getByRole("heading", { name: "SABnzbd API" }),
  ).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "qBittorrent API" }),
  ).toBeVisible();
  await audit(page);
});
