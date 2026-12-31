import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  cleanup,
  fireEvent,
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

const zero = {
  global: 0,
  usenet: 0,
  direct: 0,
  http: 0,
  remote: 0,
  debrid: 0,
  torrent: 0,
  torrent_up: 0,
};
const speed = {
  limits: { ...zero },
  alt: { ...zero },
  alt_active: false,
  effective: { ...zero, usenet: 50 * 1024 * 1024 },
};

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi({
    ...baseRoutes(),
    "GET /api/v1/settings/speed-limits": speed,
    "GET /api/v1/settings/protocols": {
      protocols: { torrent: { enabled: false } },
    },
    "PUT /api/v1/status": {},
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Settings route="settings" param="protocols" />);
  return api;
}

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.location.hash = "";
});

describe("Protocols table", () => {
  it("shows each protocol with its limit and switch, and saves a switch at once", async () => {
    const api = setup({
      "PUT /api/v1/settings/protocols": {
        protocols: { torrent: { enabled: true } },
      },
    });
    const table = await screen.findByRole("table", { name: "Protocols" });
    const rows = within(table).getAllByRole("row");
    // Header and the five protocols.
    expect(rows).toHaveLength(6);
    expect(within(table).getByText("50.0 MiB/s")).toBeTruthy();
    const torrent = within(table).getByRole("switch", {
      name: "Use BitTorrent",
    }) as HTMLInputElement;
    expect(torrent.checked).toBe(false);
    await userEvent.click(torrent);
    await waitFor(() =>
      expect(
        api.calls.find(
          (c) => c.method === "PUT" && c.path === "/api/v1/settings/protocols",
        )?.body,
      ).toBe(JSON.stringify({ protocols: { torrent: { enabled: true } } })),
    );
    // A switch is not a form: it leaves nothing unsaved.
    await new Promise((r) => setTimeout(r, 20));
    expect(
      screen.queryByRole("region", { name: "Unsaved changes" }),
    ).toBeNull();
  });
});

describe("Unsaved changes", () => {
  async function edit() {
    const form = await screen.findByRole("form", { name: "Bandwidth limit" });
    const limit = within(form).getByLabelText("Limit") as HTMLInputElement;
    await waitFor(() => expect(limit.disabled).toBe(false));
    await userEvent.clear(limit);
    await userEvent.type(limit, "25");
    return limit;
  }

  it("names the card with changes, clears when its own Save succeeds", async () => {
    setup();
    await edit();
    const bar = await screen.findByRole("region", { name: "Unsaved changes" });
    expect(bar.textContent).toContain("Bandwidth limit");
    await userEvent.click(
      screen.getByRole("button", { name: "Save bandwidth limit" }),
    );
    await waitFor(() =>
      expect(
        screen.queryByRole("region", { name: "Unsaved changes" }),
      ).toBeNull(),
    );
  });

  it("keeps the bar when the save fails", async () => {
    setup({
      "PUT /api/v1/status": () =>
        new Response(JSON.stringify({ error: "x" }), { status: 500 }),
    });
    await edit();
    await screen.findByRole("region", { name: "Unsaved changes" });
    await userEvent.click(
      screen.getByRole("button", { name: "Save bandwidth limit" }),
    );
    await waitFor(() => screen.getByText("Could not save"));
    expect(
      screen.getByRole("region", { name: "Unsaved changes" }),
    ).toBeTruthy();
  });

  it("the bar's Save changes presses the card's Save", async () => {
    const api = setup();
    await edit();
    const bar = await screen.findByRole("region", { name: "Unsaved changes" });
    await userEvent.click(
      within(bar).getByRole("button", { name: "Save changes" }),
    );
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.method === "PUT" && c.path === "/api/v1/status",
        ),
      ).toBe(true),
    );
  });

  it("Discard loads the pane again", async () => {
    setup();
    const limit = await edit();
    expect(limit.value).toBe("25");
    const bar = await screen.findByRole("region", { name: "Unsaved changes" });
    await userEvent.click(
      within(bar).getByRole("button", { name: "Discard changes" }),
    );
    await waitFor(() =>
      expect(
        screen.queryByRole("region", { name: "Unsaved changes" }),
      ).toBeNull(),
    );
    const form = await screen.findByRole("form", { name: "Bandwidth limit" });
    await waitFor(() =>
      expect(
        (within(form).getByLabelText("Limit") as HTMLInputElement).value,
      ).not.toBe("25"),
    );
  });

  it("asks before leaving and goes on when told to", async () => {
    setup();
    await edit();
    await screen.findByRole("region", { name: "Unsaved changes" });
    window.history.replaceState(null, "", "#/settings/protocols");
    const before = window.location.href;
    // A link elsewhere in the app changes the hash.
    window.history.pushState(null, "", "#/history");
    fireEvent(
      window,
      new HashChangeEvent("hashchange", {
        oldURL: before,
        newURL: window.location.href,
      }),
    );
    const dialog = await screen.findByRole("dialog", {
      name: "Leave without saving?",
    });
    expect(dialog.textContent).toContain("Bandwidth limit");
    // The address went back to the pane.
    expect(window.location.hash).toBe("#/settings/protocols");
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Stay here" }),
    );
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(
      screen.getByRole("region", { name: "Unsaved changes" }),
    ).toBeTruthy();
  });
});
