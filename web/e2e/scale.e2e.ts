import {
  expect,
  test,
  type APIRequestContext,
  type Locator,
  type Page,
} from "@playwright/test";

// TestUILiveAndScale (GONZBD-96.1). Run with `npm run test:scale`: it needs a
// real Gonzo, started by playwright.scale.config.ts through
// test/uiscale/cmd/seed-serve with 5,000 queued jobs, 5,000 finished jobs, one
// job that really downloads from a fake news server, and a proxy that can cut
// the event stream. Nothing is mocked.

const USER = "admin";
const PASSWORD = "correct horse battery";

/** Targets (see docs: UI responsiveness is not in the ADR, so these are proposed here). */
const INPUT_P95_MS = 100; // event handler + next paint, p95
const RENDER_MS = 3000; // navigation to a populated 5,000-job queue

interface Api {
  get<T>(path: string): Promise<T>;
  post(path: string, data?: unknown): Promise<void>;
  put(path: string, data: unknown): Promise<void>;
  submit(name: string): Promise<void>;
}

async function newApi(
  playwright: {
    request: { newContext: (o: object) => Promise<APIRequestContext> };
  },
  baseURL: string,
): Promise<Api> {
  const ctx = await playwright.request.newContext({ baseURL });
  const origin = { Origin: baseURL };
  const login = await ctx.post("/api/v1/auth/login", {
    data: { username: USER, password: PASSWORD },
    headers: origin,
  });
  expect(login.ok()).toBe(true);
  const sess = (await (await ctx.get("/api/v1/auth/session")).json()) as {
    csrfToken: string;
  };
  const headers = { ...origin, "X-CSRF-Token": sess.csrfToken };
  return {
    async get<T>(path: string) {
      const r = await ctx.get(path);
      expect(r.ok(), path).toBe(true);
      return (await r.json()) as T;
    },
    async post(path, data) {
      const r = await ctx.post(path, { data, headers });
      expect(r.ok(), `POST ${path}: ${r.status()}`).toBe(true);
    },
    async put(path, data) {
      const r = await ctx.put(path, { data, headers });
      expect(r.ok(), `PUT ${path}: ${r.status()}`).toBe(true);
    },
    async submit(base) {
      const name = `${base}.${Math.random().toString(36).slice(2, 8)}`;
      const id = `${name}-${Date.now()}-${Math.random().toString(36).slice(2)}@uiscale`;
      const nzb = `<?xml version="1.0" encoding="UTF-8"?><nzb xmlns="http://www.newzbin.com/DTD/2003/nzb"><file poster="u" date="1700000000" subject="${name} yEnc (1/1)"><groups><group>alt.binaries.test</group></groups><segments><segment bytes="1000" number="1">${id}</segment></segments></file></nzb>`;
      const r = await ctx.post("/api/v1/jobs", {
        headers,
        multipart: {
          nzb: {
            name: `${name}.nzb`,
            mimeType: "application/x-nzb",
            buffer: Buffer.from(nzb),
          },
        },
      });
      expect(r.status(), await r.text()).toBe(201);
    },
  };
}

/** Signs the page in through the same endpoint the login form uses. */
async function signIn(page: Page, baseURL: string) {
  const r = await page.request.post("/api/v1/auth/login", {
    data: { username: USER, password: PASSWORD },
    headers: { Origin: baseURL },
  });
  expect(r.ok()).toBe(true);
}

/** Records Event Timing entries (input latency) and long tasks in the page. */
async function observeInput(page: Page) {
  await page.evaluate(() => {
    const w = window as unknown as {
      __perf: {
        events: { name: string; duration: number; delay: number }[];
        longTasks: number[];
      };
    };
    w.__perf = { events: [], longTasks: [] };
    new PerformanceObserver((list) => {
      for (const e of list.getEntries() as PerformanceEventTiming[])
        w.__perf.events.push({
          name: e.name,
          duration: e.duration,
          delay: e.processingStart - e.startTime,
        });
    }).observe({ type: "event", durationThreshold: 16, buffered: false });
    new PerformanceObserver((list) => {
      for (const e of list.getEntries()) w.__perf.longTasks.push(e.duration);
    }).observe({ type: "longtask", buffered: false });
  });
}

interface InputStats {
  sent: number;
  p95: number;
  max: number;
  maxDelay: number;
  longTasks: number;
  longTaskMax: number;
}

