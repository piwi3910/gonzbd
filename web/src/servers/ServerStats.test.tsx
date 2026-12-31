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
import type {
  EndpointStats,
  EndpointTuning,
  ServerEntry,
  ServerReply,
  ServerStats,
} from "../api/types.ts";
import { mockApi } from "../test/helpers.ts";
import { EndpointStatsBlock } from "./EndpointStatsBlock.tsx";
import { UsenetHarness } from "./testHarness.tsx";

const GIB = 1024 ** 3;

const multi: ServerEntry = {
  id: "s1",
  name: "Giganews",
  host: "news.us.example",
  port: 563,
  tls: true,
  endpoints: [
    { id: "e-us", host: "news.us.example", port: 563, tls: true, label: "US" },
    { id: "e-eu", host: "news.eu.example", port: 443, tls: true, label: "EU" },
  ],
  endpoint_mode: "failover",
  endpoint_tuning: true,
  username: "me",
  password: "********",
  max_conns: 30,
  pipeline_depth: 2,
  priority: 0,
  role: "primary",
  enabled: true,
  retention_days: 4000,
  account_id: "",
  account: "",
  account_max_conns: 0,
  quota_bytes: 0,
  quota_period: "none",
  quota_reset_day: 0,
  cost: null,
};
const single: ServerEntry = {
  ...multi,
  id: "s2",
  name: "Plain",
  host: "news.plain.example",
  endpoints: [
    { id: "e-plain", host: "news.plain.example", port: 563, tls: true },
  ],
};

const reply = (over: Partial<ServerReply>): ServerReply => ({
  code: 502,
  kind: "error",
  text: "too many connections",
  count_hour: 12,
  count_total: 12,
  first_seen: "2026-05-01T14:00:00Z",
  last_seen: "2026-05-01T15:00:00Z",
  ...over,
});

const us: EndpointStats = {
  id: "e-us",
  label: "US",
  host: "news.us.example",
  port: 563,
  tls: true,
  position: 0,
  using: false,
  healthy: false,
  down: {
    since: "2026-05-01T14:00:00Z",
    next_probe: "2026-05-01T15:05:00Z",
    last_error: "connection refused",
    consecutive_failures: 2,
    probes_ok: 1,
    flaps: 0,
  },
  connections: 0,
  bytes: 3 * GIB,
  articles_ok: 4000,
  articles_missing: 40,
  articles_failed: 9,
  latency_p95_ms: 0,
  probe_ms: 0,
  weight: 1,
  replies: [
    reply({
      kind: "connection",
      code: 0,
      class: "refused",
      text: "connection refused",
      endpoint: "e-us",
    }),
  ],
  errors_hour: 12,
};
const eu: EndpointStats = {
  ...us,
  id: "e-eu",
  label: "EU",
  host: "news.eu.example",
  port: 443,
  position: 1,
  using: true,
  healthy: true,
  down: undefined,
  connections: 18,
  bytes: 9 * GIB,
  articles_ok: 12000,
  articles_missing: 12,
  articles_failed: 0,
  latency_p95_ms: 41,
  replies: [],
  errors_hour: 0,
};

