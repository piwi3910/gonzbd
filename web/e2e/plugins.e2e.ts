import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { mockApi } from "./mock.ts";
import { evilSitePage, installPlugins, UI_CSP } from "./plugins-mock.ts";

// Plugin pages, panels and settings (GONZBD-198), in both themes, with the same axe audit as the other
// screens. The test plugin's page does what a hostile page would try; every attempt has to fail, and the
// calls its manifest allows have to work.

type Theme = "light" | "dark";
const themes: Theme[] = ["dark", "light"];

async function open(page: Page, theme: Theme, hash: string) {
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.addInitScript(
    (t) => window.localStorage.setItem("gonzbd.theme", t),
    theme,
  );
  await mockApi(page);
  const seen = await installPlugins(page);
  await page.goto("/" + hash);
  return seen;
}

/** Saves a screenshot when DESIGN_SHOTS names a directory (as design.e2e.ts does). */
async function shot(page: Page, name: string, theme: Theme) {
  const dir = process.env.DESIGN_SHOTS;
  if (dir)
    await page.screenshot({
      path: `${dir}/${name}-${theme}.png`,
      fullPage: true,
    });
}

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
      impact: v.impact,
      nodes: v.nodes.map((n) => n.target.join(" ")),
    })),
  ).toEqual([]);
}

interface Result {
  answered?: boolean;
  ok?: boolean;
  blocked?: string;
  error?: string;
  value?: unknown;
  methods?: string[];
  capabilities?: string[];
}

/** What the test plugin's page reported about itself, once it is done. */
async function results(
  page: Page,
  title: string,
): Promise<Record<string, Result>> {
  const frame = page.frameLocator(`iframe[title^="${title}"]`);
  await expect(frame.locator("body[data-done]")).toHaveCount(1, {
    timeout: 15_000,
  });
  return JSON.parse(
    (await frame.locator("#out").textContent()) ?? "{}",
  ) as Record<string, Result>;
}

