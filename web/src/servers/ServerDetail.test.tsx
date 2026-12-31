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
  Account,
  QuotaForecast,
  ServerEntry,
  ServerStats,
  ServerTuning,
} from "../api/types.ts";
import { mockApi } from "../test/helpers.ts";
import { UsenetHarness } from "./testHarness.tsx";

const server: ServerEntry = {
  id: "s1",
  name: "Alpha EU",
  host: "news.alpha.example",
  port: 563,
  tls: true,
  username: "me",
  password: "********",
  max_conns: 60,
  pipeline_depth: 2,
  priority: 0,
  role: "primary",
  enabled: true,
  retention_days: 3000,
  account_id: "",
  account: "",
  account_max_conns: 0,
  quota_bytes: 0,
  quota_period: "none",
  quota_reset_day: 0,
  cost: null,
};
const block: ServerEntry = {
  ...server,
  id: "s2",
  name: "Charlie block",
  host: "eu.charlie.example",
  role: "fallback",
  priority: 1,
  max_conns: 40,
  quota_bytes: 500 * 1024 ** 3,
  quota_period: "block",
  cost: { amount: 15.5, currency: "USD", per: "block" },
};
const stats: ServerStats = {
  server_id: "s1",
  bytes: 2048,
  articles_ok: 9996,
  articles_missing: 4,
  articles_failed: 1,
  active_connections: 7,
  throughput_bytes_per_sec: 58 * 1024 ** 2,
  quota_used: 0,
  quota_bytes: 0,
  next_reset: "0001-01-01T00:00:00Z",
  latency_p95_ms: 38.4,
  bytes_today: 182 * 1024 ** 3,
  missing_rate: 0.0004,
  recovered_articles: 0,
};
const blockStats: ServerStats = {
  ...stats,
  server_id: "s2",
  throughput_bytes_per_sec: 1.5 * 1024 ** 2,
  quota_used: 412 * 1024 ** 3,
  quota_bytes: 500 * 1024 ** 3,
  bytes_today: 4 * 1024 ** 3,
  recovered_articles: 742,
};
const tuning: ServerTuning = {
  server_id: "s1",
  tuned: 56,
  ceiling: 60,
  override: null,
  mode: "auto",
  state: "holding",
  goodput_bytes_per_sec: 58 * 1024 ** 2,
  window_seconds: 60,
  decisions: [
    {
      at: "2026-05-01T15:04:10Z",
      from: 56,
      to: 56,
      kind: "probe",
      reason: "Goodput flat within 2% over 60 s",
      goodput_bytes_per_sec: 58 * 1024 ** 2,
      error_rate: 0,
    },
    {
      at: "2026-05-01T15:03:10Z",
      from: 52,
      to: 56,
      kind: "ramp",
      reason: "+4 conns raised goodput 6.8%",
      goodput_bytes_per_sec: 57 * 1024 ** 2,
      error_rate: 0,
    },
    {
      at: "2026-05-01T15:01:10Z",
      from: 56,
      to: 48,
      kind: "backoff",
      reason: "Error rate 2.1% above 1% limit",
      goodput_bytes_per_sec: 50 * 1024 ** 2,
      error_rate: 0.021,
    },
  ],
};
const forecast: QuotaForecast = {
  server_id: "s2",
  quota_bytes: 500 * 1024 ** 3,
  quota_period: "block",
  used_bytes: 412 * 1024 ** 3,
  remaining_bytes: 88 * 1024 ** 3,
  daily_rate_bytes: 10 * 1024 ** 3,
  days_left: 8.8,
  run_out_date: "2026-05-10",
  next_reset: null,
  resets_before_run_out: false,
};
const account: Account = {
  id: "a1",
  name: "alpha-account",
  max_conns: 120,
  members: ["s1", "s2"],
  in_use: 104,
};

function routes(extra: Record<string, unknown> = {}) {
  return {
    "GET /api/v1/servers": [server],
    "GET /api/v1/servers/s1/stats": stats,
    "GET /api/v1/servers/s1/tuning": tuning,
    "GET /api/v1/metrics/series": {
      start: "2026-05-01T14:00:00Z",
      window_seconds: 3600,
      step_seconds: 300,
      points: 4,
      server: "s1",
      network_bytes_per_sec: [50, 55, null, 58],
    },
    "GET /api/v1/accounts": [],
    ...extra,
  };
}

