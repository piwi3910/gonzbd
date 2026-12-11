import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { mockApi, type SessionKind } from "./mock.ts";

type Theme = "light" | "dark";

interface View {
  name: string;
  session: SessionKind;
  hash: string;
  /** Brings the view into the state to audit and waits until it is stable. */
  ready: (page: Page) => Promise<void>;
}

const views: View[] = [
  {
    name: "login",
    session: "signedOut",
    hash: "",
    ready: async (p) =>
      void (await expect(
        p.getByRole("heading", { name: "Sign in to gonzbd" }),
      ).toBeVisible()),
  },
  {
    name: "setup",
    session: "setup",
    hash: "",
    ready: async (p) =>
      void (await expect(
        p.getByRole("heading", { name: "Set up gonzbd" }),
      ).toBeVisible()),
  },
  {
    name: "queue",
    session: "authenticated",
    hash: "#/queue",
    ready: async (p) => {
      await expect(
        p.getByRole("progressbar", { name: /Progress of/ }),
      ).toBeVisible();
      await expect(p.getByText("Too many articles are missing")).toBeVisible();
      await p
        .getByRole("region", { name: "Recently failed" })
        .getByText("Technical details")
        .click();
      await expect(p.getByText(/not enough recovery blocks/)).toBeVisible();
    },
  },
  {
    name: "queue with cancel dialog",
    session: "authenticated",
    hash: "#/queue",
    ready: async (p) => {
      await p
        .getByRole("button", { name: /^Cancel Example.Show.S01E02/ })
        .click();
      await expect(
        p.getByRole("dialog", { name: "Cancel this download?" }),
      ).toBeVisible();
    },
  },
  {
    name: "add with a rejected file",
    session: "authenticated",
    hash: "#/add",
    ready: async (p) => {
      await p.getByLabel("NZB files").setInputFiles([
        {
          name: "good.nzb",
          mimeType: "application/x-nzb",
          buffer: Buffer.from("<nzb/>"),
        },
        {
          name: "bad.nzb",
          mimeType: "application/x-nzb",
          buffer: Buffer.from("nope"),
        },
      ]);
      await p.getByRole("button", { name: "Add 2 files to queue" }).click();
      await expect(
        p.getByText("unsupported NZB: bad.nzb: not an NZB document"),
      ).toBeVisible();
      await expect(p.getByText("Added to the queue")).toBeVisible();
    },
  },
  {
    name: "history",
    session: "authenticated",
    hash: "#/history",
    ready: async (p) => {
      await expect(p.getByText("Finished.Movie.2025.2160p")).toBeVisible();
      await p.getByLabel("Outcome").selectOption("completed");
      await p.getByText("History retention").click();
      await expect(p.getByLabel("Keep entries for (days)")).toBeVisible();
    },
  },
  {
    name: "history detail drawer",
    session: "authenticated",
    hash: "#/history",
    ready: async (p) => {
      await p
        .getByRole("button", { name: "Details for Another.Show.S02E05.720p" })
        .click();
      const dlg = p.getByRole("dialog", { name: "Another.Show.S02E05.720p" });
      await expect(dlg).toBeVisible();
      await dlg.getByText(/repair, attempt 1: failed/).click();
      await expect(
        dlg.getByText(/You need 12 more recovery blocks/),
      ).toBeVisible();
      await dlg
        .getByRole("button", { name: "Run post-processing again" })
        .click();
      await expect(dlg.getByText(/downloaded files are gone/)).toBeVisible();
    },
  },
  {
    name: "servers",
    session: "authenticated",
    hash: "#/servers",
    ready: async (p) => {
      await expect(p.getByText("50.0 MiB/s").first()).toBeVisible();
      await p
        .getByRole("button", { name: "Test connection to Primary provider" })
        .click();
      await expect(p.getByText(/Connected: Connected to news/)).toBeVisible();
    },
  },
  {
    name: "diagnostics",
    session: "authenticated",
    hash: "#/diagnostics",
    ready: async (p) => {
      await expect(
        p.getByRole("heading", { name: "Diagnostics" }),
      ).toBeVisible();
      await expect(p.getByText("Primary provider").first()).toBeVisible();
      await expect(p.getByText("network limited")).toBeVisible();
      await expect(p.getByText(/Only one server was tested/)).toBeVisible();
      await expect(p.getByText("Container memory")).toBeVisible();
    },
  },
  {
    name: "servers edit form",
    session: "authenticated",
    hash: "#/servers",
    ready: async (p) => {
      await p.getByRole("button", { name: "Edit Primary provider" }).click();
      await expect(
        p.getByRole("heading", { name: "Edit Primary provider" }),
      ).toBeVisible();
      await p
        .getByRole("button", { name: "Test connection", exact: true })
        .click();
      await expect(
        p.getByText(/Connected: Connected to news/).first(),
      ).toBeVisible();
    },
  },
  {
    name: "servers add form with validation errors",
    session: "authenticated",
    hash: "#/servers",
    ready: async (p) => {
      await p.getByRole("button", { name: "Add server" }).click();
      await p.getByLabel("Port").fill("0");
      await p.getByRole("button", { name: "Save server" }).click();
      await expect(p.getByText("The host name is required")).toBeVisible();
    },
  },
];

const themes: Theme[] = ["light", "dark"];
const widths = [360, 1440];

for (const view of views) {
  for (const theme of themes) {
    for (const width of widths) {
      test(`${view.name} / ${theme} / ${width}px has no serious axe violations and no horizontal scroll`, async ({
        page,
      }) => {
        // A serious contrast, name, role or landmark bug, or content wider than the viewport, fails here.
        await page.setViewportSize({ width, height: 900 });
        await page.addInitScript(
          (t) => window.localStorage.setItem("gonzbd.theme", t),
          theme,
        );
        await mockApi(page, view.session);
        await page.goto("/" + view.hash);
        await view.ready(page);
        await expect(page.locator("html")).toHaveAttribute("data-theme", theme);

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
      });
    }
  }
}

test("follows prefers-color-scheme until the user toggles, and remembers the choice", async ({
  page,
}) => {
  // Ignoring the OS preference, the toggle, or its persistence would fail one of these steps.
  await page.emulateMedia({ colorScheme: "dark" });
  await mockApi(page);
  await page.goto("/#/queue");
  await expect(page.getByRole("heading", { name: "Queue" })).toBeVisible();
  const bg = () =>
    page.evaluate(() => getComputedStyle(document.body).backgroundColor);
  expect(await bg()).toBe("rgb(15, 18, 23)");
  const toggle = page.getByRole("button", { name: "Dark mode" });
  await expect(toggle).toHaveAttribute("aria-pressed", "true");
  await toggle.click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  expect(await bg()).toBe("rgb(244, 245, 247)");
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  expect(await page.evaluate(() => localStorage.getItem("gonzbd.theme"))).toBe(
    "light",
  );
});

test("shell shows speed from the stream, the bandwidth limit and a reconnect indicator", async ({
  page,
}) => {
  // Dropping the SSE speed, the /status limit, or the reconnecting state would fail here.
  await mockApi(page);
  await page.goto("/#/queue");
  const status = page.getByRole("group", { name: "Download status" });
  await expect(status.getByText("40.0 MiB/s")).toBeVisible();
  await expect(status.getByText("Limit 50.0 MiB/s")).toBeVisible();
  // The mocked stream ends right after its first events, as a dropped connection would.
  await expect(status.getByRole("status")).toHaveText(/Reconnecting/);
});
