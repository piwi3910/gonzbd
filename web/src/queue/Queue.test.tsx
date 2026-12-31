import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import type { Job } from "../api/types.ts";
import { Shell } from "../shell/Shell.tsx";
import {
  idleStatus,
  queueJob,
  queueList,
  queueSummary,
} from "../test/fixtures.ts";
import { FakeEventSource, mockApi, session } from "../test/helpers.ts";

// The pane is the job area's; here it only has to appear with the id the address names.
vi.mock("../job/JobPane.tsx", () => ({
  JobPane: ({ id, onClose }: { id: string; onClose: () => void }) => (
    <div data-testid="pane">
      pane of {id}
      <button onClick={onClose}>close pane</button>
    </div>
  ),
}));

const jobs = () =>
  queueList([
    queueJob("a", {
      state: "downloading",
      bytes: 2000,
      bytes_total: 2000,
      bytes_done: 500,
      speed: 2048,
      eta_seconds: 90,
      files_total: 4,
      files_done: 1,
    }),
    queueJob("b", { priority: 1 }),
    queueJob("c", { state: "paused" }),
    queueJob("d", {
      state: "waiting_for_space",
      needs_space_bytes: 31 * 1024 ** 3,
    }),
  ]);

/** The queue's own settings sit behind a button; open them. */
async function openControls() {
  await userEvent.click(
    await screen.findByRole("button", { name: "Queue controls" }),
  );
}

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi({
    "GET /api/v1/queue": jobs(),
    "GET /api/v1/queue/summary": queueSummary({
      total: 4,
      counts: {
        ...queueSummary().counts,
        waiting_for_space: 1,
      },
    }),
    "GET /api/v1/history": { total: 0, limit: 10, offset: 0, jobs: [] },
    "GET /api/v1/seeding": { total: 0, jobs: [] },
    "GET /api/v1/queue/order": {
      placement: "priority",
      small_first: true,
      small_seconds: 60,
    },
    "GET /api/v1/line-speed": {
      bytes_per_sec: 0,
      measured: false,
      samples: 0,
      small_bytes: 0,
    },
    "GET /api/v1/status": idleStatus,
    "GET /api/v1/categories": {
      categories: [
        { name: "tv", dir: "tv", priority: 0, post_process: 3 },
        { name: "movies", dir: "movies", priority: 0, post_process: 3 },
      ],
    },
    "POST /api/v1/jobs/b/pause": queueJob("b", { state: "paused" }),
    "POST /api/v1/jobs/c/resume": queueJob("c"),
    "POST /api/v1/jobs/bulk": {
      action: "pause",
      ok: 2,
      failed: 0,
      results: [],
    },
    "PATCH /api/v1/jobs/b": queueJob("b"),
    "PUT /api/v1/status": { ...idleStatus, downloads_paused: true },
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Shell session={session} onLogout={() => undefined} />);
  return api;
}

const gets = (calls: { method: string; path: string; search: string }[]) =>
  calls.filter((c) => c.method === "GET" && c.path === "/api/v1/queue");
const bodies = (
  calls: { method: string; path: string; body: unknown }[],
  method: string,
  path: string,
) =>
  calls
    .filter((c) => c.method === method && c.path === path)
    .map((c) => JSON.parse(c.body as string));
const row = (name: string) =>
  screen.getByRole("link", { name }).closest("tr")! as HTMLElement;

