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
import { ApiTokensSection } from "./ApiTokensBox.tsx";
import { expiryAt, expiryLabel } from "./tokens.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const session = (role: string, over: object = {}) => ({
  authenticated: true,
  setupRequired: false,
  username: "root",
  csrfToken: "tok",
  role,
  ...over,
});

const token = (id: string, name: string, over: object = {}) => ({
  id,
  name,
  prefix: `gzt_${id}Ab3`,
  scope: "write",
  effective: "write",
  userId: 1,
  username: "root",
  createdAt: new Date().toISOString(),
  expiresAt: null,
  lastUsedAt: null,
  lastIp: "",
  expired: false,
  ...over,
});

const mine = [
  token("t1", "backup script", {
    lastUsedAt: new Date().toISOString(),
    lastIp: "10.0.4.9",
    expiresAt: "2030-01-15T00:00:00Z",
  }),
  token("t2", "dashboard", { scope: "admin", effective: "read" }),
  token("t3", "old job", { expired: true, expiresAt: "2020-01-15T00:00:00Z" }),
];

const push = vi.fn();

function setup(role: string, over: Record<string, unknown> = {}) {
  const api = mockApi({
    "GET /api/v1/auth/session": session(role),
    "GET /api/v1/me/tokens": { tokens: mine },
    ...over,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<ApiTokensSection push={push} />);
  return api;
}

const sent = (api: ReturnType<typeof mockApi>, method: string, path: string) =>
  JSON.parse(
    String(api.calls.find((c) => c.method === method && c.path === path)?.body),
  );

describe("Personal API tokens", () => {
  it("lists the tokens with their prefix, scope, last use and expiry", async () => {
    setup("admin");
    const table = await screen.findByRole("table", {
      name: "Personal API tokens",
    });
    const rows = within(table).getAllByRole("row");
    expect(rows).toHaveLength(4);
    expect(within(rows[1]!).getByText("backup script")).toBeTruthy();
    expect(within(rows[1]!).getByText("gzt_t1Ab3…")).toBeTruthy();
    expect(within(rows[1]!).getByText(/10\.0\.4\.9/)).toBeTruthy();
    expect(within(rows[1]!).getByText("15 Jan 2030")).toBeTruthy();
    expect(within(rows[2]!).getByText("never used")).toBeTruthy();
    // A scope the user's role caps says so.
    expect(within(rows[2]!).getByText("limited to read")).toBeTruthy();
    expect(within(rows[3]!).getByText("expired")).toBeTruthy();
  });

  it("makes a token, shows it once with a copy button, and never again", async () => {
    const write = vi.fn(async () => undefined);
    Object.defineProperty(navigator, "clipboard", {
      value: { writeText: write },
      configurable: true,
    });
    const api = setup("admin", {
      "POST /api/v1/me/tokens": () =>
        new Response(
          JSON.stringify({
            ...token("t9", "ci", { scope: "read", effective: "read" }),
            token: "gzt_secretsecretsecret",
          }),
          { status: 201 },
        ),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "New token" }),
    );
    const dlg = screen.getByRole("dialog", { name: "New token" });
    await userEvent.type(within(dlg).getByLabelText("Name"), "ci");
    await userEvent.selectOptions(within(dlg).getByLabelText("Can"), "read");
    await userEvent.selectOptions(within(dlg).getByLabelText("Expires"), "90");
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Create token" }),
    );
    await waitFor(() => {
      const body = sent(api, "POST", "/api/v1/me/tokens");
      expect(body.name).toBe("ci");
      expect(body.scope).toBe("read");
      // 90 days from now, as an RFC 3339 time.
      const days =
        (new Date(body.expiresAt).getTime() - Date.now()) / 86_400_000;
      expect(days).toBeGreaterThan(89);
      expect(days).toBeLessThan(91);
    });
    const shown = await screen.findByRole("dialog", { name: "Token ci" });
    expect(
      (within(shown).getByLabelText("API token") as HTMLInputElement).value,
    ).toBe("gzt_secretsecretsecret");
    expect(
      (within(shown).getByLabelText("Try it") as HTMLInputElement).value,
    ).toContain("Authorization: Bearer gzt_secretsecretsecret");
    await userEvent.click(
      within(shown).getByRole("button", { name: "Copy token" }),
    );
    expect(write).toHaveBeenCalledWith("gzt_secretsecretsecret");
    await userEvent.click(within(shown).getByRole("button", { name: "Done" }));
    expect(screen.queryByDisplayValue("gzt_secretsecretsecret")).toBeNull();
  });

  it("offers a viewer read tokens only", async () => {
    setup("viewer");
    await userEvent.click(
      await screen.findByRole("button", { name: "New token" }),
    );
    const dlg = screen.getByRole("dialog", { name: "New token" });
    const can = within(dlg).getByLabelText("Can") as HTMLSelectElement;
    expect([...can.options].map((o) => o.value)).toEqual(["read"]);
    expect(
      within(dlg).getByText("A viewer can make read tokens only."),
    ).toBeTruthy();
    // And a viewer has no list of everyone's tokens.
    expect(
      screen.queryByRole("switch", { name: "Everyone's tokens" }),
    ).toBeNull();
  });

  it("revokes only after a confirmation", async () => {
    const api = setup("admin", { "DELETE /api/v1/me/tokens/t1": { ok: true } });
    await userEvent.click(
      await screen.findByRole("button", { name: "Revoke backup script" }),
    );
    expect(api.calls.some((c) => c.method === "DELETE")).toBe(false);
    await userEvent.click(screen.getByRole("button", { name: "Revoke token" }));
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.method === "DELETE" && c.path === "/api/v1/me/tokens/t1",
        ),
      ).toBe(true),
    );
    await waitFor(() =>
      expect(push).toHaveBeenCalledWith(
        expect.objectContaining({
          title: "The token backup script was revoked",
        }),
      ),
    );
  });

  it("lets an admin list and revoke everyone's tokens", async () => {
    const api = setup("admin", {
      "GET /api/v1/tokens": {
        tokens: [token("u7", "kiosk script", { username: "lhams" })],
      },
      "DELETE /api/v1/tokens/u7": { ok: true },
    });
    await userEvent.click(
      await screen.findByRole("switch", { name: "Everyone's tokens" }),
    );
    const table = await screen.findByRole("table", {
      name: "Personal API tokens",
    });
    expect(within(table).getByText("lhams")).toBeTruthy();
    await userEvent.click(
      within(table).getByRole("button", { name: "Revoke kiosk script" }),
    );
    await userEvent.click(screen.getByRole("button", { name: "Revoke token" }));
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.method === "DELETE" && c.path === "/api/v1/tokens/u7",
        ),
      ).toBe(true),
    );
  });

  it("shows nothing for a token-only kiosk account", async () => {
    const api = setup("viewer", {
      "GET /api/v1/auth/session": session("viewer", { tokenOnly: true }),
    });
    await waitFor(() =>
      expect(api.calls.some((c) => c.path === "/api/v1/auth/session")).toBe(
        true,
      ),
    );
    expect(screen.queryByText("Personal API tokens")).toBeNull();
    expect(api.calls.some((c) => c.path === "/api/v1/me/tokens")).toBe(false);
  });
});

describe("token expiry choices", () => {
  it("turns a choice into a time and a time into a date", () => {
    const now = new Date("2026-01-01T00:00:00Z");
    expect(expiryAt("never", now)).toBeNull();
    expect(expiryAt("30", now)).toBe("2026-01-31T00:00:00.000Z");
    expect(expiryLabel(null)).toBe("Never");
    expect(expiryLabel("2030-01-15T00:00:00Z")).toBe("15 Jan 2030");
  });
});
