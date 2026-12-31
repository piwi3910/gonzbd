import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { ImportPage } from "./ImportPage.tsx";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.location.hash = "";
});

const preview = {
  client: "qbittorrent",
  token: "tok-1",
  counts: { supported: 2, changed: 1, unsupported: 1 },
  items: [
    {
      key: "category:tv",
      kind: "category",
      name: "tv",
      status: "supported",
      selected: true,
      details: { dir: "tv" },
    },
    {
      key: "setting:speed.torrent",
      kind: "setting",
      name: "speed.torrent",
      status: "changed",
      selected: false,
      conflict: {
        code: "import.setting_differs",
        params: { setting: "speed.torrent", current: "100" },
      },
      details: { id: "speed.torrent", value: "1048576" },
    },
    {
      key: "torrents",
      kind: "setting",
      name: "torrents",
      status: "unsupported",
      selected: false,
      messages: [{ code: "import.torrents_not_imported" }],
    },
  ],
};

const result = {
  import_id: "imp-1",
  client: "qbittorrent",
  backup: "pre-import.db",
  rollback_available: true,
  items: [
    { key: "category:tv", kind: "category", name: "tv", action: "created" },
    {
      key: "setting:speed.torrent",
      kind: "setting",
      name: "speed.torrent",
      action: "updated",
    },
  ],
  warnings: [{ code: "import.port_fixed" }],
};

function setup() {
  const api = mockApi({
    "GET /api/v1/import/clients": {
      clients: [
        { id: "sabnzbd" },
        { id: "nzbget" },
        { id: "qbittorrent" },
        { id: "transmission" },
        { id: "jdownloader" },
      ],
    },
    "GET /api/v1/import/sabnzbd": { last: null },
    "GET /api/v1/import/qbittorrent": { last: null },
    "POST /api/v1/import/qbittorrent/preview": preview,
    "POST /api/v1/import/qbittorrent/apply": result,
    "POST /api/v1/import/qbittorrent/cancel": { cancelled: true },
    "POST /api/v1/import/qbittorrent/rollback": { import_id: "imp-1" },
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<ImportPage />);
  return api;
}

async function toPreview(api: ReturnType<typeof mockApi>) {
  await userEvent.click(
    await screen.findByRole("button", { name: "qBittorrent" }),
  );
  const input = await screen.findByLabelText("Settings file of qBittorrent");
  await userEvent.upload(input, [
    new File(["[BitTorrent]"], "qBittorrent.conf"),
    new File(["{}"], "categories.json"),
  ]);
  await userEvent.click(screen.getByRole("button", { name: "Preview import" }));
  await screen.findByRole("table", {
    name: "Settings found in the qBittorrent file",
  });
  void api;
}

describe("Import from the other clients", () => {
  it("offers the five clients and starts with SABnzbd", async () => {
    setup();
    expect(
      await screen.findByRole("heading", {
        name: "Import from SABnzbd",
        level: 1,
      }),
    ).toBeTruthy();
    for (const n of ["NZBGet", "qBittorrent", "Transmission", "JDownloader"])
      expect(screen.getByRole("button", { name: n })).toBeTruthy();
  });

  it("uploads both qBittorrent files in one request", async () => {
    const api = setup();
    await toPreview(api);
    const call = api.calls.find(
      (c) => c.path === "/api/v1/import/qbittorrent/preview",
    );
    const files = (call?.body as FormData).getAll("file") as File[];
    expect(files.map((f) => f.name)).toEqual([
      "qBittorrent.conf",
      "categories.json",
    ]);
  });

  it("shows status chips, the translated conflict and never the torrents as importable", async () => {
    const api = setup();
    await toPreview(api);
    const table = screen.getByRole("table", {
      name: "Settings found in the qBittorrent file",
    });
    expect(within(table).getByText("Differs here")).toBeTruthy();
    expect(within(table).getByText("BitTorrent download limit")).toBeTruthy();
    expect(
      within(table).getByText(
        "Torrents, with or without resume data, are not imported.",
      ),
    ).toBeTruthy();
    const torrents = within(table).getByRole("checkbox", {
      name: "Import torrents",
    }) as HTMLInputElement;
    expect(torrents.disabled).toBe(true);
  });

  it("applies the chosen keys, with replace for the ones that differ, then rolls back", async () => {
    const api = setup();
    await toPreview(api);
    await userEvent.click(
      screen.getByRole("checkbox", {
        name: "Replace the settings here that differ (1)",
      }),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Import 2 selected" }),
    );
    const apply = api.calls.find(
      (c) => c.path === "/api/v1/import/qbittorrent/apply",
    );
    expect(JSON.parse(String(apply?.body))).toEqual({
      token: "tok-1",
      items: ["category:tv", "setting:speed.torrent"],
      replace: true,
    });
    expect(await screen.findByText("Import finished")).toBeTruthy();
    expect(
      screen.getByText(
        "The listening port is fixed by the environment of this server, so it is not changed.",
      ),
    ).toBeTruthy();
    await userEvent.click(
      screen.getByRole("button", { name: "Roll back this import" }),
    );
    expect(
      api.calls.some((c) => c.path === "/api/v1/import/qbittorrent/rollback"),
    ).toBe(true);
  });

  it("drops the preview when it is cancelled", async () => {
    const api = setup();
    await toPreview(api);
    await userEvent.click(
      screen.getByRole("button", { name: "Cancel import" }),
    );
    expect(
      api.calls.some((c) => c.path === "/api/v1/import/qbittorrent/cancel"),
    ).toBe(true);
  });
});
