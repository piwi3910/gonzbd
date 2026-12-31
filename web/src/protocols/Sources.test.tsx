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
import { baseRoutes } from "../settings/testFixtures.ts";
import { Sources } from "./Sources.tsx";
import type { SourceItem } from "./sourceModel.ts";

export const source = (over: Partial<SourceItem>): SourceItem => ({
  id: "server:s1",
  kind: "nzb",
  name: "Alpha EU",
  enabled: true,
  state: "healthy",
  state_reason: null,
  role: "primary",
  speed_bps: 58 * 1024 ** 2,
  connections: 56,
  quota: null,
  last_error: null,
  ...over,
});

const LIST: SourceItem[] = [
  source({}),
  source({
    id: "server:s2",
    name: "Delta backup",
    role: "fallback",
    state: "down",
    state_reason: {
      code: "server_down",
      params: { failures: 3, retry_at: "2026-05-01T15:04:00Z" },
    },
    speed_bps: 0,
    connections: 0,
    last_error: { code: "auth_failed" },
  }),
  source({
    id: "server:s3",
    name: "Charlie block",
    role: "fallback",
    enabled: false,
    state: "disabled",
    state_reason: { code: "switched_off" },
    speed_bps: 0,
    connections: null,
    quota: { unit: "bytes", used: 412 * 1024 ** 3, limit: 500 * 1024 ** 3 },
  }),
  source({
    id: "debrid:d1",
    kind: "debrid",
    name: "Real-Debrid",
    role: undefined,
    state: "idle",
    speed_bps: 0,
    connections: null,
    quota: { unit: "slots", used: 2, limit: 4 },
  }),
  source({
    id: "torrent:network",
    kind: "torrent",
    name: "",
    role: undefined,
    enabled: true,
    state: "slow",
    state_reason: { code: "path_down", params: { mode: "interface" } },
    speed_bps: 0,
    connections: 38,
  }),
];

const routes = (extra: Record<string, unknown> = {}) => ({
  ...baseRoutes(),
  "GET /api/v1/sources": {
    sources: LIST,
    summary: { total: 5, healthy: 1, slow: 1, down: 1, idle: 1, disabled: 1 },
  },
  "GET /api/v1/servers": [],
  "GET /api/v1/accounts": [],
  "GET /api/v1/indexers": { indexers: [] },
  "GET /api/v1/settings/debrid-accounts": {
    accounts: [{ id: "d1", name: "Real-Debrid", service: "rd", slots: 4 }],
    services: [{ id: "rd", label: "Real-Debrid" }],
  },
  "GET /api/v1/remote-sources": { sources: [], kinds: ["sftp"] },
  "GET /api/v1/settings/http-sites": { sites: [] },
  "GET /api/v1/settings/torrent-network": {
    mode: "direct",
    interface: "",
    proxy: "",
    port_mapping: false,
    port: 0,
    interfaces: [],
    status: { state: "direct", running: false },
  },
  "GET /api/v1/settings/downloads": { cancel_policy: "retain" },
  ...extra,
});

function show(param = "", hash = "#/sources", extra = {}) {
  window.location.hash = hash;
  const api = mockApi(routes(extra));
  vi.stubGlobal("fetch", api.fetch);
  render(<Sources param={param} />);
  return api;
}