/**
 * Event Timing only reports events slower than 16 ms, so the events that were
 * sent but not reported count as 0 ms for the percentile.
 */
async function inputStats(page: Page, sent: number): Promise<InputStats> {
  const raw = await page.evaluate(
    () =>
      (
        window as unknown as {
          __perf: {
            events: { duration: number; delay: number }[];
            longTasks: number[];
          };
        }
      ).__perf,
  );
  const durations = raw.events.map((e) => e.duration).sort((a, b) => a - b);
  const all = [
    ...Array<number>(Math.max(0, sent - durations.length)).fill(0),
    ...durations,
  ];
  const p95 = all.length
    ? all[Math.min(all.length - 1, Math.ceil(all.length * 0.95) - 1)]!
    : 0;
  return {
    sent,
    p95,
    max: durations.at(-1) ?? 0,
    maxDelay: Math.max(0, ...raw.events.map((e) => e.delay)),
    longTasks: raw.longTasks.length,
    longTaskMax: Math.max(0, ...raw.longTasks),
  };
}

/** Presses `key` until `target` has focus; fails if the keyboard cannot reach it. */
async function tabTo(page: Page, target: Locator, key = "Tab", max = 120) {
  for (let i = 0; i < max; i++) {
    const focused = await target
      .evaluate((el) => el === document.activeElement)
      .catch(() => false);
    if (focused) return;
    await page.keyboard.press(key);
  }
  throw new Error(`could not reach ${target} with the keyboard`);
}

/**
 * Something that has focus shows it: an outline of 2 px or more, or (the design
 * system's text inputs) a solid box-shadow ring of 2 px or more around it.
 */
async function expectFocusRing(page: Page) {
  // Text inputs fade their ring in, so read it until it has settled.
  await expect
    .poll(
      () =>
        page.evaluate(() => {
          const el = document.activeElement;
          if (!el || el === document.body) return "nothing has focus";
          const s = getComputedStyle(el);
          const shadow = /\b0px 0px 0px (\d+(?:\.\d+)?)px\b/.exec(s.boxShadow);
          const outlined =
            s.outlineStyle !== "none" && parseFloat(s.outlineWidth) >= 2;
          return outlined || (shadow && parseFloat(shadow[1]!) >= 2)
            ? "ring"
            : `no ring: outline ${s.outlineStyle} ${s.outlineWidth}, shadow ${s.boxShadow}`;
        }),
      { timeout: 2000 },
    )
    .toBe("ring");
}

const num = (s: string | null) => Number((s ?? "").replace(/[^\d]/g, ""));

