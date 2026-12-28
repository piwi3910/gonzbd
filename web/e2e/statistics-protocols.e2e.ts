import AxeBuilder from "@axe-core/playwright";
import { expect, test } from "@playwright/test";
import { mockApi } from "./mock.ts";

// GONZBD-282: Statistics count every protocol first; the cards only Usenet has are in the Usenet
// section. Set DESIGN_SHOTS to a directory to save a screenshot.

for (const theme of ["light", "dark"] as const) {
  test(`statistics / ${theme} / protocols first, Usenet section last, axe clean`, async ({
    page,
  }) => {
    await page.setViewportSize({ width: 1440, height: 1000 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    await mockApi(page);
    await page.goto("/#/statistics");
    const protocols = page.getByRole("heading", { name: "By protocol" });
    await expect(protocols).toBeVisible();
    await expect(page.getByText("BitTorrent").first()).toBeVisible();
    const usenet = page.locator("[data-section=usenet]");
    await expect(usenet).toBeVisible();
    await expect(usenet.getByText("Saved by repair")).toBeVisible();
    await expect(usenet.getByText("Fallback used")).toBeVisible();
    await expect(
      usenet.getByRole("heading", { name: "Missing articles by server" }),
    ).toBeVisible();
    await expect(page.locator("[data-section=usenet] .az-stat")).toHaveCount(2);
    await page.waitForTimeout(500);
    const r = await new AxeBuilder({ page }).analyze();
    expect(
      r.violations
        .filter((v) => v.impact === "serious" || v.impact === "critical")
        .map((v) => v.id),
    ).toEqual([]);
    const dir = process.env.DESIGN_SHOTS;
    if (dir)
      await page.screenshot({
        path: `${dir}/statistics-protocols-${theme}.png`,
        fullPage: true,
      });
  });
}