beforeEach(() => {
  FakeEventSource.reset();
  vi.stubGlobal("EventSource", FakeEventSource);
  window.location.hash = "#/downloads";
  setCsrfToken("tok");
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("Queue screen", () => {
  // A required server that is down pauses the downloads; the banner says why.
  it("shows the reason when a required server holds the downloads", async () => {
    setup({
      "GET /api/v1/queue/summary": queueSummary({
        total: 4,
        next_blocked: {
          job_id: "",
          name: "",
          state: "",
          reason: "required_server_down",
          detail:
            "required server News One is unreachable; downloads resume when it answers",
        },
      }),
    });
    expect(
      await screen.findByText(
        "Downloads are paused: a required server is unreachable",
      ),
    ).toBeTruthy();
    expect(screen.getByText(/News One is unreachable/)).toBeTruthy();
  });

  // Tabs, counts, badges and the totals line come from the summary and the entries.
  it("shows the state tabs with counts, a badge per row and the totals", async () => {
    setup();
    await screen.findByRole("link", { name: "Show b" });
    const tabs = screen.getByRole("group", { name: "Status" });
    expect(within(tabs).getByRole("button", { name: /All\s*4/ })).toBeTruthy();
    expect(
      within(tabs).getByRole("button", { name: /Paused\s*1/ }),
    ).toBeTruthy();
    expect(
      within(tabs).getByRole("button", { name: /Needs attention\s*1/ }),
    ).toBeTruthy();
    expect(within(row("Show a")).getByText("Downloading")).toBeTruthy();
    expect(within(row("Show a")).getByText("1 of 4 files")).toBeTruthy();
    expect(within(row("Show a")).getByText("2.0 KiB/s")).toBeTruthy();
    expect(within(row("Show a")).getByText("1m 30s")).toBeTruthy();
    expect(within(row("Show b")).getByText("High")).toBeTruthy();
    expect(within(row("Show d")).getByText("Waiting for space")).toBeTruthy();
    expect(within(row("Show d")).getByText(/needs 31.0 GiB free/)).toBeTruthy();
    expect(screen.getByText(/all done around/)).toBeTruthy();
  });

  // GONZBD-274: every row names its protocol; a job without a kind is an NZB.
  it("shows the protocol badge of each kind in the rows", async () => {
    const kinds = ["nzb", "torrent", "debrid", "http", "remote"] as const;
    const names = ["Usenet", "BitTorrent", "Debrid", "HTTP", "Remote files"];
    setup({
      "GET /api/v1/queue": queueList([
        ...kinds.map((k) => queueJob(k, { source_kind: k })),
        queueJob("old"),
      ]),
    });
    await screen.findByRole("link", { name: "Show old" });
    kinds.forEach((k, i) => {
      const badge = row(`Show ${k}`).querySelector(`[data-kind=${k}]`);
      expect(badge?.getAttribute("aria-label"), k).toBe(names[i]);
    });
    expect(
      row("Show old")
        .querySelector("[data-kind=nzb]")
        ?.getAttribute("aria-label"),
    ).toBe("Usenet");
  });

  // The protocol filter lists every protocol (even those without a job), narrows the list and lives in the address.
  it("filters by protocol, keeps the choice in the address and keeps it over a reload", async () => {
    const mixed = [
      queueJob("n", { source_kind: "nzb" }),
      queueJob("t", { source_kind: "torrent" }),
    ];
    const answer = ({ url }: { url: URL }) => {
      const k = url.searchParams.get("kind");
      const js = mixed.filter((j) => !k || j.source_kind === k);
      return { ...queueList(js), kinds: ["nzb", "torrent"] };
    };
    const first = setup({ "GET /api/v1/queue": answer });
    const group = await screen.findByRole("group", { name: "Protocol" });
    // Every protocol in a fixed order, although the server lists jobs of two only.
    expect(
      within(group)
        .getAllByRole("button")
        .map((o) => o.textContent),
    ).toEqual([
      "All protocols",
      "Usenet",
      "BitTorrent",
      "Debrid",
      "HTTP",
      "Remote files",
    ]);
    expect(gets(first.calls)[0]!.search).not.toContain("kind=");
    await userEvent.click(
      within(group).getByRole("button", { name: "BitTorrent" }),
    );
    await waitFor(() =>
      expect(gets(first.calls).at(-1)!.search).toContain("kind=torrent"),
    );
    await waitFor(() => expect(screen.queryByText("Show n")).toBeNull());
    expect(screen.getByText("Show t")).toBeTruthy();
    expect(window.location.hash).toBe("#/downloads?kind=torrent");

    // A reload: the same address gives the same filter, before anything is chosen.
    cleanup();
    const again = setup({ "GET /api/v1/queue": answer });
    await screen.findByText("Show t");
    expect(gets(again.calls)[0]!.search).toContain("kind=torrent");
    expect(
      within(screen.getByRole("group", { name: "Protocol" }))
        .getByRole("button", { name: "BitTorrent" })
        .getAttribute("aria-pressed"),
    ).toBe("true");
    expect(screen.queryByText("Show n")).toBeNull();

    // Back to all protocols drops it from the address.
    await userEvent.click(
      within(screen.getByRole("group", { name: "Protocol" })).getByRole(
        "button",
        { name: "All protocols" },
      ),
    );
    await waitFor(() => expect(window.location.hash).toBe("#/downloads"));
    expect(await screen.findByText("Show n")).toBeTruthy();
  });

  it("lists every protocol even when the server has jobs of one only, and ignores a kind that does not exist", async () => {
    window.location.hash = "#/downloads?kind=bogus";
    const { calls } = setup();
    await screen.findByRole("link", { name: "Show b" });
    const group = screen.getByRole("group", { name: "Protocol" });
    expect(within(group).getAllByRole("button")).toHaveLength(6);
    expect(
      within(group)
        .getByRole("button", { name: "All protocols" })
        .getAttribute("aria-pressed"),
    ).toBe("true");
    expect(gets(calls)[0]!.search).not.toContain("kind=");
  });

  // GONZBD-229: a finished torrent that still uploads is a completed job; it is listed apart from the queue.
  it("lists the seeding torrents on a tab of their own, with ratio and seed time", async () => {
    // Fails if there is no Seeding tab when torrents seed, the tab leaves out the ratio against its limit or the
    // time against its limit, the queue rows are mixed with the seeding ones, or the tab shows with nothing seeding.
    const seeding = {
      total: 1,
      jobs: [
        {
          id: "t1",
          name: "Some.Linux.ISO",
          category: "iso",
          seeding: {
            state: "seeding",
            uploaded_bytes: 3 * 1024 ** 3,
            size_bytes: 2 * 1024 ** 3,
            ratio: 1.5,
            seconds: 7200,
            started_at: "2026-12-23T10:00:00Z",
            ended_at: null,
            peers: 4,
            ratio_limit: 2,
            minutes_limit: 1440,
          },
        },
      ],
    };
    setup({ "GET /api/v1/seeding": seeding });
    await screen.findByRole("link", { name: "Show b" });
    const tab = await screen.findByRole("button", { name: /Seeding\s*1/ });
    await userEvent.click(tab);
    const r = (
      await screen.findByRole("link", { name: "Some.Linux.ISO" })
    ).closest("tr")!;
    expect(within(r).getByText("3.0 GiB")).toBeTruthy();
    expect(within(r).getByText("1.50 of 2.00")).toBeTruthy();
    expect(within(r).getByText("2h 00m of 1d 0h")).toBeTruthy();
    expect(within(r).getByText("4")).toBeTruthy();
    expect(screen.queryByRole("link", { name: "Show b" })).toBeNull();
  });

  it("has no Seeding tab while nothing seeds", async () => {
    // Fails if the tab shows although no torrent seeds.
    setup();
    await screen.findByRole("link", { name: "Show b" });
    expect(screen.queryByRole("button", { name: /Seeding/ })).toBeNull();
  });

  // GONZBD-178: a job held for propagation is visibly waiting, with the time it starts.
  it("shows a job held for propagation with the time it starts", async () => {
    const until = new Date(Date.now() + 20 * 60_000);
    const hhmm = until.toLocaleTimeString([], {
      hour: "2-digit",
      minute: "2-digit",
      hour12: false,
    });
    setup({
      "GET /api/v1/queue": queueList([
        queueJob("e", {
          state: "queued",
          held_by: {
            kind: "propagation",
            until: until.toISOString(),
            message: "Waiting for propagation",
          },
        }),
        queueJob("f"),
      ]),
    });
    await screen.findByRole("link", { name: "Show e" });
    expect(within(row("Show e")).getByText("Propagating")).toBeTruthy();
    expect(
      within(row("Show e")).getByText(`Waiting for propagation until ${hhmm}`),
    ).toBeTruthy();
    expect(within(row("Show f")).queryByText("Propagating")).toBeNull();
  });

  // GONZBD-242: a job held by the allowance says so with the renewal time; GONZBD-253: the order shows.
  // Fails if the hold reads as a normal queued job, or the rank and its reason are missing.
  it("shows a job held by the allowance and the effective start order", async () => {
    const until = new Date(Date.now() + 3 * 3_600_000);
    const hhmm = until.toLocaleTimeString([], {
      hour: "2-digit",
      minute: "2-digit",
      hour12: false,
    });
    setup({
      "GET /api/v1/queue": queueList([
        queueJob("q", {
          held_by: {
            kind: "quota",
            until: until.toISOString(),
            message: "Download allowance used up",
            quota: { period: "day", bytes: 1000, used: 1000, max_jobs: 0 },
          },
          order: { rank: 2, why: "turn", weight: 3 },
        }),
        queueJob("r", { order: { rank: 1, why: "force" } }),
        queueJob("p", {
          held_by: {
            kind: "protocol_full",
            code: "protocol_full",
            params: { protocol: "torrent", limit: 2 },
            message: "Limit of 2 torrent jobs downloading at once",
          },
        }),
        queueJob("s", {
          held_by: {
            kind: "user_limit",
            message: "Limit of 2 jobs",
            quota: { period: "day", bytes: 0, used: 0, max_jobs: 2 },
          },
        }),
      ]),
    });
    await screen.findByRole("link", { name: "Show q" });
    expect(
      within(row("Show q")).getByText(`allowance used up until ${hhmm}`),
    ).toBeTruthy();
    const chip = within(row("Show q")).getByText("#2");
    expect(chip.getAttribute("title")).toBe(
      "Start #2: turn of the owner, weight 3",
    );
    expect(within(row("Show r")).getByText("#1").getAttribute("title")).toBe(
      "Starts first (forced)",
    );
    expect(
      within(row("Show s")).getByText("waiting: 2 jobs at once"),
    ).toBeTruthy();
    // GONZBD-307: a protocol at its cap is worded from the code and params.
    expect(
      within(row("Show p")).getByText(
        "waiting: BitTorrent is at its limit of 2 at once",
      ),
    ).toBeTruthy();
  });

  // GONZBD-181: a duplicate shows why it is one and which job it duplicates.
  // Fails if the reason or the original is missing from the row, a backup reads
  // as a plain duplicate, or a job that is no duplicate carries a note.
  it("shows the duplicate reason and the original on the job", async () => {
    setup({
      "GET /api/v1/queue": queueList([
        queueJob("g", {
          state: "paused",
          explanation: "Duplicate of Show.S01E01.720p (Show S01E01)",
          duplicate: {
            reason: "smart",
            detail: "Show S01E01",
            action: "pause",
            backup: false,
            original_id: "orig1",
            original_name: "Show.S01E01.720p",
          },
        }),
        queueJob("h", {
          state: "paused",
          duplicate: {
            reason: "hash",
            action: "backup",
            backup: true,
            original_id: "orig2",
            original_name: "Other.Show.S02E02",
          },
        }),
        queueJob("i"),
      ]),
    });
    await screen.findByRole("link", { name: "Show g" });
    const g = within(row("Show g")).getByText("duplicate of Show.S01E01.720p");
    expect(g.getAttribute("title")).toBe(
      "Show S01E01; paused until you decide",
    );
    const h = within(row("Show h")).getByText("backup of Other.Show.S02E02");
    expect(h.getAttribute("title")).toBe(
      "same NZB; starts if the original fails",
    );
    expect(
      within(row("Show i")).queryByText(/duplicate of|backup of/),
    ).toBeNull();
  });

  // GONZBD-203: a queued job whose forecast is doubtful or unlikely carries a small badge
  // whose accessible text and tooltip are the first reason; a likely job shows nothing.
  // Fails if a likely or missing forecast shows a badge, a doubtful or unlikely one shows
  // none, or the first reason is not the tooltip and the accessible label.
  it("shows a forecast badge with the first reason on doubtful and unlikely jobs only", async () => {
    const reason = {
      code: "par2_short",
      severity: "bad" as const,
      params: { coverage_pct: 8, missing_pct: 12 },
    };
    setup({
      "GET /api/v1/queue": queueList([
        queueJob("f1", { forecast: { class: "doubtful", reason } }),
        queueJob("f2", {
          forecast: {
            class: "unlikely",
            reason: { code: "par2_none", severity: "bad" },
          },
        }),
        queueJob("f3", {
          forecast: {
            class: "likely",
            reason: { code: "sample_complete", severity: "info" },
          },
        }),
        queueJob("f4", { forecast: null }),
      ]),
    });
    await screen.findByRole("link", { name: "Show f1" });
    const text = "PAR2 covers 8 % but 12 % look missing";
    const f1 = within(row("Show f1"));
    expect(f1.getByText(`Completion forecast: Doubtful. ${text}`)).toBeTruthy();
    expect(
      f1.getByText("Doubtful").closest("[title]")?.getAttribute("title"),
    ).toBe(text);
    expect(
      within(row("Show f2")).getByText(
        "Completion forecast: Unlikely to complete. No PAR2 recovery data",
      ),
    ).toBeTruthy();
    for (const name of ["Show f3", "Show f4"])
      expect(within(row(name)).queryByText(/Completion forecast/)).toBeNull();
  });

  // A tab, the search box and the sort select must reach the API as state, q and sort.
  it("filters by tab, search and sort through the queue query", async () => {
    const { calls } = setup();
    await screen.findByRole("link", { name: "Show b" });
    await userEvent.click(screen.getByRole("button", { name: /Paused/ }));
    await waitFor(() =>
      expect(gets(calls).some((c) => c.search.includes("state=paused"))).toBe(
        true,
      ),
    );
    await userEvent.type(screen.getByLabelText("Search queue"), "sonar");
    await waitFor(() =>
      expect(gets(calls).some((c) => c.search.includes("q=sonar"))).toBe(true),
    );
    await userEvent.selectOptions(
      screen.getByLabelText("Sort by"),
      "Name, A to Z",
    );
    await waitFor(() =>
      expect(gets(calls).some((c) => c.search.includes("sort=name"))).toBe(
        true,
      ),
    );
  });

  // Pausing via the wrong verb or path, or not reloading afterwards, would break this.
  it("pause POSTs to /pause and refetches the queue", async () => {
    const { calls } = setup();
    await screen.findByRole("link", { name: "Show b" });
    const before = gets(calls).length;
    await userEvent.click(screen.getByRole("button", { name: "Pause Show b" }));
    await waitFor(() => expect(gets(calls).length).toBeGreaterThan(before));
    const post = calls.find(
      (c) => c.method === "POST" && c.path === "/api/v1/jobs/b/pause",
    )!;
    expect(post.headers["X-CSRF-Token"]).toBe("tok");
  });

  // A paused job offering Pause instead of Resume would strand it.
  it("resume POSTs to /resume for a paused job", async () => {
    const { calls } = setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Resume Show c" }),
    );
    await waitFor(() =>
      expect(calls.some((c) => c.path === "/api/v1/jobs/c/resume")).toBe(true),
    );
  });

  // The API's 409 reason must reach the user, not a bare failure.
  it("force start shows the 409 reason in a toast", async () => {
    const { calls } = setup({
      "POST /api/v1/jobs/d/force": new Response(
        JSON.stringify({
          error: "not enough free space",
          reason: "disk_hard_floor",
        }),
        { status: 409 },
      ),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Force start Show d" }),
    );
    expect(await screen.findByText("Show d cannot be forced")).toBeTruthy();
    expect(screen.getByText(/too little free disk space/)).toBeTruthy();
    expect(screen.getByText(/not enough free space/)).toBeTruthy();
    expect(calls.some((c) => c.path === "/api/v1/jobs/d/force")).toBe(true);
  });

  // Row moves PATCH the zero-based position; the menu offers up, down and bottom.
  it("move to top and the row menu PATCH the target position", async () => {
    const { calls } = setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Move Show c to top" }),
    );
    await waitFor(() =>
      expect(bodies(calls, "PATCH", "/api/v1/jobs/c")).toHaveLength(1),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "More actions for Show b" }),
    );
    await userEvent.click(screen.getByRole("menuitem", { name: "Move down" }));
    await waitFor(() =>
      expect(bodies(calls, "PATCH", "/api/v1/jobs/b")).toHaveLength(1),
    );
    expect(bodies(calls, "PATCH", "/api/v1/jobs/c")).toEqual([{ position: 0 }]);
    expect(bodies(calls, "PATCH", "/api/v1/jobs/b")).toEqual([{ position: 2 }]);
  });

  // The priority entry of the menu must send the number, not the label.
  it("the row menu sets the priority", async () => {
    const { calls } = setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "More actions for Show b" }),
    );
    await userEvent.click(screen.getByRole("menuitem", { name: "Force" }));
    await waitFor(() =>
      expect(bodies(calls, "PATCH", "/api/v1/jobs/b")).toEqual([
        { priority: 2 },
      ]),
    );
  });

  // GONZBD-252: a job's menu offers the header's presets and a value of its own; the row shows the limit.
  it("the row menu limits one job's speed and the row shows it", async () => {
    const limited = queueList([
      queueJob("a", { state: "downloading", speed_limit: 2 * 1024 ** 2 }),
      queueJob("b"),
    ]);
    const { calls } = setup({ "GET /api/v1/queue": limited });
    const a = await screen.findByRole("link", { name: "Show a" });
    expect(
      within(a.closest("tr")!).getByText(/limited to 2\.0 MiB\/s/),
    ).toBeTruthy();
    expect(within(row("Show b")).queryByText(/limited to/)).toBeNull();
    await userEvent.click(
      screen.getByRole("button", { name: "More actions for Show b" }),
    );
    await userEvent.click(screen.getByRole("menuitem", { name: "25 MiB/s" }));
    await waitFor(() =>
      expect(bodies(calls, "PATCH", "/api/v1/jobs/b")).toEqual([
        { speed_limit: 25 * 1024 ** 2 },
      ]),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "More actions for Show a" }),
    );
    await userEvent.click(screen.getByRole("menuitem", { name: "No limit" }));
    await waitFor(() =>
      expect(bodies(calls, "PATCH", "/api/v1/jobs/a")).toEqual([
        { speed_limit: 0 },
      ]),
    );
  });

  it("asks for a value of its own for one job's limit", async () => {
    const { calls } = setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "More actions for Show b" }),
    );
    await userEvent.click(screen.getByRole("menuitem", { name: "Custom…" }));
    const input = await screen.findByLabelText("Limit");
    await userEvent.type(input, "60%");
    expect(screen.getByRole("button", { name: "Set limit" })).toHaveProperty(
      "disabled",
      true,
    );
    await userEvent.clear(input);
    await userEvent.type(input, "7");
    await userEvent.click(screen.getByRole("button", { name: "Set limit" }));
    await waitFor(() =>
      expect(bodies(calls, "PATCH", "/api/v1/jobs/b")).toEqual([
        { speed_limit: 7 * 1024 ** 2 },
      ]),
    );
  });

  // Dropping a row on another moves it to that row's queue position.
  it("dragging a row onto another PATCHes the position of the target", async () => {
    const { calls } = setup();
    await screen.findByRole("link", { name: "Show b" });
    const dt = { setData: () => undefined, effectAllowed: "" };
    fireEvent.dragStart(row("Show c"), { dataTransfer: dt });
    fireEvent.dragOver(row("Show a"), { dataTransfer: dt });
    fireEvent.drop(row("Show a"), { dataTransfer: dt });
    await waitFor(() =>
      expect(bodies(calls, "PATCH", "/api/v1/jobs/c")).toEqual([
        { position: 0 },
      ]),
    );
  });

  // Rows are not draggable while sorted by anything but queue order: the positions would mislead.
  it("rows are only draggable in queue order", async () => {
    setup();
    await screen.findByRole("link", { name: "Show b" });
    expect(row("Show b").getAttribute("draggable")).toBe("true");
    await userEvent.selectOptions(
      screen.getByLabelText("Sort by"),
      "Name, A to Z",
    );
    await waitFor(() =>
      expect(row("Show b").getAttribute("draggable")).toBe("false"),
    );
  });
});

