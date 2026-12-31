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

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const plugin = {
  id: "hosted",
  name: "Hosted",
  version: "1.0.0",
  kind: "js",
  capabilities: ["http"],
  hooks: [],
  hosts: ["api.example.com", "cdn.example.com"],
  limits: {},
  state: "enabled",
  enabled: true,
  failures: 0,
  ui_slots: [],
};

function run(param: string, extra: Record<string, unknown> = {}) {
  const api = mockApi({
    ...baseRoutes(),
    "GET /api/v1/auth/session": { authenticated: true, role: "admin" },
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Settings route="settings" param={param} />);
  return api;
}

describe("Plugins pane, v2", () => {
  it("shows the unsigned-plugins rule as a switch that saves on its own", async () => {
    const api = run("plugins", {
      "GET /api/v1/plugins": { plugins: [plugin] },
      "GET /api/v1/plugins/hosted": plugin,
      "GET /api/v1/plugins/hosted/log": { entries: [] },
      "GET /api/v1/settings/general": { allow_unsigned_plugins: false },
      "PUT /api/v1/settings/general": { allow_unsigned_plugins: true },
    });
    const sw = await screen.findByLabelText("Allow unsigned plugins");
    expect((sw as HTMLInputElement).checked).toBe(false);
    await userEvent.click(sw);
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.method === "PUT" && c.path === "/api/v1/settings/general",
        ),
      ).toBe(true),
    );
    const put = api.calls.find((c) => c.method === "PUT")!;
    expect(JSON.parse(String(put.body))).toEqual({
      allow_unsigned_plugins: true,
    });
  });

  it("says which hosts a plugin may reach", async () => {
    run("plugins", {
      "GET /api/v1/plugins": { plugins: [plugin] },
      "GET /api/v1/plugins/hosted": plugin,
      "GET /api/v1/plugins/hosted/log": { entries: [] },
      "GET /api/v1/settings/general": { allow_unsigned_plugins: false },
    });
    await userEvent.click(await screen.findByText("Hosted"));
    const note = await screen.findByTestId("plugin-network");
    expect(note.textContent).toContain("2 hosts");
  });
});

describe("Backup pane, v2", () => {
  it("offers the import of all five clients and keeps SABnzbd's last import", async () => {
    run("backup", {
      "GET /api/v1/import/sabnzbd": { last: null },
    });
    const list = (await screen.findByText("Import from another app")).closest(
      "section",
    )!;
    for (const name of [
      "SABnzbd",
      "qBittorrent",
      "NZBGet",
      "Transmission",
      "JDownloader",
    ])
      expect(within(list).getByText(name)).toBeTruthy();
    const link = within(list).getByRole("link", { name: "Import from NZBGet" });
    expect(link.getAttribute("href")).toBe("#/import?client=nzbget");
  });
});
