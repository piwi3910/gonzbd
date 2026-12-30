import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { addSyncedIndexers, searchThroughProwlarr } from "./indexers-mock.ts";
import { mockApi } from "./mock.ts";

// GONZBD-201, GONZBD-202: the Search page and the Indexers pane in both
// themes at 1440 px, with the same axe audit as design.e2e.ts. Set
// DESIGN_SHOTS to a directory to also save screenshots.

type Theme = "light" | "dark";

async function audit(page: Page) {
  await page.evaluate(() =>
    Promise.all(
      document
        .getAnimations()
        .filter((a) => a.effect?.getComputedTiming().iterations !== Infinity)
        .map((a) => a.finished.catch(() => undefined)),
    ),
  );
  const results = await new AxeBuilder({ page }).analyze();
  expect(
    results.violations
      .filter((v) => v.impact === "serious" || v.impact === "critical")
      .map((v) => ({
        id: v.id,
        nodes: v.nodes.map((n) => n.target.join(" ")),
      })),
  ).toEqual([]);
  const overflow = await page.evaluate(() => ({
    scroll: document.documentElement.scrollWidth,
    client: document.documentElement.clientWidth,
  }));
  expect(overflow.scroll).toBeLessThanOrEqual(overflow.client);
}

async function shot(page: Page, name: string, theme: Theme) {
  const dir = process.env.DESIGN_SHOTS;
  if (dir)
    await page.screenshot({
      path: `${dir}/${name}-${theme}.png`,
      fullPage: true,
    });
}

async function open(page: Page, theme: Theme, hash: string) {
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.addInitScript(
    (t) => window.localStorage.setItem("gonzo.theme", t),
    theme,
  );
  const writes = await mockApi(page);
  await page.goto("/" + hash);
  return writes;
}

