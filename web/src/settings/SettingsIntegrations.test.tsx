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
import { mergeClients, type SeenClient } from "./IntegrationsPane.tsx";
import { Settings } from "./Settings.tsx";
import { baseRoutes } from "./testFixtures.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

function setup(param = "integrations", extra: Record<string, unknown> = {}) {
  const api = mockApi({ ...baseRoutes(), ...extra });
  vi.stubGlobal("fetch", api.fetch);
  render(<Settings route="settings" param={param} />);
  return api;
}

const body = (api: ReturnType<typeof mockApi>, method: string, path: string) =>
  JSON.parse(
    String(api.calls.find((c) => c.method === method && c.path === path)?.body),
  );

describe("Sonarr and Radarr", () => {
  // Clients seen in the last day are live (dot); older ones are only remembered (outline).
  it("shows the clients seen on the SABnzbd API", async () => {
    setup();
    const row = (await screen.findByText("Clients seen")).closest(
      ".az-set-row",
    )!;
    const sonarr = await within(row as HTMLElement).findByText(
      "Sonarr v4.0.11",
    );
    expect(sonarr.className).toContain("az-badge--good");
    expect(sonarr.querySelector(".az-badge__dot")).toBeTruthy();
    expect(
      within(row as HTMLElement).getByText("Radarr v5.14").className,
    ).toContain("az-badge--good");
    const lidarr = within(row as HTMLElement).getByText("Lidarr");
    expect(lidarr.className).toContain("az-badge--outline");
    expect(lidarr.querySelector(".az-badge__dot")).toBeNull();
    expect(screen.getByText(/Last seen: Sonarr/)).toBeTruthy();
  });

  it("merges one client seen with both key scopes into a single badge", () => {
    const c = (
      scope: "main" | "nzb",
      calls: number,
      at: string,
    ): SeenClient => ({
      name: "Sonarr",
      version: "4.0",
      scope,
      first_seen: at,
      last_seen: at,
      calls,
    });
    const merged = mergeClients([
      c("main", 5, "2026-12-12T10:00:00Z"),
      c("nzb", 2, "2026-12-12T11:00:00Z"),
    ]);
    expect(merged).toHaveLength(1);
    expect(merged[0]?.last_seen).toBe("2026-12-12T11:00:00Z");
    expect(merged[0]?.calls).toBe(7);
  });

  it("says when no client has called yet and when the list fails", async () => {
    setup("integrations", {
      "GET /api/v1/integrations/clients": { clients: [], window_hours: 24 },
    });
    expect(await screen.findByText("None yet")).toBeTruthy();
    expect(screen.getByText("No client seen yet")).toBeTruthy();
    cleanup();
    setup("integrations", {
      "GET /api/v1/integrations/clients": () =>
        new Response(JSON.stringify({ error: "boom" }), { status: 500 }),
    });
    expect(await screen.findByText("boom")).toBeTruthy();
  });

  // The keys are masked on screen; revealing asks the server, hiding forgets the key.
  it("reveals, copies and regenerates a key", async () => {
    const writeText = vi.fn(async () => undefined);
    vi.stubGlobal("navigator", { clipboard: { writeText } });
    const api = setup("integrations", {
      "GET /api/v1/apikeys/main/reveal": { key: "revealed-main-key" },
      "POST /api/v1/apikeys/main/regenerate": {},
    });
    const field = (await screen.findByLabelText("API key")) as HTMLInputElement;
    expect(field.value).toBe("************abcd");
    expect(field.type).toBe("password");
    await userEvent.click(
      screen.getByRole("button", { name: "Reveal API key" }),
    );
    await waitFor(() => expect(field.value).toBe("revealed-main-key"));
    expect(field.type).toBe("text");
    await userEvent.click(screen.getByRole("button", { name: "Copy API key" }));
    await waitFor(() =>
      expect(writeText).toHaveBeenCalledWith("revealed-main-key"),
    );
    await userEvent.click(screen.getByRole("button", { name: "Hide API key" }));
    expect(field.type).toBe("password");

    await userEvent.click(
      screen.getByRole("button", { name: "Regenerate API key" }),
    );
    const dlg = screen.getByRole("dialog", {
      name: "Regenerate the SABnzbd API key?",
    });
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Regenerate key" }),
    );
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) =>
            c.method === "POST" && c.path === "/api/v1/apikeys/main/regenerate",
        ),
      ).toBe(true),
    );
    expect(await screen.findByText(/was regenerated/)).toBeTruthy();
  });

  it("keeps the key hidden when the server refuses to show it", async () => {
    setup("integrations", {
      "GET /api/v1/apikeys/nzb/reveal": () =>
        new Response(JSON.stringify({ error: "sign in again" }), {
          status: 403,
        }),
    });
    await screen.findByLabelText("NZB key");
    await userEvent.click(
      screen.getByRole("button", { name: "Reveal NZB key" }),
    );
    expect(await screen.findByText("Could not show the nzb key")).toBeTruthy();
    expect((screen.getByLabelText("NZB key") as HTMLInputElement).type).toBe(
      "password",
    );
  });
});

