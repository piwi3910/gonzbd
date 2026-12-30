import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { mockApi } from "./mock.ts";

// GONZBD-274, GONZBD-275: the protocol badge in the queue and the history, one of each kind, and
// the filter by protocol, with the axe audit. Set DESIGN_SHOTS to a directory to also save screenshots.

type Theme = "light" | "dark";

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

async function shot(page: Page, name: string, theme: Theme) {
  const dir = process.env.DESIGN_SHOTS;
  if (dir)
    await page.screenshot({
      path: `${dir}/${name}-${theme}.png`,
      fullPage: true,
    });
}

const names: Record<string, string> = {
  nzb: "Usenet",
  torrent: "BitTorrent",
  debrid: "Debrid",
  http: "HTTP",
  remote: "Remote files",
};

for (const theme of ["light", "dark"] as Theme[]) {
  test(`protocol badge / ${theme} / the queue shows one badge of each kind`, async ({
    page,
  }) => {
    // A row without its badge, a badge with the wrong name or an axe violation fails here.
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    await mockApi(page);
    await page.goto("/#/downloads");
    await expect(page.getByRole("table")).toBeVisible();
    const table = page.getByRole("table");
    for (const [kind, name] of Object.entries(names)) {
      await expect(table.locator(`[data-protocol=${kind}]`).first()).toHaveText(
        name,
      );
    }
    await shot(page, "queue-protocols", theme);
    await audit(page);
  });
}

test("protocol badge / the history shows the badge of each job", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  await mockApi(page);
  await page.goto("/#/history");
  const table = page.getByRole("table");
  await expect(table.locator("[data-protocol=torrent]")).toHaveText(
    "BitTorrent",
  );
  await expect(table.locator("[data-protocol=http]")).toHaveText("HTTP");
  await shot(page, "history-protocols", "light");
  await audit(page);
});

test("protocol filter / the queue filters by protocol, keeps it in the address over a reload", async ({
  page,
}) => {
  // A filter that does not narrow the rows, is lost on reload or fails the axe audit fails here.
  await page.setViewportSize({ width: 1440, height: 900 });
  await mockApi(page);
  await page.goto("/#/downloads");
  const table = page.getByRole("table");
  await expect(table.locator("[data-protocol]")).toHaveCount(5);
  const filter = page.getByRole("combobox", { name: "Protocol" });
  await expect(filter.locator("option")).toHaveText([
    "All protocols",
    "Usenet",
    "BitTorrent",
    "Debrid",
    "HTTP",
    "Remote files",
  ]);
  await filter.selectOption("torrent");
  await expect(table.locator("[data-protocol]")).toHaveCount(1);
  await expect(page).toHaveURL(/#\/downloads\?kind=torrent$/);
  await shot(page, "queue-protocol-filter", "light");
  await audit(page);
  await page.reload();
  await expect(table.locator("[data-protocol]")).toHaveCount(1);
  await expect(page.getByRole("combobox", { name: "Protocol" })).toHaveValue(
    "torrent",
  );
});

test("protocol filter / the history filters by protocol", async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  await mockApi(page);
  await page.goto("/#/history?kind=http");
  const table = page.getByRole("table");
  await expect(table.locator("[data-protocol]")).toHaveCount(1);
  await expect(table.locator("[data-protocol=http]")).toHaveText("HTTP");
  await expect(page.getByRole("combobox", { name: "Protocol" })).toHaveValue(
    "http",
  );
  await audit(page);
});