test.describe("TestUILiveAndScale", () => {
  test.describe.configure({ mode: "serial" });

  let api: Api;
  test.beforeAll(async ({ playwright, baseURL }) => {
    api = await newApi(playwright, baseURL!);
  });
  test.beforeEach(async ({ page, baseURL }) => {
    await signIn(page, baseURL!);
  });

  test("a 5,000-job queue renders fast and typing stays responsive while it updates", async ({
    page,
  }, info) => {
    const t0 = Date.now();
    await page.goto("/#/downloads");
    await expect(
      page.getByRole("heading", { level: 2, name: /^Downloads/ }),
    ).toContainText(/5[,.]?0\d\d/);
    await expect(
      page.getByRole("link", { name: "Lead.Download.2160p" }),
    ).toBeVisible();
    const renderMs = Date.now() - t0;
    const rendered = await page.evaluate(() => ({
      rows: document.querySelectorAll("tr[data-job]").length,
      nodes: document.getElementsByTagName("*").length,
    }));
    console.log(
      `queue: ${rendered.rows} rows / ${rendered.nodes} DOM nodes for the 5,000-job queue, ready in ${renderMs} ms`,
    );
    expect(renderMs).toBeLessThan(RENDER_MS);
    expect(rendered.rows).toBeLessThanOrEqual(100); // paged, not 5,000 rows
    info.annotations.push({
      type: "queue-render-ms",
      description: String(renderMs),
    });

    // Page through the queue with the keyboard while progress events stream in.
    await observeInput(page);
    const pager = page.getByRole("navigation", { name: "Pagination" }).first();
    const next = pager.getByRole("button", { name: "Next page" });
    await next.focus();
    let sent = 0;
    for (let i = 1; i <= 12; i++) {
      await page.keyboard.press("Enter");
      sent += 2; // keydown + keyup
      await expect(pager).toContainText(`${i * 50 + 1}`);
      await expect(
        page
          .getByRole("link", {
            name: new RegExp(
              `S\\d+E${String(i * 50 - 1).padStart(4, "0")}|Queued.Show`,
            ),
          })
          .first(),
      ).toBeVisible();
    }
    const paging = await inputStats(page, sent);
    console.log(`queue paging: ${JSON.stringify(paging)}`);
    expect(paging.p95).toBeLessThan(INPUT_P95_MS);

    // Typing in the History search box (5,000 finished jobs) while the queue
    // keeps receiving events.
    await page.goto("/#/history");
    await expect(
      page.getByRole("heading", { name: /^Finished jobs/ }),
    ).toContainText(/\d,\d{3}/);
    await observeInput(page);
    const search = page.getByRole("searchbox");
    await search.focus();
    const word = "S18E0407";
    await page.keyboard.type(word, { delay: 30 });
    sent = word.length * 3; // keydown, keypress/input, keyup
    await expect(
      page.getByRole("table", { name: "Finished jobs" }).locator("tbody tr"),
    ).toHaveCount(1);
    const typing = await inputStats(page, sent);
    console.log(`history search typing: ${JSON.stringify(typing)}`);
    expect(typing.p95).toBeLessThan(INPUT_P95_MS);
    info.annotations.push({
      type: "input-p95-ms",
      description: `${paging.p95.toFixed(0)} paging, ${typing.p95.toFixed(0)} typing`,
    });
  });

  test("the job screen reads the files, articles and servers of a job that really downloads", async ({
    page,
  }) => {
    // GONZBD-129: the engine's per-article state, not a mock, feeds the views.
    const q = await api.get<{ jobs: { id: string; name: string }[] }>(
      "/api/v1/queue?state=downloading&limit=5",
    );
    const lead = q.jobs.find((j) => j.name === "Lead.Download.2160p");
    expect(lead, "the seeded job that downloads").toBeTruthy();
    const id = lead!.id;
    const files = await api.get<{
      total: number;
      files: { name: string; segments: number }[];
    }>(`/api/v1/jobs/${id}/files`);
    expect(files.total).toBeGreaterThan(0);
    expect(files.files[0]!.segments).toBeGreaterThan(0);
    const map = await api.get<{
      total_articles: number;
      buckets: number;
      cells: {
        done: number;
        in_flight: number;
        missing: number;
        missing_recoverable: number;
        pending: number;
      }[];
    }>(`/api/v1/jobs/${id}/articles?buckets=100`);
    expect(map.buckets).toBeLessThanOrEqual(100);
    const sum = map.cells.reduce(
      (a, c) =>
        a +
        c.done +
        c.in_flight +
        c.missing +
        c.missing_recoverable +
        c.pending,
      0,
    );
    expect(sum).toBe(map.total_articles);
    await expect
      .poll(
        async () =>
          (
            await api.get<{ servers: { bytes: number }[] }>(
              `/api/v1/jobs/${id}/servers`,
            )
          ).servers.reduce((a, s) => a + s.bytes, 0),
        { timeout: 20_000 },
      )
      .toBeGreaterThan(0);
    const why = await api.get<{ title: string }>(`/api/v1/jobs/${id}/explain`);
    expect(why.title.length).toBeGreaterThan(0);

    await page.goto(`/#/job/${id}`);
    await expect(
      page.getByRole("heading", { name: "Lead.Download.2160p", level: 1 }),
    ).toBeVisible();
    await expect(
      page.getByRole("img", { name: /^Article map: / }),
    ).toBeVisible();
    await expect(
      page.getByRole("heading", { name: "Where the bytes came from" }),
    ).toBeVisible();
  });

  test("all five views update live without a reload", async ({ page }) => {
    await page.goto("/#/downloads");
    await page.evaluate(
      () => ((window as unknown as { __noReload: boolean }).__noReload = true),
    );
    const stillSamePage = async () =>
      expect(
        await page.evaluate(
          () => (window as unknown as { __noReload?: boolean }).__noReload,
        ),
      ).toBe(true);
    const go = async (hash: string) => {
      await page.evaluate((h) => (window.location.hash = h), hash); // client-side route change
      await stillSamePage();
    };

    // Queue: progress of the downloading job moves, and a submission appears.
    const lead = page.getByRole("row").filter({
      has: page.getByRole("link", { name: "Lead.Download.2160p" }),
    });
    // The downloaded column reads "done / total" and grows while it downloads.
    const stats = lead.locator('td[data-col="size"]');
    await expect(stats).toContainText(" / ");
    const before = await stats.textContent();
    await expect
      .poll(async () => stats.textContent(), { timeout: 15_000 })
      .not.toBe(before);
    const total = num(
      await page
        .getByRole("heading", { level: 2, name: /^Downloads/ })
        .textContent(),
    );
    await api.submit("Live.Queue.Submission");
    await expect(
      page.getByRole("heading", { level: 2, name: /^Downloads/ }),
    ).toContainText((total + 1).toLocaleString("en-US"), { timeout: 15_000 });
    await stillSamePage();

    // History: a job finished by another client shows up.
    await go("#/history");
    const finished = page.getByRole("heading", { name: /^Finished jobs/ });
    await expect(finished).toContainText(/\d,\d{3}/);
    const histBefore = num(await finished.textContent());
    const queue = await api.get<{ jobs: { id: string }[] }>(
      "/api/v1/queue?limit=1&offset=2500",
    );
    await api.post(`/api/v1/jobs/${queue.jobs[0]!.id}/cancel`);
    await expect(finished).toContainText(
      (histBefore + 1).toLocaleString("en-US"),
      {
        timeout: 15_000,
      },
    );

    // Servers: the per-server counters move while the lead job downloads.
    await go("#/sources/usenet");
    const downloaded = page
      .locator(".gz-stat")
      .filter({ hasText: "Today" })
      .locator(".gz-stat__v")
      .first();
    await expect(downloaded).toBeVisible();
    const dBefore = await downloaded.textContent();
    await expect
      .poll(async () => downloaded.textContent(), { timeout: 15_000 })
      .not.toBe(dBefore);

    // Diagnostics: pushed metrics samples change the totals.
    await go("#/diagnostics");
    const pipeline = page
      .getByRole("heading", { name: "Pipeline" })
      .locator("xpath=ancestor::section[1]");
    await expect(pipeline).toBeVisible();
    const mBefore = await pipeline.textContent();
    await expect
      .poll(async () => pipeline.textContent(), { timeout: 20_000 })
      .not.toBe(mBefore);

    // Settings: a bandwidth limit set by another client replaces the shown value.
    await go("#/settings/downloads");
    const limit = page
      .getByRole("form", { name: "Bandwidth limit" })
      .getByLabel("Limit");
    await expect(limit).toBeEnabled();
    // A new installation shows speeds in bits: 25,000,000 B/s is 200 Mbit/s.
    await api.put("/api/v1/status", { bandwidth_limit: 25_000_000 });
    await expect(limit).toHaveValue("200", { timeout: 15_000 });
    await api.put("/api/v1/status", { bandwidth_limit: 0 });
    await expect(limit).toHaveValue("0", { timeout: 15_000 });
    await stillSamePage();
  });

  test("the UI recovers when the event stream drops", async ({
    page,
    request,
    baseURL,
  }) => {
    await page.goto("/#/downloads");
    const info = () =>
      request
        .get("/__uiscale/info")
        .then((r) => r.json() as Promise<{ sse: number; drops: number }>);
    await expect.poll(async () => (await info()).sse).toBe(1);
    const lead = page.getByRole("row").filter({
      has: page.getByRole("link", { name: "Lead.Download.2160p" }),
    });
    const stats = lead.locator('td[data-col="size"]');
    await expect(stats).toContainText(" / ");
    const total = num(
      await page
        .getByRole("heading", { level: 2, name: /^Downloads/ })
        .textContent(),
    );
    const drops = (await info()).drops;

    // Cut the stream and keep it down for 3 s, then change state meanwhile.
    expect(
      (
        await request.post("/__uiscale/drop-sse?hold=3000", {
          headers: { Origin: baseURL! },
        })
      ).status(),
    ).toBe(204);
    await expect.poll(async () => (await info()).drops).toBe(drops + 1);
    await expect(
      page.getByRole("status").filter({ hasText: "Reconnecting" }).first(),
    ).toBeVisible({ timeout: 5000 });
    await api.submit("Missed.While.Disconnected");

    // The stream returns by itself, the status notice goes, the missed job is
    // fetched again (hello triggers a refetch) and progress moves again.
    await expect(
      page.getByRole("status").filter({ hasText: "Reconnecting" }),
    ).toHaveCount(0, { timeout: 20_000 });
    await expect(
      page.getByRole("heading", { level: 2, name: /^Downloads/ }),
    ).toContainText((total + 1).toLocaleString("en-US"), { timeout: 15_000 });
    await expect
      .poll(async () => (await info()).sse, { timeout: 10_000 })
      .toBe(1);
    const after = await stats.textContent();
    await expect
      .poll(async () => stats.textContent(), { timeout: 15_000 })
      .not.toBe(after);

    // Diagnostics reads the same stream: it keeps updating after a second drop.
    await page.evaluate(() => (window.location.hash = "#/diagnostics"));
    const pipeline = page
      .getByRole("heading", { name: "Pipeline" })
      .locator("xpath=ancestor::section[1]");
    await expect(pipeline).toBeVisible();
    await request.post("/__uiscale/drop-sse", {
      headers: { Origin: baseURL! },
    });
    const mBefore = await pipeline.textContent();
    await expect
      .poll(async () => pipeline.textContent(), { timeout: 20_000 })
      .not.toBe(mBefore);
  });

  for (const theme of ["light", "dark"] as const) {
    test(`every view works with the keyboard alone in the ${theme} theme`, async ({
      page,
    }) => {
      // The saved preference wins over the local copy, so save the theme too.
      await api.put("/api/v1/me/preferences", { theme });
      await page.addInitScript(
        (t) => window.localStorage.setItem("gonzo.theme", t),
        theme,
      );
      await page.goto("/#/downloads");
      await expect(
        page.getByRole("heading", { name: "Downloads", level: 1 }),
      ).toBeVisible();
      await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
      const nav = page.getByRole("navigation", { name: "Primary" });

      const open = async (name: string, heading: string) => {
        // Back from wherever focus is, as a keyboard user would.
        await tabTo(page, nav.getByRole("link", { name }), "Shift+Tab", 400);
        await expectFocusRing(page);
        await page.keyboard.press("Enter");
        await expect(
          page.getByRole("heading", { name: heading, level: 1 }),
        ).toBeVisible();
        await expect(page.locator("main")).toBeFocused();
      };
      // Queue: Next page.
      const pager = page
        .getByRole("navigation", { name: "Pagination" })
        .first();
      await tabTo(page, pager.getByRole("button", { name: "Next page" }));
      await expectFocusRing(page);
      await page.keyboard.press("Space");
      await expect(pager).toContainText(/51.100 of 5[,.]?0\d\d/);

      // History: search for one release.
      await open("History", "History");
      await tabTo(page, page.getByRole("searchbox"));
      await expectFocusRing(page);
      await page.keyboard.type("S10E0909", { delay: 20 });
      await expect(
        page.getByRole("table", { name: "Finished jobs" }).locator("tbody tr"),
      ).toHaveCount(1);

      // Sources, opening on Usenet: the Add server button focuses the form; Cancel clears it.
      await open("Sources", "Usenet");
      await tabTo(page, page.getByRole("button", { name: "Add server" }));
      await expectFocusRing(page);
      await page.keyboard.press("Enter");
      await expect(page.getByLabel("Display name")).toBeFocused();
      await page.keyboard.type("Draft");
      await tabTo(
        page,
        page.getByRole("button", { name: "Cancel", exact: true }),
      );
      await expectFocusRing(page);
      await page.keyboard.press("Enter");
      await expect(page.getByLabel("Display name")).toHaveValue("");

      // Diagnostics: reach the benchmark button.
      await open("Diagnostics", "Diagnostics");
      await tabTo(
        page,
        page.getByRole("button", { name: "Run benchmark" }).first(),
      );
      await expectFocusRing(page);

      // Settings: reach a pane from the settings menu.
      await open("Settings", "Settings");
      await tabTo(
        page,
        page
          .getByRole("navigation", { name: "Settings" })
          .getByRole("button", { name: "Backup and import" }),
      );
      await expectFocusRing(page);
      await page.keyboard.press("Enter");
      await expect(
        page.getByRole("heading", { name: "Backups", exact: true }),
      ).toBeVisible();
    });
  }
});