describe("Queue bulk actions", () => {
  // The bar must send every selected id in one /jobs/bulk call, and only appear with a selection.
  it("acts on the selected jobs through /jobs/bulk", async () => {
    const { calls } = setup();
    await screen.findByRole("link", { name: "Show b" });
    expect(screen.queryByRole("toolbar")).toBeNull();
    await userEvent.click(screen.getByLabelText("Select Show b"));
    await userEvent.click(screen.getByLabelText("Select Show c"));
    const bar = screen.getByRole("toolbar", {
      name: "Actions for the selected jobs",
    });
    expect(within(bar).getByText("2 selected")).toBeTruthy();
    await userEvent.click(within(bar).getByRole("button", { name: "Pause" }));
    await waitFor(() =>
      expect(bodies(calls, "POST", "/api/v1/jobs/bulk")).toHaveLength(1),
    );
    await userEvent.click(
      within(bar).getByRole("button", { name: "Move to top" }),
    );
    await waitFor(() =>
      expect(bodies(calls, "POST", "/api/v1/jobs/bulk")).toHaveLength(2),
    );
    expect(bodies(calls, "POST", "/api/v1/jobs/bulk")).toEqual([
      { ids: ["b", "c"], action: "pause" },
      { ids: ["b", "c"], action: "move_top" },
    ]);
  });

  // Priority and category are chosen from menus and sent as value.
  it("sends the priority and category chosen in the bar's menus", async () => {
    const { calls } = setup();
    await screen.findByRole("link", { name: "Show b" });
    await userEvent.click(screen.getByLabelText("Select Show b"));
    await userEvent.click(screen.getByRole("button", { name: "Priority" }));
    await userEvent.click(screen.getByRole("menuitem", { name: "High" }));
    await userEvent.click(screen.getByRole("button", { name: "Category" }));
    await userEvent.click(screen.getByRole("menuitem", { name: "movies" }));
    await waitFor(() =>
      expect(bodies(calls, "POST", "/api/v1/jobs/bulk")).toHaveLength(2),
    );
    expect(bodies(calls, "POST", "/api/v1/jobs/bulk")).toEqual([
      { ids: ["b"], action: "priority", value: 1 },
      { ids: ["b"], action: "category", value: "movies" },
    ]);
  });

  // Removing asks first, and sends delete_data from the checkbox; Keep sends nothing.
  it("remove asks in a dialog and cancels with delete_data from the checkbox", async () => {
    const { calls } = setup();
    await screen.findByRole("link", { name: "Show b" });
    await userEvent.click(screen.getByLabelText("Select Show b"));
    await userEvent.click(screen.getByRole("button", { name: "Remove" }));
    const dlg = screen.getByRole("dialog", { name: "Remove this download?" });
    expect(bodies(calls, "POST", "/api/v1/jobs/bulk")).toHaveLength(0);
    await userEvent.click(
      within(dlg).getByLabelText("Also delete the data downloaded so far"),
    );
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Remove download" }),
    );
    await waitFor(() =>
      expect(bodies(calls, "POST", "/api/v1/jobs/bulk")).toEqual([
        { ids: ["b"], action: "cancel", delete_data: true },
      ]),
    );
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("closing the remove dialog with Escape sends nothing", async () => {
    const { calls } = setup();
    await screen.findByRole("link", { name: "Show b" });
    await userEvent.click(screen.getByLabelText("Select Show b"));
    await userEvent.click(screen.getByRole("button", { name: "Remove" }));
    await userEvent.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(bodies(calls, "POST", "/api/v1/jobs/bulk")).toHaveLength(0);
  });

  // Jobs the action did not apply to must be reported, not swallowed.
  it("reports the jobs a bulk action did not change", async () => {
    setup({
      "POST /api/v1/jobs/bulk": {
        action: "resume",
        ok: 0,
        failed: 1,
        results: [{ id: "b", ok: false, reason: "invalid_state" }],
      },
    });
    await screen.findByRole("link", { name: "Show b" });
    await userEvent.click(screen.getByLabelText("Select Show b"));
    await userEvent.click(screen.getByRole("button", { name: "Resume" }));
    expect(await screen.findByText("1 of 1 job was not changed")).toBeTruthy();
  });

  // Shift-click selects the range between two rows.
  it("shift-click selects a range", async () => {
    setup();
    await screen.findByRole("link", { name: "Show b" });
    await userEvent.click(screen.getByLabelText("Select Show a"));
    fireEvent.click(screen.getByLabelText("Select Show c"), { shiftKey: true });
    expect(screen.getByText("3 selected")).toBeTruthy();
  });
});

describe("Queue keyboard shortcuts", () => {
  // J moves the cursor, X selects the row under it, Space pauses the selection.
  it("J and X select the row and Space pauses the selection", async () => {
    const { calls } = setup();
    await screen.findByRole("link", { name: "Show b" });
    await userEvent.keyboard("jjx");
    expect(screen.getByText("1 selected")).toBeTruthy();
    expect(
      (screen.getByLabelText("Select Show b") as HTMLInputElement).checked,
    ).toBe(true);
    await userEvent.keyboard(" ");
    await waitFor(() =>
      expect(bodies(calls, "POST", "/api/v1/jobs/bulk")).toEqual([
        { ids: ["b"], action: "pause" },
      ]),
    );
  });

  // GONZBD-158: with nothing selected Space opens the row under the cursor, as it does in history.
  it("Space opens the job under the cursor when nothing is selected", async () => {
    const { calls } = setup();
    await screen.findByRole("link", { name: "Show b" });
    await userEvent.keyboard(" "); // no cursor yet: nothing to open
    expect(window.location.hash).not.toContain("job");
    await userEvent.keyboard("jj ");
    expect(window.location.hash).toBe("#/downloads/b");
    expect(bodies(calls, "POST", "/api/v1/jobs/bulk")).toEqual([]);
  });

  // Delete asks first; Cmd+Up moves the selection to the top; Cmd+A selects all shown.
  it("Delete opens the remove dialog and Ctrl+Up moves to the top", async () => {
    const { calls } = setup();
    await screen.findByRole("link", { name: "Show b" });
    fireEvent.keyDown(window, { key: "a", ctrlKey: true });
    expect(screen.getByText("4 selected")).toBeTruthy();
    fireEvent.keyDown(window, { key: "ArrowUp", ctrlKey: true });
    await waitFor(() =>
      expect(bodies(calls, "POST", "/api/v1/jobs/bulk")).toEqual([
        { ids: ["a", "b", "c", "d"], action: "move_top" },
      ]),
    );
    fireEvent.keyDown(window, { key: "Delete" });
    expect(
      await screen.findByRole("dialog", { name: "Remove 4 downloads?" }),
    ).toBeTruthy();
  });

  // Typing in the search box must not select or move anything.
  it("ignores the keys while typing in the search box", async () => {
    setup();
    await screen.findByRole("link", { name: "Show b" });
    await userEvent.type(screen.getByLabelText("Search queue"), "jx ");
    expect(screen.queryByText(/selected/)).toBeNull();
  });
});

describe("Timed pause", () => {
  // The top bar menu must send a pause_until in the future with the flag.
  it("Pause all > 15 minutes PUTs downloads_paused and pause_until", async () => {
    const { calls } = setup();
    const btn = await screen.findByRole("button", { name: "Pause all" });
    await waitFor(() =>
      expect((btn as HTMLButtonElement).disabled).toBe(false),
    );
    const before = Date.now();
    await userEvent.click(btn);
    await userEvent.click(screen.getByRole("menuitem", { name: /15 minutes/ }));
    await waitFor(() =>
      expect(bodies(calls, "PUT", "/api/v1/status")).toHaveLength(1),
    );
    const body = bodies(calls, "PUT", "/api/v1/status")[0];
    expect(body.downloads_paused).toBe(true);
    const until = new Date(body.pause_until).getTime();
    expect(until).toBeGreaterThan(before + 14 * 60_000);
    expect(until).toBeLessThan(Date.now() + 16 * 60_000);
  });

  // The custom entry asks for minutes and validates them.
  it("Custom asks for minutes and refuses a bad number", async () => {
    const { calls } = setup();
    const btn = await screen.findByRole("button", { name: "Pause all" });
    await waitFor(() =>
      expect((btn as HTMLButtonElement).disabled).toBe(false),
    );
    await userEvent.click(btn);
    await userEvent.click(screen.getByRole("menuitem", { name: /Custom/ }));
    const dlg = screen.getByRole("dialog", {
      name: "Pause for a custom time",
    });
    const input = within(dlg).getByLabelText("Minutes");
    await userEvent.clear(input);
    await userEvent.type(input, "0");
    expect(
      (within(dlg).getByRole("button", { name: "Pause" }) as HTMLButtonElement)
        .disabled,
    ).toBe(true);
    await userEvent.clear(input);
    await userEvent.type(input, "45");
    await userEvent.click(within(dlg).getByRole("button", { name: "Pause" }));
    await waitFor(() =>
      expect(bodies(calls, "PUT", "/api/v1/status")).toHaveLength(1),
    );
    const body = bodies(calls, "PUT", "/api/v1/status")[0];
    expect(new Date(body.pause_until).getTime()).toBeGreaterThan(
      Date.now() + 44 * 60_000,
    );
  });

  // P followed by 1, 2 or 3 pauses for 15 min, 1 h, 3 h; the sheet lists it.
  it("P then 2 pauses for an hour and the shortcuts sheet lists it", async () => {
    const { calls } = setup();
    await screen.findByRole("button", { name: "Pause all" });
    await act(async () => {
      await Promise.resolve();
    });
    await userEvent.keyboard("p2");
    await waitFor(() =>
      expect(
        bodies(calls, "PUT", "/api/v1/status").some((b) => b.pause_until),
      ).toBe(true),
    );
    const timed = bodies(calls, "PUT", "/api/v1/status").find(
      (b) => b.pause_until,
    );
    expect(new Date(timed.pause_until).getTime()).toBeGreaterThan(
      Date.now() + 59 * 60_000,
    );
    await userEvent.keyboard("?");
    const dlg = await screen.findByRole("dialog", {
      name: "Keyboard shortcuts",
    });
    expect(within(dlg).getByText("Pause 15 min, 1 h, 3 h")).toBeTruthy();
    expect(within(dlg).getByText("Next or previous row")).toBeTruthy();
    expect(within(dlg).getByText("Select row")).toBeTruthy();
  });

  // The queue's own Pause menu: both stages at once, and the switches show the flags.
  it("the Pause menu pauses everything and the switches follow the status", async () => {
    const { calls } = setup();
    await openControls();
    const sw = await screen.findByRole("switch", {
      name: /Download new data/,
    });
    await waitFor(() => expect((sw as HTMLInputElement).checked).toBe(true));
    await userEvent.click(screen.getAllByRole("button", { name: "Pause" })[0]!);
    await userEvent.click(screen.getByRole("menuitem", { name: "Everything" }));
    await waitFor(() =>
      expect(bodies(calls, "PUT", "/api/v1/status")).toEqual([
        { downloads_paused: true, postprocessing_paused: true },
      ]),
    );
    await userEvent.click(
      screen.getByRole("switch", { name: /Post-processing/ }),
    );
    await waitFor(() =>
      expect(bodies(calls, "PUT", "/api/v1/status")).toHaveLength(2),
    );
  });
});

describe("Speed limit", () => {
  // The preset sends bytes per second (MiB * 1048576); Off sends 0.
  it("a preset PUTs the limit in bytes per second", async () => {
    const { calls } = setup();
    await openControls();
    const seg = await screen.findByRole("radiogroup", { name: "Speed limit" });
    await userEvent.click(within(seg).getByRole("radio", { name: "50" }));
    await waitFor(() =>
      expect(bodies(calls, "PUT", "/api/v1/status")).toEqual([
        { bandwidth_limit: 50 * 1024 * 1024 },
      ]),
    );
  });

  it("Custom takes MiB/s and refuses text", async () => {
    const { calls } = setup();
    await openControls();
    const seg = await screen.findByRole("radiogroup", { name: "Speed limit" });
    await userEvent.click(within(seg).getByRole("radio", { name: "Custom" }));
    const box = screen.getByLabelText("Custom limit");
    await userEvent.type(box, "fast{Enter}");
    expect(await screen.findByText(/Enter a speed in MiB\/s/)).toBeTruthy();
    expect(bodies(calls, "PUT", "/api/v1/status")).toHaveLength(0);
    await userEvent.clear(box);
    await userEvent.type(box, "7.5 MiB/s{Enter}");
    await waitFor(() =>
      expect(bodies(calls, "PUT", "/api/v1/status")).toEqual([
        { bandwidth_limit: 7.5 * 1024 * 1024 },
      ]),
    );
  });

  // A timed limit and a schedule rule must be visible so the number is not a surprise.
  it("says when a timed limit lifts", async () => {
    setup({
      "GET /api/v1/status": {
        ...idleStatus,
        bandwidth_limit: 25 * 1024 * 1024,
        limit_until: new Date(Date.now() + 3600_000).toISOString(),
        limit_source: "manual",
      },
    });
    await openControls();
    expect(
      await screen.findByText(/Held until .*, then the previous limit returns/),
    ).toBeTruthy();
    expect(
      (
        within(
          screen.getByRole("radiogroup", { name: "Speed limit" }),
        ).getByRole("radio", { name: "25" }) as HTMLElement
      ).getAttribute("aria-checked"),
    ).toBe("true");
  });
});

describe("Queue order card", () => {
  // Fails if the card does not show the stored policy, or a change is not sent as the policy fields.
  it("shows where new jobs go and saves a change", async () => {
    const { calls } = setup({
      "PUT /api/v1/queue/order": {
        placement: "size",
        small_first: true,
        small_seconds: 60,
      },
    });
    await openControls();
    const card = (
      await screen.findByRole("heading", { name: "Queue order" })
    ).closest("section")! as HTMLElement;
    const pick = within(card).getByLabelText(
      "New jobs go",
    ) as HTMLSelectElement;
    await waitFor(() => expect(pick.value).toBe("priority"));
    expect(within(card).getByText("How new jobs are placed")).toBeTruthy();
    expect(
      (
        within(card).getByRole("checkbox", {
          name: /Start small jobs first when they finish in under 1 min/,
        }) as HTMLInputElement
      ).checked,
    ).toBe(true);
    await userEvent.selectOptions(pick, "size");
    await waitFor(() =>
      expect(bodies(calls, "PUT", "/api/v1/queue/order")).toEqual([
        { placement: "size" },
      ]),
    );
    await userEvent.click(
      within(card).getByRole("checkbox", { name: /Start small jobs first/ }),
    );
    await waitFor(() =>
      expect(bodies(calls, "PUT", "/api/v1/queue/order")).toHaveLength(2),
    );
    expect(bodies(calls, "PUT", "/api/v1/queue/order")[1]).toEqual({
      small_first: false,
    });
  });

  // GONZBD-253: the choice between users is saved as owner_order.
  it("offers the queue position or one job per user in turn", async () => {
    const { calls } = setup({
      "GET /api/v1/queue/order": {
        placement: "priority",
        small_first: false,
        small_seconds: 60,
        owner_order: "position",
      },
      "PUT /api/v1/queue/order": {
        placement: "priority",
        small_first: false,
        small_seconds: 60,
        owner_order: "users",
      },
    });
    await openControls();
    const card = (
      await screen.findByRole("heading", { name: "Queue order" })
    ).closest("section")! as HTMLElement;
    const pick = within(card).getByLabelText(
      "Between users",
    ) as HTMLSelectElement;
    await waitFor(() => expect(pick.value).toBe("position"));
    expect(within(card).getByText(/Force and the Force priority/)).toBeTruthy();
    await userEvent.selectOptions(pick, "users");
    await waitFor(() =>
      expect(bodies(calls, "PUT", "/api/v1/queue/order")).toEqual([
        { owner_order: "users" },
      ]),
    );
    await waitFor(() => expect(pick.value).toBe("users"));
  });

  it("says small jobs first waits for a measured line speed", async () => {
    setup();
    await openControls();
    expect(
      await screen.findByText("Waits for a measured line speed; none yet"),
    ).toBeTruthy();
  });
});

describe("Speed limit as a share of the line speed", () => {
  // Fails if "60%" is sent as bytes, or text that is neither a speed nor a percentage is accepted.
  it("Custom takes a percentage and sends bandwidth_percent", async () => {
    const { calls } = setup();
    await openControls();
    const seg = await screen.findByRole("radiogroup", { name: "Speed limit" });
    await userEvent.click(within(seg).getByRole("radio", { name: "Custom" }));
    const box = screen.getByLabelText("Custom limit");
    expect(
      screen.getByText("Any MiB/s value, or a % of the measured line speed"),
    ).toBeTruthy();
    await userEvent.type(box, "150%{Enter}");
    expect(
      await screen.findByText(/or a percentage of the line speed/),
    ).toBeTruthy();
    expect(bodies(calls, "PUT", "/api/v1/status")).toHaveLength(0);
    await userEvent.clear(box);
    await userEvent.type(box, "60%{Enter}");
    await waitFor(() =>
      expect(bodies(calls, "PUT", "/api/v1/status")).toEqual([
        { bandwidth_percent: 60 },
      ]),
    );
  });

  // Fails if a percent limit without a measured line speed claims to limit anything.
  it("says a percent limit does nothing until the line speed is measured", async () => {
    setup({
      "GET /api/v1/status": {
        ...idleStatus,
        bandwidth_limit: 0,
        bandwidth_percent: 60,
        limit_source: "manual",
      },
    });
    await openControls();
    expect(
      await screen.findByText(
        "60% of the line speed; none is measured yet, so this does nothing for now",
      ),
    ).toBeTruthy();
    expect(
      within(screen.getByRole("radiogroup", { name: "Speed limit" }))
        .getByRole("radio", { name: "Custom" })
        .getAttribute("aria-checked"),
    ).toBe("true");
  });

  it("shows what a percent limit comes to once the line speed is known", async () => {
    setup({
      "GET /api/v1/status": {
        ...idleStatus,
        bandwidth_limit: 60 * 1024 * 1024,
        bandwidth_percent: 60,
        limit_source: "manual",
      },
      "GET /api/v1/line-speed": {
        bytes_per_sec: 100 * 1024 * 1024,
        measured: true,
        samples: 5,
        small_bytes: 0,
      },
    });
    await openControls();
    expect(
      await screen.findByText(
        /Applies now: 60% of the line speed, 60\.0 MiB\/s/,
      ),
    ).toBeTruthy();
  });
});

describe("Import NZB folder", () => {
  it("imports a server folder and reports what it added", async () => {
    // Fails if the path is not sent, the result is not shown, or the files that were refused are not named.
    const { calls } = setup({
      "POST /api/v1/queue/import-folder": {
        path: "/data/nzbs",
        added: 2,
        failed: 1,
        moved: false,
        failures: [{ file: "bad.nzb", reason: "unsupported NZB" }],
      },
    });
    await screen.findByRole("link", { name: "Show b" });
    expect(screen.queryByRole("button", { name: "Upload NZB" })).toBeNull();
    await userEvent.click(
      screen.getByRole("button", { name: "Import NZB folder" }),
    );
    const dialog = await screen.findByRole("dialog");
    await userEvent.type(
      within(dialog).getByLabelText("Folder on the server"),
      "/data/nzbs",
    );
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Import" }),
    );
    await waitFor(() =>
      expect(bodies(calls, "POST", "/api/v1/queue/import-folder")).toEqual([
        { path: "/data/nzbs" },
      ]),
    );
    expect(
      await within(dialog).findByText(/Added 2 NZBs, 1 not added/),
    ).toBeTruthy();
    expect(within(dialog).getByText("bad.nzb")).toBeTruthy();
  });

  it("shows why a folder was refused", async () => {
    setup({
      "POST /api/v1/queue/import-folder": new Response(
        JSON.stringify({
          error: "cannot import this folder",
          detail: "use an absolute path, such as /data/nzbs",
          field: "path",
        }),
        { status: 400 },
      ),
    });
    await screen.findByRole("link", { name: "Show b" });
    await userEvent.click(
      screen.getByRole("button", { name: "Import NZB folder" }),
    );
    const dialog = await screen.findByRole("dialog");
    await userEvent.type(
      within(dialog).getByLabelText("Folder on the server"),
      "nzbs",
    );
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Import" }),
    );
    expect(
      await within(dialog).findByText(
        "use an absolute path, such as /data/nzbs",
      ),
    ).toBeTruthy();
  });
});

