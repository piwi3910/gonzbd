import { expect, test, type Page } from "@playwright/test";
import { mockApi, queueSummary } from "./mock.ts";

// GONZBD-286: the empty queue speaks of files and links for every protocol, in each language, without
// naming one kind of file. Set SHOTS_DIR to also save a desktop screenshot per language.
const dir = process.env.SHOTS_DIR;

async function emptyQueue(page: Page) {
  await mockApi(page);
  const empty = {
    total: 0,
    limit: 50,
    offset: 0,
    jobs: [],
    owners: [],
    kinds: ["nzb", "http", "remote", "debrid", "torrent"],
  };
  await page.route(/\/api\/v1\/queue(\?.*)?$/, (route) =>
    route.fulfill({ json: empty }),
  );
  await page.route(/\/api\/v1\/queue\/summary$/, (route) =>
    route.fulfill({
      json: {
        ...queueSummary,
        total: 0,
        active_downloads: 0,
        bytes_remaining: 0,
      },
    }),
  );
  await page.goto("/#/downloads");
}

for (const [locale, text] of [
  ["en-US", "Drop files here, paste a link with"],
  ["nl-NL", "Zet bestanden hier neer, plak een link met"],
  ["ja-JP", "ファイルをここにドロップするか"],
] as const) {
  test.describe(`browser in ${locale}`, () => {
    test.use({ locale, viewport: { width: 1440, height: 900 } });

    test("the empty queue names no kind of file", async ({ page }) => {
      await emptyQueue(page);
      const body = page.getByText(text);
      await expect(body).toBeVisible();
      await expect(body).not.toContainText(/nzb/i);
      if (dir) {
        await page.waitForTimeout(600);
        await page.screenshot({ path: `${dir}/empty-queue-${locale}.png` });
      }
    });
  });
}
