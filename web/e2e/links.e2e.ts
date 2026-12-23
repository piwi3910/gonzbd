import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { mockApi } from "./mock.ts";

// GONZBD-254: the link list tab of Add NZBs, in both themes, with the axe audit.
// Set DESIGN_SHOTS to a directory to also save screenshots.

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

const list = [
  "# the season",
  "https://indexer.example/getnzb/Show.S01E01.nzb?apikey=SECRET",
  "https://indexer.example/getnzb/Show.S01E02.nzb",
  "https://indexer.example/getnzb/Show.S01E02.dup.nzb",
  "magnet:?xt=urn:btih:abc123",
  "https://indexer.example/getnzb/Show.bad",
  "",
].join("\n");

for (const theme of ["dark", "light"] as Theme[]) {
  test(`add link list / ${theme} / a pasted list and a .txt file give one request and a result per line`, async ({
    page,
  }) => {
    // A tab that does not send the shared options, a result that hides a skipped line or its reason, or an axe violation fails here.
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzbd.theme", t),
      theme,
    );
    const writes = await mockApi(page);
    await page.goto("/#/add");
    const dialog = page.getByRole("dialog", { name: "Add download" });
    await expect(dialog).toBeVisible();
    await dialog.getByRole("tab", { name: "Link list" }).click();
    await expect(
      dialog.getByText("Paste links or choose a .txt file"),
    ).toBeVisible();
    await expect(
      dialog.getByRole("button", { name: "Add 0 links" }),
    ).toBeDisabled();

    await dialog.getByLabel("Text file with links").setInputFiles({
      name: "season.txt",
      mimeType: "text/plain",
      buffer: Buffer.from(list),
    });
    await expect(dialog.getByText("5 links", { exact: true })).toBeVisible();
    await shot(page, "link-list-input", theme);
    await audit(page);

    await dialog.getByRole("radio", { name: "High" }).click();
    await dialog.getByRole("button", { name: "Add paused" }).click();

    const rows = dialog.getByRole("list", { name: "Result per link" });
    await expect(rows.getByRole("listitem")).toHaveCount(5);
    await expect(rows.getByText("Added", { exact: true })).toHaveCount(2);
    await expect(rows.getByText("Skipped, duplicate")).toBeVisible();
    await expect(
      rows.getByText("Skipped: a copy of Spring.Blender.Studio.4K"),
    ).toBeVisible();
    await expect(
      rows.getByText("Not supported yet", { exact: true }),
    ).toBeVisible();
    await expect(rows.getByText("Invalid", { exact: true })).toBeVisible();
    await expect(
      rows.getByText("the response is not a supported NZB"),
    ).toBeVisible();
    await expect(dialog.getByRole("status")).toContainText(
      "2 jobs added; 3 lines skipped",
    );
    await shot(page, "link-list-result", theme);
    await audit(page);

    const post = writes.find(
      (w) => w.method === "POST" && w.path === "/api/v1/jobs/links",
    );
    expect(post?.body).toContain('"start_paused":true');
    expect(post?.body).toContain('"priority":1');

    await dialog.getByRole("button", { name: "Done" }).click();
    await expect(dialog).toBeHidden();
  });
}

test("add link list / 390px / the tab and the result fit the phone", async ({
  page,
}) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await mockApi(page);
  await page.goto("/#/add");
  const dialog = page.getByRole("dialog", { name: "Add download" });
  await dialog.getByRole("tab", { name: "Link list" }).click();
  await dialog.getByLabel("Links", { exact: true }).fill(list);
  await dialog.getByRole("button", { name: "Add 5 links" }).click();
  await expect(
    dialog.getByRole("list", { name: "Result per link" }),
  ).toBeVisible();
  const overflow = await page.evaluate(() => ({
    scroll: document.documentElement.scrollWidth,
    inner: window.innerWidth,
  }));
  expect(overflow.scroll).toBeLessThanOrEqual(overflow.inner);
  const dir = process.env.DESIGN_SHOTS;
  if (dir)
    await page.screenshot({
      path: `${dir}/link-list-result-390.png`,
      fullPage: true,
    });
});
