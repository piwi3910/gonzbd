import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { mockApi } from "./mock.ts";

// GONZBD-193: gonzbd installs as an app. The pane is Settings > "Phone and
// desktop app" (it holds "Install as app"; there is no install control under
// Appearance). The page is the production build, so the manifest, the icons
// and the service worker are the files the Go binary embeds.
// The other e2e files run with service workers blocked; these tests need one.
test.use({ serviceWorkers: "allow" });

async function openApp(page: Page, theme: "dark" | "light" = "dark") {
  await page.addInitScript(
    (t) => window.localStorage.setItem("gonzbd.theme", t),
    theme,
  );
  await mockApi(page);
  await page.goto("/#/settings/app");
  await expect(
    page.getByRole("heading", { name: "Phone and desktop app" }),
  ).toBeVisible();
}

/** What Chromium fires when the app is installable. */
async function fireInstallPrompt(page: Page) {
  await page.evaluate(() => {
    const w = window as unknown as { __installed?: string };
    const e = new Event("beforeinstallprompt", { cancelable: true });
    Object.assign(e, {
      prompt: () => {
        w.__installed = "prompted";
        return Promise.resolve();
      },
      userChoice: Promise.resolve({ outcome: "accepted" }),
    });
    window.dispatchEvent(e);
  });
}

test("the page links a manifest that is installable: JSON, icons that load, relative addresses", async ({
  page,
  request,
}) => {
  // A missing manifest link, a wrong content type, an icon that 404s or an
  // absolute address (which breaks installs below a base URL) fails here.
  await openApp(page);
  const href = await page
    .locator('link[rel="manifest"]')
    .evaluate((l) => (l as HTMLLinkElement).href);
  const res = await request.get(href);
  expect(res.status()).toBe(200);
  expect(res.headers()["content-type"]).toMatch(/json/);
  const m = await res.json();
  expect(m.display).toBe("standalone");
  expect(m.start_url).toBe("./");
  expect(m.scope).toBe("./");
  const purposes = m.icons.map(
    (i: { sizes: string; purpose?: string }) =>
      `${i.sizes}:${i.purpose ?? "any"}`,
  );
  expect(purposes).toEqual(
    expect.arrayContaining(["192x192:any", "512x512:any", "512x512:maskable"]),
  );
  for (const i of m.icons) {
    const r = await request.get(new URL(i.src, href).href);
    expect(r.status(), i.src).toBe(200);
    expect(r.headers()["content-type"]).toBe("image/png");
  }
  expect(m.shortcuts.map((s: { name: string }) => s.name)).toEqual([
    "Queue",
    "History",
    "Add NZB",
  ]);
  // Both theme colours are announced to the browser chrome.
  await expect(page.locator('meta[name="theme-color"]')).toHaveCount(2);
});

test("the service worker caches the app shell under a build-versioned name and never an API response", async ({
  page,
}) => {
  // A worker that caches /api, or one without the build in its cache name
  // (a new release would then keep serving old files), fails here.
  await openApp(page);
  await page.evaluate(() => navigator.serviceWorker.ready);
  // The worker controls the page after it claims it; reload so the page's own
  // requests pass through it, then let the shell be cached.
  await page.reload();
  await expect(
    page.getByRole("heading", { name: "Phone and desktop app" }),
  ).toBeVisible();
  const shell = () =>
    page.evaluate(async () => {
      const names = await caches.keys();
      const urls: string[] = [];
      for (const k of names)
        for (const r of await (await caches.open(k)).keys()) urls.push(r.url);
      return {
        names,
        js: urls.some((u) => /\/assets\/.+\.js$/.test(u)),
        index: urls.some((u) => new URL(u).pathname === "/"),
        icon: urls.some((u) => u.endsWith("/icons/icon-192.png")),
        api: urls.filter((u) => /\/api\//.test(u)),
      };
    });
  await expect.poll(async () => (await shell()).js).toBe(true);
  const got = await shell();
  // The other cache is the button texts of push notifications (GONZBD-239): no
  // file, no API response, and it is not the shell cache a release replaces.
  const shellCaches = got.names.filter((n) => n.startsWith("gonzbd-shell-"));
  expect(shellCaches).toHaveLength(1);
  expect(shellCaches[0]).toMatch(/^gonzbd-shell-[0-9a-f]{12}$/);
  expect(got.names.filter((n) => !n.startsWith("gonzbd-shell-"))).toEqual(
    got.names.length > 1 ? ["gonzbd-push-labels"] : [],
  );
  expect(got.index).toBe(true);
  expect(got.icon).toBe(true);
  expect(got.api).toEqual([]);
  // Offline, the installed app still opens from the cache.
  await page.context().setOffline(true);
  await page.goto("/");
  await expect(page.locator("#root")).toBeAttached();
  await expect(page).toHaveTitle(/gonzbd/); // the app booted, not the browser offline page
  await page.context().setOffline(false);
});

test("Install app offers the browser's install prompt and runs it once", async ({
  page,
}) => {
  // Without the beforeinstallprompt handler there is no button; a button that
  // does not call prompt() installs nothing.
  await openApp(page);
  await expect(page.getByRole("button", { name: "Install app" })).toHaveCount(
    0,
  );
  await fireInstallPrompt(page);
  const install = page.getByRole("button", { name: "Install app" });
  await expect(install).toBeVisible();
  await install.click();
  await expect
    .poll(() =>
      page.evaluate(
        () => (window as never as { __installed?: string }).__installed,
      ),
    )
    .toBe("prompted");
  await expect(page.getByText("gonzbd is being installed")).toBeVisible();
  // The event is single-use: the button goes away.
  await expect(page.getByRole("button", { name: "Install app" })).toHaveCount(
    0,
  );
  // The QR code stays available for phones.
  await expect(
    page.getByRole("button", { name: "Show QR code" }),
  ).toBeVisible();
});

test("an installed app says so instead of offering the install again", async ({
  page,
}) => {
  await openApp(page);
  await fireInstallPrompt(page);
  await expect(page.getByRole("button", { name: "Install app" })).toBeVisible();
  await page.evaluate(() => window.dispatchEvent(new Event("appinstalled")));
  await expect(
    page.getByText("gonzbd is installed on this device"),
  ).toBeVisible();
  await expect(page.getByRole("button", { name: "Install app" })).toHaveCount(
    0,
  );
});

test.describe("on an iPhone, which has no install prompt", () => {
  test.use({
    userAgent:
      "Mozilla/5.0 (iPhone; CPU iPhone OS 17_4 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.4 Mobile/15E148 Safari/604.1",
  });
  test("Settings tells how to Add to Home Screen", async ({ page }) => {
    await openApp(page);
    await expect(
      page.getByText("Tap Share in Safari, then choose Add to Home Screen"),
    ).toBeVisible();
    await expect(page.getByRole("button", { name: "Install app" })).toHaveCount(
      0,
    );
  });
});

for (const theme of ["dark", "light"] as const) {
  test(`the install row is axe clean in ${theme}`, async ({ page }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await openApp(page, theme);
    await fireInstallPrompt(page);
    await expect(
      page.getByRole("button", { name: "Install app" }),
    ).toBeVisible();
    const r = await new AxeBuilder({ page }).analyze();
    expect(
      r.violations.filter(
        (v) => v.impact === "serious" || v.impact === "critical",
      ),
    ).toEqual([]);
  });
}
