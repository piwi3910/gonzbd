import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { mockApi } from "./mock.ts";

// The password list sources of Settings, Post-processing (GONZBD-235) in both
// themes: the list, the editor of a web address and of a file, "Refresh now",
// and the Scheduler's "Refresh password lists" action, each with the same axe
// audit as the other screens. Set DESIGN_SHOTS to a directory to save screenshots.

type Theme = "light" | "dark";
const themes: Theme[] = ["dark", "light"];

async function open(page: Page, theme: Theme, hash: string) {
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.addInitScript(
    (t) => window.localStorage.setItem("gonzbd.theme", t),
    theme,
  );
  const writes = await mockApi(page);
  await page.goto("/" + hash);
  return writes;
}

async function shot(page: Page, name: string, theme: Theme) {
  const dir = process.env.DESIGN_SHOTS;
  if (dir)
    await page.screenshot({
      path: `${dir}/${name}-${theme}.png`,
      fullPage: true,
    });
}

async function axe(page: Page) {
  const found = await new AxeBuilder({ page })
    .withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"])
    .analyze();
  expect(
    found.violations.map((v) => `${v.id}: ${v.nodes.length}`),
    "axe violations",
  ).toEqual([]);
}

for (const theme of themes) {
  test.describe(`password list sources (${theme})`, () => {
    test("lists the sources and adds a web address with a header", async ({
      page,
    }) => {
      const writes = await open(page, theme, "#/settings/pp");
      await expect(
        page.getByRole("heading", { name: "Password list sources" }),
      ).toBeVisible();
      await expect(page.getByText("1,842 passwords")).toBeVisible();
      await expect(page.getByText("the file does not exist")).toBeVisible();
      await expect(page.locator("body")).not.toContainText("Summer2019");
      await shot(page, "password-sources", theme);
      await axe(page);

      await page.getByRole("button", { name: "Add source" }).click();
      await page.getByLabel("Name", { exact: true }).fill("Token list");
      await page
        .getByLabel("Address", { exact: true })
        .fill("https://lists.example/p.txt?t=abc");
      await page.getByLabel("Header name").fill("X-Token");
      await page.getByLabel("Header value").fill("FAKE-HEADER-VALUE-BBBB");
      await page.getByLabel("Refresh", { exact: true }).selectOption("hourly");
      await shot(page, "password-sources-editor", theme);
      await axe(page);
      await page.getByRole("button", { name: "Save", exact: true }).click();
      await expect(page.getByText("Source added")).toBeVisible();
      const post = writes.find(
        (w) =>
          w.method === "POST" &&
          w.path === "/api/v1/settings/postprocess/password-sources",
      );
      expect(JSON.parse(post?.body ?? "{}")).toMatchObject({
        kind: "url",
        header_name: "X-Token",
        interval: "hourly",
      });
      await expect(page.getByText("Token list")).toBeVisible();
    });

    test("adds a file in the config folder", async ({ page }) => {
      await open(page, theme, "#/settings/pp");
      await page.getByRole("button", { name: "Add source" }).click();
      await page
        .getByRole("radio", { name: "File in the config folder" })
        .click();
      await page.getByLabel("File", { exact: true }).fill("passwords/new.txt");
      await expect(
        page.getByRole("button", { name: /Browse/ }).first(),
      ).toBeVisible();
      await shot(page, "password-sources-file", theme);
      await axe(page);
    });

    test("refreshes a source now and everything at once", async ({ page }) => {
      const writes = await open(page, theme, "#/settings/pp");
      await page
        .getByRole("button", { name: "Refresh My own file now" })
        .click();
      await expect(page.getByText("My own file refreshed")).toBeVisible();
      await page.getByRole("button", { name: "Refresh all" }).click();
      await expect(page.getByText("Password lists refreshed")).toBeVisible();
      expect(
        writes.filter((w) => w.path.endsWith("/refresh")).length,
      ).toBeGreaterThanOrEqual(2);
    });

    test("the scheduler offers Refresh password lists", async ({ page }) => {
      await open(page, theme, "#/scheduler");
      await page
        .getByRole("button", { name: /Add rule/ })
        .first()
        .click();
      const action = page.getByLabel("Action");
      await action.selectOption("refresh");
      await expect(page.getByLabel("Until")).toHaveCount(0);
      await expect(
        page.getByText(/Fetches every enabled password list source/),
      ).toBeVisible();
      await shot(page, "scheduler-refresh-passwords", theme);
      await axe(page);
    });
  });
}
