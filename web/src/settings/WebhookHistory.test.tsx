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
import { PANES, paneFor } from "./panes.ts";
import { baseRoutes } from "./testFixtures.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const at = (h: number, m: number, s = 0) =>
  new Date(2026, 11, 12, h, m, s).toISOString();

const fire = (o: Record<string, unknown>) => ({
  id: 1,
  event_id: 4,
  kind: "webhook",
  target_id: "jf",
  target_name: "Jellyfin library scan",
  method: "webhook",
  at: at(15, 6, 12),
  event: "job.completed",
  attempt: 1,
  status: "ok",
  duration_ms: 84,
  http_method: "POST",
  target: "jellyfin.lan/Library/Refresh",
  signed: true,
  request: '{"event":"job.completed","title":"Cosmos.Laundromat completed"}',
  response_code: 204,
  ...o,
});

const history = {
  deliveries: [
    fire({
      id: 3,
      attempt: 2,
      status: "failed",
      response_code: 500,
      duration_ms: 1210,
      error: "the endpoint answered 500 Internal Server Error",
      response_body: "database is locked",
    }),
    fire({ id: 2, attempt: 1, status: "retrying", response_code: 500 }),
    fire({ id: 1, signed: false, http_method: "GET" }),
  ],
  event_keys: ["job.added", "job.completed", "job.failed", "test"],
  webhooks: [
    {
      kind: "webhook",
      id: "jf",
      name: "Jellyfin library scan",
      method: "webhook",
    },
    { kind: "webhook", id: "ha", name: "Home Assistant", method: "webhook" },
  ],
};

function setup(pane: string, extra: Record<string, unknown> = {}) {
  const api = mockApi({
    ...baseRoutes(),
    "GET /api/v1/webhooks": { webhooks: [], events: history.event_keys },
    "GET /api/v1/webhooks/secrets": { secrets: [] },
    "GET /api/v1/webhooks/history": history,
    "GET /api/v1/push/subscriptions": { subscriptions: [] },
    "GET /api/v1/push/settings": {
      enabled: true,
      quiet_start: "",
      quiet_end: "",
      tz: "UTC",
      events: [],
    },
    "GET /api/v1/settings/metrics": {
      enabled: false,
      trusted_network: false,
      grafana_url: "",
    },
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Settings route="settings" param={pane} />);
  return api;
}

describe("Webhook history", () => {
  it("lists every fire with what, when and how", async () => {
    setup("webhooks");
    const table = await screen.findByRole("table", { name: "Webhook fires" });
    const rows = within(table).getAllByRole("row").slice(1);
    expect(rows).toHaveLength(3);
    const failed = rows[0]!;
    expect(within(failed).getByText("Jellyfin library scan")).toBeTruthy();
    expect(within(failed).getByText("Job completed")).toBeTruthy();
    expect(
      within(failed).getByText("POST jellyfin.lan/Library/Refresh"),
    ).toBeTruthy();
    expect(within(failed).getByText("signed")).toBeTruthy();
    expect(within(failed).getByText("Failed")).toBeTruthy();
    expect(within(failed).getByText("500")).toBeTruthy();
    expect(within(failed).getByText("1210 ms")).toBeTruthy();
    expect(within(rows[1]!).getByText("Retrying")).toBeTruthy();
    expect(within(rows[2]!).queryByText("signed")).toBeNull();
    // No secret reaches the page: addresses are host and path.
    expect(table.textContent).not.toMatch(/token|api_key|\?/i);
  });

  it("shows the request body and the response of a fire", async () => {
    setup("webhooks");
    const table = await screen.findByRole("table", { name: "Webhook fires" });
    const first = within(table).getAllByRole("row")[1]!;
    await userEvent.click(
      within(first).getByRole("button", { name: /Details/ }),
    );
    expect(
      await screen.findByText(
        '{"event":"job.completed","title":"Cosmos.Laundromat completed"}',
      ),
    ).toBeTruthy();
    expect(screen.getByText(/database is locked/)).toBeTruthy();
  });

  it("filters by webhook, event and result on the server", async () => {
    const api = setup("webhooks");
    await screen.findByRole("table", { name: "Webhook fires" });
    await userEvent.selectOptions(screen.getByLabelText("Webhook"), "ha");
    await userEvent.selectOptions(screen.getByLabelText("Event"), "job.failed");
    await userEvent.selectOptions(screen.getByLabelText("Result"), "failed");
    await waitFor(() => {
      const last = api.calls
        .filter((c) => c.path === "/api/v1/webhooks/history")
        .pop()!;
      expect(Object.fromEntries(new URLSearchParams(last.search))).toEqual({
        webhook: "ha",
        event: "job.failed",
        result: "failed",
      });
    });
  });

  it("sends a failed fire again", async () => {
    const api = setup("webhooks", {
      "POST /api/v1/notifications/log/deliveries/3/resend": { ok: true },
    });
    await userEvent.click(
      await screen.findByRole("button", {
        name: "Re-send to Jellyfin library scan",
      }),
    );
    expect(await screen.findByText("Queued to send again.")).toBeTruthy();
    expect(
      api.calls.filter(
        (c) => c.method === "POST" && c.path.endsWith("/deliveries/3/resend"),
      ),
    ).toHaveLength(1);
    // The other attempts did not fail, so they offer no re-send.
    expect(screen.getAllByRole("button", { name: /Re-send/ })).toHaveLength(1);
  });
});

describe("Settings panes of the app and metrics", () => {
  it("lists the three panes and keeps the old pane id on Webhooks", () => {
    const labels = Object.fromEntries(PANES.map((p) => [p.id, p.label]));
    expect(labels.webhooks).toBe("Webhooks");
    expect(labels.app).toBe("Phone and desktop app");
    expect(labels.metrics).toBe("Metrics");
    expect(PANES.find((p) => p.id === "app")?.icon).toBe("smartphone");
    expect(paneFor("settings", "webhooks")).toBe("webhooks");
    expect(paneFor("settings-webhooks", "")).toBe("webhooks");
    expect(paneFor("settings", "app")).toBe("app");
    expect(paneFor("settings", "metrics")).toBe("metrics");
  });

  it("holds only webhooks and their history on the Webhooks pane", async () => {
    setup("webhooks");
    await screen.findByRole("table", { name: "Webhook fires" });
    expect(
      screen.queryByRole("heading", { name: "Phone and desktop app" }),
    ).toBeNull();
    expect(screen.queryByRole("heading", { name: "Metrics" })).toBeNull();
    expect(screen.queryByText("Push notifications")).toBeNull();
  });

  it("shows the app on its own pane and metrics on theirs", async () => {
    setup("app");
    expect(
      await screen.findByRole("heading", { name: "Phone and desktop app" }),
    ).toBeTruthy();
    expect(screen.queryByRole("heading", { name: "Metrics" })).toBeNull();
    expect(screen.queryByRole("table", { name: "Webhook fires" })).toBeNull();
    cleanup();
    setup("metrics");
    expect(
      await screen.findByRole("heading", { name: "Metrics" }),
    ).toBeTruthy();
    expect(
      screen.queryByRole("heading", { name: "Phone and desktop app" }),
    ).toBeNull();
  });
});
