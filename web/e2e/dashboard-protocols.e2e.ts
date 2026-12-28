import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { mockApi } from "./mock.ts";

// GONZBD-281: the dashboard shows the whole downloader first and a section for each protocol in use
// below it, on the desktop and on a phone. The standard mock has every protocol in use. Set
// DESIGN_SHOTS to a directory to save a screenshot of each.

type Theme = "light" | "dark";

async function open(page: Page, theme: Theme, width: number, height: number) {
  await page.setViewportSize({ width, height });
  await page.addInitScript(
    (t) => window.localStorage.setItem("gonzo.theme", t),
    theme,
  );
  await mockApi(page);
  await page.goto("/#/dashboard");
}

async function audit(page: Page) {
  const r = await new AxeBuilder({ page }).analyze();
  const bad = r.violations.filter(
    (v) => v.impact === "serious" || v.impact === "critical",
  );
  expect(
    bad.map((v) => `${v.id}: ${v.nodes.map((n) => n.target).join(" | ")}`),
  ).toEqual([]);
}

const sections = (page: Page) =>
  page.evaluate(() =>
    [...document.querySelectorAll("[data-section]")].map((e) =>
      e.getAttribute("data-section"),
    ),
  );

for (const theme of ["light", "dark"] as Theme[]) {
  test(`dashboard / ${theme} / desktop lists the top cards, then a section for each protocol in use`, async ({
    page,
  }) => {
    await open(page, theme, 1440, 1100);
    await expect(
      page.getByRole("heading", { name: "Active downloads" }),
    ).toBeVisible();
    await expect
      .poll(() => sections(page))
      .toEqual(["usenet", "torrent", "debrid", "web"]);
    for (const name of ["Usenet", "BitTorrent", "Debrid"])
      await expect(
        page.locator(`[data-section] h2 a`).filter({ hasText: name }),
      ).toBeVisible();
    await expect(
      page.getByRole("heading", { name: "By protocol" }),
    ).toBeVisible();
    await page.waitForTimeout(600);
    await audit(page);
    const dir = process.env.DESIGN_SHOTS;
    if (dir)
      await page.screenshot({
        path: `${dir}/dashboard-protocols-1440-${theme}.png`,
        fullPage: true,
      });
  });

  test(`dashboard / ${theme} / 390px phone has the same split, no overflow and touch targets of 44 px`, async ({
    page,
  }) => {
    await open(page, theme, 390, 844);
    await expect(page.getByTestId("md-downloads")).toBeVisible();
    await expect(page.getByTestId("md-volume")).toBeVisible();
    await expect
      .poll(() => sections(page))
      .toEqual(["usenet", "torrent", "debrid", "web"]);
    await page.waitForTimeout(600);
    const w = await page.evaluate(() => ({
      scroll: document.documentElement.scrollWidth,
      inner: window.innerWidth,
    }));
    expect(w.scroll).toBeLessThanOrEqual(w.inner);
    await audit(page);
    const small = await page.evaluate(() => {
      const out: string[] = [];
      for (const el of document.querySelectorAll<HTMLElement>(
        '[data-testid="md-section"] a[href]',
      )) {
        const r = el.getBoundingClientRect();
        if (r.height < 43.5)
          out.push(`${el.textContent?.trim()} ${Math.round(r.height)}`);
      }
      return out;
    });
    expect(small).toEqual([]);
    const dir = process.env.DESIGN_SHOTS;
    if (dir)
      await page.screenshot({
        path: `${dir}/dashboard-protocols-390-${theme}.png`,
        fullPage: true,
      });
  });
}