describe("Watched folder", () => {
  it("saves the folder and interval and rejects a bad interval", async () => {
    const api = setup("watch", {
      "PUT /api/v1/settings/watch": {
        path: "/inbox",
        source: "settings",
        interval_seconds: 30,
        category_from_subfolder: false,
        enabled: true,
        last_scan: null,
      },
    });
    const folder = (await screen.findByLabelText(
      "Watched folder",
    )) as HTMLInputElement;
    await waitFor(() => expect(folder.value).toBe("/watch"));
    const interval = screen.getByLabelText("Scan interval in seconds");
    await userEvent.clear(interval);
    await userEvent.type(interval, "0");
    await userEvent.click(
      screen.getByRole("button", { name: "Save watched folder" }),
    );
    expect(
      await screen.findByText("Enter whole seconds from 1 to 3600."),
    ).toBeTruthy();

    await userEvent.clear(folder);
    await userEvent.type(folder, "/inbox");
    await userEvent.clear(interval);
    await userEvent.type(interval, "30");
    await userEvent.click(
      screen.getByRole("switch", { name: "Category from subfolder" }),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save watched folder" }),
    );
    await waitFor(() =>
      expect(body(api, "PUT", "/api/v1/settings/watch")).toEqual({
        path: "/inbox",
        interval_seconds: 30,
        category_from_subfolder: false,
      }),
    );
    expect(await screen.findByText("Watched folder saved")).toBeTruthy();
  });

  it("shows the server's complaint about the folder next to the field", async () => {
    setup("watch", {
      "PUT /api/v1/settings/watch": () =>
        new Response(
          JSON.stringify({
            error: "invalid folder",
            detail: "not a directory",
            field: "path",
          }),
          { status: 400 },
        ),
    });
    await screen.findByLabelText("Watched folder");
    await userEvent.click(
      screen.getByRole("button", { name: "Save watched folder" }),
    );
    expect(
      await screen.findByText("invalid folder: not a directory"),
    ).toBeTruthy();
  });

  it("scans now and reports what was added", async () => {
    setup("watch", {
      "POST /api/v1/watch/scan": {
        at: "2026-12-12T15:00:00Z",
        added: 3,
        failed: 1,
      },
    });
    expect(await screen.findByText(/2 files added at/)).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Scan now" }));
    expect(await screen.findByText("3 files added")).toBeTruthy();
    expect(screen.getByText("1 file could not be added.")).toBeTruthy();
  });

  it("cannot scan while watching is off", async () => {
    setup("watch", {
      "GET /api/v1/settings/watch": {
        path: "",
        source: "",
        interval_seconds: 10,
        category_from_subfolder: true,
        enabled: false,
        last_scan: null,
      },
    });
    const btn = await screen.findByRole("button", { name: "Scan now" });
    expect((btn as HTMLButtonElement).disabled).toBe(true);
    expect(screen.getByText("Not scanned yet")).toBeTruthy();
  });
});

describe("Reset", () => {
  // Clearing history is destructive: it must be confirmed and must never ask for files to go.
  it("clears history only after confirming and leaves the files", async () => {
    const api = setup("integrations", {
      "GET /api/v1/history/summary": { total: 1284 },
      "DELETE /api/v1/history": { deleted: 1284, files_removed: 0, failed: [] },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Clear history" }),
    );
    const dlg = await screen.findByRole("dialog", {
      name: "Clear the whole history?",
    });
    expect(await within(dlg).findByText(/Removes 1,284 rows/)).toBeTruthy();
    expect(api.calls.some((c) => c.method === "DELETE")).toBe(false);
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Clear history" }),
    );
    await waitFor(() =>
      expect(body(api, "DELETE", "/api/v1/history")).toEqual({
        filter: { outcome: "completed,failed,cancelled" },
        delete_files: false,
      }),
    );
    expect(
      await screen.findByText("Removed 1284 rows from history"),
    ).toBeTruthy();
  });
});

describe("Users and keys", () => {
  it("lists the keys and says masking is not encryption", async () => {
    setup("users");
    expect(await screen.findByLabelText("API key")).toBeTruthy();
    expect(screen.getByText(/That is masking, not encryption/)).toBeTruthy();
  });
});
