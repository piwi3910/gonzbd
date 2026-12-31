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
import { WithToasts } from "./testHarness.tsx";
import { DebridSection } from "./DebridSection.tsx";
import { baseRoutes } from "./testFixtures.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.location.hash = "";
});

const services = [
  { id: "realdebrid", label: "Real-Debrid" },
  { id: "alldebrid", label: "AllDebrid" },
  { id: "premiumize", label: "Premiumize" },
  { id: "torbox", label: "TorBox" },
];

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi({
    ...baseRoutes(),
    "GET /api/v1/settings/downloads": { cancel_policy: "retain" },
    "GET /api/v1/settings/http-sites": { sites: [] },
    "GET /api/v1/settings/debrid-accounts": {
      accounts: [
        {
          id: "deb_1",
          name: "Main",
          service: "realdebrid",
          token: "********",
          created_at: "",
        },
      ],
      services,
    },
    "POST /api/v1/settings/debrid-accounts": { id: "deb_2" },
    "POST /api/v1/settings/debrid-accounts/test": () => ({
      ok: true,
      username: "alice",
      premium: true,
      expires_at: "2030-01-01T00:00:00Z",
    }),
    "DELETE /api/v1/settings/debrid-accounts/deb_1": () =>
      new Response(null, { status: 204 }),
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<WithToasts>{(push) => <DebridSection push={push} />}</WithToasts>);
  return api;
}

describe("Debrid accounts on its page", () => {
  it("lists accounts without their tokens, tests one, adds one and removes one", async () => {
    // Fails if a token is shown, Test does not ask the stored account, a new account is saved without its
    // token and service, or removing one asks the wrong address.
    const api = setup();
    expect(await screen.findByText("Main")).toBeTruthy();
    expect(document.body.textContent).not.toContain("debrid-test-token");
    await userEvent.click(
      screen.getByRole("button", { name: "Test the debrid account Main" }),
    );
    expect(
      await screen.findByText("Real-Debrid accepted the token"),
    ).toBeTruthy();
    expect(
      api.calls.find((c) => c.path === "/api/v1/settings/debrid-accounts/test")
        ?.body,
    ).toBe(JSON.stringify({ id: "deb_1" }));

    const form = screen.getByRole("form", { name: "Debrid accounts" });
    await userEvent.click(screen.getByRole("button", { name: "Add account" }));
    expect(
      await screen.findByText("Enter a name for the account."),
    ).toBeTruthy();
    expect(screen.getByText("Enter the API token.")).toBeTruthy();
    await userEvent.type(within(form).getByLabelText("Name"), "Spare");
    await userEvent.selectOptions(
      within(form).getByLabelText("Service"),
      "torbox",
    );
    await userEvent.type(
      within(form).getByLabelText("API token"),
      "secret-token",
    );
    await userEvent.click(screen.getByRole("button", { name: "Add account" }));
    await waitFor(() =>
      expect(
        api.calls.find(
          (c) =>
            c.method === "POST" &&
            c.path === "/api/v1/settings/debrid-accounts",
        )?.body,
      ).toBe(
        JSON.stringify({
          name: "Spare",
          service: "torbox",
          token: "secret-token",
          slots: 0,
        }),
      ),
    );

    await userEvent.click(
      screen.getByRole("button", { name: "Remove the debrid account Main" }),
    );
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) =>
            c.method === "DELETE" &&
            c.path === "/api/v1/settings/debrid-accounts/deb_1",
        ),
      ).toBe(true),
    );
  });

  it("says when the token was refused", async () => {
    // Fails if a refused token is reported as success.
    setup({
      "POST /api/v1/settings/debrid-accounts/test": () => ({
        ok: false,
        error: "Real-Debrid refused the API token",
      }),
    });
    await userEvent.click(
      await screen.findByRole("button", {
        name: "Test the debrid account Main",
      }),
    );
    expect(await screen.findByText("The token was not accepted")).toBeTruthy();
  });
});
