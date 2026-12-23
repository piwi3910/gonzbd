import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  cleanup,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { Settings } from "./Settings.tsx";
import { baseRoutes } from "./testFixtures.ts";
import { parseSize, ruleSets, ruleTests, type RssRule } from "./rss.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const at = (h: number, m: number) => new Date(2026, 11, 12, h, m).toISOString();

const feeds = [
  {
    id: "f1",
    name: "Indexer TV",
    url: "https://idx.example/rss?t=5040&apikey=REDACTED",
    interval_minutes: 15,
    category: "tv",
    priority: null,
    enabled: true,
    take_backlog: false,
    torrent: false,
    rules: 3,
    last_fetch_at: at(14, 40),
    last_status: "ok",
    last_items: 25,
    last_taken: 2,
    failures: 0,
  },
  {
    id: "f2",
    name: "Indexer movies",
    url: "https://movies.example/rss?r=REDACTED",
    interval_minutes: 60,
    category: "movies",
    priority: 1,
    enabled: true,
    take_backlog: false,
    torrent: false,
    rules: 0,
    last_fetch_at: at(14, 0),
    last_status: "error",
    last_error: "the server answered 403 Forbidden",
    last_items: 0,
    last_taken: 0,
    failures: 2,
  },
];

const rules: RssRule[] = [
  {
    id: "r1",
    feed_id: "f1",
    position: 0,
    action: "reject",
    title: "re:cam|hdts",
  },
  {
    id: "r2",
    feed_id: "f1",
    position: 1,
    action: "require",
    size_max: 8 * 1024 ** 3,
  },
  {
    id: "r3",
    feed_id: "f1",
    position: 2,
    action: "accept",
    title: "*1080p*",
    set_category: "hd",
    set_priority: 1,
    pause: true,
  },
];

const preview = {
  total: 3,
  would: 1,
  items: [
    {
      title: "Show.S02E01.1080p.WEB",
      link: "https://idx.example/getnzb/1.nzb?apikey=REDACTED",
      size: 2 * 1024 ** 3,
      categories: ["TV > HD"],
      published: new Date(Date.now() - 3 * 3_600_000).toISOString(),
      decision: { outcome: "accept", rule: 3, reason: "accepted by rule 3" },
      would: true,
    },
    {
      title: "Show.S02E01.CAM",
      link: "https://idx.example/getnzb/2.nzb?apikey=REDACTED",
      size: 700 * 1024 ** 2,
      decision: { outcome: "reject", rule: 1, reason: "rejected by rule 1" },
      would: false,
    },
    {
      title: "Show.S01E09.1080p.WEB",
      link: "https://idx.example/getnzb/3.nzb?apikey=REDACTED",
      size: 2 * 1024 ** 3,
      decision: { outcome: "accept", rule: 3, reason: "accepted by rule 3" },
      remembered: "taken",
      would: false,
    },
  ],
};

const history = [
  {
    feed_id: "f1",
    feed_name: "Indexer TV",
    title: "Show.S01E09.1080p.WEB",
    state: "taken",
    job_id: "job-9",
    rule: 3,
    at: at(14, 41),
  },
];

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi({
    ...baseRoutes(),
    "GET /api/v1/rss/feeds": { feeds },
    "GET /api/v1/rss/feeds/f1/rules": { rules },
    "GET /api/v1/rss/feeds/f2/rules": { rules: [] },
    "POST /api/v1/rss/preview": preview,
    "GET /api/v1/rss/history": { items: history },
    "GET /api/v1/auth/session": { authenticated: true, role: "admin" },
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Settings route="settings" param="rss" />);
  return api;
}

