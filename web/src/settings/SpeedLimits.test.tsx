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

const MIB = 1024 * 1024;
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
const doc = {
  limits: { ...zero, global: 50 * MIB, usenet: 20 * MIB, torrent: 8 * MIB },
  alt: { ...zero, global: 5 * MIB },
  alt_active: false,
  effective: { ...zero },
};

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.location.hash = "";
});

describe("Limits per protocol in the Downloads pane", () => {
  // GONZBD-251. Fails if the limits are not read, a figure is sent in the wrong unit or under the
  // wrong protocol, the global limit is sent along (it has its own section), or the switch is lost.
  it("shows and saves the limit and the alternative of each protocol", async () => {
    const api = mockApi({
      ...baseRoutes(),
      "GET /api/v1/settings/downloads": { cancel_policy: "retain" },
      "GET /api/v1/settings/speed-limits": doc,
      "PUT /api/v1/settings/speed-limits": doc,
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<Settings route="settings" param="downloads" />);
    const form = await screen.findByRole("form", {
      name: "Limits per protocol",
    });
    const usenet = within(form).getByLabelText("Usenet");
    await waitFor(() => expect((usenet as HTMLInputElement).value).toBe("20"));
    expect(
      (
        within(form).getByLabelText(
          "Global limit, alternative",
        ) as HTMLInputElement
      ).value,
    ).toBe("5");
    await userEvent.clear(within(form).getByLabelText("BitTorrent upload"));
    await userEvent.type(
      within(form).getByLabelText("BitTorrent upload"),
      "1.5",
    );
    await userEvent.clear(
      within(form).getByLabelText("BitTorrent download, alternative"),
    );
    await userEvent.type(
      within(form).getByLabelText("BitTorrent download, alternative"),
      "2",
    );
    await userEvent.click(
      screen.getByRole("switch", { name: "Alternative speeds" }),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save limits per protocol" }),
    );
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) =>
            c.method === "PUT" && c.path === "/api/v1/settings/speed-limits",
        ),
      ).toBe(true),
    );
    const put = api.calls.find(
      (c) => c.method === "PUT" && c.path === "/api/v1/settings/speed-limits",
    )!;
    expect(JSON.parse(put.body as string)).toEqual({
      limits: {
        usenet: 20 * MIB,
        direct: 0,
        http: 0,
        remote: 0,
        debrid: 0,
        torrent: 8 * MIB,
        torrent_up: 1.5 * MIB,
      },
      alt: {
        global: 5 * MIB,
        usenet: 0,
        direct: 0,
        http: 0,
        remote: 0,
        debrid: 0,
        torrent: 2 * MIB,
        torrent_up: 0,
      },
      alt_active: true,
    });
  });

  it("refuses a figure that is not a speed", async () => {
    const api = mockApi({
      ...baseRoutes(),
      "GET /api/v1/settings/downloads": { cancel_policy: "retain" },
      "GET /api/v1/settings/speed-limits": doc,
      "PUT /api/v1/settings/speed-limits": doc,
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<Settings route="settings" param="downloads" />);
    const form = await screen.findByRole("form", {
      name: "Limits per protocol",
    });
    const usenet = within(form).getByLabelText("Usenet");
    await waitFor(() => expect((usenet as HTMLInputElement).value).toBe("20"));
    await userEvent.clear(usenet);
    await userEvent.type(usenet, "fast");
    await userEvent.click(
      screen.getByRole("button", { name: "Save limits per protocol" }),
    );
    expect(await screen.findByText(/Enter a number, 0 or more/)).toBeTruthy();
    expect(
      api.calls.some(
        (c) => c.method === "PUT" && c.path === "/api/v1/settings/speed-limits",
      ),
    ).toBe(false);
  });
});