describe("Queue empty and loading states", () => {
  // An empty queue offers to add something instead of an empty table.
  it("shows the empty state when the queue has nothing", async () => {
    setup({
      "GET /api/v1/queue": queueList([]),
      "GET /api/v1/queue/summary": queueSummary({ total: 0, counts: {} }),
    });
    expect(await screen.findByText("No downloads yet")).toBeTruthy();
    expect(screen.queryByRole("table")).toBeNull();
  });

  it("shows the loading state before the queue arrives", async () => {
    const api = setup();
    const real = api.fetch;
    vi.stubGlobal("fetch", (u: string, i?: RequestInit) =>
      String(u).includes("/queue") ? new Promise(() => undefined) : real(u, i),
    );
    cleanup();
    render(<Shell session={session} onLogout={() => undefined} />);
    expect(
      (await screen.findAllByText("Loading the queue…")).length,
    ).toBeGreaterThan(0);
  });

  it("shows an error when the queue cannot be loaded", async () => {
    setup({
      "GET /api/v1/queue": new Response(JSON.stringify({ error: "boom" }), {
        status: 500,
      }),
    });
    expect(await screen.findByText("Could not load the queue")).toBeTruthy();
  });
});

describe("Queue live updates", () => {
  // Not refetching on hello would show a stale queue after a reconnect.
  it("refetches on hello and on a sequence gap but not on the next batch", async () => {
    const { calls } = setup();
    await screen.findByRole("link", { name: "Show b" });
    const es = FakeEventSource.last;
    let n = gets(calls).length;
    act(() => es.emit("hello", { seq: 10, gap: false }));
    await waitFor(() => expect(gets(calls).length).toBeGreaterThan(n));
    n = gets(calls).length;
    act(() => es.emit("batch", { seq: 11, items: [] }));
    await new Promise((r) => setTimeout(r, 50));
    expect(gets(calls).length).toBe(n);
    act(() => es.emit("batch", { seq: 13, items: [] }));
    await waitFor(() => expect(gets(calls).length).toBeGreaterThan(n));
  });

  // Progress batches must reach the row without a refetch.
  it("shows progress, speed and ETA from a batch", async () => {
    setup();
    await screen.findByRole("link", { name: "Show b" });
    act(() => {
      FakeEventSource.last.emit("hello", { seq: 1, gap: false });
      FakeEventSource.last.emit("batch", {
        seq: 2,
        items: [
          {
            topic: "job",
            key: "a",
            data: {
              job_id: "a",
              bytes_done: 1500,
              bytes_total: 2000,
              speed: 4096,
              eta_seconds: 3700,
              files_total: 4,
              files_done: 3,
              stage: "download",
            },
          },
        ],
      });
    });
    const r = within(row("Show a"));
    expect(await r.findByText("75%")).toBeTruthy();
    expect(r.getByText("4.0 KiB/s")).toBeTruthy();
    expect(r.getByText("1h 01m")).toBeTruthy();
    expect(r.getByText("3 of 4 files")).toBeTruthy();
  });

  // GONZBD-141: the bar of a job past the download is the progress of its
  // stage, labelled with the stage, and follows the stream.
  it("shows the stage and its progress on a post-processing row", async () => {
    setup({
      "GET /api/v1/queue": queueList([
        queueJob("a", {
          state: "repairing",
          stage: "repair",
          stage_progress: 0.64,
          bytes_done: 1000,
        }),
        queueJob("b", { state: "extracting", stage: "extract" }),
        queueJob("c", { state: "finalizing", stage: "finalize" }),
      ]),
    });
    const a = within(
      await screen
        .findByRole("link", { name: "Show a" })
        .then(() => row("Show a")),
    );
    expect(a.getByText("Repair 64%")).toBeTruthy();
    expect(within(row("Show b")).getByText("Extract 0%")).toBeTruthy();
    expect(within(row("Show c")).getByText("Finalize")).toBeTruthy();
    expect(screen.queryByText("downloaded")).toBeNull();
    act(() => {
      FakeEventSource.last.emit("hello", { seq: 1, gap: false });
      FakeEventSource.last.emit("batch", {
        seq: 2,
        items: [
          {
            topic: "job",
            key: "b",
            data: { job_id: "b", stage: "extract", stage_progress: 0.78 },
          },
        ],
      });
    });
    expect(await within(row("Show b")).findByText("Extract 78%")).toBeTruthy();
    expect(within(row("Show a")).getByText("Repair 64%")).toBeTruthy();
  });

  // GONZBD-227: while the debrid service works on an item, the bar is the service's progress.
  it("shows how far the debrid service is on a debrid job, then the download", async () => {
    // Fails if a job waiting at the service shows 0% of bytes instead of the service's state and percent.
    setup({
      "GET /api/v1/queue": queueList([
        queueJob("a", { state: "downloading", remote: "queued" }),
        queueJob("b", {
          state: "downloading",
          remote: "downloading",
          remote_percent: 42,
        }),
      ]),
    });
    expect(
      await within(
        await screen
          .findByRole("link", { name: "Show a" })
          .then(() => row("Show a")),
      ).findByText("Waiting at the debrid service"),
    ).toBeTruthy();
    expect(
      within(row("Show b")).getByText("At the debrid service 42%"),
    ).toBeTruthy();
    act(() => {
      FakeEventSource.last.emit("hello", { seq: 1, gap: false });
      FakeEventSource.last.emit("batch", {
        seq: 2,
        items: [
          {
            topic: "job",
            key: "b",
            data: {
              job_id: "b",
              stage: "download",
              bytes_done: 50,
              bytes_total: 100,
            },
          },
        ],
      });
    });
    expect(await within(row("Show b")).findByText("50%")).toBeTruthy();
  });

  // The queue.summary topic updates the counts and totals without a request.
  it("updates the tab counts from a queue.summary event", async () => {
    const { calls } = setup();
    await screen.findByRole("link", { name: "Show b" });
    act(() => FakeEventSource.last.emit("hello", { seq: 1, gap: false }));
    await new Promise((r) => setTimeout(r, 50));
    const n = calls.filter((c) => c.path === "/api/v1/queue/summary").length;
    act(() => {
      FakeEventSource.last.emit("batch", {
        seq: 2,
        items: [
          {
            topic: "queue.summary",
            key: "global",
            data: queueSummary({
              total: 9,
              counts: { ...queueSummary().counts, paused: 5 },
            }),
          },
        ],
      });
    });
    expect(
      await screen.findByRole("button", { name: /Paused\s*5/ }),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: /All\s*9/ })).toBeTruthy();
    expect(calls.filter((c) => c.path === "/api/v1/queue/summary").length).toBe(
      n, // no request: the event carries the numbers
    );
  });

  // A dropped stream must say so, then reconnect on its own.
  it("shows a reconnecting indicator and reopens the stream", async () => {
    setup();
    await screen.findByRole("link", { name: "Show b" });
    expect(FakeEventSource.instances).toHaveLength(1);
    act(() => FakeEventSource.last.fail());
    const hits = await screen.findAllByText(/Reconnecting/);
    expect(hits.some((h) => h.getAttribute("role") === "status")).toBe(true);
    expect(hits.length).toBeGreaterThanOrEqual(2);
    expect(FakeEventSource.instances[0]!.closed).toBe(true);
    await waitFor(() => expect(FakeEventSource.instances).toHaveLength(2), {
      timeout: 2500,
    });
  });
});

