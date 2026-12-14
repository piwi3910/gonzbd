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

  test("system health, speed tests and Sorting are in Dutch and pass axe", async ({
    page,
  }) => {
    await mockApi(page);
    await page.goto("/#/diagnostics");
    const health = page.getByRole("region", { name: "Systeemstatus" });
    await expect(health.getByText("3 om te bekijken")).toBeVisible();
    // A finding is worded from its code and facts, in Dutch.
    await expect(
      health.getByText("Er kan niet in een map worden geschreven"),
    ).toBeVisible();
    await expect(
      health.getByText(
        /De tijdelijke map \(\/tmp\/gonzbd\): permission denied\./,
      ),
    ).toBeVisible();
    await expect(
      health.getByRole("link", { name: "Opslaginstellingen openen" }).first(),
    ).toHaveAttribute("href", "#/settings/storage");
    await expect(
      page.getByRole("region", { name: "Snelheidstests" }),
    ).toBeVisible();
    await expect(page.getByText("System health")).toHaveCount(0);
    await expect(page.getByText("Speed tests")).toHaveCount(0);
    expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);

    await page.goto("/#/settings/sorting");
    await expect(
      page.getByRole("heading", { name: "Sorteren", exact: true }),
    ).toBeVisible();
    await expect(
      page.getByRole("button", { name: "Sorteerregel toevoegen" }),
    ).toBeVisible();
    await expect(page.getByText("Sorting", { exact: true })).toHaveCount(0);
    await expect(page.getByText("Stands for")).toHaveCount(0);
    expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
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
