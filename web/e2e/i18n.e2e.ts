import AxeBuilder from "@axe-core/playwright";
import { expect, test } from "@playwright/test";
import { layoutIssues } from "./layout-audit.ts";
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

// GONZBD-216: every page in each of the added languages, at the desktop and the
// phone width, without text that is cut off, text over other text or a page
// wider than the screen, and without a font loaded from the network. The
// browser's language picks the interface (the stored choice is "auto").

const LANGUAGES_UNDER_TEST = [
  "de",
  "fr",
  "es",
  "it",
  "pt-BR",
  "pl",
  "sv",
  "cs",
  "zh-CN",
  "ja",
  "ru",
];

const PAGES = [
  "#/dashboard",
  "#/queue",
  "#/job/1",
  "#/job/9",
  "#/add",
  "#/history",
  "#/servers",
  "#/statistics",
  "#/scheduler",
  "#/diagnostics",
  "#/activity",
  "#/settings",
  "#/settings/storage",
  "#/settings/pp",
  "#/settings/backup",
  "#/settings/general",
  "#/settings/network",
  "#/settings/appearance",
  "#/settings/about",
  "#/settings/downloads",
  "#/settings/watch",
  "#/settings/sorting",
  "#/search",
  "#/settings/indexers",
  "#/settings/plugins",
  "#/settings/rss",
  "#/settings/users",
  "#/settings/webhooks",
  "#/settings/app",
  "#/settings/metrics",
  "#/settings/notifications",
  "#/import",
  "#/customize",
];

for (const lang of LANGUAGES_UNDER_TEST) {
  test.describe(`layout in ${lang}`, () => {
    test.use({ locale: lang });
    for (const [width, height] of [
      [1440, 900],
      [390, 844],
    ] as const) {
      test(`every page at ${width}px has no cut-off or overlapping text`, async ({
        page,
      }) => {
        // 33 pages each: the wait per page is short so these tests do not starve
        // the 30 s tests that share the CI shard's CPUs.
        test.setTimeout(240_000);
        const hosts = new Set<string>();
        page.on("request", (r) => hosts.add(new URL(r.url()).host));
        await page.setViewportSize({ width, height });
        await mockApi(page);
        const problems: string[] = [];
        for (const hash of PAGES) {
          await page.goto("/" + hash);
          await expect(page.locator("html")).toHaveAttribute("lang", lang);
          await page.waitForTimeout(250);
          await page.evaluate(() => document.fonts.ready);
          for (const i of await layoutIssues(page))
            problems.push(`${hash} ${i.kind}: ${i.where} | ${i.text}`);
        }
        // The command palette and the shortcuts sheet are dialogs of their own.
        await page.goto("/#/dashboard");
        await page.waitForTimeout(400);
        await page.keyboard.press("Control+k");
        await expect(page.getByRole("dialog")).toBeVisible();
        for (const i of await layoutIssues(page))
          problems.push(`palette ${i.kind}: ${i.where} | ${i.text}`);
        expect(problems).toEqual([]);
        // No font (or anything else) comes from outside the app.
        expect([...hosts]).toEqual([
          "127.0.0.1:" + (process.env.PW_PORT ?? 4173),
        ]);
      });
    }

    test("uses a system font stack that covers the script", async ({
      page,
    }) => {
      await mockApi(page);
      await page.goto("/#/queue");
      const family = await page.evaluate(
        () => getComputedStyle(document.body).fontFamily,
      );
      if (lang === "ja")
        expect(family).toMatch(/Hiragino|Yu Gothic|Noto Sans CJK JP/);
      if (lang === "zh-CN")
        expect(family).toMatch(/PingFang SC|Microsoft YaHei|Noto Sans CJK SC/);
      // Every language has the generic fallbacks the platform fills with its own fonts.
      expect(family).toMatch(/system-ui/);
      // A character of the language is drawn from a real font, not left as a box.
      const covered = await page.evaluate(
        (sample) =>
          document.fonts.check(
            "16px " + getComputedStyle(document.body).fontFamily,
            sample,
          ),
        { ja: "日本語", "zh-CN": "简体中文", ru: "Русский" }[lang] ?? "Aa",
      );
      expect(covered).toBe(true);
    });
  });
}

test.describe("language picker", () => {
  test("marks the added languages as machine drafts and lists them in their own names", async ({
    page,
  }) => {
    await mockApi(page);
    await page.goto("/#/settings/general");
    const picker = page.getByLabel("Language", { exact: true });
    await expect(picker).toBeVisible();
    const labels = await picker.locator("option").allTextContents();
    expect(labels).toContain("English");
    expect(labels).toContain("Nederlands");
    for (const name of [
      "Deutsch",
      "Français",
      "Español",
      "Italiano",
      "Português (Brasil)",
      "Polski",
      "Svenska",
      "Čeština",
      "简体中文",
      "日本語",
      "Русский",
    ])
      expect(labels).toContain(`${name} (machine draft)`);
  });
});
