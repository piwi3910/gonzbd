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
import type { ServerEntry, ServerStats, ServerTuning } from "../api/types.ts";
import { mockApi } from "../test/helpers.ts";
import { Servers } from "./Servers.tsx";

const server: ServerEntry = {
  id: "s1",
  name: "Main",
  host: "news.example.com",
  port: 563,
  tls: true,
  username: "me",
  password: "********",
  max_conns: 20,
  pipeline_depth: 2,
  priority: 0,
  role: "primary",
  enabled: true,
  retention_days: 3000,
  account: "",
  account_max_conns: 0,
  quota_bytes: 0,
  quota_period: "none",
  quota_reset_day: 0,
};
const stats: ServerStats = {
  server_id: "s1",
  bytes: 0,
  articles_ok: 0,
  articles_missing: 0,
  articles_failed: 0,
  active_connections: 0,
  throughput_bytes_per_sec: 0,
  quota_used: 0,
  quota_bytes: 0,
  next_reset: "0001-01-01T00:00:00Z",
};
const tuning: ServerTuning = {
  server_id: "s1",
  tuned: 8,
  ceiling: 20,
  override: null,
  state: "probing",
  goodput_bytes_per_sec: 1048576,
  window_seconds: 10,
  decisions: [
    {
      at: "2026-03-10T12:00:20Z",
      from: 4,
      to: 8,
      kind: "ramp",
      reason: "slow start: 4 to 8 connections, goodput 9.4 MB/s",
      goodput_bytes_per_sec: 1,
      error_rate: 0,
    },
    {
      at: "2026-03-10T12:00:00Z",
      from: 0,
      to: 4,
      kind: "start",
      reason: "start at 4 connections (ceiling 20)",
      goodput_bytes_per_sec: 0,
      error_rate: 0,
    },
  ],
};

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi({
    "GET /api/v1/servers": [server],
    "GET /api/v1/servers/s1/stats": stats,
    "GET /api/v1/servers/s1/tuning": tuning,
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Servers />);
  return api;
}

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("Servers view tuning", () => {
  // The card must show the tuned count against the ceiling, plus every recent decision with its reason.
  it("shows the tuned value, the ceiling and the decisions with their reasons", async () => {
    setup();
    const panel = await screen.findByRole("group", {
      name: "Connection tuning for Main",
    });
    expect(within(panel).getByText("Connections in use: 8")).toBeTruthy();
    expect(within(panel).getByText(/of 20 allowed/)).toBeTruthy();
    expect(
      within(panel).getByText(/slow start: 4 to 8 connections/),
    ).toBeTruthy();
    expect(within(panel).getByText(/start at 4 connections/)).toBeTruthy();
  });

  // Pinning must PUT the typed count and show the pinned state from the response.
  it("pins the connection count", async () => {
    const pinned = { ...tuning, tuned: 6, override: 6, state: "pinned" };
    const { calls } = setup({ "PUT /api/v1/servers/s1/tuning": pinned });
    await userEvent.type(
      await screen.findByLabelText("Pin connections for Main"),
      "6",
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Pin Main to this many connections" }),
    );
    await waitFor(() => expect(screen.getByText("pinned at 6")).toBeTruthy());
    const put = calls.find((c) => c.method === "PUT")!;
    expect(JSON.parse(put.body as string)).toEqual({ override: 6 });
    expect(
      screen.getByRole("button", { name: "Release the pin on Main" }),
    ).toBeTruthy();
  });

  // A count above the ceiling must be refused in the page, without a request.
  it("refuses an override above the ceiling", async () => {
    const { calls } = setup();
    await userEvent.type(
      await screen.findByLabelText("Pin connections for Main"),
      "21",
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Pin Main to this many connections" }),
    );
    expect((await screen.findByRole("alert")).textContent).toContain("1 to 20");
    expect(calls.some((c) => c.method === "PUT")).toBe(false);
  });

  // Releasing must send a null override so the tuner resumes.
  it("releases a pin with a null override", async () => {
    const pinned = { ...tuning, tuned: 6, override: 6, state: "pinned" };
    const { calls } = setup({
      "GET /api/v1/servers/s1/tuning": pinned,
      "PUT /api/v1/servers/s1/tuning": tuning,
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Release the pin on Main" }),
    );
    await waitFor(() =>
      expect(calls.some((c) => c.method === "PUT")).toBe(true),
    );
    expect(
      JSON.parse(calls.find((c) => c.method === "PUT")!.body as string),
    ).toEqual({ override: null });
    await waitFor(() => expect(screen.queryByText("pinned at 6")).toBeNull());
  });

  // A server without tuning (404) must not show an empty panel.
  it("shows no tuning panel when the server is not tuned", async () => {
    setup({
      "GET /api/v1/servers/s1/tuning": new Response(
        JSON.stringify({ error: "off" }),
        { status: 404 },
      ),
    });
    await screen.findByRole("button", { name: "Edit Main" });
    await waitFor(() =>
      expect(
        screen.queryByRole("group", { name: /Connection tuning/ }),
      ).toBeNull(),
    );
  });
});
