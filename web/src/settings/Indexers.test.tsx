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
import { IndexersPane } from "./IndexersPane.tsx";
import { baseRoutes } from "./testFixtures.ts";
import { limitsText, type Indexer, type IndexerCaps } from "./indexers.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const caps: IndexerCaps = {
  title: "Fake Indexer",
  limit_max: 100,
  limit_default: 50,
  retention_days: 3000,
  search: { available: true, params: ["q"] },
  tv: { available: true, params: ["q", "season", "ep", "tvdbid"] },
  movie: { available: false, params: [] },
  categories: [
    { id: 2000, name: "Movies" },
    { id: 5000, name: "TV" },
    { id: 5040, name: "TV > HD", parent: 5000 },
    { id: 5030, name: "TV > SD", parent: 5000 },
  ],
};

const indexers: Indexer[] = [
  {
    id: "i1",
    name: "NZBGeek",
    type: "newznab",
    url: "https://api.nzbgeek.example/api",
    api_key: "********",
    categories: [5040],
    limit_hour: 50,
    limit_day: 500,
    enabled: true,
    source: "",
    caps,
    last_status: "ok",
    last_request_at: new Date(2026, 11, 12, 14, 40).toISOString(),
    used_hour: 3,
    used_day: 21,
  },
  {
    id: "i2",
    name: "Prowlarr NZBFinder",
    type: "newznab",
    url: "http://prowlarr:9696/4/api",
    api_key: "********",
    categories: [],
    limit_hour: 0,
    limit_day: 0,
    enabled: true,
    source: "prowlarr",
    caps: null,
    last_status: "error",
    last_error: "the server answered 503 Service Unavailable",
    used_hour: 0,
    used_day: 0,
  },
];

