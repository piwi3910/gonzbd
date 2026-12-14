import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  cleanup,
  fireEvent,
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
import {
  eventsSummary,
  headersToText,
  parseHeaders,
  parseQuiet,
  quietText,
  secretRefs,
} from "./webhooks.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const at = (h: number, m: number) => new Date(2026, 11, 12, h, m).toISOString();

const hooks = [
  {
    id: "ha",
    name: "Home Assistant",
    url: "https://ha.lan/api/webhook/gonzbd",
    method: "POST",
    headers: {},
    events: ["job.failed", "disk.low", "queue.finished"],
    categories: [],
    payload_template: "",
    signing_secret: "********",
    enabled: true,
    last: { at: at(14, 44), status: "ok", ok: true, code: 200 },
  },
  {
    id: "jf",
    name: "Jellyfin library scan",
    url: "https://jellyfin.lan/Library/Refresh",
    method: "POST",
    headers: { "X-Emby-Token": "{{secret:jellyfin}}" },
    events: ["job.completed"],
    categories: ["movies", "tv"],
    payload_template: "",
    enabled: true,
    last: { at: at(15, 6), status: "retrying", ok: false, code: 500 },
  },
];

const deliveries = [
  {
    id: 2,
    at: at(15, 6),
    event: "job.completed",
    attempt: 2,
    status: "retrying",
    duration_ms: 41,
    response_code: 500,
    response_body: "internal error",
  },
  {
    id: 1,
    at: at(15, 5),
    event: "job.completed",
    attempt: 1,
    status: "failed",
    duration_ms: 12,
    error: "the endpoint answered 502 Bad Gateway",
  },
];

const events = [
  "job.added",
  "job.completed",
  "job.failed",
  "disk.low",
  "server.down",
  "queue.finished",
];

const pushSettings = {
  enabled: true,
  quiet_start: "23:00",
  quiet_end: "07:00",
  tz: "UTC",
  events: ["job.failed"],
};

function routes(extra: Record<string, unknown> = {}) {
  return {
    ...baseRoutes(),
    "GET /api/v1/webhooks": { webhooks: hooks, events },
    "GET /api/v1/webhooks/secrets": {
      secrets: [{ name: "jellyfin", updated_at: at(9, 0), used_by: 1 }],
    },
    "POST /api/v1/webhooks/preview": {
      payload: '{"event":"job.completed","title":"x"}',
    },
    "GET /api/v1/webhooks/jf/deliveries": { deliveries },
    "GET /api/v1/push/subscriptions": {
      subscriptions: [
        {
          id: "aaaa",
          device: "iPhone",
          endpoint_host: "web.push.apple.com",
          created_at: at(8, 0),
          last_at: at(12, 0),
          last_ok: true,
        },
        {
          id: "bbbb",
          device: "MacBook",
          endpoint_host: "fcm.googleapis.com",
          created_at: at(8, 5),
          last_ok: false,
        },
      ],
    },
    "GET /api/v1/push/settings": pushSettings,
    ...extra,
  };
}

function setup(extra: Record<string, unknown> = {}, pane = "webhooks") {
  const api = mockApi(routes(extra));
  vi.stubGlobal("fetch", api.fetch);
  render(<Settings route="settings" param={pane} />);
  return api;
}

const setupApp = (extra: Record<string, unknown> = {}) => setup(extra, "app");
const setupMetrics = (extra: Record<string, unknown> = {}) =>
  setup(extra, "metrics");

const sent = (
  api: ReturnType<typeof mockApi>,
  method: string,
  path: string,
) => {
  const c = api.calls.filter((x) => x.method === method && x.path === path);
  return c.length ? JSON.parse(String(c[c.length - 1]!.body)) : undefined;
};