function setup(extra: Record<string, unknown> = {}, adding = false) {
  const api = mockApi({
    "GET /api/v1/settings/downloads": { cancel_policy: "retain" },
    ...routes(extra),
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<UsenetHarness adding={adding} />);
  return api;
}

const body = (
  calls: { method: string; path?: string; body: unknown }[],
  method: string,
  path?: string,
) =>
  JSON.parse(
    calls.find((c) => c.method === method && (!path || c.path === path))!
      .body as string,
  );

const card = (name: string) => screen.getByRole("region", { name });

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const takedown = {
  code: 451,
  kind: "removed" as const,
  text: "0 <abc@news>",
  count_hour: 3263,
  count_total: 5000,
  first_seen: "2026-05-01T14:00:00Z",
  last_seen: "2026-05-01T15:00:00Z",
  last_job_id: "job-1",
};

describe("Server replies", () => {
  // A server answering 451 for every removed article used to be invisible: only "86.8% failed".
  // Fails if the status line, the code's plain-language meaning or the table is missing,
  // or a server with only not-found replies shows an error line.
  it("shows the 451 status line and a details table with its meaning", async () => {
    setup({
      "GET /api/v1/servers/s1/stats": {
        ...stats,
        replies: [
          takedown,
          {
            ...takedown,
            code: 502,
            kind: "error",
            text: "too many connections",
            count_hour: 12,
            count_total: 12,
          },
        ],
        erroring: true,
        errors_hour: 12,
      },
    });
    const c = within(await screen.findByRole("region", { name: "Alpha EU" }));
    expect(
      await c.findByText(
        "Errors: 451 removed ×3,263 in the last hour, and 1 other reply",
      ),
    ).toBeTruthy();
    await userEvent.click(c.getByRole("button", { name: /Details/ }));
    expect(c.getByText(/Removed for legal reasons/)).toBeTruthy();
    expect(c.getByText("“too many connections”")).toBeTruthy();
    expect(c.getByText("502 error")).toBeTruthy();
  });

  it("shows no error line when the server only said not found", async () => {
    setup({
      "GET /api/v1/servers/s1/stats": {
        ...stats,
        replies: [{ ...takedown, code: 430, kind: "not_found" }],
      },
    });
    const c = within(await screen.findByRole("region", { name: "Alpha EU" }));
    expect(await c.findByText("58.0 MiB/s")).toBeTruthy();
    expect(c.queryByTestId("server-replies")).toBeNull();
  });
});

describe("Servers screen", () => {
  // The card must show what the stats and tuning endpoints report; a broken poll leaves dashes.
  it("shows speed, latency, missing rate, today and the tuner on a server card", async () => {
    setup();
    const c = within(await screen.findByRole("region", { name: "Alpha EU" }));
    expect(await c.findByText("58.0 MiB/s")).toBeTruthy();
    expect(c.getByText("38 ms")).toBeTruthy();
    expect(c.getByText("0.04%")).toBeTruthy();
    expect(c.getByText("182 GiB")).toBeTruthy();
    expect(c.getByText("Healthy")).toBeTruthy();
    expect(c.getByText("Primary")).toBeTruthy();
    expect(c.getByText("Priority 0")).toBeTruthy();
    expect(c.getByText("news.alpha.example:563")).toBeTruthy();
    await waitFor(() =>
      expect(c.getByText("Connections · tuner: holding at 56")).toBeTruthy(),
    );
    expect(c.getByText("56 / 60")).toBeTruthy();
  });

  // The header sums the allowance with a shared account counted once, not per entry.
  it("states the server count and the connections allowed, counting a shared account once", async () => {
    setup({
      "GET /api/v1/servers": [
        { ...server, account_id: "a1", max_conns: 100 },
        { ...block, account_id: "a1", max_conns: 100, role: "primary" },
      ],
      "GET /api/v1/accounts": [account],
      "GET /api/v1/servers/s2/stats": blockStats,
      "GET /api/v1/servers/s2/tuning": new Response("{}", { status: 404 }),
    });
    expect(
      await screen.findByText(/2 servers · 120 connections allowed/),
    ).toBeTruthy();
  });

  // Each card draws the per-server series the metrics endpoint returns for ITS id.
  it("asks the metrics series for each server by id", async () => {
    const { calls } = setup();
    await screen.findByRole("region", { name: "Alpha EU" });
    await waitFor(() =>
      expect(
        calls.some(
          (c) =>
            c.path === "/api/v1/metrics/series" &&
            c.search.includes("server=s1"),
        ),
      ).toBe(true),
    );
  });

  // A fallback shows recovered articles, a block quota with its forecast and what it costs per GiB.
  it("shows recovered articles, the block quota, its forecast and cost on a fallback", async () => {
    setup({
      "GET /api/v1/servers": [server, block],
      "GET /api/v1/servers/s2/stats": blockStats,
      "GET /api/v1/servers/s2/quota/forecast": forecast,
    });
    const c = within(
      await screen.findByRole("region", { name: "Charlie block" }),
    );
    expect(await c.findByText("742 art.")).toBeTruthy();
    expect(c.getByText("Recovered")).toBeTruthy();
    expect(c.getByText("Fallback")).toBeTruthy();
    expect(c.getByText("Block quota · no reset")).toBeTruthy();
    expect(c.getByText("412 GiB / 500 GiB")).toBeTruthy();
    expect(
      c.getByText("Connections · used only for missing articles"),
    ).toBeTruthy();
    expect(c.getByText(/Block cost · \$15\.50 for 500 GiB/)).toBeTruthy();
    expect(c.getByText(/\$0\.031 \/ GiB · \$12\.77 used/)).toBeTruthy();
    expect(
      await c.findByText(/8\.8 days left at 10\.0 GiB a day/),
    ).toBeTruthy();
    expect(c.getByText(/Runs out 2026-05-10/)).toBeTruthy();
  });

  // Leaving the password field alone must keep the stored one: the request carries "".
  it("saving an edit without touching the password sends an empty password", async () => {
    const { calls } = setup({ "PUT /api/v1/servers/s1": server });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Alpha EU" }),
    );
    await userEvent.clear(screen.getByLabelText("Max connections"));
    await userEvent.type(screen.getByLabelText("Max connections"), "8");
    await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
    await waitFor(() =>
      expect(calls.some((c) => c.method === "PUT")).toBe(true),
    );
    expect(body(calls, "PUT")).toMatchObject({
      password: "",
      max_conns: 8,
      host: "news.alpha.example",
      account_id: "",
    });
    // Nothing pointing elsewhere changed, so no connection test stood in the way.
    expect(calls.some((c) => c.path === "/api/v1/servers/test")).toBe(false);
  });

  // Typing a new password must send exactly the typed text, without the mask.
  it("typing a new password replaces the stored one", async () => {
    const { calls } = setup({
      "PUT /api/v1/servers/s1": server,
      "POST /api/v1/servers/test": {
        ok: true,
        stage: "ok",
        message: "Connected",
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Alpha EU" }),
    );
    const pw = screen.getByLabelText("Password") as HTMLInputElement;
    expect(pw.type).toBe("password");
    await userEvent.type(pw, "hunter2");
    expect(pw.value).toBe("hunter2");
    await userEvent.click(screen.getByRole("button", { name: "Show" }));
    expect(pw.type).toBe("text");
    await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
    await waitFor(() =>
      expect(calls.some((c) => c.method === "PUT")).toBe(true),
    );
    expect(body(calls, "PUT").password).toBe("hunter2");
  });

  // The stored password must never be revealable: Show stays off until the user types.
  it("cannot reveal a stored password", async () => {
    setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Alpha EU" }),
    );
    expect(
      (screen.getByRole("button", { name: "Show" }) as HTMLButtonElement)
        .disabled,
    ).toBe(true);
    expect(screen.getByText(/cannot be shown again/)).toBeTruthy();
  });

  // Client validation must block the request and name the field, like the server would.
  it("blocks an invalid form and shows the error next to the field", async () => {
    const { calls } = setup({ "POST /api/v1/servers": server }, true);
    await screen.findByRole("region", { name: "Alpha EU" });
    await userEvent.click(screen.getByRole("button", { name: "Save server" }));
    const host = screen.getByLabelText("Host");
    expect(host.getAttribute("aria-invalid")).toBe("true");
    const described = host.getAttribute("aria-describedby")!;
    expect(document.getElementById(described)!.textContent).toBe(
      "The host name is required",
    );
    expect(calls.some((c) => c.method === "POST")).toBe(false);
  });

  // A server-side 400 {error, field} must land next to that field, not in a generic banner.
  it("shows a server 400 next to its field", async () => {
    setup(
      {
        "POST /api/v1/servers": new Response(
          JSON.stringify({
            error: "the port must be between 1 and 65535",
            field: "port",
          }),
          { status: 400 },
        ),
        "POST /api/v1/servers/test": {
          ok: true,
          stage: "ok",
          message: "Connected",
        },
      },
      true,
    );
    await screen.findByRole("region", { name: "Alpha EU" });
    await userEvent.type(screen.getByLabelText("Host"), "h.example");
    await userEvent.click(screen.getByRole("button", { name: "Save server" }));
    const err = await screen.findByText("the port must be between 1 and 65535");
    expect(err.id).toBe(
      screen.getByLabelText("Port").getAttribute("aria-describedby"),
    );
  });

  // A new server is saved only after a passing test; a failing one offers Save anyway.
  it("tests a new server before saving and offers to save anyway after a failure", async () => {
    const { calls } = setup(
      {
        "POST /api/v1/servers": { ...server, id: "s9" },
        "POST /api/v1/servers/test": {
          ok: false,
          stage: "auth",
          message: "The server rejected the username or password",
        },
      },
      true,
    );
    await screen.findByRole("region", { name: "Alpha EU" });
    await userEvent.type(screen.getByLabelText("Host"), "new.example");
    await userEvent.click(screen.getByRole("button", { name: "Save server" }));
    expect(await screen.findByText("Authentication failed")).toBeTruthy();
    expect(
      screen.getByText("The server rejected the username or password"),
    ).toBeTruthy();
    expect(
      calls.some((c) => c.method === "POST" && c.path === "/api/v1/servers"),
    ).toBe(false);
    await userEvent.click(screen.getByRole("button", { name: "Save anyway" }));
    await waitFor(() =>
      expect(
        calls.some((c) => c.method === "POST" && c.path === "/api/v1/servers"),
      ).toBe(true),
    );
    expect(body(calls, "POST", "/api/v1/servers")).toMatchObject({
      host: "new.example",
      cost: null,
    });
  });

  // The inline test must post the form's values (with the stored-password marker) and show TLS, certificate and retention.
  it("tests the connection with the form values and shows TLS, certificate expiry and retention", async () => {
    const { calls } = setup({
      "POST /api/v1/servers/test": {
        ok: true,
        stage: "ok",
        message: "Connected to news.alpha.example on port 563 and signed in",
        latency_ms: 212,
        tls_version: "TLS 1.3",
        cert_expires: "2099-08-01T00:00:00Z",
        retention_days: null,
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Alpha EU" }),
    );
    await userEvent.click(screen.getByRole("button", { name: "Test" }));
    expect(await screen.findByText("Connected in 212 ms")).toBeTruthy();
    expect(
      screen.getByText(/TLS 1\.3, certificate valid until 2099-08-01/),
    ).toBeTruthy();
    expect(screen.getByText(/does not report its retention/)).toBeTruthy();
    expect(body(calls, "POST", "/api/v1/servers/test")).toMatchObject({
      id: "s1",
      password: "",
      host: "news.alpha.example",
    });
  });

  // GONZBD-183: the form sends the address family and proxy, and the test says which were used.
  it("sends the address family and proxy and reports what the test used", async () => {
    const { calls } = setup({
      "POST /api/v1/servers/test": {
        ok: true,
        stage: "ok",
        message: "Connected to news.alpha.example on port 563",
        latency_ms: 90,
        ip_version: "ipv6",
        address_family: "IPv6",
        address: "2001:db8::1",
        proxy: "socks5://proxy.lan:1080",
        retention_days: null,
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Alpha EU" }),
    );
    await userEvent.selectOptions(
      screen.getByLabelText("Address family"),
      "ipv6",
    );
    await userEvent.type(
      screen.getByLabelText("SOCKS5 proxy"),
      "socks5://bob:pw@proxy.lan:1080",
    );
    await userEvent.click(screen.getByRole("button", { name: "Test" }));
    expect(await screen.findByText("Connected in 90 ms")).toBeTruthy();
    expect(screen.getByText(/Used IPv6 \(2001:db8::1\), as set/)).toBeTruthy();
    expect(
      screen.getByText(/Through the SOCKS5 proxy socks5:\/\/proxy\.lan:1080/),
    ).toBeTruthy();
    expect(body(calls, "POST", "/api/v1/servers/test")).toMatchObject({
      ip_version: "ipv6",
      proxy: "socks5://bob:pw@proxy.lan:1080",
    });
  });

  it("refuses a proxy that is not a socks5 address before saving", async () => {
    const { calls } = setup({ "PUT /api/v1/servers/s1": server });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Alpha EU" }),
    );
    await userEvent.type(
      screen.getByLabelText("SOCKS5 proxy"),
      "http://p:3128",
    );
    await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
    expect(await screen.findByText(/Use a socks5:\/\/ address/)).toBeTruthy();
    expect(calls.some((c) => c.method === "PUT")).toBe(false);
  });

  // A card's Test button tests the stored server and shows why it failed.
  it("tests a stored server from its card", async () => {
    const { calls } = setup({
      "POST /api/v1/servers/s1/test": {
        ok: false,
        stage: "tls",
        message: "The server's TLS certificate is not valid",
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Test Alpha EU" }),
    );
    expect(await screen.findByText("Secure connection failed")).toBeTruthy();
    expect(calls.some((c) => c.path === "/api/v1/servers/s1/test")).toBe(true);
  });

  // Cost and a new shared account go out with the server: cost on the server, the account with it as a member.
  it("saves a cost and creates a new shared account with the server as its member", async () => {
    const { calls } = setup({
      "PUT /api/v1/servers/s1": server,
      "POST /api/v1/accounts": account,
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Alpha EU" }),
    );
    await userEvent.selectOptions(
      screen.getByLabelText("Provider account"),
      "New shared account…",
    );
    await userEvent.type(screen.getByLabelText("Account name"), "acme");
    await userEvent.type(screen.getByLabelText("Shared connections"), "40");
    await userEvent.type(screen.getByLabelText("Cost"), "9.5");
    await userEvent.selectOptions(
      screen.getByLabelText("Cost is"),
      "Paid every month",
    );
    await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
    await waitFor(() =>
      expect(
        calls.some((c) => c.path === "/api/v1/accounts" && c.method === "POST"),
      ).toBe(true),
    );
    expect(body(calls, "PUT")).toMatchObject({
      cost: { amount: 9.5, currency: "USD", per: "month" },
    });
    expect(body(calls, "POST", "/api/v1/accounts")).toEqual({
      name: "acme",
      max_conns: 40,
      members: ["s1"],
    });
  });

  // Deleting must go through an in-page confirmation and then DELETE the right id.
  it("delete confirms in a dialog then DELETEs", async () => {
    const { calls } = setup({
      "DELETE /api/v1/servers/s1": new Response(null, { status: 204 }),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "More for Alpha EU" }),
    );
    await userEvent.click(
      screen.getByRole("menuitem", { name: "Delete server" }),
    );
    expect(calls.some((c) => c.method === "DELETE")).toBe(false);
    await userEvent.click(
      within(
        screen.getByRole("dialog", { name: "Delete this server?" }),
      ).getByRole("button", { name: "Delete server" }),
    );
    await waitFor(() =>
      expect(
        calls.some(
          (c) => c.method === "DELETE" && c.path === "/api/v1/servers/s1",
        ),
      ).toBe(true),
    );
  });

  // The enable switch saves the whole server with the flag flipped and the password marker, so nothing else changes.
  it("the enable switch PUTs the server with enabled flipped and the password kept", async () => {
    const { calls } = setup({
      "PUT /api/v1/servers/s1": { ...server, enabled: false },
    });
    await userEvent.click(
      await screen.findByRole("switch", { name: "Enable Alpha EU" }),
    );
    await waitFor(() =>
      expect(calls.some((c) => c.method === "PUT")).toBe(true),
    );
    expect(body(calls, "PUT")).toMatchObject({
      enabled: false,
      password: "********",
      host: "news.alpha.example",
    });
  });

  // A down server shows a Down badge and an alert with the reason and the retry time; both go when it is up again.
  it("shows a Down badge with the reason and clears it when up", async () => {
    let down: ServerStats["down"] = {
      since: new Date(Date.now() - 30_000).toISOString(),
      next_retry: new Date(Date.now() + 20_000).toISOString(),
      last_error: "dial tcp: connection refused",
      consecutive_failures: 5,
    };
    const api = mockApi(
      routes({ "GET /api/v1/servers/s1/stats": () => ({ ...stats, down }) }),
    );
    vi.stubGlobal("fetch", api.fetch);
    render(<UsenetHarness />);
    expect(await screen.findByText("Down")).toBeTruthy();
    expect(screen.getByText(/connection refused/)).toBeTruthy();
    expect(screen.getByText(/after 5 failures. Next retry in/)).toBeTruthy();
    down = undefined;
    await waitFor(() => expect(screen.queryByText("Down")).toBeNull(), {
      timeout: 4000,
    });
    expect(screen.queryByText(/connection refused/)).toBeNull();
  });

  // An optional server in its back-off shows Skipped with when it is asked again, and a required one says downloads wait for it.
  it("shows a skipped optional server with its retry time and a required badge", async () => {
    const api = mockApi(
      routes({
        "GET /api/v1/servers": [{ ...server, optional: true }],
        "GET /api/v1/servers/s1/stats": {
          ...stats,
          down: {
            since: new Date(Date.now() - 30_000).toISOString(),
            next_retry: new Date(Date.now() + 90_000).toISOString(),
            last_error: "dial tcp: connection refused",
            consecutive_failures: 3,
            skipped: true,
          },
        },
      }),
    );
    vi.stubGlobal("fetch", api.fetch);
    render(<UsenetHarness />);
    expect(await screen.findByText("Skipped")).toBeTruthy();
    expect(screen.getByText("Optional")).toBeTruthy();
    expect(screen.getByText(/skipped since .* after 3 failures/)).toBeTruthy();
    expect(screen.getByText(/Asked again at .*, in /)).toBeTruthy();
    expect(screen.queryByText("Down")).toBeNull();
  });

  it("says a required server holds the downloads while it is down", async () => {
    const api = mockApi(
      routes({
        "GET /api/v1/servers": [{ ...server, required: true }],
        "GET /api/v1/servers/s1/stats": {
          ...stats,
          down: {
            since: new Date(Date.now() - 30_000).toISOString(),
            next_retry: new Date(Date.now() + 20_000).toISOString(),
            last_error: "dial tcp: connection refused",
            consecutive_failures: 4,
          },
        },
      }),
    );
    vi.stubGlobal("fetch", api.fetch);
    render(<UsenetHarness />);
    // The stats arrive after the card, so wait for the alert, not the badge.
    expect(
      await screen.findByText(/downloads are paused until it answers/),
    ).toBeTruthy();
    expect(screen.getByText("Required")).toBeTruthy();
  });

  // Shared accounts show connections held against the allowance and can be created, changed and deleted.
  it("lists shared accounts with their members and manages them", async () => {
    const { calls } = setup({
      "GET /api/v1/servers": [
        { ...server, account_id: "a1" },
        { ...block, account_id: "a1" },
      ],
      "GET /api/v1/servers/s2/stats": blockStats,
      "GET /api/v1/accounts": [account],
      "PUT /api/v1/accounts/a1": account,
      "DELETE /api/v1/accounts/a1": new Response(null, { status: 204 }),
    });
    expect(
      await screen.findByText("alpha-account · Alpha EU + Charlie block"),
    ).toBeTruthy();
    expect(screen.getByText("104 / 120 connections")).toBeTruthy();
    await userEvent.click(
      screen.getByRole("button", { name: "Edit account alpha-account" }),
    );
    const ed = within(
      screen.getByRole("group", { name: "Edit account alpha-account" }),
    );
    await userEvent.clear(ed.getByLabelText("Shared connections"));
    await userEvent.type(ed.getByLabelText("Shared connections"), "90");
    await userEvent.click(ed.getByLabelText(/Charlie block/));
    await userEvent.click(ed.getByRole("button", { name: "Save account" }));
    await waitFor(() =>
      expect(
        calls.some(
          (c) => c.method === "PUT" && c.path === "/api/v1/accounts/a1",
        ),
      ).toBe(true),
    );
    expect(body(calls, "PUT", "/api/v1/accounts/a1")).toEqual({
      name: "alpha-account",
      max_conns: 90,
      members: ["s1"],
    });

    await userEvent.click(
      await screen.findByRole("button", { name: "Edit account alpha-account" }),
    );
    await userEvent.click(
      within(
        screen.getByRole("group", { name: "Edit account alpha-account" }),
      ).getByRole("button", { name: "Delete account" }),
    );
    await userEvent.click(
      within(
        screen.getByRole("dialog", { name: "Delete this account?" }),
      ).getByRole("button", { name: "Delete account" }),
    );
    await waitFor(() =>
      expect(
        calls.some(
          (c) => c.method === "DELETE" && c.path === "/api/v1/accounts/a1",
        ),
      ).toBe(true),
    );
  });

  // A bad allowance must stop at the form, with the server's own wording.
  it("validates a new account before posting it", async () => {
    const { calls } = setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "New account" }),
    );
    await userEvent.click(screen.getByRole("button", { name: "Save account" }));
    expect(screen.getByText("The account name is required")).toBeTruthy();
    expect(
      screen.getByText(
        "An account needs a shared connection limit of at least 1",
      ),
    ).toBeTruthy();
    expect(calls.some((c) => c.method === "POST")).toBe(false);
  });

  // Pin holds the count (mode pin, no number: where it is now); Auto releases it.
  it("switches the tuner between Auto and Pin", async () => {
    const pinned: ServerTuning = {
      ...tuning,
      mode: "pin",
      override: 56,
      state: "pinned",
    };
    const { calls } = setup({ "PUT /api/v1/servers/s1/tuning": pinned });
    expect(
      await screen.findByRole("heading", {
        name: "Tuner decisions · Alpha EU",
      }),
    ).toBeTruthy();
    expect(
      await screen.findByText("Goodput flat within 2% over 60 s"),
    ).toBeTruthy();
    expect(screen.getByText("shrink")).toBeTruthy();
    expect(screen.getByText("hold")).toBeTruthy();
    expect(screen.getByText("grow")).toBeTruthy();
    const mode = screen.getByRole("radiogroup", { name: "Tuning mode" });
    expect(
      within(mode)
        .getByRole("radio", { name: "Auto" })
        .getAttribute("aria-checked"),
    ).toBe("true");
    await userEvent.click(within(mode).getByRole("radio", { name: "Pin" }));
    await waitFor(() =>
      expect(calls.some((c) => c.method === "PUT")).toBe(true),
    );
    expect(body(calls, "PUT")).toEqual({ mode: "pin" });
    await waitFor(() =>
      expect(
        within(mode)
          .getByRole("radio", { name: "Pin" })
          .getAttribute("aria-checked"),
      ).toBe("true"),
    );
    // Pinning at a number.
    await userEvent.type(
      screen.getByLabelText("Pinned connections for Alpha EU"),
      "30",
    );
    await userEvent.click(
      screen.getByRole("button", {
        name: "Pin Alpha EU to this many connections",
      }),
    );
    await waitFor(() =>
      expect(calls.filter((c) => c.method === "PUT").length).toBe(2),
    );
    expect(
      JSON.parse(calls.filter((c) => c.method === "PUT")[1]!.body as string),
    ).toEqual({ mode: "pin", connections: 30 });
    await userEvent.click(within(mode).getByRole("radio", { name: "Auto" }));
    await waitFor(() =>
      expect(calls.filter((c) => c.method === "PUT").length).toBe(3),
    );
    expect(
      JSON.parse(calls.filter((c) => c.method === "PUT")[2]!.body as string),
    ).toEqual({ mode: "auto" });
  });

  // The Tuning log button points the decisions card at that server.
  it("the Tuning log button shows that server's decisions", async () => {
    setup({
      "GET /api/v1/servers": [server, block],
      "GET /api/v1/servers/s2/stats": blockStats,
      "GET /api/v1/servers/s2/tuning": new Response("{}", { status: 404 }),
    });
    await userEvent.click(
      await screen.findByRole("button", {
        name: "Tuning log of Charlie block",
      }),
    );
    expect(
      await screen.findByRole("heading", {
        name: "Tuner decisions · Charlie block",
      }),
    ).toBeTruthy();
    expect(card("Charlie block")).toBeTruthy();
  });
});