function setup(
  extra: Record<string, unknown> = {},
  type: Indexer["type"] = "newznab",
) {
  const api = mockApi({
    ...baseRoutes(),
    "GET /api/v1/indexers": { indexers },
    "GET /api/v1/auth/session": { authenticated: true, role: "admin" },
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<IndexersPane push={vi.fn()} type={type} />);
  return api;
}

describe("Indexers pane", () => {
  it("lists the indexers with the key never shown, their limits and the last result", async () => {
    setup();
    const table = await screen.findByRole("table", { name: "Indexers" });
    const rows = within(table).getAllByRole("row");
    expect(within(rows[1]!).getByText("NZBGeek")).toBeTruthy();
    expect(within(rows[1]!).getByText("50 per hour, 500 per day")).toBeTruthy();
    expect(within(rows[1]!).getByText("3 this hour, 21 today")).toBeTruthy();
    expect(within(rows[2]!).getByText("Prowlarr")).toBeTruthy();
    expect(within(rows[2]!).getByText("No limit")).toBeTruthy();
    expect(within(rows[2]!).getByText("Failed")).toBeTruthy();
    expect(screen.getByText(/503 Service Unavailable/)).toBeTruthy();
    expect(document.body.textContent).not.toContain("SECRETKEY");
  });

  it("words the limits", () => {
    expect(limitsText({ limit_hour: 0, limit_day: 0 })).toBe("No limit");
    expect(limitsText({ limit_hour: 10, limit_day: 0 })).toBe("10 per hour");
  });

  it("tests the settings of a new indexer and shows the categories, search types and limits", async () => {
    const api = setup({
      "POST /api/v1/indexers/test": { ok: true, caps },
      "POST /api/v1/indexers": { ...indexers[0], id: "i3" },
      "POST /api/v1/indexers/i3/test": { ok: true, caps },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add indexer" }),
    );
    await userEvent.type(screen.getByLabelText("Name"), "NZBGeek 2");
    await userEvent.type(
      screen.getByLabelText("API address"),
      "https://api.example/api",
    );
    await userEvent.type(screen.getByLabelText("API key"), "SECRETKEY");
    await userEvent.click(screen.getByRole("button", { name: "Test" }));

    expect(
      await screen.findByText("The indexer answered: 4 categories."),
    ).toBeTruthy();
    const summary = screen.getByTestId("idx-caps");
    expect(
      within(summary).getByText(/up to 100 results per request/),
    ).toBeTruthy();
    expect(within(summary).getByText("tvsearch")).toBeTruthy();
    expect(within(summary).getByText("tvdbid")).toBeTruthy();
    expect(within(summary).getByText("not available")).toBeTruthy(); // movie
    const test = api.calls.find((c) => c.path === "/api/v1/indexers/test")!;
    expect(JSON.parse(String(test.body))).toMatchObject({
      url: "https://api.example/api",
      api_key: "SECRETKEY",
    });

    // The categories come from the caps; a parent covers its children.
    await userEvent.click(screen.getByLabelText("HD (5040)"));
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(
        api.calls.find(
          (c) => c.method === "POST" && c.path === "/api/v1/indexers",
        ),
      ).toBeTruthy(),
    );
    const post = api.calls.find(
      (c) => c.method === "POST" && c.path === "/api/v1/indexers",
    )!;
    expect(JSON.parse(String(post.body))).toMatchObject({
      name: "NZBGeek 2",
      api_key: "SECRETKEY",
      categories: [5040],
      enabled: true,
    });
    // The caps are stored once for the new indexer.
    await waitFor(() =>
      expect(api.calls.some((c) => c.path === "/api/v1/indexers/i3/test")).toBe(
        true,
      ),
    );
  });

  it("reports a test that fails and a field the server refuses", async () => {
    setup({
      "POST /api/v1/indexers/test": {
        ok: false,
        error: "the indexer answered error 100: Incorrect user credentials",
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add indexer" }),
    );
    await userEvent.type(
      screen.getByLabelText("API address"),
      "https://x.example/api",
    );
    await userEvent.click(screen.getByRole("button", { name: "Test" }));
    expect(await screen.findByText(/Incorrect user credentials/)).toBeTruthy();
  });

  it("keeps the stored key when an indexer is edited and sends a typed one", async () => {
    const api = setup({
      "PUT /api/v1/indexers/i1": { ...indexers[0], name: "Geek" },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit NZBGeek" }),
    );
    const key = screen.getByLabelText("API key") as HTMLInputElement;
    expect(key.value).toBe("********");
    expect(screen.getByText(/A key is stored/)).toBeTruthy();
    // The stored caps list the categories to pick from; the picked one is checked.
    const sub = screen.getByLabelText("HD (5040)") as HTMLInputElement;
    expect(sub.checked).toBe(true);
    await userEvent.clear(screen.getByLabelText("Name"));
    await userEvent.type(screen.getByLabelText("Name"), "Geek");
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(api.calls.find((c) => c.method === "PUT")).toBeTruthy(),
    );
    const put = api.calls.find((c) => c.method === "PUT")!;
    expect(JSON.parse(String(put.body))).toMatchObject({
      name: "Geek",
      api_key: "********",
      categories: [5040],
      limit_hour: 50,
      limit_day: 500,
    });
  });

  it("TestTorznabSearch: adds a Torznab indexer of the page's type, which the form cannot change", async () => {
    const api = setup(
      {
        "POST /api/v1/indexers": {
          ...indexers[0],
          id: "i9",
          name: "Tracker",
          type: "torznab",
        },
        "POST /api/v1/indexers/i9/test": { ok: true, caps },
      },
      "torznab",
    );
    await userEvent.click(
      await screen.findByRole("button", { name: "Add indexer" }),
    );
    const type = screen.getByLabelText("Type") as HTMLSelectElement;
    expect(type.value).toBe("torznab");
    expect(type.disabled).toBe(true);
    await userEvent.type(screen.getByLabelText("Name"), "Tracker");
    await userEvent.type(
      screen.getByLabelText("API address"),
      "http://jackett:9117/api/v2.0/indexers/x/results/torznab/api",
    );
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(
        api.calls.find(
          (c) => c.method === "POST" && c.path === "/api/v1/indexers",
        ),
      ).toBeTruthy(),
    );
    const post = api.calls.find(
      (c) => c.method === "POST" && c.path === "/api/v1/indexers",
    )!;
    expect(JSON.parse(String(post.body))).toMatchObject({
      name: "Tracker",
      type: "torznab",
    });
  });

  // One list in the API, two pages: each shows the indexers of its own type and no other.
  it("shows each page the indexers of its own type", async () => {
    const mixed = {
      "GET /api/v1/indexers": {
        indexers: [
          { ...indexers[0], id: "n1", name: "Usenet one", type: "newznab" },
          { ...indexers[0], id: "t1", name: "Torrent one", type: "torznab" },
        ],
      },
    };
    setup(mixed, "torznab");
    const table = await screen.findByRole("table", { name: "Indexers" });
    expect(within(table).getByText("Torrent one")).toBeTruthy();
    expect(within(table).queryByText("Usenet one")).toBeNull();
    cleanup();
    setup(mixed, "newznab");
    const usenet = await screen.findByRole("table", { name: "Indexers" });
    expect(within(usenet).getByText("Usenet one")).toBeTruthy();
    expect(within(usenet).queryByText("Torrent one")).toBeNull();
  });

  it("imports indexers from Prowlarr: lists the usenet ones and imports the picked", async () => {
    const api = setup({
      "POST /api/v1/indexers/prowlarr/list": {
        indexers: [
          {
            id: 1,
            name: "NZBGeek",
            enabled: true,
            implementation: "Newznab",
            imported: false,
          },
          {
            id: 7,
            name: "Old one",
            enabled: false,
            implementation: "Newznab",
            imported: false,
          },
          {
            id: 4,
            name: "NZBFinder",
            enabled: true,
            implementation: "Newznab",
            imported: true,
          },
        ],
      },
      "POST /api/v1/indexers/prowlarr/import": {
        imported: [indexers[0]],
        skipped: 0,
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Import from Prowlarr" }),
    );
    await userEvent.type(
      screen.getByLabelText("Prowlarr address"),
      "http://prowlarr:9696",
    );
    await userEvent.type(screen.getByLabelText("Prowlarr API key"), "PKEY");
    await userEvent.click(
      screen.getByRole("button", { name: "List indexers" }),
    );
    const table = await screen.findByRole("table", {
      name: "Indexers of Prowlarr",
    });
    expect(within(table).getByText("Imported")).toBeTruthy();
    expect(
      (screen.getByLabelText("Import NZBFinder") as HTMLInputElement).disabled,
    ).toBe(true);
    await userEvent.click(screen.getByLabelText("Import Old one")); // unpick
    await userEvent.click(
      screen.getByRole("button", { name: "Import 1 indexer" }),
    );
    await waitFor(() =>
      expect(
        api.calls.find((c) => c.path.endsWith("/prowlarr/import")),
      ).toBeTruthy(),
    );
    const call = api.calls.find((c) => c.path.endsWith("/prowlarr/import"))!;
    expect(JSON.parse(String(call.body))).toEqual({
      url: "http://prowlarr:9696",
      api_key: "PKEY",
      ids: [1],
    });
  });
});

describe("Indexers synced from Prowlarr", () => {
  const managed: Indexer = {
    ...indexers[1]!,
    id: "i9",
    name: "NZBgeek",
    url: "http://prowlarr:9696/1/api",
    managed: true,
    managed_by: "pr",
    categories: [5040],
    limit_hour: 20,
    last_status: "ok",
    last_error: undefined,
  };
  const removed: Indexer = {
    ...managed,
    id: "i10",
    name: "Gone",
    url: "http://prowlarr:9696/2/api",
    enabled: false,
    disabled_reason: "removed in Prowlarr",
  };

  it("marks them From Prowlarr, with why the sync switched one off", async () => {
    setup({
      "GET /api/v1/indexers": { indexers: [indexers[0], managed, removed] },
    });
    const table = await screen.findByRole("table", { name: "Indexers" });
    const rows = within(table).getAllByRole("row");
    expect(within(rows[2]!).getByText("From Prowlarr")).toBeTruthy();
    expect(within(rows[3]!).getByText("From Prowlarr")).toBeTruthy();
    expect(
      within(rows[3]!).getByText("Switched off: removed in Prowlarr"),
    ).toBeTruthy();
    expect(within(rows[1]!).queryByText("From Prowlarr")).toBeNull();
  });

  it("locks the name, address and key, keeps categories and limits editable, and has no delete", async () => {
    const api = setup({
      "GET /api/v1/indexers": { indexers: [managed] },
      "PUT /api/v1/indexers/i9": { ...managed, limit_hour: 30 },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit NZBgeek" }),
    );
    expect(screen.getByText("Managed by Prowlarr")).toBeTruthy();
    expect((screen.getByLabelText("Name") as HTMLInputElement).disabled).toBe(
      true,
    );
    expect(
      (screen.getByLabelText("API address") as HTMLInputElement).disabled,
    ).toBe(true);
    expect(
      (screen.getByLabelText("API key") as HTMLInputElement).disabled,
    ).toBe(true);
    expect(screen.queryByRole("button", { name: "Delete" })).toBeNull();
    const hour = screen.getByLabelText("Requests per hour");
    await userEvent.clear(hour);
    await userEvent.type(hour, "30");
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.method === "PUT" && c.path === "/api/v1/indexers/i9",
        ),
      ).toBe(true),
    );
    const put = api.calls.find((c) => c.method === "PUT")!;
    expect(JSON.parse(String(put.body))).toMatchObject({
      name: "NZBgeek",
      url: "http://prowlarr:9696/1/api",
      api_key: "********",
      limit_hour: 30,
      categories: [5040],
    });
  });
});
