import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { mockApi } from "./mock.ts";

// The design shell and every design screen at the design's 1440 x 900 viewport,
// in both themes, with the same axe audit as a11y.e2e.ts. Set DESIGN_SHOTS to a
// directory to also save a screenshot of each page for visual comparison.

type Theme = "light" | "dark";

interface Screen {
  name: string;
  hash: string;
  /** Text that shows the screen has rendered. */
  ready: (p: Page) => Promise<void>;
}

const heading = (name: string) => async (p: Page) =>
  void (await expect(p.getByRole("heading", { name, level: 1 })).toBeVisible());

const screens: Screen[] = [
  {
    name: "dashboard",
    hash: "#/dashboard",
    ready: async (p) => {
      await heading("Dashboard")(p);
      await expect(
        p.getByRole("heading", { name: "Throughput" }),
      ).toBeVisible();
      await expect(
        p.getByText("Example.Show.S01E03.1080p.WEB-DL"),
      ).toBeVisible();
    },
  },
  { name: "queue", hash: "#/queue", ready: heading("Queue") },
  {
    name: "job",
    hash: "#/job/9",
    ready: async (p) => {
      await expect(
        p.getByRole("heading", { name: "Properties" }),
      ).toBeVisible();
    },
  },
  { name: "add", hash: "#/add", ready: heading("Add NZBs") },
  { name: "history", hash: "#/history", ready: heading("History") },
  { name: "servers", hash: "#/servers", ready: heading("Servers") },
  { name: "statistics", hash: "#/statistics", ready: heading("Statistics") },
  { name: "scheduler", hash: "#/scheduler", ready: heading("Scheduler") },
  { name: "diagnostics", hash: "#/diagnostics", ready: heading("Diagnostics") },
  { name: "activity", hash: "#/activity", ready: heading("Activity log") },
  { name: "settings", hash: "#/settings", ready: heading("Settings") },
  {
    name: "settings storage",
    hash: "#/settings/storage",
    ready: heading("Storage"),
  },
  {
    name: "settings backup",
    hash: "#/settings/backup",
    ready: heading("Backup"),
  },
  { name: "settings users", hash: "#/settings/users", ready: heading("Users") },
  {
    name: "settings webhooks",
    hash: "#/settings/webhooks",
    ready: heading("Webhooks"),
  },
  { name: "import", hash: "#/import", ready: heading("Import SABnzbd config") },
  { name: "api", hash: "#/api", ready: heading("API and keys") },
  {
    name: "customize",
    hash: "#/customize",
    ready: heading("Customize dashboard"),
  },
  { name: "states", hash: "#/states", ready: heading("States") },
];

async function audit(page: Page) {
  // Entrance animations (palette, dialogs) skew colour contrast while they run.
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
      impact: v.impact,
      nodes: v.nodes.map((n) => n.target.join(" ")),
    })),
  ).toEqual([]);
  const overflow = await page.evaluate(() => ({
    scroll: document.documentElement.scrollWidth,
    inner: window.innerWidth,
  }));
  expect(overflow.scroll).toBeLessThanOrEqual(overflow.inner);
}

async function shot(page: Page, name: string, theme: Theme) {
  const dir = process.env.DESIGN_SHOTS;
  if (dir)
    await page.screenshot({
      path: `${dir}/${name.replace(/\s+/g, "-")}-${theme}.png`,
      fullPage: true,
    });
}

async function open(page: Page, theme: Theme, hash: string) {
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.addInitScript(
    (t) => window.localStorage.setItem("gonzbd.theme", t),
    theme,
  );
  await mockApi(page);
  await page.goto("/" + hash);
}

for (const s of screens) {
  for (const theme of ["dark", "light"] as Theme[]) {
    test(`${s.name} / ${theme} / 1440px renders in the shell and has no serious axe violations`, async ({
      page,
    }) => {
      // A screen without a route, a broken shell landmark, or a contrast bug in either theme fails here.
      await open(page, theme, s.hash);
      await s.ready(page);
      await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
      await expect(
        page.getByRole("navigation", { name: "Primary" }),
      ).toBeVisible();
      await expect(page.getByRole("banner")).toBeVisible();
      await expect(
        page.getByRole("button", { name: "Pause all" }),
      ).toBeVisible();
      await expect(page.getByText("1 of 2 servers up")).toBeVisible();
      await audit(page);
      await shot(page, s.name, theme);
    });
  }
}

for (const theme of ["dark", "light"] as Theme[]) {
  test(`command palette / ${theme} opens with Ctrl+K and is axe clean`, async ({
    page,
  }) => {
    // The palette missing its dialog role, labels or contrast fails here.
    await open(page, theme, "#/dashboard");
    await expect(
      page.getByRole("heading", { name: "Dashboard", level: 1 }),
    ).toBeVisible();
    await page.keyboard.press("Control+k");
    const dlg = page.getByRole("dialog", { name: "Command palette" });
    await expect(dlg).toBeVisible();
    await dlg.getByRole("textbox").fill("pa");
    await expect(dlg.getByRole("option").first()).toBeVisible();
    await audit(page);
    await shot(page, "command-palette", theme);
  });

  test(`shortcuts sheet / ${theme} opens with ? and is axe clean`, async ({
    page,
  }) => {
    // The sheet not opening on "?" or failing contrast fails here.
    await open(page, theme, "#/dashboard");
    await expect(
      page.getByRole("heading", { name: "Dashboard", level: 1 }),
    ).toBeVisible();
    await page.keyboard.press("Shift+?");
    await expect(
      page.getByRole("dialog", { name: "Keyboard shortcuts" }),
    ).toBeVisible();
    await audit(page);
    await shot(page, "shortcuts", theme);
  });
}