describe("Failed jobs", () => {
  // The plain-language explanation must be visible; the transitions only on demand.
  it("shows the explanation and loads technical details when opened", async () => {
    const failed: Job = {
      ...queueJob("f", {
        state: "failed",
        explanation: "Too many articles are missing to repair this download.",
      }),
    };
    const { calls } = setup({
      "GET /api/v1/history": { total: 1, limit: 10, offset: 0, jobs: [failed] },
      "GET /api/v1/jobs/f": {
        job: failed,
        transitions: [
          {
            from: "downloading",
            to: "failed",
            explanation: "par2 repair impossible",
            at: "2026-01-01T01:00:00Z",
          },
        ],
      },
    });
    const section = (
      await screen.findByRole("heading", { name: "Recently failed" })
    ).closest("section")!;
    expect(
      within(section).getByText(
        "Too many articles are missing to repair this download.",
      ),
    ).toBeTruthy();
    expect(calls.some((c) => c.path === "/api/v1/jobs/f")).toBe(false);
    await userEvent.click(within(section).getByText("Technical details"));
    expect(
      await within(section).findByText(/par2 repair impossible/),
    ).toBeTruthy();
  });
});

describe("Queue held jobs", () => {
  // GONZBD-144 and GONZBD-145: the row says which rule, or the lack of space, holds a job back.
  it("shows the schedule rule that holds a job back and the disk reason", async () => {
    // Fails if held_by is not read, names the wrong rule, or marks jobs nothing holds.
    setup({
      "GET /api/v1/queue": queueList([
        queueJob("a", {
          category: "tv",
          held_by: {
            kind: "schedule_rule",
            rule_id: "kids",
            rule_name: "Kids evening",
            categories: ["tv"],
            message: "Held by the rule Kids evening for tv",
          },
        }),
        queueJob("b", {
          category: "movies",
          held_by: {
            kind: "low_disk",
            message:
              "only 3 GiB free on /incomplete, below the 50 GiB threshold",
          },
        }),
        queueJob("c", { held_by: null }),
      ]),
    });
    await screen.findByRole("link", { name: "Show a" });
    const held = within(row("Show a")).getByText("held by Kids evening");
    expect(held.getAttribute("title")).toBe(
      "Held by the rule Kids evening for tv",
    );
    expect(held.className).toContain("gz-warn");
    const disk = within(row("Show b")).getByText("waiting for disk space");
    expect(disk.getAttribute("title")).toContain("only 3 GiB free");
    expect(
      within(row("Show c")).queryByText(/held by|waiting for disk/),
    ).toBeNull();
  });

  it("reloads the queue when a schedule rule starts or ends", async () => {
    // Fails if the list is not read again on a schedule event, so a hold would show up only at the next poll.
    const api = setup();
    await screen.findByRole("link", { name: "Show b" });
    const es = FakeEventSource.last;
    act(() => es.emit("hello", { seq: 1, gap: false }));
    await waitFor(() => expect(gets(api.calls).length).toBeGreaterThan(1));
    const before = gets(api.calls).length;
    act(() =>
      es.emit("batch", {
        seq: 2,
        items: [
          {
            topic: "schedule",
            key: "scopes",
            data: { event: "scopes_changed" },
          },
        ],
      }),
    );
    await waitFor(() => expect(gets(api.calls).length).toBeGreaterThan(before));
  });
});