describe("webhook helpers", () => {
  it("summarises events and the category filter as the design does", () => {
    expect(eventsSummary(hooks[0]!)).toBe(
      "Job failed, disk low, queue finished",
    );
    expect(eventsSummary(hooks[1]!)).toBe("Job completed: movies, tv");
    expect(eventsSummary({ events: [], categories: [] })).toBe("No events");
  });

  it("round-trips header lines and names a bad line", () => {
    const text = headersToText({
      "X-A": "1",
      Authorization: "Bearer {{secret:t}}",
    });
    expect(parseHeaders(text)).toEqual({
      headers: { "X-A": "1", Authorization: "Bearer {{secret:t}}" },
    });
    expect(parseHeaders("\n  \n")).toEqual({ headers: {} });
    expect(parseHeaders("oops")).toEqual({
      error: '"oops" is not a header; write it as Name: value.',
    });
    expect(secretRefs("a {{secret:x}} b {secret:y-1}")).toEqual(["x", "y-1"]);
  });

  it("reads quiet hours with a dash, a hyphen or 'to'", () => {
    expect(parseQuiet("23:00–07:00")).toEqual({ start: "23:00", end: "07:00" });
    expect(parseQuiet("9:30 - 17:00")).toEqual({
      start: "09:30",
      end: "17:00",
    });
    expect(parseQuiet("22:00 to 06:00")).toEqual({
      start: "22:00",
      end: "06:00",
    });
    expect(parseQuiet("")).toEqual({ start: "", end: "" });
    expect("error" in parseQuiet("25:00-07:00")).toBe(true);
    expect("error" in parseQuiet("late")).toBe(true);
    expect(quietText({ quiet_start: "23:00", quiet_end: "07:00" })).toBe(
      "23:00–07:00",
    );
    expect(quietText({ quiet_start: "", quiet_end: "" })).toBe("");
  });
});