for (const theme of ["dark", "light"] as Theme[]) {
  test(`search / ${theme} results, per-indexer outcomes and the add buttons are axe clean`, async ({
    page,
  }) => {
    // A result table, filter bar or indexer chip with a contrast or label bug fails here.
    const writes = await open(page, theme, "#/discover");
    await expect(page.getByRole("link", { name: "Discover" })).toBeVisible();
    await page.getByRole("radio", { name: "TV" }).click();
    await page.getByLabel("Search text").fill("Example Show");
    await page.getByLabel("Season").fill("2");
    await page.getByLabel("Episode").fill("4");
    await page.getByRole("button", { name: "Search", exact: true }).click();
    const table = page.getByRole("table", { name: "Search results" });
    await expect(table).toBeVisible();
    await expect(table.getByRole("row")).toHaveCount(5);
    // One indexer is over its limit and one failed; the others still answered.
    const status = page.getByRole("status", {
      name: "How each indexer answered",
    });
    await expect(status.getByText("Alpha: 2 results")).toBeVisible();
    await expect(status.getByText("Gamma: limit reached")).toBeVisible();
    await expect(status.getByText("Delta: failed")).toBeVisible();
    await expect(
      page.getByText(/Delta: the server answered 503/),
    ).toBeVisible();
    await audit(page);
    await shot(page, "search-results", theme);

    // Filters narrow the list without asking the indexers again.
    const before = writes.length;
    await page
      .getByLabel("Indexer", { exact: true })
      .selectOption({ label: "Alpha" });
    await expect(table.getByRole("row")).toHaveCount(3);
    await page
      .getByLabel("Indexer", { exact: true })
      .selectOption({ label: "All indexers" });
    await page.getByRole("button", { name: "Size", exact: true }).click();
    await expect(table.getByRole("row").nth(1)).toContainText("REMUX");
    expect(writes.length).toBe(before);

    // A health check, then add paused and add with a chosen category.
    await page
      .getByRole("button", {
        name: "Check the health of Example.Show.S02E04.1080p.WEB-DL.DDP5.1.x264-GRP",
      })
      .click();
    await expect(page.getByText("Health 99%")).toBeVisible();
    await page
      .getByRole("button", {
        name: "Add Example.Show.S02E04.1080p.WEB-DL.DDP5.1.x264-GRP paused",
      })
      .click();
    await expect(page.getByText(/^Added .* paused$/)).toBeVisible();
    const add = writes.find(
      (w) => w.path === "/api/v1/indexers/results/res-1/add",
    )!;
    expect(JSON.parse(add.body ?? "{}")).toMatchObject({ paused: true });
    await audit(page);
    await shot(page, "search-added", theme);
  });

  test(`search / ${theme} asks before adding a duplicate and is axe clean`, async ({
    page,
  }) => {
    // The duplicate dialog without a role, a label or the contrast fails here.
    await open(page, theme, "#/discover");
    await page.getByLabel("Search text").fill("example");
    await page.getByRole("button", { name: "Search", exact: true }).click();
    const name = "Example.Show.S02E04.1080p.WEB-DL.DDP5.1.x264-GRP";
    await expect(
      page.getByRole("table", { name: "Search results" }),
    ).toBeVisible();
    await page
      .getByRole("button", { name: `Add ${name}`, exact: true })
      .click();
    await expect(page.getByText(/^Added /)).toBeVisible();
    await page
      .getByRole("button", { name: `Add ${name}`, exact: true })
      .click();
    const dlg = page.getByRole("dialog", { name: "Already added?" });
    await expect(dlg).toBeVisible();
    await expect(dlg.getByText(/already in the queue/)).toBeVisible();
    await audit(page);
    await shot(page, "search-duplicate", theme);
    await dlg.getByRole("button", { name: "Add anyway" }).click();
    await expect(dlg).toHaveCount(0);
  });

  test(`search / ${theme} without an enabled indexer points to Settings and is axe clean`, async ({
    page,
  }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    await mockApi(page);
    await page.route("**/api/v1/indexers", (route) =>
      route.fulfill({ json: { indexers: [] } }),
    );
    await page.goto("/#/discover");
    await expect(page.getByText("No indexers to search")).toBeVisible();
    await expect(
      page.getByRole("link", { name: "Set up indexers" }),
    ).toHaveAttribute("href", "#/sources/usenet");
    await audit(page);
  });

  test(`search / ${theme} through Prowlarr shows the indexer of each result and is axe clean`, async ({
    page,
  }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    await mockApi(page);
    searchThroughProwlarr();
    let searches = 0;
    page.on("request", (r) => {
      if (new URL(r.url()).pathname === "/api/v1/indexers/search") searches++;
    });
    await page.goto("/#/discover");
    await expect(
      page.getByText("Searching through Prowlarr, which asks its indexers"),
    ).toBeVisible();
    await expect(page.getByText("No indexers to search")).toHaveCount(0);
    await page.getByLabel("Search text").fill("example");
    await page.getByRole("button", { name: "Search", exact: true }).click();
    const table = page.getByRole("table", { name: "Search results" });
    await expect(table.getByRole("row")).toHaveCount(3);
    await expect(table.getByRole("row").nth(1)).toContainText("NZBgeek");
    await expect(table.getByRole("row").nth(2)).toContainText("DrunkenSlug");
    expect(searches).toBe(1);
    await audit(page);
    await shot(page, "search-prowlarr", theme);
    await page
      .getByLabel("Indexer", { exact: true })
      .selectOption({ label: "DrunkenSlug" });
    await expect(table.getByRole("row")).toHaveCount(2);
  });

  test(`settings / ${theme} indexers synced from Prowlarr are marked and locked and are axe clean`, async ({
    page,
  }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    await mockApi(page);
    addSyncedIndexers();
    await page.goto("/#/usenet");
    const table = page.getByRole("table", { name: "Indexers", exact: true });
    await expect(table.getByText("From Prowlarr")).toHaveCount(2);
    await expect(
      table.getByText("Switched off: removed in Prowlarr"),
    ).toBeVisible();
    await audit(page);
    await shot(page, "indexers-synced", theme);
    await page.getByRole("button", { name: "Edit NZBgeek" }).click();
    await expect(page.getByText("Managed by Prowlarr")).toBeVisible();
    await expect(page.getByLabel("API address")).toBeDisabled();
    await expect(page.getByLabel("API key")).toBeDisabled();
    await expect(page.getByRole("button", { name: "Delete" })).toHaveCount(0);
    await audit(page);
    await shot(page, "indexer-synced-editor", theme);
  });

  test(`settings / ${theme} indexer editor and Prowlarr import are axe clean`, async ({
    page,
  }) => {
    // Three axe audits, three screenshots and the whole import in one test:
    // about 6 s here, and it timed out twice at 30 s on a loaded runner whose
    // shard took half as long again as usual. Triple the budget, not the steps.
    test.slow();
    const writes = await open(page, theme, "#/usenet");
    await expect(
      page.getByRole("heading", { name: "Indexers", exact: true }),
    ).toBeVisible();
    await expect(page.getByText("20 per hour")).toBeVisible();
    await audit(page);
    await shot(page, "indexers", theme);

    await page.getByRole("button", { name: "Edit Alpha" }).click();
    await expect(page.getByLabel("API key")).toHaveValue("********");
    await expect(page.getByTestId("idx-caps")).toBeVisible();
    await page
      .getByRole("button", { name: "Test", exact: true })
      .last()
      .click();
    await expect(page.getByTestId("idx-test")).toContainText(
      "The indexer answered",
    );
    await audit(page);
    await shot(page, "indexer-editor", theme);
    await page.getByRole("button", { name: "Save", exact: true }).click();
    const put = writes.find(
      (w) => w.method === "PUT" && w.path.endsWith("/alpha"),
    )!;
    expect(JSON.parse(put.body ?? "{}")).toMatchObject({ api_key: "********" });

    await page.getByRole("button", { name: "Import from Prowlarr" }).click();
    await page.getByLabel("Prowlarr address").fill("http://prowlarr:9696");
    await page.getByLabel("Prowlarr API key").fill("PROWLARRKEY");
    await page.getByRole("button", { name: "List indexers" }).click();
    await expect(
      page.getByRole("table", { name: "Indexers of Prowlarr" }),
    ).toBeVisible();
    await audit(page);
    await shot(page, "prowlarr-import", theme);
  });
}
