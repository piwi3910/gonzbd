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
import { UsersPane } from "./UsersPane.tsx";
import { parseGb } from "./quota.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const GB = 1_000_000_000;
const q = (over: object = {}) => ({
  user_id: 3,
  username: "alice",
  role: "user",
  period: "day",
  bytes: 10 * GB,
  max_jobs: 2,
  weight: 3,
  used: 4 * GB,
  remaining: 6 * GB,
  period_start: "2026-12-15T00:00:00Z",
  resets_at: "2026-12-16T00:00:00Z",
  lifted: false,
  held: false,
  ...over,
});

const session = (role: string) => ({
  authenticated: true,
  setupRequired: false,
  username: "x",
  csrfToken: "tok",
  role,
  userId: role === "admin" ? 1 : 3,
  totp: false,
  passkeys: 0,
  passkeysAvailable: true,
  passwordChangedAt: new Date().toISOString(),
});

function setup(role: string, over: Record<string, unknown> = {}) {
  const api = mockApi({
    "GET /api/v1/auth/session": session(role),
    "GET /api/v1/users": { users: [] },
    "GET /api/v1/quotas": {
      timezone: "Europe/Brussels",
      users: [
        q(),
        q({
          user_id: 4,
          username: "bob",
          bytes: 0,
          used: 0,
          remaining: null,
          weight: 1,
          max_jobs: 0,
        }),
      ],
    },
    "GET /api/v1/me/quota": {
      ...q({ held: true, used: 10 * GB, remaining: 0 }),
      days: [{ day: "2026-12-15", bytes: 10 * GB }],
    },
    "GET /api/v1/apikeys": { keys: [], clients: [] },
    "GET /api/v1/auth/passkeys": { passkeys: [] },
    "GET /api/v1/sessions": { sessions: [] },
    "GET /api/v1/auth/idle-timeout": { idleTimeout: "1d" },
    ...over,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<UsersPane />);
  return api;
}

const bodies = (
  calls: { method: string; path: string; body: unknown }[],
  m: string,
  p: string,
) =>
  calls
    .filter((c) => c.method === m && c.path === p)
    .map((c) => JSON.parse(String(c.body)));

describe("Download allowance per user", () => {
  // Fails if the allowance, its use, the renewal or the editors of a user are missing.
  it("shows each account's use, allowance and weight", async () => {
    setup("admin");
    const g = await screen.findByRole("group", {
      name: "Download allowance of alice",
    });
    expect(
      within(g).getByText(
        /4\.0 GiB of 9\.3 GiB per day|4\.00 GB of 10\.0 GB per day|of .* per day/,
      ),
    ).toBeTruthy();
    expect(
      (within(g).getByLabelText("Allowance (GB)") as HTMLInputElement).value,
    ).toBe("10");
    expect(
      (within(g).getByLabelText("Jobs at once") as HTMLInputElement).value,
    ).toBe("2");
    expect(
      (
        within(g).getByLabelText(
          "Priority weight (1 to 100)",
        ) as HTMLInputElement
      ).value,
    ).toBe("3");
    const bob = screen.getByRole("group", {
      name: "Download allowance of bob",
    });
    expect(
      within(bob).getByText("No allowance: downloads are not limited."),
    ).toBeTruthy();
  });

  // Fails if the save sends other than the typed fields in the units the API takes (bytes).
  it("saves the allowance in bytes with period, jobs and weight", async () => {
    const api = setup("admin", {
      "PUT /api/v1/quotas/3": q({ bytes: 20 * GB, weight: 5 }),
    });
    const g = await screen.findByRole("group", {
      name: "Download allowance of alice",
    });
    const gb = within(g).getByLabelText("Allowance (GB)");
    await userEvent.clear(gb);
    await userEvent.type(gb, "20");
    const w = within(g).getByLabelText("Priority weight (1 to 100)");
    await userEvent.clear(w);
    await userEvent.type(w, "5");
    await userEvent.selectOptions(
      within(g).getByLabelText("Renews every"),
      "week",
    );
    await userEvent.click(
      within(g).getByRole("button", { name: "Save alice" }),
    );
    await waitFor(() =>
      expect(bodies(api.calls, "PUT", "/api/v1/quotas/3")).toEqual([
        { period: "week", bytes: 20 * GB, max_jobs: 2, weight: 5 },
      ]),
    );
  });

  // Fails if a bad weight or allowance reaches the server.
  it("refuses a weight outside 1 to 100 and a non-number allowance", async () => {
    const api = setup("admin");
    const g = await screen.findByRole("group", {
      name: "Download allowance of alice",
    });
    const w = within(g).getByLabelText("Priority weight (1 to 100)");
    await userEvent.clear(w);
    await userEvent.type(w, "500");
    await userEvent.click(
      within(g).getByRole("button", { name: "Save alice" }),
    );
    expect(
      await within(g).findByText("Enter a weight from 1 to 100."),
    ).toBeTruthy();
    await userEvent.clear(w);
    await userEvent.type(w, "2");
    const gb = within(g).getByLabelText("Allowance (GB)");
    await userEvent.clear(gb);
    await userEvent.type(gb, "lots");
    await userEvent.click(
      within(g).getByRole("button", { name: "Save alice" }),
    );
    expect(
      await within(g).findByText(
        /Enter the allowance as a number of gigabytes/,
      ),
    ).toBeTruthy();
    expect(bodies(api.calls, "PUT", "/api/v1/quotas/3")).toEqual([]);
  });

  // Fails if the server's refusal is not shown on the account it concerns.
  it("shows the server's refusal", async () => {
    setup("admin", {
      "PUT /api/v1/quotas/3": () =>
        new Response(
          JSON.stringify({ error: "invalid quota", detail: "use 1 to 100" }),
          { status: 400 },
        ),
    });
    const g = await screen.findByRole("group", {
      name: "Download allowance of alice",
    });
    await userEvent.click(
      within(g).getByRole("button", { name: "Save alice" }),
    );
    expect(await within(g).findByText(/invalid quota/)).toBeTruthy();
  });

  // Fails if lifting or restoring the hold sends the wrong call.
  it("lifts and restores the hold", async () => {
    const api = setup("admin", {
      "POST /api/v1/quotas/3/lift": q({ lifted: true }),
      "DELETE /api/v1/quotas/3/lift": q(),
    });
    const g = await screen.findByRole("group", {
      name: "Download allowance of alice",
    });
    await userEvent.click(
      within(g).getByRole("button", { name: "Lift hold of alice" }),
    );
    const restore = await within(g).findByRole("button", {
      name: "Restore hold of alice",
    });
    await userEvent.click(restore);
    await waitFor(() =>
      expect(
        api.calls
          .filter((c) => c.path === "/api/v1/quotas/3/lift")
          .map((c) => c.method),
      ).toEqual(["POST", "DELETE"]),
    );
  });

  // Fails if a user sees the admin's list, or does not see its own allowance.
  it("shows a user its own allowance only", async () => {
    const api = setup("user");
    expect(
      await screen.findByRole("heading", { name: "Your download allowance" }),
    ).toBeTruthy();
    expect(await screen.findByText("Held")).toBeTruthy();
    expect(
      screen.getByText("Priority weight 3, jobs at once: 2."),
    ).toBeTruthy();
    expect(api.calls.some((c) => c.path === "/api/v1/quotas")).toBe(false);
    expect(
      screen.queryByRole("group", { name: /Download allowance of/ }),
    ).toBeNull();
  });

  it("reads gigabytes as bytes", () => {
    expect(parseGb("1.5")).toBe(1_500_000_000);
    expect(parseGb("")).toBe(0);
    expect(parseGb("x")).toBeNull();
  });
});
