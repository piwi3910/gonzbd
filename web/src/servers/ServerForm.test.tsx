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
import type { ServerEntry } from "../api/types.ts";
import { mockApi } from "../test/helpers.ts";
import { ServerForm } from "./ServerForm.tsx";
import { toRequest, validate, valuesFrom } from "./form.ts";

const stored: ServerEntry = {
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
  endpoint_distinct_spools: false,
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
  ...stored,
  id: "s2",
  name: "Plain",
  host: "news.plain.example",
  endpoints: [
    { id: "e-plain", host: "news.plain.example", port: 563, tls: true },
  ],
};

function setup(
  server: ServerEntry | null,
  routes: Record<string, unknown> = {},
) {
  const api = mockApi({
    "POST /api/v1/servers/test": {
      ok: true,
      stage: "ok",
      message: "Connected",
    },
    "PUT /api/v1/servers/s1": stored,
    "POST /api/v1/servers": stored,
    ...routes,
  });
  vi.stubGlobal("fetch", api.fetch);
  const onSaved = vi.fn();
  render(
    <ServerForm
      server={server}
      accounts={[]}
      focusTick={0}
      onSaved={onSaved}
      onCancel={() => undefined}
    />,
  );
  return { ...api, onSaved };
}

const sent = (
  calls: { method: string; path: string; body: unknown }[],
  method: string,
  path: string,
) =>
  JSON.parse(
    calls.find((c) => c.method === method && c.path === path)!.body as string,
  );

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("Server form endpoints", () => {
  // GONZBD-247: a server carries an ordered list of addresses; the form must
  // send them in order with their ids so the server keeps their statistics.
  // Fails if the list is not sent, the order or ids are lost, or the mode,
  // tuning and spool switches are not carried.
  it("adds an alternative address and sends the list with its mode and switches", async () => {
    const { calls } = setup(single, { "PUT /api/v1/servers/s2": single });
    expect(screen.queryByText("How the addresses are used")).toBeNull();
    await userEvent.click(
      screen.getByRole("button", { name: "Add an alternative address" }),
    );
    const row = within(
      screen.getByRole("group", { name: "Alternative address 1" }),
    );
    await userEvent.type(row.getByLabelText("Label"), "EU");
    await userEvent.type(row.getByLabelText("Host"), "news.eu.example");
    await userEvent.clear(row.getByLabelText("Port"));
    await userEvent.type(row.getByLabelText("Port"), "443");
    expect(screen.getByText("How the addresses are used")).toBeTruthy();
    await userEvent.click(screen.getByLabelText(/Load balance/));
    await userEvent.click(
      screen.getByRole("switch", {
        name: /^Let tuning reorder the addresses/,
      }),
    );
    await userEvent.click(
      screen.getByRole("switch", {
        name: /^The addresses hold different articles/,
      }),
    );
    await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
    await waitFor(() =>
      expect(
        calls.some(
          (c) => c.method === "PUT" && c.path === "/api/v1/servers/s2",
        ),
      ).toBe(true),
    );
    const req = sent(calls, "PUT", "/api/v1/servers/s2");
    expect(req.endpoints).toEqual([
      {
        id: "e-plain",
        host: "news.plain.example",
        port: 563,
        tls: true,
        label: "",
      },
      { host: "news.eu.example", port: 443, tls: true, label: "EU" },
    ]);
    expect(req).toMatchObject({
      host: "news.plain.example",
      endpoint_mode: "balance",
      endpoint_tuning: false,
      endpoint_distinct_spools: true,
    });
  });

  it("shows the stored addresses in order and reorders them with Make primary", async () => {
    const { calls } = setup(stored);
    const row = within(
      screen.getByRole("group", { name: "Alternative address 1" }),
    );
    expect((row.getByLabelText("Host") as HTMLInputElement).value).toBe(
      "news.eu.example",
    );
    expect(
      (screen.getByLabelText("Label of this address") as HTMLInputElement)
        .value,
    ).toBe("US");
    await userEvent.click(
      row.getByRole("button", {
        name: "Make primary: alternative address 1",
      }),
    );
    expect(
      (screen.getAllByLabelText("Host")[0] as HTMLInputElement).value,
    ).toBe("news.eu.example");
    await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
    await waitFor(() =>
      expect(
        calls.some(
          (c) => c.method === "PUT" && c.path === "/api/v1/servers/s1",
        ),
      ).toBe(true),
    );
    const req = sent(calls, "PUT", "/api/v1/servers/s1");
    // The test before saving ran first: the address changed.
    expect(req.endpoints.map((e: { id: string }) => e.id)).toEqual([
      "e-eu",
      "e-us",
    ]);
    expect(req.host).toBe("news.eu.example");
    expect(req.port).toBe(443);
  });

  it("tests every address and reports each one's latency, TLS and sign-in", async () => {
    setup(stored, {
      "POST /api/v1/servers/test": {
        ok: true,
        stage: "ok",
        message: "Connected to news.us.example on port 563 and signed in",
        latency_ms: 80,
        tls_version: "TLS 1.3",
        endpoints: [
          {
            id: "e-us",
            label: "US",
            host: "news.us.example",
            port: 563,
            tls: true,
            ok: true,
            stage: "ok",
            message: "Connected to news.us.example on port 563 and signed in",
            latency_ms: 80,
            tls_version: "TLS 1.3",
          },
          {
            id: "e-eu",
            label: "EU",
            host: "news.eu.example",
            port: 443,
            tls: true,
            ok: false,
            stage: "tls",
            message:
              "The server's TLS certificate is not valid for news.eu.example",
          },
        ],
      },
    });
    await userEvent.click(screen.getByRole("button", { name: "Test" }));
    const list = await screen.findByTestId("endpoint-test");
    const items = within(list).getAllByRole("listitem");
    expect(items).toHaveLength(2);
    expect(items[0]!.textContent).toMatch(
      /US.*connected in 80 ms, TLS 1\.3.*signed in/,
    );
    expect(items[1]!.textContent).toMatch(
      /EU.*TLS handshake failed|certificate is not valid/,
    );
    expect(screen.getByText("1 of 2 addresses do not connect")).toBeTruthy();
  });

  it("names the endpoint the server refused", async () => {
    setup(single, {
      "PUT /api/v1/servers/s2": new Response(
        JSON.stringify({
          error: "the port must be between 1 and 65535",
          field: "endpoints[1].port",
        }),
        { status: 400 },
      ),
    });
    await userEvent.click(
      screen.getByRole("button", { name: "Add an alternative address" }),
    );
    const row = within(
      screen.getByRole("group", { name: "Alternative address 1" }),
    );
    await userEvent.type(row.getByLabelText("Host"), "x.example");
    await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
    const err = await screen.findByText("the port must be between 1 and 65535");
    expect(err.id).toBe(
      row.getByLabelText("Port").getAttribute("aria-describedby"),
    );
  });
});

describe("Server form endpoint values", () => {
  // Mirrors Server.normalizeEndpoints in internal/servers/endpoints.go.
  it("refuses an empty host, a bad port, a repeated address and a long label before sending", () => {
    const v = valuesFrom(stored);
    expect(validate(v)).toEqual({});
    const bad = {
      ...v,
      extra: [
        { id: "", label: "x".repeat(33), host: "", port: "563", tls: true },
        { id: "", label: "", host: "news.us.example", port: "563", tls: true },
        { id: "", label: "", host: "ok.example", port: "70000", tls: true },
      ],
    };
    expect(Object.keys(validate(bad)).sort()).toEqual([
      "endpoints[1].host",
      "endpoints[1].label",
      "endpoints[2].host",
      "endpoints[3].port",
    ]);
  });

  it("sends a server with one address as a one-item list", () => {
    const req = toRequest(valuesFrom({ ...single, endpoints: undefined }));
    expect(req.endpoints).toEqual([
      { host: "news.plain.example", port: 563, tls: true, label: "" },
    ]);
    expect(req.endpoint_mode).toBe("failover");
    expect(req.endpoint_tuning).toBe(true);
  });
});