describe("Webhooks, the app and metrics", () => {
  it("lists the webhooks with events, last delivery and a switch", async () => {
    setup();
    const ha = (await screen.findByText("Home Assistant")).closest("tr")!;
    expect(
      within(ha).getByText("https://ha.lan/api/webhook/gonzbd"),
    ).toBeTruthy();
    expect(
      within(ha).getByText("Job failed, disk low, queue finished"),
    ).toBeTruthy();
    const ok = within(ha).getByText(/^200 · /);
    expect(ok.className).toContain("az-badge--good");
    const jf = screen.getByText("Jellyfin library scan").closest("tr")!;
    expect(within(jf).getByText("Job completed: movies, tv")).toBeTruthy();
    const bad = within(jf).getByText(/^500 · retrying /);
    expect(bad.className).toContain("az-badge--bad");
    expect(
      (
        within(jf).getByRole("switch", {
          name: "Enable Jellyfin library scan",
        }) as HTMLInputElement
      ).checked,
    ).toBe(true);
  });

  it("switches a webhook off without sending its id, result or a changed secret", async () => {
    const api = setup({ "PUT /api/v1/webhooks/ha": {} });
    await screen.findByText("Home Assistant");
    await userEvent.click(
      screen.getByRole("switch", { name: "Enable Home Assistant" }),
    );
    await waitFor(() =>
      expect(sent(api, "PUT", "/api/v1/webhooks/ha")).toBeTruthy(),
    );
    const b = sent(api, "PUT", "/api/v1/webhooks/ha");
    expect(b.enabled).toBe(false);
    expect(b.signing_secret).toBe("********");
    expect(b.id).toBeUndefined();
    expect(b.last).toBeUndefined();
  });

  it("edits a webhook: the form shows its values, the secret masked, and saves the parsed headers", async () => {
    const api = setup({ "PUT /api/v1/webhooks/jf": {} });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Jellyfin library scan" }),
    );
    expect(
      await screen.findByRole("heading", {
        name: "Edit webhook · Jellyfin library scan",
      }),
    ).toBeTruthy();
    expect((screen.getByLabelText("URL") as HTMLInputElement).value).toBe(
      "https://jellyfin.lan/Library/Refresh",
    );
    expect(
      (screen.getByLabelText("Headers") as HTMLTextAreaElement).value,
    ).toBe("X-Emby-Token: {{secret:jellyfin}}");
    expect(screen.getByText("movies")).toBeTruthy();
    // The payload preview comes from the server.
    expect(await screen.findByText(/"job.completed"/)).toBeTruthy();
    expect(sent(api, "POST", "/api/v1/webhooks/preview").event).toBe(
      "job.completed",
    );

    const hdr = screen.getByLabelText("Headers");
    fireEvent.change(hdr, {
      target: { value: "X-Emby-Token: {{secret:jellyfin}}\nX-Other: 1" },
    });
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(sent(api, "PUT", "/api/v1/webhooks/jf")).toBeTruthy(),
    );
    const b = sent(api, "PUT", "/api/v1/webhooks/jf");
    expect(b.headers).toEqual({
      "X-Emby-Token": "{{secret:jellyfin}}",
      "X-Other": "1",
    });
    expect(b.events).toEqual(["job.completed"]);
    expect(b.categories).toEqual(["movies", "tv"]);
    expect(b.method).toBe("POST");
    expect(b.signing_secret).toBe("");
  });

  it("adds a webhook and shows the field the server refuses", async () => {
    let calls = 0;
    const api = setup({
      "POST /api/v1/webhooks": () => {
        calls++;
        return calls === 1
          ? new Response(
              JSON.stringify({
                error: "invalid webhook",
                detail: "the scheme must be http or https",
                field: "url",
              }),
              { status: 400 },
            )
          : { id: "new" };
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add webhook" }),
    );
    await userEvent.type(screen.getByLabelText("Name"), "Discord");
    await userEvent.type(screen.getByLabelText("URL"), "ftp://x/y");
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(
      await screen.findByText("the scheme must be http or https"),
    ).toBeTruthy();
    await userEvent.clear(screen.getByLabelText("URL"));
    await userEvent.type(
      screen.getByLabelText("URL"),
      "https://discord.example/hook",
    );
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => expect(calls).toBe(2));
    const b = sent(api, "POST", "/api/v1/webhooks");
    expect(b).toMatchObject({
      name: "Discord",
      url: "https://discord.example/hook",
      method: "POST",
      enabled: true,
    });
    expect(await screen.findByText("Webhook added")).toBeTruthy();
  });

  it("stores a secret and never asks for the stored value again", async () => {
    const api = setup({
      "PUT /api/v1/webhooks/secrets/emby": { name: "emby" },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Home Assistant" }),
    );
    expect(
      (
        screen.getByLabelText(
          "Signing secret (HMAC-SHA256)",
        ) as HTMLInputElement
      ).value,
    ).toBe("********");
    expect(
      screen.getByText("Stored. Type a new value to replace it."),
    ).toBeTruthy();
    await userEvent.type(screen.getByLabelText("Secret name"), "emby");
    await userEvent.type(screen.getByLabelText("Secret value"), "k-123");
    await userEvent.click(screen.getByRole("button", { name: "Store secret" }));
    await waitFor(() =>
      expect(sent(api, "PUT", "/api/v1/webhooks/secrets/emby")).toEqual({
        value: "k-123",
      }),
    );
    expect(await screen.findByText("Secret emby stored")).toBeTruthy();
  });

  it("sends a test and reports the answer", async () => {
    const api = setup({
      "POST /api/v1/webhooks/jf/test": {
        ok: true,
        status: "ok",
        response_code: 204,
        duration_ms: 37,
      },
    });
    await userEvent.click(
      await screen.findByRole("button", {
        name: "Send test to Jellyfin library scan",
      }),
    );
    await waitFor(() =>
      expect(api.calls.some((c) => c.path === "/api/v1/webhooks/jf/test")).toBe(
        true,
      ),
    );
    expect(
      await screen.findByText(
        "Test call to Jellyfin library scan answered 204",
      ),
    ).toBeTruthy();
  });

  it("shows the delivery log with status, attempt, code and the response", async () => {
    setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Jellyfin library scan" }),
    );
    await userEvent.click(
      await screen.findByRole("button", { name: "Delivery log" }),
    );
    const dlg = await screen.findByRole("dialog", {
      name: "Delivery log · Jellyfin library scan",
    });
    const rows = within(dlg).getAllByRole("row").slice(1);
    expect(rows).toHaveLength(2);
    expect(within(rows[0]!).getByText("retrying").className).toContain(
      "az-badge--warn",
    );
    expect(within(rows[0]!).getByText("500")).toBeTruthy();
    expect(within(rows[0]!).getByText("internal error")).toBeTruthy();
    expect(within(rows[0]!).getByText("41 ms")).toBeTruthy();
    expect(within(rows[1]!).getByText("failed").className).toContain(
      "az-badge--bad",
    );
    expect(
      within(rows[1]!).getByText("the endpoint answered 502 Bad Gateway"),
    ).toBeTruthy();
  });

  it("lists the subscribed devices and saves quiet hours with the time zone", async () => {
    const api = setupApp({
      "PUT /api/v1/push/settings": {
        ...pushSettings,
        quiet_start: "22:30",
        quiet_end: "06:00",
      },
    });
    expect(
      await screen.findByText(/^2 devices subscribed · iPhone, MacBook/),
    ).toBeTruthy();
    const q = screen.getByLabelText("Quiet hours") as HTMLInputElement;
    expect(q.value).toBe("23:00–07:00");
    await userEvent.clear(q);
    await userEvent.type(q, "22:30-06:00");
    fireEvent.blur(q);
    await waitFor(() =>
      expect(sent(api, "PUT", "/api/v1/push/settings")).toBeTruthy(),
    );
    const b = sent(api, "PUT", "/api/v1/push/settings");
    expect(b).toMatchObject({ quiet_start: "22:30", quiet_end: "06:00" });
    expect(typeof b.tz).toBe("string");
    expect(q.value).toBe("22:30–06:00");

    await userEvent.clear(q);
    await userEvent.type(q, "never");
    fireEvent.blur(q);
    expect(
      await screen.findByText("Use 24-hour times, like 23:00–07:00."),
    ).toBeTruthy();
  });

  it("removes a device and sends a test push", async () => {
    const api = setupApp({
      "DELETE /api/v1/push/subscriptions/bbbb": {},
      "POST /api/v1/push/test": { sent: 2, failed: 0 },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Remove MacBook" }),
    );
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) =>
            c.method === "DELETE" &&
            c.path === "/api/v1/push/subscriptions/bbbb",
        ),
      ).toBe(true),
    );
    await userEvent.click(screen.getByRole("button", { name: "Send test" }));
    expect(await screen.findByText("Test sent to 2 devices")).toBeTruthy();
  });

  it("says why push cannot be turned on in this browser", async () => {
    // jsdom has no service worker or push manager.
    setupApp();
    expect(
      await screen.findByText(
        /This browser does not support Web Push|Push needs HTTPS/,
      ),
    ).toBeTruthy();
    expect(
      (screen.getByRole("switch", { name: "Push" }) as HTMLInputElement)
        .disabled,
    ).toBe(true);
  });

  it("turns push on for this device: permission, worker, VAPID key, subscription, then the server", async () => {
    const sub = {
      endpoint: "https://push.example/abc",
      toJSON: () => ({
        endpoint: "https://push.example/abc",
        keys: { p256dh: "PK", auth: "AK" },
      }),
      unsubscribe: vi.fn(async () => true),
    };
    const subscribe = vi.fn(async () => sub);
    const reg = {
      pushManager: { getSubscription: vi.fn(async () => null), subscribe },
    };
    vi.stubGlobal("isSecureContext", true);
    vi.stubGlobal("PushManager", class {});
    vi.stubGlobal("Notification", {
      requestPermission: vi.fn(async () => "granted"),
    });
    vi.stubGlobal("navigator", {
      ...navigator,
      userAgent:
        "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) Chrome/130.0 Safari/537.36",
      serviceWorker: {
        register: vi.fn(async () => reg),
        ready: Promise.resolve(reg),
        getRegistration: vi.fn(async () => undefined),
      },
    });
    const api = setupApp({
      "GET /api/v1/push/vapid-key": { public_key: "BAUQ" },
      "POST /api/v1/push/subscriptions": {
        id: "cccc",
        device: "Chrome on macOS",
      },
    });
    const sw = await screen.findByRole("switch", { name: "Push" });
    await waitFor(() => expect((sw as HTMLInputElement).disabled).toBe(false));
    await userEvent.click(sw);
    await waitFor(() =>
      expect(sent(api, "POST", "/api/v1/push/subscriptions")).toBeTruthy(),
    );
    expect(sent(api, "POST", "/api/v1/push/subscriptions")).toEqual({
      endpoint: "https://push.example/abc",
      keys: { p256dh: "PK", auth: "AK" },
      device: "Chrome on macOS",
    });
    const opts = (
      subscribe.mock.calls[0] as unknown as [
        { userVisibleOnly: boolean; applicationServerKey: Uint8Array },
      ]
    )[0];
    expect(opts.userVisibleOnly).toBe(true);
    expect(opts.applicationServerKey.length).toBeGreaterThan(0);
    expect(await screen.findByText("Push is on for this device")).toBeTruthy();
  });

  it("shows a QR code for the address of the app", async () => {
    setupApp();
    await userEvent.click(
      await screen.findByRole("button", { name: "Show QR code" }),
    );
    const dlg = await screen.findByRole("dialog", { name: "Install as app" });
    const img = within(dlg).getByRole("img");
    expect(img.getAttribute("aria-label")).toMatch(/^QR code for http/);
    expect(img.querySelector("path")?.getAttribute("d")).toMatch(/^M/);
  });

  it("keeps the pane out of the way when the backend has no webhooks", async () => {
    setupApp({
      "GET /api/v1/webhooks": () =>
        new Response(JSON.stringify({ error: "x" }), { status: 501 }),
      "GET /api/v1/push/subscriptions": () =>
        new Response(JSON.stringify({ error: "x" }), { status: 501 }),
    });
    expect(
      await screen.findByRole("heading", { name: "Phone and desktop app" }),
    ).toBeTruthy();
    expect(screen.queryByRole("heading", { name: "Webhooks" })).toBeNull();
    expect(screen.queryByText("Push notifications")).toBeNull();
  });

  // GONZBD-150: a webhook can be a GET; the editor offers it and saves it.
  it("offers GET as a method and saves it", async () => {
    const api = setup({ "PUT /api/v1/webhooks/jf": {} });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Jellyfin library scan" }),
    );
    const method = (await screen.findByLabelText(
      "Method",
    )) as HTMLSelectElement;
    expect([...method.options].map((o) => o.value)).toEqual([
      "POST",
      "GET",
      "PUT",
    ]);
    fireEvent.change(method, { target: { value: "GET" } });
    expect(
      screen.getByText("Sends the payload fields as query parameters"),
    ).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(sent(api, "PUT", "/api/v1/webhooks/jf")).toBeTruthy(),
    );
    expect(sent(api, "PUT", "/api/v1/webhooks/jf").method).toBe("GET");
  });

  // GONZBD-150: the Metrics section shows what is stored and saves each change.
  it("turns /metrics on, sets the trusted network and the Grafana address", async () => {
    let state = { enabled: false, trusted_network: false, grafana_url: "" };
    const api = setupMetrics({
      "GET /api/v1/settings/metrics": () => state,
      "PUT /api/v1/settings/metrics": ({ init }: { init?: RequestInit }) => {
        const body = JSON.parse(String(init?.body));
        if (body.grafana_url === "javascript:x")
          return new Response(
            JSON.stringify({
              error: "invalid Grafana address",
              detail: "must be an http or https URL",
              field: "grafana_url",
            }),
            { status: 400 },
          );
        state = { ...state, ...body };
        return state;
      },
    });
    const sw = (await screen.findByRole("switch", {
      name: "Expose /metrics",
    })) as HTMLInputElement;
    expect(sw.checked).toBe(false);
    expect(
      screen.queryByRole("switch", { name: /Trusted network/ }),
    ).toBeNull();
    expect(
      screen
        .getByRole("link", { name: /Get dashboard JSON/ })
        .getAttribute("href"),
    ).toContain("/api/v1/metrics/dashboard");

    await userEvent.click(sw);
    await waitFor(() =>
      expect(sent(api, "PUT", "/api/v1/settings/metrics")).toEqual({
        enabled: true,
      }),
    );
    const trusted = await screen.findByRole("switch", {
      name: /Trusted network/,
    });
    await userEvent.click(trusted);
    await waitFor(() =>
      expect(sent(api, "PUT", "/api/v1/settings/metrics")).toEqual({
        trusted_network: true,
      }),
    );

    const input = screen.getByLabelText("Grafana address");
    await userEvent.type(input, "javascript:x{Enter}");
    expect(
      await screen.findByText(/must be an http or https URL/),
    ).toBeTruthy();
    await userEvent.clear(input);
    await userEvent.type(input, "https://grafana.lan/d/gonzbd{Enter}");
    await waitFor(() =>
      expect(sent(api, "PUT", "/api/v1/settings/metrics")).toEqual({
        grafana_url: "https://grafana.lan/d/gonzbd",
      }),
    );
  });
});