describe("Disk full panel", () => {
  const GIB = 1024 ** 3;
  const intake = {
    paused: true,
    waived: false,
    path: "/downloads/incomplete",
    role: "incomplete",
    free_bytes: 40 * GIB,
    total_bytes: 512 * GIB,
    used_percent: 92,
    threshold_bytes: 61 * GIB,
    needed_bytes: 41 * GIB,
    orphan_bytes: 18 * GIB,
    orphan_count: 1,
  };
  const storage = (i: Record<string, unknown>) => ({
    dirs: [],
    volumes: [],
    intake: i,
  });

  // Fails if the queue does not show why intake is held (the folder, how full it is, what jobs
  // need, when it resumes) or hides the panel while space is fine.
  it("shows the panel while intake is paused for space, and not otherwise", async () => {
    setup({ "GET /api/v1/storage": storage(intake) });
    expect(
      await screen.findByText(
        "Downloads paused: /downloads/incomplete is 92% full",
      ),
    ).toBeTruthy();
    expect(
      screen.getByText(/40.0 GiB free, 41.0 GiB needed by jobs in progress/),
    ).toBeTruthy();
    expect(
      screen.getByText(/Downloads resume on their own above 12% free/),
    ).toBeTruthy();
    expect(screen.getByText("472 GiB / 512 GiB")).toBeTruthy();
    cleanup();
    setup({ "GET /api/v1/storage": storage({ ...intake, paused: false }) });
    await screen.findByRole("link", { name: "Show b" });
    expect(screen.queryByText(/Downloads paused:/)).toBeNull();
  });

  // Fails if "Resume anyway" does not reach the server or leaves the panel up afterwards.
  it("resumes anyway through the API and takes the panel down", async () => {
    let waived = false;
    const api = setup({
      "GET /api/v1/storage": () =>
        storage(waived ? { ...intake, paused: false, waived: true } : intake),
      "POST /api/v1/storage/intake/resume": () => {
        waived = true;
        return { ...intake, paused: false, waived: true };
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Resume anyway" }),
    );
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) =>
            c.method === "POST" && c.path === "/api/v1/storage/intake/resume",
        ),
      ).toBe(true),
    );
    await waitFor(() =>
      expect(screen.queryByText(/Downloads paused:/)).toBeNull(),
    );
  });

  // Fails if cleaning does not list what goes before removing it, or removes anything but the
  // listed paths.
  it("lists the orphans, then removes exactly those", async () => {
    const api = setup({
      "GET /api/v1/storage": storage(intake),
      "POST /api/v1/storage/cleanup": ({ init }: { init?: RequestInit }) => {
        const b = JSON.parse(String(init?.body)) as { dry_run?: boolean };
        return b.dry_run === false
          ? {
              dry_run: false,
              orphans: [],
              total_bytes: 0,
              freed_bytes: 18 * GIB,
            }
          : {
              dry_run: true,
              orphans: [
                {
                  path: "/downloads/incomplete/stray",
                  role: "incomplete",
                  kind: "dir",
                  bytes: 18 * GIB,
                },
              ],
              total_bytes: 18 * GIB,
            };
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Clean 18.0 GiB of orphans" }),
    );
    const dialog = await screen.findByRole("dialog");
    expect(
      within(dialog).getByText("/downloads/incomplete/stray"),
    ).toBeTruthy();
    expect(
      bodies(api.calls, "POST", "/api/v1/storage/cleanup").some(
        (b) => b.dry_run === false,
      ),
    ).toBe(false);
    await userEvent.click(
      within(dialog).getByRole("button", { name: /Remove 1 item/ }),
    );
    await waitFor(() => {
      const applied = bodies(api.calls, "POST", "/api/v1/storage/cleanup").find(
        (b) => b.dry_run === false,
      );
      expect(applied.paths).toEqual(["/downloads/incomplete/stray"]);
    });
    expect(
      await screen.findByText("Removed 18.0 GiB of orphans."),
    ).toBeTruthy();
  });

  it("opens the storage settings from Change threshold, and pauses post-processing", async () => {
    const api = setup({
      "GET /api/v1/storage": storage(intake),
      "PUT /api/v1/status": { ...idleStatus, postprocessing_paused: true },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Pause post-processing" }),
    );
    await waitFor(() =>
      expect(
        bodies(api.calls, "PUT", "/api/v1/status").some(
          (b) => b.postprocessing_paused === true,
        ),
      ).toBe(true),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Change threshold" }),
    );
    expect(window.location.hash).toBe("#/settings/storage");
  });
});

describe("Queue owners (GONZBD-241)", () => {
  const owned = (owners = true) => ({
    ...queueList([
      queueJob("a", { owner_id: 2, owner: "alice" }),
      queueJob("b", { owner_id: 3, owner: "bob" }),
      queueJob("c", { owner_id: 0 }),
    ]),
    owners: owners
      ? [
          { id: 0, name: "" },
          { id: 2, name: "alice" },
          { id: 3, name: "bob" },
        ]
      : [],
  });

  it("shows who owns each job and filters the queue by owner", async () => {
    const api = setup({ "GET /api/v1/queue": owned() });
    const r = await screen.findByRole("link", { name: "Show a" });
    expect(within(r.closest("tr")!).getByText("alice")).toBeTruthy();
    expect(within(row("Show b")).getByText("bob")).toBeTruthy();
    // The jobs no person added belong to the system.
    expect(within(row("Show c")).getByText("System")).toBeTruthy();
    await userEvent.selectOptions(
      screen.getByRole("combobox", { name: "Owner" }),
      "bob",
    );
    await waitFor(() =>
      expect(
        gets(api.calls).some(
          (c) => new URLSearchParams(c.search).get("owner") === "3",
        ),
      ).toBe(true),
    );
    await userEvent.selectOptions(
      screen.getByRole("combobox", { name: "Owner" }),
      "System",
    );
    await waitFor(() =>
      expect(
        gets(api.calls).some(
          (c) => new URLSearchParams(c.search).get("owner") === "system",
        ),
      ).toBe(true),
    );
  });

  it("offers neither the owner nor a filter when one person has every job", async () => {
    setup({
      "GET /api/v1/queue": {
        ...owned(false),
        owners: [{ id: 1, name: "admin" }],
      },
    });
    await screen.findByRole("link", { name: "Show a" });
    expect(screen.queryByRole("combobox", { name: "Owner" })).toBeNull();
    expect(within(row("Show a")).queryByText("alice")).toBeNull();
  });
});

describe("Queue for the user role (GONZBD-ADR-20)", () => {
  it("has the queue, the history and the account, and no pause of everything", async () => {
    const api = mockApi({
      "GET /api/v1/queue": {
        ...queueList([queueJob("a", { owner_id: 2, owner: "alice" })]),
        owners: [],
      },
      "GET /api/v1/queue/summary": queueSummary({ total: 1 }),
      "GET /api/v1/status": idleStatus,
      "GET /api/v1/categories": { categories: [{ name: "*" }] },
    });
    vi.stubGlobal("fetch", api.fetch);
    render(
      <Shell
        session={{ ...session, role: "user", userId: 2 }}
        onLogout={() => undefined}
      />,
    );
    await screen.findByRole("link", { name: "Show a" });
    const nav = screen.getByRole("navigation", { name: /main|primary/i });
    expect(within(nav).getByText("Downloads")).toBeTruthy();
    expect(within(nav).getByText("History")).toBeTruthy();
    expect(within(nav).getByText("Account")).toBeTruthy();
    for (const hidden of ["Servers", "Settings", "Dashboard", "Statistics"])
      expect(within(nav).queryByText(hidden)).toBeNull();
    expect(screen.queryByRole("button", { name: /Pause all/ })).toBeNull();
    // A page that is not theirs sends them to the queue.
    window.location.hash = "#/settings";
    await waitFor(() => expect(window.location.hash).toBe("#/downloads"));
    expect(screen.queryByRole("combobox", { name: "Owner" })).toBeNull();
    // The shell never asks for what the server refuses them.
    expect(api.calls.some((c) => c.path === "/api/v1/users")).toBe(false);
  });
});

describe("Downloads detail pane (#/downloads/<job id>)", () => {
  // Fails if the address does not open the job in the pane, a row click does not write it into the
  // address (keeping the protocol filter), or closing the pane does not drop the job from it.
  it("opens the job named in the address, and a row click and Escape move it", async () => {
    window.location.hash = "#/downloads/c";
    setup();
    expect((await screen.findByTestId("pane")).textContent).toContain(
      "pane of c",
    );
    await userEvent.click(within(row("Show b")).getByText("Show b"));
    expect(window.location.hash).toBe("#/downloads/b");
    await waitFor(() =>
      expect(screen.getByTestId("pane").textContent).toContain("pane of b"),
    );
    await userEvent.click(screen.getByRole("button", { name: "close pane" }));
    expect(window.location.hash).toBe("#/downloads");
    expect(screen.queryByTestId("pane")).toBeNull();
  });

  it("keeps the protocol filter in the address when a job opens", async () => {
    window.location.hash = "#/downloads?kind=nzb";
    setup();
    await screen.findByRole("link", { name: "Show b" });
    await userEvent.click(screen.getByRole("link", { name: "Show b" }));
    expect(window.location.hash).toBe("#/downloads/b?kind=nzb");
  });

  it("shows a torrent's upload next to its download speed", async () => {
    setup({
      "GET /api/v1/queue": queueList([
        queueJob("t", {
          source_kind: "torrent",
          state: "downloading",
          speed: 4096,
          upload_speed: 1024,
        }),
      ]),
    });
    await screen.findByRole("link", { name: "Show t" });
    expect(within(row("Show t")).getByText("1.0 KiB/s")).toBeTruthy();
    expect(within(row("Show t")).getByText("4.0 KiB/s")).toBeTruthy();
  });
});