beforeEach(() => {
  setCsrfToken("tok");
  window.location.hash = "#/sources";
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const table = async () =>
  within(await screen.findByRole("table", { name: "Sources" }));

describe("Sources page (GONZBD-304)", () => {
  // Fails when a kind of source is left out of the one list, or a column of the design is missing.
  it("lists every source with its protocol, state, speed, connections, quota and last error", async () => {
    show();
    const tb = await table();
    expect(await tb.findByText("Alpha EU")).toBeTruthy();
    for (const name of ["Delta backup", "Charlie block", "Real-Debrid"])
      expect(tb.getByText(name)).toBeTruthy();
    // The torrent network has no name of its own.
    expect(tb.getByText("Torrent network")).toBeTruthy();
    for (const col of ["Source", "State", "Speed", "Quota", "Last error"])
      expect(tb.getByRole("columnheader", { name: col })).toBeTruthy();
    expect(tb.getByText("58.0 MiB/s")).toBeTruthy();
    expect(tb.getByText("2 of 4 slots")).toBeTruthy();
    expect(tb.getByText("Sign-in refused")).toBeTruthy();
    expect(tb.getByText(/412.* of 500/)).toBeTruthy();
  });

  // Fails when a server sentence or a raw code reaches the screen instead of the catalogue's words.
  it("words a reason and a last error from their codes", async () => {
    show();
    const tb = await table();
    expect(
      await tb.findByText(/Down after 3 failures, trying again at/),
    ).toBeTruthy();
    expect(tb.getByText("Switched off")).toBeTruthy();
    expect(
      tb.getByText("The network path is down, torrents are held back"),
    ).toBeTruthy();
    expect(document.body.textContent).not.toContain("server_down");
    expect(document.body.textContent).not.toContain("auth_failed");
  });

  it("counts the sources that work in the header and the cards", async () => {
    show();
    expect(await screen.findByText("2 of 5 sources working")).toBeTruthy();
  });

  // Fails when the old tab addresses stop filtering by protocol.
  it("filters by the protocol of the old tab address and by state", async () => {
    show("debrid");
    let tb = await table();
    expect(await tb.findByText("Real-Debrid")).toBeTruthy();
    expect(tb.queryByText("Alpha EU")).toBeNull();
    cleanup();
    show("");
    tb = await table();
    await tb.findByText("Alpha EU");
    await userEvent.click(screen.getByRole("button", { name: /^Down/ }));
    expect(tb.getByText("Delta backup")).toBeTruthy();
    expect(tb.queryByText("Alpha EU")).toBeNull();
  });

  it("chooses the protocol with the filter chips, which move the address", async () => {
    show();
    await table();
    await userEvent.click(screen.getByRole("button", { name: /^BitTorrent/ }));
    expect(window.location.hash).toBe("#/sources/bittorrent");
  });

  // Fails when the switch of a server does not reach PATCH /sources/{id}.
  it("switches a Usenet server off with PATCH and gives the others no switch", async () => {
    const api = show("", "#/sources", {
      "PATCH /api/v1/sources/server%3As1": () => source({ enabled: false }),
    });
    const tb = await table();
    const sw = await tb.findByRole("switch", {
      name: "Switch Alpha EU on or off",
    });
    expect(tb.getAllByRole("switch")).toHaveLength(3);
    await userEvent.click(sw);
    await waitFor(() =>
      expect(api.calls.find((c) => c.method === "PATCH")?.body).toBe(
        JSON.stringify({ enabled: false }),
      ),
    );
  });

  it("opens a source in the pane from a click and puts it in the address", async () => {
    show("debrid");
    const tb = await table();
    await userEvent.click(await tb.findByText("Real-Debrid"));
    expect(window.location.hash).toContain("source=debrid");
    expect(
      await screen.findByRole("complementary", { name: "Selected source" }),
    ).toBeTruthy();
  });

  // Fails when the name of a debrid account cannot be changed from the pane.
  it("renames a source and words a refused name from its code", async () => {
    const api = show("debrid", "#/sources/debrid?source=debrid%3Ad1", {
      "PATCH /api/v1/sources/debrid%3Ad1": () =>
        new Response(
          JSON.stringify({ error: "x", reason: "source_name_invalid" }),
          { status: 400 },
        ),
    });
    const pane = within(
      await screen.findByRole("complementary", { name: "Selected source" }),
    );
    await userEvent.click(await pane.findByRole("button", { name: "Rename" }));
    const input = pane.getByLabelText("Name");
    await userEvent.clear(input);
    await userEvent.type(input, "Main");
    await userEvent.click(pane.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(api.calls.find((c) => c.method === "PATCH")?.body).toBe(
        JSON.stringify({ name: "Main" }),
      ),
    );
    expect(
      await pane.findByText("The name is empty or too long."),
    ).toBeTruthy();
  });

  it("offers the four kinds that can be added, and opens the form of the one chosen", async () => {
    show();
    await table();
    await userEvent.click(screen.getByRole("button", { name: "Add source" }));
    for (const n of [
      "Usenet server",
      "Debrid account",
      "Remote source",
      "Web site login",
    ])
      expect(screen.getByRole("menuitem", { name: n })).toBeTruthy();
    await userEvent.click(
      screen.getByRole("menuitem", { name: "Debrid account" }),
    );
    expect(window.location.hash).toContain("source=new");
    const pane = within(
      await screen.findByRole("complementary", { name: "Selected source" }),
    );
    expect(await pane.findByLabelText("API token")).toBeTruthy();
  });

  // Fails when a protocol with no source shows only an empty table.
  it("says what to do for a protocol that has no source yet", async () => {
    show("remote-sources", "#/sources/remote-sources", {
      "GET /api/v1/sources": {
        sources: [source({})],
        summary: {
          total: 1,
          healthy: 1,
          slow: 0,
          down: 0,
          idle: 0,
          disabled: 0,
        },
      },
    });
    expect(
      await screen.findByRole("heading", { name: "Set up Remote sources" }),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: "Remote source" })).toBeTruthy();
  });

  it("shows an error with a retry when the list cannot be loaded", async () => {
    show("", "#/sources", {
      "GET /api/v1/sources": () => new Response("{}", { status: 500 }),
    });
    expect(await screen.findByRole("button", { name: "Retry" })).toBeTruthy();
  });

  it("keeps the settings of the whole protocol under the list: allowances, ranking and the Usenet rules", async () => {
    show();
    expect(
      await screen.findByLabelText("Propagation delay (minutes)"),
    ).toBeTruthy();
    expect(
      await screen.findByLabelText("Fail jobs that cannot complete"),
    ).toBeTruthy();
  });
});

