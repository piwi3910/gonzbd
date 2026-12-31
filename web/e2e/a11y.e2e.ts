import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { mockApi, type SessionKind } from "./mock.ts";

type Theme = "light" | "dark";

interface View {
  name: string;
  session: SessionKind;
  hash: string;
  /** The widths to audit; the standard pair when left out. */
  widths?: number[];
  /** Brings the view into the state to audit and waits until it is stable. */
  ready: (page: Page) => Promise<void>;
}

/** Adds the Peers by country card in Customize and leaves it, so the dashboard shows it (GONZBD-335). */
async function addPeersCard(p: Page) {
  await p.getByRole("button", { name: /^Add card/ }).click();
  await p.getByRole("button", { name: "Add Peers by country" }).click();
  await p.getByRole("button", { name: "Done" }).click();
  await expect(
    p.getByRole("heading", { name: "Peers by country" }),
  ).toBeVisible();
}

const views: View[] = [
  {
    name: "login",
    session: "signedOut",
    hash: "",
    ready: async (p) =>
      void (await expect(
        p.getByRole("heading", { name: "Sign in to Gonzo" }),
      ).toBeVisible()),
  },
  {
    name: "setup",
    session: "setup",
    hash: "",
    ready: async (p) =>
      void (await expect(
        p.getByRole("heading", { name: "Set up Gonzo" }),
      ).toBeVisible()),
  },
  {
    name: "queue",
    session: "authenticated",
    hash: "#/downloads",
    ready: async (p) => {
      await expect(p.getByRole("table")).toBeVisible();
      await expect(
        p.getByRole("link", { name: "Example.Show.S01E01.1080p.WEB-DL" }),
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
    hash: "#/downloads",
    ready: async (p) => {
      await p
        .getByRole("button", { name: /^More actions for Example.Show.S01E02/ })
        .click();
      await p.getByRole("menuitem", { name: "Remove…" }).click();
      await expect(
        p.getByRole("dialog", { name: "Remove this download?" }),
      ).toBeVisible();
      // The dialog fades in; colours are only final once it has.
      await p.evaluate(() =>
        Promise.all(
          document
            .getAnimations()
            .filter(
              (x) => x.effect?.getComputedTiming().iterations !== Infinity,
            )
            .map((x) => x.finished.catch(() => undefined)),
        ),
      );
    },
  },
  {
    name: "add dialog with a duplicate and a rejected file",
    session: "authenticated",
    hash: "#/add",
    ready: async (p) => {
      await p
        .getByTestId("dropzone")
        .getByLabel("Download files")
        .setInputFiles(
          ["good.nzb", "dup.nzb", "bad.nzb"].map((name) => ({
            name,
            mimeType: "application/x-nzb",
            buffer: Buffer.from("<nzb/>"),
          })),
        );
      await expect(p.getByText("1 duplicate", { exact: true })).toBeVisible();
      await expect(
        p.getByText("unsupported NZB: bad.nzb: not an NZB document"),
      ).toBeVisible();
      await p.getByRole("button", { name: "Add anyway" }).click();
      await expect(p.getByText("1 duplicate will be added")).toBeVisible();
      // The dialog fades in; colours are only final once it has.
      await p.evaluate(() =>
        Promise.all(
          document
            .getAnimations()
            .filter(
              (x) => x.effect?.getComputedTiming().iterations !== Infinity,
            )
            .map((x) => x.finished.catch(() => undefined)),
        ),
      );
    },
  },
  {
    name: "history",
    session: "authenticated",
    hash: "#/history",
    ready: async (p) => {
      await expect(
        p.getByRole("button", {
          name: "Finished.Movie.2025.2160p",
          exact: true,
        }),
      ).toBeVisible();
      await p.getByRole("tab", { name: /Completed/ }).click();
      await expect(p.getByLabel("Keep history for")).toBeVisible();
    },
  },
  {
    name: "history detail drawer",
    session: "authenticated",
    hash: "#/history",
    ready: async (p) => {
      await p
        .getByRole("button", { name: "Another.Show.S02E05.720p", exact: true })
        .click();
      const dlg = p.getByRole("dialog", { name: "Another.Show.S02E05.720p" });
      await expect(dlg).toBeVisible();
      await dlg.getByText(/repair, attempt 1: failed/).click();
      await expect(
        dlg.getByText(/You need 12 more recovery blocks/),
      ).toBeVisible();
      await expect(dlg.getByText("Primary provider")).toBeVisible();
      await dlg.getByRole("button", { name: "Retry post-processing" }).click();
      await expect(dlg.getByText(/downloaded files are gone/)).toBeVisible();
    },
  },
  {
    name: "servers",
    session: "authenticated",
    hash: "#/usenet",
    ready: async (p) => {
      await expect(p.getByText("50.0 MiB/s").first()).toBeVisible();
      await expect(p.getByText("Down", { exact: true })).toBeVisible();
      await expect(p.getByText(/connection refused/)).toBeVisible();
      await p.getByRole("button", { name: "Test Primary provider" }).click();
      await expect(p.getByText("Connected in 212 ms")).toBeVisible();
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
      await expect(p.getByText("Memory · container")).toBeVisible();
      await expect(
        p.getByText("Likely limit: provider throughput"),
      ).toBeVisible();
    },
  },
  {
    name: "servers edit form",
    session: "authenticated",
    hash: "#/usenet",
    ready: async (p) => {
      await p.getByRole("button", { name: "Edit Primary provider" }).click();
      await expect(
        p.getByRole("heading", { name: "Edit Primary provider" }),
      ).toBeVisible();
      await p.getByRole("button", { name: "Test", exact: true }).click();
      await expect(p.getByText("Connected in 212 ms")).toBeVisible();
      await expect(
        p.getByText(/TLS 1\.3, certificate valid until/),
      ).toBeVisible();
    },
  },
  {
    name: "servers add form with validation errors",
    session: "authenticated",
    hash: "#/usenet",
    ready: async (p) => {
      await p.getByRole("button", { name: "Add server" }).click();
      await p.getByLabel("Port").fill("0");
      await p.getByRole("button", { name: "Save server" }).click();
      await expect(p.getByText("The host name is required")).toBeVisible();
    },
  },
  {
    name: "settings",
    session: "authenticated",
    hash: "#/settings/arr",
    ready: async (p) => {
      await expect(
        p.getByText("Sonarr v4.0.11", { exact: true }),
      ).toBeVisible();
      await expect(p.getByLabel("API key", { exact: true })).toHaveValue(
        "************abcd",
      );
      await expect(
        p.getByRole("heading", { name: "API keys per app" }),
      ).toBeVisible();
    },
  },
  {
    name: "settings downloads without a schedule card",
    session: "authenticated",
    hash: "#/settings/downloads",
    ready: async (p) => {
      await expect(
        p.getByRole("button", { name: "Open scheduler" }),
      ).toHaveCount(0);
      await expect(p.getByLabel("Limit", { exact: true })).toBeEnabled();
    },
  },
  {
    name: "settings storage with validation errors",
    session: "authenticated",
    hash: "#/settings/storage",
    ready: async (p) => {
      await p.getByRole("button", { name: "Edit category software" }).click();
      await p.getByLabel("Speed cap for this category").selectOption("custom");
      await p.getByLabel("Custom speed cap (MiB/s)").fill("plenty");
      await p.getByRole("button", { name: "Save category" }).click();
      await expect(p.getByText(/Enter a speed in MiB\/s/)).toBeVisible();
      await p.getByRole("button", { name: "Add category" }).click();
      await p.getByRole("button", { name: "Save category" }).click();
      await expect(p.getByText(/Enter a name for the category/)).toBeVisible();
    },
  },
  {
    name: "settings default category editor",
    session: "authenticated",
    hash: "#/settings/storage",
    ready: async (p) => {
      await p.getByRole("button", { name: "Edit category *" }).click();
      await expect(
        p.getByRole("heading", { name: "Edit category · default" }),
      ).toBeInViewport();
      await expect(
        p.getByLabel("Output folder", { exact: true }),
      ).toBeFocused();
      await expect(p.getByLabel("Name", { exact: true })).toBeDisabled();
      await expect(p.getByText(/cannot be renamed or deleted/)).toBeVisible();
    },
  },
  {
    name: "scheduler with a rule error",
    session: "authenticated",
    hash: "#/scheduler",
    ready: async (p) => {
      await p.getByRole("button", { name: "Edit Evenings" }).click();
      await p.getByLabel("From").fill("6pm");
      await p.getByRole("button", { name: "Save rule" }).click();
      await expect(p.getByText(/Enter a time as HH:MM/)).toBeVisible();
    },
  },
  {
    name: "settings api key regenerate dialog",
    session: "authenticated",
    hash: "#/settings/arr",
    ready: async (p) => {
      await p.getByRole("button", { name: "Regenerate NZB key" }).click();
      await expect(
        p.getByRole("dialog", { name: "Regenerate the NZB key?" }),
      ).toBeVisible();
    },
  },
  {
    name: "settings delete category dialog",
    session: "authenticated",
    hash: "#/settings/storage",
    ready: async (p) => {
      await p.getByRole("button", { name: "Delete category audio" }).click();
      await expect(
        p.getByRole("dialog", { name: "Delete category audio?" }),
      ).toBeVisible();
    },
  },
  {
    name: "settings backup restore dialog",
    session: "authenticated",
    hash: "#/settings/backup",
    ready: async (p) => {
      await p
        .getByRole("button", { name: "Restore pre-import-sabnzbd.tar.gz" })
        .click();
      await expect(p.getByText("Downloads pause during restore")).toBeVisible();
    },
  },
  {
    name: "import preview",
    session: "authenticated",
    hash: "#/import",
    ready: async (p) => {
      await p.getByLabel("SABnzbd config file (sabnzbd.ini)").setInputFiles({
        name: "sabnzbd.ini",
        mimeType: "text/plain",
        buffer: Buffer.from("[misc]\n"),
      });
      await p.getByRole("button", { name: "Preview import" }).click();
      await expect(p.getByText("Matches Bravo US")).toBeVisible();
      await p.getByText(/All settings in the file/).click();
      await expect(p.getByText("scripts are never run")).toBeVisible();
    },
  },
  {
    name: "dashboard peers by country as a list",
    session: "authenticated",
    hash: "#/customize",
    // The phone has its own dashboard without Customize.
    widths: [1440],
    ready: async (p) => {
      await addPeersCard(p);
      await expect(p.getByText("Belgium")).toBeVisible();
      await expect(p.getByRole("link", { name: "DB-IP" })).toBeVisible();
    },
  },
  {
    name: "dashboard peers by country as a table",
    session: "authenticated",
    hash: "#/customize",
    widths: [1440],
    ready: async (p) => {
      await addPeersCard(p);
      // The table alternative is a button away from the keyboard: focus it and press Enter.
      await p.getByRole("button", { name: "Show as table" }).focus();
      await p.keyboard.press("Enter");
      await expect(
        p.getByRole("region", { name: "Peers by country, as a table" }),
      ).toBeVisible();
      await expect(p.getByRole("rowheader", { name: "Belgium" })).toBeVisible();
      await expect(
        p.getByRole("columnheader", { name: "Peers" }),
      ).toBeVisible();
    },
  },
  {
    name: "import result",
    session: "authenticated",
    hash: "#/import",
    ready: async (p) => {
      await p.getByLabel("SABnzbd config file (sabnzbd.ini)").setInputFiles({
        name: "sabnzbd.ini",
        mimeType: "text/plain",
        buffer: Buffer.from("[misc]\n"),
      });
      await p.getByRole("button", { name: "Preview import" }).click();
      await p.getByRole("button", { name: /^Apply \d+ settings?$/ }).click();
      await expect(p.getByText("Import finished.")).toBeVisible();
      await expect(
        p.getByRole("button", { name: "Roll back this import" }),
      ).toBeVisible();
    },
  },
];

const themes: Theme[] = ["light", "dark"];
const widths = [360, 1440];

for (const view of views) {
  for (const theme of themes) {
    for (const width of view.widths ?? widths) {
      test(`${view.name} / ${theme} / ${width}px has no serious axe violations and no horizontal scroll`, async ({
        page,
      }) => {
        // A serious contrast, name, role or landmark bug, or content wider than the viewport, fails here.
        await page.setViewportSize({ width, height: 900 });
        await page.addInitScript(
          (t) => window.localStorage.setItem("gonzo.theme", t),
          theme,
        );
        await mockApi(page, view.session);
        await page.goto("/" + view.hash);
        await view.ready(page);
        await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
        // A dialog fades in; contrast measured mid-animation is not what users see.
        await page.evaluate(() =>
          Promise.all(
            document
              .getAnimations()
              .filter((a) => a.effect?.getTiming().iterations !== Infinity)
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
      });
    }
  }
}

test("the HTTPS certificate section works with the keyboard only and its controls have names", async ({
  page,
}) => {
  // A control of the section that Tab cannot reach, one without a label, or a confirmation that cannot be answered from the keyboard fails here.
  await mockApi(page);
  await page.goto("/#/settings/network");
  const sw = page.getByRole("switch", {
    name: "Serve HTTPS with a certificate",
  });
  await expect(sw).toBeVisible();
  for (const name of [
    "Domain names",
    "Email address (optional)",
    "Certificate authority",
    "HTTPS address",
    "Proof of the domain",
    "Extra address for the HTTP proof",
  ])
    await expect(page.getByLabel(name, { exact: true })).toBeVisible();

  const tabTo = async (target: ReturnType<Page["locator"]>) => {
    for (let i = 0; i < 120; i++) {
      if (await target.evaluate((el) => el === document.activeElement)) return;
      await page.keyboard.press("Tab");
    }
    throw new Error("not reachable with the keyboard");
  };
  await tabTo(sw);
  await page.keyboard.press("Space");
  await expect(sw).toBeChecked();
  await tabTo(page.getByLabel("Domain names", { exact: true }));
  await page.keyboard.type("gonzo.example.com");
  await tabTo(page.getByRole("button", { name: "Save HTTPS settings" }));
  await page.keyboard.press("Enter");
  const dialog = page.getByRole("dialog", { name: "Turn on HTTPS?" });
  await expect(dialog).toBeVisible();
  // the buttons wait for the terms; Escape closes the dialog without saving
  await expect(
    dialog.getByRole("button", { name: "Turn on HTTPS" }),
  ).toBeDisabled();
  await page.keyboard.press("Escape");
  await expect(dialog).toHaveCount(0);
  await page.getByRole("button", { name: "Save HTTPS settings" }).focus();
  await page.keyboard.press("Enter");
  const accept = dialog.getByRole("checkbox", {
    name: "I accept the terms of service",
  });
  await expect(accept).toBeVisible();
  await tabTo(accept);
  await page.keyboard.press("Space");
  await tabTo(dialog.getByRole("button", { name: "Turn on HTTPS" }));
  await page.keyboard.press("Enter");
  await expect(page.getByText("HTTPS settings saved")).toBeVisible();
  await expect(page.getByTestId("https-names")).toHaveText("gonzo.example.com");
});

test("follows prefers-color-scheme until the user toggles, and remembers the choice", async ({
  page,
}) => {
  // Ignoring the OS preference, the toggle, or its persistence would fail one of these steps.
  await page.emulateMedia({ colorScheme: "dark" });
  await mockApi(page);
  await page.goto("/#/downloads");
  await expect(
    page.getByRole("heading", { name: "Downloads", exact: true }),
  ).toBeVisible();
  const bg = () =>
    page.evaluate(() => getComputedStyle(document.body).backgroundColor);
  expect(await bg()).toBe("rgb(9, 13, 20)");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await page.getByRole("button", { name: "Switch theme" }).click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  expect(await bg()).toBe("rgb(245, 247, 249)");
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  expect(await page.evaluate(() => localStorage.getItem("gonzo.theme"))).toBe(
    "light",
  );
});

test("shell shows speed from the stream, the bandwidth limit and a reconnect indicator", async ({
  page,
}) => {
  // Dropping the SSE speed, the /status limit, or the reconnecting state would fail here.
  await mockApi(page);
  await page.goto("/#/downloads");
  const status = page.getByRole("group", { name: "Download status" });
  await expect(status.getByText("40.0 MiB/s")).toBeVisible();
  await expect(status.getByText("Limit 50.0 MiB/s")).toBeVisible();
  // The mocked stream ends right after its first events, as a dropped connection would.
  await expect(status.getByRole("status")).toHaveText(/Reconnecting/);
});

test("a speed is read with its full unit, not the abbreviation", async ({
  page,
}) => {
  // GONZBD-354. Fails if the speed is exposed as "MiB/s" to assistive technology.
  await mockApi(page);
  await page.goto("/#/downloads");
  const status = page.getByRole("group", { name: "Download status" });
  await expect(status.getByText("40.0 MiB/s")).toBeVisible();
  const tree = await status.locator(".gz-speed").ariaSnapshot();
  expect(tree).toContain("40.0 mebibytes per second");
  expect(tree).not.toContain("MiB/s");
});

test("the header limit opens a menu of limits and a custom limit, axe clean", async ({
  page,
}) => {
  // A badge that cannot be clicked, a menu without presets or a custom limit that is not sent would fail here.
  const writes = await mockApi(page);
  await page.goto("/#/downloads");
  const status = page.getByRole("group", { name: "Download status" });
  await status.getByRole("button", { name: "Limit 50.0 MiB/s" }).click();
  const menu = page.getByRole("menu");
  for (const name of [
    "No limit",
    "25 MiB/s",
    "50 MiB/s",
    "100 MiB/s",
    "Custom…",
  ])
    await expect(menu.getByRole("menuitem", { name })).toBeVisible();
  // The menu fades in; measure contrast once it is fully drawn.
  await menu.evaluate((el) =>
    Promise.all(el.getAnimations({ subtree: true }).map((a) => a.finished)),
  );
  // Serious and critical only, as for the views above: the menu panel sits in
  // a body portal outside the landmarks, which the best-practice "region" rule flags.
  const { violations } = await new AxeBuilder({ page }).analyze();
  expect(
    violations.filter((v) => v.impact === "serious" || v.impact === "critical"),
  ).toEqual([]);
  await menu.getByRole("menuitem", { name: "Custom…" }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("Limit").fill("75");
  await dialog.getByRole("button", { name: "Set limit" }).click();
  await expect
    .poll(() =>
      writes.some(
        (w) =>
          w.method === "PUT" &&
          w.path === "/api/v1/status" &&
          JSON.parse(w.body ?? "null")?.bandwidth_limit === 75 * 1024 * 1024,
      ),
    )
    .toBe(true);
  await expect(page.getByText("LIVE", { exact: true })).toHaveCount(0);
});