const stats = (over: Partial<ServerStats> = {}): ServerStats => ({
  server_id: "s1",
  bytes: 12 * GIB,
  articles_ok: 16000,
  articles_missing: 52,
  articles_failed: 9,
  active_connections: 18,
  throughput_bytes_per_sec: 50 * 1024 ** 2,
  quota_used: 0,
  quota_bytes: 0,
  next_reset: "0001-01-01T00:00:00Z",
  endpoint_mode: "failover",
  endpoints: [us, eu],
  replies: [
    reply({
      kind: "connection",
      code: 0,
      class: "refused",
      text: "connection refused",
      endpoint: "e-us",
    }),
  ],
  ...over,
});

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("Server stats per endpoint", () => {
  // GONZBD-247: the card says which address is in use, which is down and why,
  // and what each served. Fails if a state, a figure or the endpoint of a reply
  // is missing.
  it("shows each address with its state, data, answers and replies", () => {
    render(
      <EndpointStatsBlock
        endpoints={[us, eu]}
        mode="failover"
        name="Giganews"
      />,
    );
    const group = within(
      screen.getByRole("group", { name: "Addresses of Giganews" }),
    );
    const rows = group
      .getAllByText(/^(US|EU)$/)
      .map((n) => n.closest("[data-endpoint]")!);
    expect(rows.map((r) => r.getAttribute("data-endpoint"))).toEqual([
      "e-us",
      "e-eu",
    ]);
    const usRow = within(rows[0] as HTMLElement);
    expect(usRow.getByText("Down")).toBeTruthy();
    expect(usRow.getByText(/connection refused\. Next probe/)).toBeTruthy();
    expect(usRow.getByText("3.0 GiB · 25%")).toBeTruthy();
    expect(usRow.getByText("4,000 found, 40 missing, 9 failed")).toBeTruthy();
    expect(
      usRow.getByText(/Errors: refused connection ×12 in the last hour/),
    ).toBeTruthy();
    const euRow = within(rows[1] as HTMLElement);
    expect(euRow.getByText("In use")).toBeTruthy();
    expect(euRow.getByText("9.0 GiB · 75%")).toBeTruthy();
    expect(euRow.getByText("41 ms")).toBeTruthy();
    expect(euRow.getByText("18")).toBeTruthy();
  });

  // Fails if a lowered pipeline depth and its evidence are not shown per address.
  it("shows the pipelining of each address and why one was lowered", () => {
    render(
      <EndpointStatsBlock
        endpoints={[
          {
            ...us,
            pipeline: {
              configured: 8,
              effective: 1,
              supported: false,
              reason: "3 pipelined connections were reset",
            },
          },
          { ...eu, pipeline: { configured: 8, effective: 8, supported: true } },
        ]}
        mode="failover"
        name="Giganews"
      />,
    );
    const lines = screen.getAllByTestId("endpoint-pipeline");
    expect(lines[0]?.textContent).toBe(
      "Pipelining not supported: depth 1 of 8. 3 pipelined connections were reset",
    );
    expect(lines[1]?.textContent).toBe("Pipelining depth 8");
  });

  it("shows the share of the load in balance mode and nothing for a single address", () => {
    const { rerender } = render(
      <EndpointStatsBlock
        endpoints={[
          { ...us, healthy: true, down: undefined, using: true, weight: 0.4 },
          eu,
        ]}
        mode="balance"
        name="Giganews"
      />,
    );
    expect(screen.getAllByText("In rotation")).toHaveLength(2);
    expect(screen.getByText("Share 40%")).toBeTruthy();
    rerender(
      <EndpointStatsBlock endpoints={[eu]} mode="failover" name="Plain" />,
    );
    expect(screen.queryByTestId("endpoint-stats")).toBeNull();
    rerender(
      <EndpointStatsBlock
        endpoints={undefined}
        mode={undefined}
        name="Plain"
      />,
    );
    expect(screen.queryByTestId("endpoint-stats")).toBeNull();
  });

  it("puts the address block on the card of a server with several addresses and not on a plain one", async () => {
    const api = mockApi({
      "GET /api/v1/servers": [multi, single],
      "GET /api/v1/servers/s1/stats": stats(),
      "GET /api/v1/servers/s2/stats": stats({
        server_id: "s2",
        endpoints: undefined,
        endpoint_mode: undefined,
        replies: [],
      }),
      "GET /api/v1/servers/s1/tuning": { error: "x" },
      "GET /api/v1/accounts": [],
      "GET /api/v1/servers/s1/endpoints/tuning": {
        enabled: true,
        order: ["e-us", "e-eu"],
        can_undo: false,
        decisions: [],
      } satisfies EndpointTuning,
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<UsenetHarness />);
    const card = within(
      await screen.findByRole("region", { name: "Giganews" }),
    );
    expect(await card.findByTestId("endpoint-stats")).toBeTruthy();
    expect(card.getByText("2 addresses, failover")).toBeTruthy();
    const plain = within(screen.getByRole("region", { name: "Plain" }));
    expect(plain.queryByTestId("endpoint-stats")).toBeNull();
  });

  // The replies table names the address a reply came from.
  it("names the endpoint of a reply in the details table", async () => {
    const api = mockApi({
      "GET /api/v1/servers": [multi],
      "GET /api/v1/servers/s1/stats": stats(),
      "GET /api/v1/servers/s1/tuning": { error: "x" },
      "GET /api/v1/accounts": [],
      "GET /api/v1/servers/s1/endpoints/tuning": {
        enabled: true,
        order: ["e-us", "e-eu"],
        can_undo: false,
        decisions: [],
      },
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<UsenetHarness />);
    const card = within(
      await screen.findByRole("region", { name: "Giganews" }),
    );
    const block = within(await card.findByTestId("server-replies"));
    await userEvent.click(block.getByRole("button", { name: /Details/ }));
    const table = within(block.getByRole("region", { name: /Server replies/ }));
    expect(table.getByText("Address")).toBeTruthy();
    expect(table.getByText("US")).toBeTruthy();
  });
});

describe("Endpoint order tuning", () => {
  const decision = {
    id: 7,
    at: "2026-05-01T15:00:00Z",
    kind: "endpoint_order" as const,
    reason:
      "EU moved ahead of US: over the last 15 minutes US had 6.2% errors in 1840 requests against 0.4% in 2210 on EU",
    order_before: ["e-us", "e-eu"],
    order_after: ["e-eu", "e-us"],
    figures: [
      {
        id: "e-us",
        label: "US",
        requests: 1840,
        error_rate: 0.062,
        speed_bytes_per_sec: 0,
        downs: 0,
        down_seconds: 0,
      },
      {
        id: "e-eu",
        label: "EU",
        requests: 2210,
        error_rate: 0.004,
        speed_bytes_per_sec: 12 * 1024 ** 2,
        downs: 0,
        down_seconds: 0,
      },
    ],
    undone: false,
  };

  it("lists a move with its numbers, undoes it and shows the order locked", async () => {
    let state: EndpointTuning = {
      enabled: true,
      order: ["e-eu", "e-us"],
      can_undo: true,
      decisions: [decision],
    };
    const api = mockApi({
      "GET /api/v1/servers": [multi],
      "GET /api/v1/servers/s1/stats": stats(),
      "GET /api/v1/servers/s1/tuning": { error: "x" },
      "GET /api/v1/accounts": [],
      "GET /api/v1/servers/s1/endpoints/tuning": () => state,
      "POST /api/v1/servers/s1/endpoints/tuning/undo": () => {
        state = {
          enabled: false,
          order: ["e-us", "e-eu"],
          can_undo: false,
          decisions: [{ ...decision, undone: true }],
        };
        return state;
      },
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<UsenetHarness />);
    const card = within(await screen.findByTestId("endpoint-tuner"));
    expect(await card.findByText(/EU moved ahead of US/)).toBeTruthy();
    expect(card.getByText(/US: 1,840 requests, 6\.2% errors/)).toBeTruthy();
    expect(card.getByText("EU → US")).toBeTruthy();
    await userEvent.click(
      card.getByRole("button", { name: /Undo the last reordering/ }),
    );
    await waitFor(() => expect(card.getByText("Undone")).toBeTruthy());
    expect(
      (
        card.getByRole("switch", {
          name: "Let tuning reorder the addresses",
        }) as HTMLInputElement
      ).checked,
    ).toBe(false);
  });

  it("turns the server's switch off with a write that keeps the rest", async () => {
    const api = mockApi({
      "GET /api/v1/servers": [multi],
      "GET /api/v1/servers/s1/stats": stats(),
      "GET /api/v1/servers/s1/tuning": { error: "x" },
      "GET /api/v1/accounts": [],
      "GET /api/v1/servers/s1/endpoints/tuning": {
        enabled: true,
        order: ["e-us", "e-eu"],
        can_undo: false,
        decisions: [],
      },
      "PUT /api/v1/servers/s1": multi,
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<UsenetHarness />);
    const card = within(await screen.findByTestId("endpoint-tuner"));
    await userEvent.click(
      card.getByRole("switch", { name: "Let tuning reorder the addresses" }),
    );
    await waitFor(() =>
      expect(api.calls.some((c) => c.method === "PUT")).toBe(true),
    );
    const put = JSON.parse(
      api.calls.find((c) => c.method === "PUT")!.body as string,
    );
    expect(put).toMatchObject({
      endpoint_tuning: false,
      endpoint_mode: "failover",
    });
    expect(put.endpoints).toHaveLength(2);
  });
});