const pane = async () =>
  within(await screen.findByRole("complementary", { name: "Selected source" }));

describe("the pane of the selected source", () => {
  const server = {
    id: "s1",
    name: "Alpha EU",
    host: "news.alpha.example",
    port: 563,
    tls: true,
    username: "me",
    password: "********",
    max_conns: 60,
    pipeline_depth: 2,
    priority: 0,
    role: "primary",
    enabled: true,
    retention_days: 3000,
    account_id: "",
    account: "",
    account_max_conns: 0,
    quota_bytes: 0,
    quota_period: "none",
    quota_reset_day: 0,
    cost: null,
  };

  // Fails when the Usenet editor, test and tuning of a server are no longer reachable from its row.
  it("keeps the card, the editor, tuning and the hours of a Usenet server", async () => {
    show("", "#/sources?source=server%3As1", {
      "GET /api/v1/servers": [server],
    });
    const p = await pane();
    expect(await p.findByRole("region", { name: "Alpha EU" })).toBeTruthy();
    expect(p.getByRole("button", { name: "Edit Alpha EU" })).toBeTruthy();
    expect(
      await p.findByRole("heading", { name: /Connection tuning|Tuner/ }),
    ).toBeTruthy();
    await userEvent.click(p.getByRole("button", { name: "Edit Alpha EU" }));
    expect(await p.findByLabelText("Max connections")).toBeTruthy();
  });

  // Fails when a debrid account's pane shows the other accounts or the add form.
  it("shows one debrid account with its health and its routing, not the add form", async () => {
    show("debrid", "#/sources/debrid?source=debrid%3Ad1");
    const p = await pane();
    expect(p.queryByLabelText("API token")).toBeNull();
    expect(
      await p.findByRole("button", {
        name: "Test the debrid account Real-Debrid",
      }),
    ).toBeTruthy();
  });

  it("opens the editor of a remote source directly, with a way to remove it", async () => {
    show("remote-sources", "#/sources/remote-sources?source=remote%3Ar1", {
      "GET /api/v1/sources": {
        sources: [
          source({
            id: "remote:r1",
            kind: "remote",
            name: "Seedbox",
            role: undefined,
          }),
        ],
        summary: {
          total: 1,
          healthy: 1,
          slow: 0,
          down: 0,
          idle: 0,
          disabled: 0,
        },
      },
      "GET /api/v1/remote-sources": {
        sources: [
          {
            id: "r1",
            name: "Seedbox",
            kind: "ftp",
            host: "seed.example.net",
            port: 21,
            path: "",
            username: "me",
            secrets: {
              password: "********",
              private_key: "",
              key_passphrase: "",
              secret_key: "",
            },
            watch: {
              enabled: false,
              path: "",
              category: "",
              interval_seconds: 60,
              delete_remote: false,
              error: "",
            },
            location: "ftp://seed.example.net",
          },
        ],
        kinds: ["ftp", "sftp"],
      },
    });
    const p = await pane();
    expect(
      await p.findByRole("button", { name: "Remove Seedbox" }),
    ).toBeTruthy();
  });

  it("opens the login of a site with its headers filled in", async () => {
    show("web-sites", "#/sources/web-sites?source=site%3Aexample.org", {
      "GET /api/v1/sources": {
        sources: [
          source({
            id: "site:example.org",
            kind: "http",
            name: "example.org",
            role: undefined,
          }),
        ],
        summary: {
          total: 1,
          healthy: 1,
          slow: 0,
          down: 0,
          idle: 0,
          disabled: 0,
        },
      },
      "GET /api/v1/settings/http-sites": {
        sites: [
          {
            host: "example.org",
            headers: { "X-Token": "********" },
            cookie: "",
          },
        ],
      },
    });
    const p = await pane();
    await waitFor(() =>
      expect((p.getByLabelText("Headers") as HTMLTextAreaElement).value).toBe(
        "X-Token: ********",
      ),
    );
  });

  it("shows the torrent network with its route, seeding and the qBittorrent API link", async () => {
    show("bittorrent", "#/sources/bittorrent?source=torrent%3Anetwork");
    const p = await pane();
    expect(
      await p.findByRole("heading", { name: "Torrent network", level: 2 }),
    ).toBeTruthy();
    expect(
      await p.findByRole("heading", { name: "Seeding torrents" }),
    ).toBeTruthy();
    await userEvent.click(p.getByRole("button", { name: "qBittorrent API" }));
    expect(window.location.hash).toBe("#/settings/integrations");
  });

  it.each([
    ["nzb", "Host"],
    ["remote", "Name"],
    ["http", "Site"],
  ])("opens the form that adds a %s source", async (kind, label) => {
    show("", `#/sources?source=new%3A${kind}`);
    const p = await pane();
    expect((await p.findAllByLabelText(label)).length).toBeGreaterThan(0);
  });
});