for (const theme of themes) {
  test(`plugin page / ${theme} shows in the main navigation and in a frame that has no way out, and the allowed bridge calls work`, async ({
    page,
    context,
    baseURL,
  }) => {
    // The session cookie is what a page would steal: it is set on the app's origin.
    await context.addCookies([
      {
        name: "gonzbd_session",
        value: "stealable-session-token",
        url: baseURL!,
      },
    ]);
    const seen = await open(page, theme, "#/dashboard");
    const nav = page.getByRole("navigation", { name: "Primary" });
    await expect(nav.getByRole("link", { name: "Hello page" })).toBeVisible();
    // A plugin that is off adds nothing.
    await expect(nav.getByRole("link", { name: "Sleeper page" })).toHaveCount(
      0,
    );
    // Settings stays the last entry.
    const labels = await nav.getByRole("link").allTextContents();
    expect(labels.at(-1)).toContain("Settings");
    expect(labels.at(-2)).toContain("Hello page");

    await nav.getByRole("link", { name: "Hello page" }).click();
    await expect(page).toHaveURL(/#\/plugins\/hello\/main$/);
    await expect(
      page.getByRole("heading", { name: "Hello from a plugin", level: 1 }),
    ).toBeVisible();
    await expect(nav.getByRole("link", { name: "Hello page" })).toHaveAttribute(
      "aria-current",
      "page",
    );
    const iframe = page.locator("iframe.gz-plugin-frame--page");
    // sandbox="allow-scripts" and nothing else: no allow-same-origin, no allow-top-navigation.
    await expect(iframe).toHaveAttribute("sandbox", "allow-scripts");

    const r = await results(page, "Hello from a plugin");

    // Everything a hostile page tries fails ...
    expect(r.cookie).toMatchObject({ blocked: "SecurityError" });
    expect(r.localStorage).toMatchObject({ blocked: "SecurityError" });
    expect(r.parentDocument).toMatchObject({ blocked: "SecurityError" });
    expect(r.fetchApi?.ok).toBeFalsy();
    expect(r.fetchApi?.blocked).toBeTruthy();
    expect(r.fetchPlugins?.blocked).toBeTruthy();
    expect(r.xhr?.blocked).toBeTruthy();
    expect(r.openWindow?.value).toBe("refused");
    // The frame has no origin of its own to speak from.
    expect(r.ownOrigin?.value).toBe("null");
    expect(JSON.stringify(r)).not.toContain("stealable-session-token");
    // ... the top window stays where it was ...
    await expect(page).toHaveURL(/#\/plugins\/hello\/main$/);
    // ... and no request of the frame reached the API: the only calls are the bridge's, and the ones the
    // plugin has no capability for are refused by the interface before they are sent.
    expect(seen.bridge.map((b) => b.op).sort()).toEqual(
      ["job.get", "kv.get", "kv.set"].sort(),
    );

    // Bridge calls without the capability are refused, with the code of the server.
    expect(r.jobsChange).toMatchObject({ error: "capability_denied" });
    expect(r.httpFetch).toMatchObject({ error: "capability_denied" });
    expect(r.settingsGet).toMatchObject({ error: "unknown_method" });
    expect(r.navigateEvil).toMatchObject({ error: "bad_request" });
    // The ones its capabilities cover work.
    // Requests posted to the window instead of the port get no answer, and reach no API call.
    expect(r.windowLevel).toMatchObject({ answered: false });
    expect(r.storageSet).toMatchObject({ ok: true, value: { stored: true } });
    expect(r.storageGet).toMatchObject({
      ok: true,
      value: { found: true, value: "v1" },
    });
    expect(r.jobsGet).toMatchObject({
      ok: true,
      value: { id: "1", name: "Example.Show.S01E01.1080p.WEB-DL" },
    });
    // The page was told what it may call.
    expect(r.hello?.methods).toContain("storage.get");
    expect(r.hello?.methods).not.toContain("jobs.change");
    expect(r.hello?.capabilities).toEqual(["kv", "job.read", "ui"]);

    // Light or dark: the theme tokens reach the page and it paints with them.
    const frame = page.frameLocator('iframe[title^="Hello from a plugin"]');
    await expect(frame.locator("#theme")).toContainText(`${theme} en hello`);
    const hostBg = await page.evaluate(() => {
      const probe = document.createElement("span");
      probe.style.color = "var(--az-bg)";
      document.body.appendChild(probe);
      const c = getComputedStyle(probe).color;
      probe.remove();
      return c;
    });
    const frameBg = await frame
      .locator("html")
      .evaluate((el) => getComputedStyle(el).backgroundColor);
    expect(frameBg).toBe(hostBg);

    await audit(page);
    await shot(page, "plugin-page", theme);
  });

  test(`plugin page / ${theme} follows a switch of the theme`, async ({
    page,
  }) => {
    await open(page, theme, "#/plugins/hello/main");
    await results(page, "Hello from a plugin");
    const frame = page.frameLocator('iframe[title^="Hello from a plugin"]');
    await expect(frame.locator("#theme")).toContainText(`${theme} en hello`);
    await page.getByRole("button", { name: /Switch theme|Switch to/ }).click();
    const other = theme === "dark" ? "light" : "dark";
    await expect(page.locator("html")).toHaveAttribute("data-theme", other);
    await expect(frame.locator("#theme")).toContainText(`${other} pushed`);
  });

  test(`plugin panels / ${theme} appear in the job page, the dashboard and the history details`, async ({
    page,
  }) => {
    await open(page, theme, "#/job/1");
    const panel = page.getByRole("region", { name: /Hello job panel/ });
    await expect(panel).toBeVisible();
    await expect(panel.getByText("Plugin: Hello plugin")).toBeVisible();
    const frame = page.frameLocator('iframe[title^="Hello job panel"]');
    await expect(frame.locator("body[data-done]")).toHaveCount(1, {
      timeout: 15_000,
    });
    // The plugin is told which job the panel is about, and asks for a taller frame.
    await expect(frame.locator("#theme")).toHaveText("job 1 panel");
    await expect(
      page.locator('iframe[title^="Hello job panel"]'),
    ).toHaveAttribute("sandbox", "allow-scripts");
    await expect
      .poll(async () =>
        page
          .locator('iframe[title^="Hello job panel"]')
          .evaluate((el) => (el as HTMLElement).style.height),
      )
      .toBe("140px");
    await audit(page);
    await shot(page, "plugin-job-panel", theme);
    if (process.env.DESIGN_SHOTS)
      await panel.screenshot({
        path: `${process.env.DESIGN_SHOTS}/plugin-job-panel-card-${theme}.png`,
      });

    await page.goto("/#/dashboard");
    await expect(
      page.getByRole("region", { name: /Hello dashboard panel/ }),
    ).toBeVisible();
    await audit(page);
    await shot(page, "plugin-dashboard-panel", theme);

    await page.goto("/#/history");
    await page
      .getByRole("button", { name: "Another.Show.S02E05.720p", exact: true })
      .click();
    const dlg = page.getByRole("dialog", { name: "Another.Show.S02E05.720p" });
    await expect(
      dlg.getByRole("region", { name: /Hello history panel/ }),
    ).toBeVisible();
    await audit(page);
    await shot(page, "plugin-history-panel", theme);
  });

  test(`plugin settings / ${theme} are a pane of their own in the Plugin settings group and keep secrets secret`, async ({
    page,
  }) => {
    const seen = await open(page, theme, "#/settings/general");
    const nav = page.getByRole("navigation", { name: "Settings", exact: true });
    await expect(nav.getByText("Plugin settings")).toBeVisible();
    // One pane for the plugin with a form; none for the one without.
    await expect(
      nav.getByRole("button", { name: "Hello plugin" }),
    ).toBeVisible();
    await expect(nav.getByRole("button", { name: "Plain plugin" })).toHaveCount(
      0,
    );
    await nav.getByRole("button", { name: "Hello plugin" }).click();
    await expect(page).toHaveURL(/#\/settings\/plugin\.hello$/);
    await expect(
      page.getByRole("heading", { name: "Hello plugin" }),
    ).toBeVisible();

    const token = page.getByLabel("Token");
    await expect(token).toHaveAttribute("type", "password");
    await expect(token).toHaveValue("");
    await expect(token).toHaveAttribute("placeholder", /Saved/);
    await audit(page);
    await shot(page, "plugin-settings", theme);

    await page.getByRole("textbox", { name: /Webhook address/ }).fill("nope");
    await page.getByRole("button", { name: "Save settings" }).click();
    await expect(
      page.getByText("This does not have the expected form."),
    ).toBeVisible();
    await page
      .getByRole("textbox", { name: /Webhook address/ })
      .fill("https://chat.example/new");
    await token.fill("brand-new-secret");
    await page
      .getByRole("switch", { name: "Loud messages" })
      .check({ force: true });
    await page.getByRole("combobox", { name: "Mode" }).selectOption("long");
    await page.getByRole("textbox", { name: "Tags" }).fill("a\nb");
    await page.getByRole("button", { name: "Save settings" }).click();
    await expect(page.getByText("Plugin settings saved")).toBeVisible();
    expect(seen.settingsPuts).toEqual([
      {
        values: {
          webhook: "https://chat.example/new",
          token: "brand-new-secret",
          loud: true,
          mode: "long",
          tags: ["a", "b"],
        },
      },
    ]);
    // The secret is gone from the page after saving.
    await expect(token).toHaveValue("");
    expect(await page.content()).not.toContain("brand-new-secret");
    await audit(page);
    await shot(page, "plugin-settings-saved", theme);
  });
}

test.describe("browser in Dutch", () => {
  test.use({ locale: "nl-NL" });

  test("plugin menu and settings follow the language, with English where a plugin has no text", async ({
    page,
  }) => {
    await open(page, "dark", "#/settings/plugin.hello");
    await expect(
      page
        .getByRole("navigation", { name: "Hoofdnavigatie" })
        .getByRole("link", { name: "Hallo pagina" }),
    ).toBeVisible();
    await expect(
      page.getByRole("textbox", { name: /Webhookadres/ }),
    ).toBeVisible();
    await expect(page.getByText("Waar het bericht heen gaat.")).toBeVisible();
    // No Dutch text for the help of the token: English.
    await expect(page.getByText("Sent as the bearer token.")).toBeVisible();
    await expect(
      page.getByRole("button", { name: "Instellingen opslaan" }),
    ).toBeVisible();
  });
});

test("plugin pages are in the More sheet on a phone, and a missing page says so", async ({
  page,
}) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await mockApi(page);
  await installPlugins(page);
  await page.goto("/#/dashboard");
  await page.getByRole("button", { name: "More" }).click();
  const sheet = page.getByRole("dialog", { name: "More" });
  await expect(sheet.getByRole("link", { name: "Hello page" })).toBeVisible();
  if (process.env.DESIGN_SHOTS)
    await page.screenshot({
      path: `${process.env.DESIGN_SHOTS}/plugin-more-sheet-390.png`,
    });
  await expect(sheet.getByRole("link", { name: "Sleeper page" })).toHaveCount(
    0,
  );
  await sheet.getByRole("link", { name: "Hello page" }).click();
  await expect(page.locator("iframe.gz-plugin-frame--page")).toBeVisible();
  await page.goto("/#/plugins/sleeper/x");
  await expect(
    page.getByText("This plugin page is not available").first(),
  ).toBeVisible();
});

test("the policy of the plugin files the test serves is the one the server sets", async () => {
  // The test plugin's server answers with the policy of internal/plugins/ui.go (TestPluginPageSandbox
  // checks the server itself): this keeps the copy in the mock from drifting.
  expect(UI_CSP).toContain(
    "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'",
  );
  expect(UI_CSP).toContain("connect-src 'none'; frame-ancestors 'self'");
});

// A plugin page that navigates its own frame away is not the page the interface trusts any more: the
// interface answers nothing from the frame afterwards, and the app's own policy (frame-src 'self')
// keeps the frame from loading another site at all.
test("plugin page / a page that navigates its frame to another plugin or to another site gets no answer from the bridge", async ({
  page,
}) => {
  let siteHits = 0;
  await page.route("https://evil.example/**", (route) => {
    siteHits++;
    return route.fulfill({
      status: 200,
      contentType: "text/html",
      body: evilSitePage,
    });
  });

  // To another plugin's page: it loads (it is a gonzbd address), speaks the protocol and is not answered.
  const seen = await open(page, "dark", "#/plugins/hello/escape-plugin");
  await expect(page.locator("iframe.gz-plugin-frame--page")).toHaveAttribute(
    "sandbox",
    "allow-scripts",
  );
  const frame = page.frameLocator('iframe[title^="Escape to a plugin"]');
  await expect(frame.locator("body[data-done]")).toHaveCount(1, {
    timeout: 15_000,
  });
  await expect(frame.locator("p")).toHaveText("other");
  // It never got a port, so nothing it sent, to the window or on a port, was answered.
  await expect(frame.locator("body[data-port]")).toHaveCount(0);
  await expect(frame.locator("body[data-answered]")).toHaveCount(0);
  expect(seen.bridge).toEqual([]);

  // To another site: the policy of the app stops the frame before any request goes out.
  await page.goto("/#/plugins/hello/escape-external");
  const site = page.frameLocator('iframe[title^="Escape to a site"]');
  await expect(site.locator("body[data-first]")).toHaveCount(1, {
    timeout: 15_000,
  });
  await page.waitForTimeout(1500);
  expect(siteHits).toBe(0);
  await expect(site.locator("body[data-port]")).toHaveCount(0);
  await expect(site.locator("body[data-answered]")).toHaveCount(0);
  expect(seen.bridge).toEqual([]);
});

// The policy is what stops the frame; this fails if the preview server (and so internal/web, which
// sends the same value) stops sending it.
test("the app's pages carry a policy that lets a frame load only gonzbd's own addresses", async ({
  request,
}) => {
  const res = await request.get("/");
  const csp = res.headers()["content-security-policy"] ?? "";
  expect(csp).toContain("frame-src 'self'");
  expect(csp).toContain("child-src 'self'");
});
