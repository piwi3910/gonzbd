import {
  chromium,
  expect,
  test,
  type BrowserContext,
  type Page,
} from "@playwright/test";
import { mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { ADD_KEY, NZB_KEY, startFake, type Fake } from "./fakegonzbd.ts";

const dist = join(import.meta.dirname, "..", "dist", "chrome");

let fake: Fake;
let context: BrowserContext;
let profile: string;
let optionsUrl: string;

test.beforeAll(async () => {
  fake = await startFake();
  profile = await mkdtemp(join(tmpdir(), "gonzbd-ext-"));
  context = await chromium.launchPersistentContext(profile, {
    channel: "chromium",
    args: [`--disable-extensions-except=${dist}`, `--load-extension=${dist}`],
  });
  const worker =
    context.serviceWorkers()[0] ??
    (await context.waitForEvent("serviceworker"));
  optionsUrl = `chrome-extension://${new URL(worker.url()).host}/options.html`;
});

test.afterAll(async () => {
  await context.close();
  await fake.close();
  await rm(profile, { recursive: true, force: true });
});

async function openOptions(): Promise<Page> {
  const page = await context.newPage();
  await page.goto(optionsUrl);
  return page;
}

async function connect(page: Page, key: string): Promise<void> {
  await page.fill("#address", fake.address);
  await page.fill("#key", key);
  await page.click("#save");
}

test("the options page is in the browser's language and holds the key as a password field", async () => {
  const page = await openOptions();
  await expect(page.locator("h1")).toHaveText("Download with gonzbd");
  await expect(page.locator("#key")).toHaveAttribute("type", "password");
  for (const id of ["catchNzb", "catchTorrent", "catchMagnet"]) {
    await expect(page.locator(`#${id}`)).not.toBeChecked();
  }
  await page.close();
});

test("a key that is unknown is reported", async () => {
  const page = await openOptions();
  await connect(page, "wrong");
  await expect(page.locator("#status")).toHaveText(/does not know this key/);
  await expect(page.locator("#status")).toHaveClass("error");
  await page.close();
});

test("an NZB-only key connects but cannot list categories", async () => {
  const page = await openOptions();
  await connect(page, NZB_KEY);
  await expect(page.locator("#status")).toHaveText(/cannot list categories/);
  await expect(page.locator("#status")).toHaveClass("ok");
  await page.close();
});

test("an add-only key connects, sees the categories, and keeps the key in local storage only", async () => {
  const page = await openOptions();
  await connect(page, ADD_KEY);
  await expect(page.locator("#status")).toHaveText(
    /Connected\. The key can add downloads and see 2 categories/,
  );
  const stored = await page.evaluate(async () => ({
    local: await chrome.storage.local.get(null),
    sync: await chrome.storage.sync?.get(null),
  }));
  expect(stored.local).toMatchObject({ address: fake.address, key: ADD_KEY });
  expect(JSON.stringify(stored.sync ?? {})).not.toContain(ADD_KEY);
  // The background script read the categories for the menu with the key.
  await expect
    .poll(() =>
      fake.calls.some(
        (c) =>
          c.method === "GET" &&
          c.path === "/api/v1/categories" &&
          c.key === ADD_KEY,
      ),
    )
    .toBe(true);
  await page.close();
});

test("sends one NZB link through the URL add endpoint, with the category", async () => {
  const page = await openOptions();
  fake.calls.length = 0;
  const out = await page.evaluate(() =>
    chrome.runtime.sendMessage({
      type: "add",
      links: ["https://indexer.example/get/a.nzb"],
      category: "tv",
    }),
  );
  expect(out).toMatchObject({ ok: true, key: "sent" });
  const post = fake.calls.find((c) => c.path === "/api/v1/jobs");
  expect(post).toMatchObject({
    method: "POST",
    key: ADD_KEY,
    url: "https://indexer.example/get/a.nzb",
    category: "tv",
  });
  await page.close();
});

test("sends a magnet link through the link list and shows gonzbd's answer", async () => {
  const page = await openOptions();
  fake.calls.length = 0;
  const out = await page.evaluate(() =>
    chrome.runtime.sendMessage({
      type: "add",
      links: ["magnet:?xt=urn:btih:abc"],
    }),
  );
  expect(out).toMatchObject({ ok: false, key: "unsupported" });
  expect(
    fake.calls.find((c) => c.path === "/api/v1/jobs/links")?.links,
  ).toEqual(["magnet:?xt=urn:btih:abc"]);
  await page.close();
});

test("never sends a link that is not http, https or magnet", async () => {
  const page = await openOptions();
  fake.calls.length = 0;
  const out = await page.evaluate(() =>
    chrome.runtime.sendMessage({
      type: "add",
      links: ["javascript:alert(1)", "file:///etc/passwd"],
    }),
  );
  expect(out).toMatchObject({ ok: false, key: "nothingToSend" });
  expect(
    fake.calls.filter((c) => c.path.startsWith("/api/v1/jobs")),
  ).toHaveLength(0);
  await page.close();
});

test("installs with the minimum permissions and no access to pages", async () => {
  const page = await openOptions();
  const granted = await page.evaluate(() => chrome.permissions.getAll());
  expect(granted.permissions?.sort()).toEqual([
    "contextMenus",
    "notifications",
    "storage",
  ]);
  // Only the loopback test origin of this build: no page access, no <all_urls>.
  expect(granted.origins).toEqual(["http://127.0.0.1/*"]);
  await page.close();
});
