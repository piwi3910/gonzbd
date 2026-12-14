import AxeBuilder from "@axe-core/playwright";
import { expect, test } from "@playwright/test";
import { mockApi } from "./mock.ts";

// GONZBD-192: the interface follows the browser's language, or the person's
// own choice in Settings > General, and stays accessible in Dutch.

test.describe("browser in Dutch", () => {
  test.use({ locale: "nl-NL" });

  test("opens in Dutch, formats numbers for the language and passes axe", async ({
    page,
  }) => {
    await mockApi(page);
    await page.goto("/#/queue");
    await expect(page.locator("html")).toHaveAttribute("lang", "nl");
    await expect(
      page.getByRole("navigation").getByText("Wachtrij").first(),
    ).toBeVisible();
    await expect(page.getByText("Queue", { exact: true })).toHaveCount(0);
    for (const scheme of ["light", "dark"] as const) {
      await page.emulateMedia({ colorScheme: scheme });
      // Let the colour transitions of the shell finish before measuring.
      await page.waitForTimeout(400);
      const res = await new AxeBuilder({ page }).analyze();
      expect(res.violations, scheme).toEqual([]);
    }
  });

  test("a stored English choice wins over the browser", async ({ page }) => {
    await mockApi(page);
    await page.addInitScript(() =>
      localStorage.setItem("gonzbd.language", "en"),
    );
    await page.goto("/#/queue");
    await expect(page.locator("html")).toHaveAttribute("lang", "en");
  });
});

test.describe("browser in English", () => {
  test.use({ locale: "en-US" });

  test("the language setting switches the whole interface and is kept", async ({
    page,
  }) => {
    const writes = await mockApi(page);
    await page.goto("/#/settings/general");
    await expect(page.locator("html")).toHaveAttribute("lang", "en");
    await page.getByLabel("Language").selectOption("nl");
    await expect(page.locator("html")).toHaveAttribute("lang", "nl");
    await expect(page.getByLabel("Taal")).toBeVisible();
    expect(
      writes.some(
        (w) =>
          w.method === "PUT" &&
          w.path === "/api/v1/me/preferences" &&
          w.body?.includes('"language":"nl"'),
      ),
    ).toBe(true);
    expect(
      await page.evaluate(() => localStorage.getItem("gonzbd.language")),
    ).toBe("nl");
    await page.reload();
    await expect(page.getByLabel("Taal")).toBeVisible();
  });
});
