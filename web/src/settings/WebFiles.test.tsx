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
import { parseHeaders } from "./headers.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.location.hash = "";
});

describe("parseHeaders", () => {
  it("reads Name: value lines and refuses anything else", () => {
    // Fails if a header with a colon in its value loses the rest of it, or a line without a name is let through.
    expect(
      parseHeaders("Authorization: Bearer a:b\n\n X-Api-Key : k \n"),
    ).toEqual({
      Authorization: "Bearer a:b",
      "X-Api-Key": "k",
    });
    expect(parseHeaders("")).toEqual({});
    expect(parseHeaders("no colon")).toBeNull();
    expect(parseHeaders(": value")).toBeNull();
  });
});

describe("Web file downloads in the Downloads pane", () => {
  function setup(extra: Record<string, unknown> = {}) {
    const api = mockApi({
      ...baseRoutes(),
      "GET /api/v1/settings/downloads": {
        cancel_policy: "retain",
        http_connections_per_host: 4,
        http_bandwidth_limit: 0,
      },
      "GET /api/v1/settings/http-sites": {
        sites: [
          {
            host: "files.example.org",
            headers: { Authorization: "********" },
            cookie: "********",
          },
        ],
      },
      "PUT /api/v1/settings/downloads": {},
      "PUT /api/v1/settings/http-sites": {},
      "DELETE /api/v1/settings/http-sites/files.example.org": () =>
        new Response(null, { status: 204 }),
      ...extra,
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<Settings route="settings" param="downloads" />);
    return api;
  }

  it("saves the connections per host and the speed limit", async () => {
    // Fails if the two web file limits are not sent to the download settings, or a wrong number is saved.
    const api = setup();
    const form = await screen.findByRole("form", {
      name: "Web file downloads",
    });
    const conns = within(form).getByLabelText("Connections per host");
    await waitFor(() => expect((conns as HTMLInputElement).value).toBe("4"));
    await userEvent.clear(conns);
    await userEvent.type(conns, "20");
    await userEvent.click(
      screen.getByRole("button", { name: "Save web file settings" }),
    );
    expect(
      await screen.findByText("Enter a whole number from 1 to 16."),
    ).toBeTruthy();
    await userEvent.clear(conns);
    await userEvent.type(conns, "6");
    const limit = within(form).getByLabelText("Speed limit");
    await userEvent.clear(limit);
    await userEvent.type(limit, "2");
    await userEvent.click(
      screen.getByRole("button", { name: "Save web file settings" }),
    );
    await waitFor(() =>
      expect(
        api.calls.find(
          (c) =>
            c.method === "PUT" &&
            c.path === "/api/v1/settings/downloads" &&
            String(c.body).includes("http_connections_per_host"),
        )?.body,
      ).toBe(
        JSON.stringify({
          http_connections_per_host: 6,
          http_bandwidth_limit: 2 * 1024 * 1024,
        }),
      ),
    );
  });

  it("lists, saves and removes the login of a site without showing its secrets", async () => {
    // Fails if a stored secret is shown, a site is saved without its headers and cookie, or removing it asks the wrong address.
    const api = setup();
    expect(await screen.findByText("files.example.org")).toBeTruthy();
    expect(screen.getByText("Headers: 1 · Cookie: set")).toBeTruthy();
    expect(document.body.textContent).not.toContain("Bearer");
    const form = screen.getByRole("form", {
      name: "Logins for web file sites",
    });
    await userEvent.type(within(form).getByLabelText("Site"), "dl.example.net");
    await userEvent.type(
      within(form).getByLabelText("Headers"),
      "X-Api-Key: abc{Enter}Accept: text/plain",
    );
    await userEvent.type(within(form).getByLabelText("Cookie"), "sid=1");
    await userEvent.click(screen.getByRole("button", { name: "Save login" }));
    await waitFor(() =>
      expect(
        api.calls.find(
          (c) => c.method === "PUT" && c.path === "/api/v1/settings/http-sites",
        )?.body,
      ).toBe(
        JSON.stringify({
          host: "dl.example.net",
          headers: { "X-Api-Key": "abc", Accept: "text/plain" },
          cookie: "sid=1",
        }),
      ),
    );
    await userEvent.click(
      screen.getByRole("button", {
        name: "Remove the login for files.example.org",
      }),
    );
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) =>
            c.method === "DELETE" &&
            c.path === "/api/v1/settings/http-sites/files.example.org",
        ),
      ).toBe(true),
    );
  });
});