describe("RSS feeds pane", () => {
  it("lists the feeds with the address redacted and their status", async () => {
    setup();
    const table = await screen.findByRole("table", { name: "RSS feeds" });
    const rows = within(table).getAllByRole("row");
    expect(within(rows[1]!).getByText("Indexer TV")).toBeTruthy();
    expect(within(rows[1]!).getByText(/apikey=REDACTED/)).toBeTruthy();
    expect(within(rows[1]!).getByText(/25 items/)).toBeTruthy();
    expect(within(rows[1]!).getByText("2 added")).toBeTruthy();
    expect(within(rows[2]!).getByText("Error")).toBeTruthy();
    expect(within(rows[2]!).getByText("None")).toBeTruthy();
    expect(screen.getByText(/the server answered 403 Forbidden/)).toBeTruthy();
  });

  it("shows the rules in order, says what an unmatched item gets, and moves one", async () => {
    const api = setup({
      "PUT /api/v1/rss/feeds/f1/rules/order": { rules },
    });
    const table = await screen.findByRole("table", {
      name: "Rules of Indexer TV",
    });
    const rows = within(table).getAllByRole("row").slice(1);
    expect(rows).toHaveLength(4);
    expect(within(rows[0]!).getByText("Reject")).toBeTruthy();
    expect(within(rows[0]!).getByText("title re:cam|hdts")).toBeTruthy();
    expect(within(rows[1]!).getByText("Require")).toBeTruthy();
    expect(within(rows[1]!).getByText("at most 8.0 GiB")).toBeTruthy();
    expect(
      within(rows[2]!).getByText(/category hd, high priority/),
    ).toBeTruthy();
    expect(within(rows[3]!).getByText("Ignore")).toBeTruthy();
    expect(
      within(rows[3]!).getByText(/Any item no accept rule took/),
    ).toBeTruthy();

    await userEvent.click(
      screen.getByRole("button", { name: "Move rule 3 up" }),
    );
    await waitFor(() =>
      expect(
        api.calls.find(
          (c) => c.method === "PUT" && c.path.endsWith("/rules/order"),
        ),
      ).toBeTruthy(),
    );
    const put = api.calls.find((c) => c.path.endsWith("/rules/order"))!;
    expect(JSON.parse(String(put.body))).toEqual({ ids: ["r1", "r3", "r2"] });
  });

  it("TestRSSTorrentItems: a feed takes torrents only when it is switched on, and says so", async () => {
    const api = setup({
      "PUT /api/v1/rss/feeds/f1": { ...feeds[0], torrent: true },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Indexer TV" }),
    );
    const sw = (await screen.findByLabelText(
      "Take torrents",
    )) as HTMLInputElement;
    expect(sw.checked).toBe(false);
    expect(
      screen.getByText(/A feed without it never starts a torrent/),
    ).toBeTruthy();
    await userEvent.click(sw);
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(api.calls.find((c) => c.method === "PUT")).toBeTruthy(),
    );
    const put = api.calls.find(
      (c) => c.method === "PUT" && c.path === "/api/v1/rss/feeds/f1",
    )!;
    expect(JSON.parse(String(put.body))).toMatchObject({ torrent: true });
  });

  it("adds a rule with its options", async () => {
    const api = setup({
      "POST /api/v1/rss/feeds/f1/rules": { ...rules[2], id: "r4" },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add rule" }),
    );
    await userEvent.type(
      await screen.findByLabelText("Title matches"),
      "*2160p*",
    );
    await userEvent.type(screen.getByLabelText("Largest size"), "20 GB");
    await userEvent.type(screen.getByLabelText("Oldest, in hours"), "12");
    await userEvent.click(screen.getByRole("button", { name: "Save rule" }));
    await waitFor(() =>
      expect(
        api.calls.find((c) => c.method === "POST" && c.path.endsWith("/rules")),
      ).toBeTruthy(),
    );
    const post = api.calls.find(
      (c) => c.method === "POST" && c.path.endsWith("/rules"),
    )!;
    expect(JSON.parse(String(post.body))).toMatchObject({
      action: "accept",
      title: "*2160p*",
      size_max: 20 * 1024 ** 3,
      max_age_hours: 12,
    });
  });

  it("previews which rule decides each item and what a fetch would add", async () => {
    const api = setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Run preview" }),
    );
    const table = await screen.findByRole("table", {
      name: "Items in the feed",
    });
    const rows = within(table).getAllByRole("row").slice(1);
    expect(rows).toHaveLength(3);
    expect(within(rows[0]!).getByText("Accept · rule 3")).toBeTruthy();
    expect(within(rows[0]!).getByText("Would be added")).toBeTruthy();
    expect(within(rows[1]!).getByText("Reject · rule 1")).toBeTruthy();
    expect(within(rows[1]!).getByText("Not added")).toBeTruthy();
    expect(within(rows[2]!).getByText("Already added")).toBeTruthy();
    expect(screen.getByText(/3 items, 1 would be added/)).toBeTruthy();
    expect(screen.getByText(/Rule 3: 2/)).toBeTruthy();
    const call = api.calls.find((c) => c.path === "/api/v1/rss/preview")!;
    expect(JSON.parse(String(call.body))).toEqual({ feed_id: "f1" });
  });

  it("lists what was taken, so the same item is not added twice", async () => {
    setup();
    const table = await screen.findByRole("table", {
      name: "Items taken from feeds",
    });
    const row = within(table).getAllByRole("row")[1]!;
    expect(within(row).getByText("Show.S01E09.1080p.WEB")).toBeTruthy();
    expect(within(row).getByText("Indexer TV")).toBeTruthy();
  });

  it("never asks for the real address unless it is shown on request", async () => {
    const api = setup({
      "GET /api/v1/rss/feeds/f1/url/reveal": {
        feed_id: "f1",
        url: "https://idx.example/rss?t=5040&apikey=SECRET",
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Indexer TV" }),
    );
    const field = (await screen.findByLabelText("Address")) as HTMLInputElement;
    expect(field.value).toContain("apikey=REDACTED");
    expect(api.calls.some((c) => c.path.endsWith("/url/reveal"))).toBe(false);
    await userEvent.click(screen.getByRole("button", { name: "Show the key" }));
    await waitFor(() => expect(field.value).toContain("apikey=SECRET"));
  });

  it("fetches a feed now and says what it did", async () => {
    const api = setup({
      "POST /api/v1/rss/feeds/f1/fetch": {
        items: 25,
        taken: 2,
        failed: 0,
        not_modified: false,
        seeded: false,
        feed: feeds[0],
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Fetch Indexer TV now" }),
    );
    expect(await screen.findByText("25 items, 2 added.")).toBeTruthy();
    expect(api.calls.some((c) => c.path === "/api/v1/rss/feeds/f1/fetch")).toBe(
      true,
    );
  });

  it("disables every change for a viewer", async () => {
    setup({
      "GET /api/v1/auth/session": { authenticated: true, role: "viewer" },
    });
    const add = await screen.findByRole("button", { name: "Add feed" });
    await waitFor(() => expect((add as HTMLButtonElement).disabled).toBe(true));
    expect(
      (
        screen.getByRole("button", {
          name: "Fetch Indexer TV now",
        }) as HTMLButtonElement
      ).disabled,
    ).toBe(true);
  });
});

describe("rule helpers", () => {
  it("reads sizes", () => {
    expect(parseSize("500 MB")).toBe(500 * 1024 ** 2);
    expect(parseSize("1.5gb")).toBe(1.5 * 1024 ** 3);
    expect(parseSize("2048")).toBe(2048);
    expect(parseSize("big")).toBeNull();
  });
  it("describes what a rule tests and sets", () => {
    const r: RssRule = {
      id: "x",
      feed_id: "f",
      position: 0,
      action: "accept",
      title: "*x*",
      size_min: 1024 ** 3,
      size_max: 4 * 1024 ** 3,
      max_age_hours: 48,
      set_category: "hd",
      pause: true,
    };
    expect(ruleTests(r)).toBe(
      "title *x* · 1.0 GiB to 4.0 GiB · under 48 h old",
    );
    expect(ruleSets(r)).toBe("category hd, added paused");
    expect(
      ruleTests({
        ...r,
        title: "",
        size_min: 0,
        size_max: 0,
        max_age_hours: 0,
      }),
    ).toBe("every item");
  });
});
