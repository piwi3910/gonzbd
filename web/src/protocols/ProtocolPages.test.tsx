import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { DownloadsPane } from "../settings/DownloadsPane.tsx";
import { baseRoutes } from "../settings/testFixtures.ts";
import {
  BitTorrentPage,
  DebridPage,
  RemoteSourcesPage,
  UsenetPage,
  WebSitesPage,
} from "./ProtocolPages.tsx";
import { SetupProvider, loadSetup, type SetupState } from "./setup.tsx";

const routes = (extra: Record<string, unknown> = {}) => ({
  ...baseRoutes(),
  "GET /api/v1/servers": [{ id: "s1", name: "Alpha", enabled: true }],
  "GET /api/v1/accounts": { accounts: [] },
  "GET /api/v1/indexers": { indexers: [] },
  "GET /api/v1/settings/debrid-accounts": {
    accounts: [],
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

function show(ui: React.ReactNode, state: SetupState = {}, extra = {}) {
  const api = mockApi(routes(extra));
  vi.stubGlobal("fetch", api.fetch);
  render(<SetupProvider value={state}>{ui}</SetupProvider>);
  return api;
}

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("the pages of the protocols", () => {
  // Fails when a page loses a section, or a section is on the wrong protocol's page.
  it("holds the sections of its protocol", async () => {
    show(<BitTorrentPage />);
    expect(
      await screen.findByRole("heading", { name: "Torrent network" }),
    ).toBeTruthy();
    expect(
      screen.getByRole("heading", { name: "Seeding torrents" }),
    ).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Indexers" })).toBeTruthy();
    expect(screen.getByText(/No Torznab indexers yet/)).toBeTruthy();
    expect(
      screen.getByRole("button", { name: "qBittorrent API" }),
    ).toBeTruthy();
    expect(
      screen.queryByRole("heading", { name: "Debrid accounts" }),
    ).toBeNull();
  });

  it("shows debrid, remote sources and web sites each on its own page", async () => {
    show(<DebridPage />);
    expect(
      await screen.findByRole("heading", { level: 1, name: "Debrid" }),
    ).toBeTruthy();
    expect(
      screen
        .getAllByRole("heading")
        .some((h) => /debrid account/i.test(h.textContent ?? "")),
    ).toBe(true);
    cleanup();
    show(<RemoteSourcesPage />);
    expect(
      await screen.findByRole("heading", { level: 1, name: "Remote sources" }),
    ).toBeTruthy();
    cleanup();
    show(<WebSitesPage />);
    expect(
      await screen.findByRole("heading", { level: 1, name: "Web sites" }),
    ).toBeTruthy();
  });

  it("puts the Newznab indexers and the Usenet settings under the servers", async () => {
    show(<UsenetPage />);
    expect(
      await screen.findByRole("heading", { level: 1, name: "Usenet" }),
    ).toBeTruthy();
    expect(
      await screen.findByLabelText("Propagation delay (minutes)"),
    ).toBeTruthy();
    expect(
      await screen.findByLabelText("Fail jobs that cannot complete"),
    ).toBeTruthy();
    expect(await screen.findByText(/No Newznab indexers yet/)).toBeTruthy();
  });

  // The Downloads pane keeps what every protocol shares; a section of a protocol left in it would be shown twice.
  it("leaves only protocol-neutral settings in the Downloads pane", async () => {
    const api = mockApi(routes());
    vi.stubGlobal("fetch", api.fetch);
    render(<DownloadsPane push={vi.fn()} />);
    expect(
      await screen.findByRole("form", { name: "Bandwidth limit" }),
    ).toBeTruthy();
    for (const gone of [
      /torrent network/i,
      /seeding torrents/i,
      /debrid/i,
      /remote sources/i,
      /propagation/i,
      /fail jobs that cannot complete/i,
    ])
      expect(screen.queryByText(gone)).toBeNull();
  });
});

describe("a protocol that is not set up", () => {
  it("shows a set-up prompt on its page, and none once it is set up", async () => {
    const { unmount } = render(
      <SetupProvider value={{ debrid: false }}>
        <DebridPage />
      </SetupProvider>,
    );
    unmount();
    show(<DebridPage />, { debrid: false });
    expect(
      await screen.findByRole("heading", { name: "Set up Debrid" }),
    ).toBeTruthy();
    cleanup();
    show(<DebridPage />, { debrid: true });
    await screen.findByRole("heading", { level: 1, name: "Debrid" });
    expect(screen.queryByTestId("protocol-setup")).toBeNull();
  });

  it("reads the state from the lists of the API: a server, a Torznab indexer or a bound network, an account, a source, a site", async () => {
    const none = mockApi(routes());
    vi.stubGlobal("fetch", none.fetch);
    expect(await loadSetup()).toEqual({
      usenet: true,
      bittorrent: false,
      debrid: false,
      "remote-sources": false,
      "web-sites": false,
    });
    const all = mockApi(
      routes({
        "GET /api/v1/indexers": { indexers: [{ type: "torznab" }] },
        "GET /api/v1/settings/debrid-accounts": { accounts: [{ id: "a" }] },
        "GET /api/v1/remote-sources": { sources: [{ id: "r" }] },
        "GET /api/v1/settings/http-sites": { sites: [{ host: "x" }] },
        "GET /api/v1/servers": [],
      }),
    );
    vi.stubGlobal("fetch", all.fetch);
    expect(await loadSetup()).toEqual({
      usenet: false,
      bittorrent: true,
      debrid: true,
      "remote-sources": true,
      "web-sites": true,
    });
    const bound = mockApi(
      routes({ "GET /api/v1/settings/torrent-network": { mode: "interface" } }),
    );
    vi.stubGlobal("fetch", bound.fetch);
    expect((await loadSetup()).bittorrent).toBe(true);
  });

  // An answer that does not come must not make a protocol look unset.
  it("leaves a protocol unknown when its request fails", async () => {
    const api = mockApi({
      "GET /api/v1/servers": () => new Response("{}", { status: 500 }),
    });
    vi.stubGlobal("fetch", api.fetch);
    expect(await loadSetup()).toEqual({});
  });
});
