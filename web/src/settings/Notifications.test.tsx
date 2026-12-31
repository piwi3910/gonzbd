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
import type { ChannelType } from "../activity/model.ts";
import { mockApi } from "../test/helpers.ts";
import { Settings } from "./Settings.tsx";
import { baseRoutes } from "./testFixtures.ts";
import { logQuery, methodLabel, targetParams } from "./notifLog.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const types: ChannelType[] = [
  { kind: "ntfy", label: "ntfy", group: "Push", builtin: true },
  { kind: "webhook", label: "Webhook", group: "Other", builtin: true },
  { kind: "email", label: "Email (SMTP)", group: "Email", builtin: true },
  { kind: "apprise", label: "Apprise", group: "Other", builtin: true },
  {
    kind: "discord",
    label: "Discord",
    group: "Chat",
    summary: "Discord channel webhook",
    docs: "https://discord.com/developers/docs/resources/webhook",
    fields: [
      {
        name: "webhook_url",
        label: "Webhook URL",
        type: "url",
        required: true,
        secret: true,
        help: "The URL carries the token.",
      },
      { name: "username", label: "Display name", type: "text" },
    ],
  },
  {
    kind: "telegram",
    label: "Telegram",
    group: "Chat",
    fields: [
      {
        name: "bot_token",
        label: "Bot token",
        type: "text",
        required: true,
        secret: true,
      },
      { name: "chat_id", label: "Chat ID", type: "text", required: true },
      {
        name: "silent",
        label: "Notification sound",
        type: "select",
        default: "on",
        options: [
          { value: "on", label: "Normal" },
          { value: "off", label: "Silent" },
        ],
      },
    ],
  },
  { kind: "pushover", label: "Pushover", group: "Push", fields: [] },
  {
    kind: "plex",
    label: "Plex library refresh",
    group: "Home and media",
    fields: [],
  },
];

const events = [
  "job.added",
  "job.failed",
  "job.held",
  "job.completed",
  "disk.low",
  "server.down",
  "quota.low",
  "queue.finished",
  "update.available",
];

const at = (h: number, m: number) => new Date(2026, 11, 12, h, m).toISOString();

const delivery = (o: Record<string, unknown>) => ({
  id: 1,
  event_id: 10,
  kind: "channel",
  target_id: "c-discord",
  target_name: "Discord main",
  method: "discord",
  at: at(14, 44),
  event: "job.failed",
  attempt: 1,
  status: "ok",
  duration_ms: 120,
  http_method: "POST",
  target: "discord.com/api/webhooks/…/…",
  response_code: 204,
  ...o,
});

const logPage = {
  events: [
    {
      id: 11,
      at: at(15, 2),
      type: "disk.low",
      level: "warn",
      subject: "Intake paused: downloads is low on space",
      message: "12.0 GB free",
      deliveries: [],
    },
    {
      id: 10,
      at: at(14, 44),
      type: "job.failed",
      level: "error",
      subject: "Elephants.Dream",
      source_kind: "debrid",
      message: "Verify: 1.7% short",
      deliveries: [
        delivery({ id: 1 }),
        delivery({
          id: 2,
          target_id: "c-gotify",
          target_name: "Gotify",
          method: "gotify",
          status: "failed",
          attempt: 4,
          response_code: 500,
          error: "the endpoint answered 500 Internal Server Error",
        }),
        delivery({
          id: 3,
          kind: "push",
          target_id: "",
          target_name: "Web push",
          method: "push",
          status: "skipped",
          reason: "quiet hours",
        }),
      ],
    },
  ],
  event_keys: [...events, "test"],
  targets: [
    {
      kind: "channel",
      id: "c-discord",
      name: "Discord main",
      method: "discord",
    },
    { kind: "channel", id: "c-gotify", name: "Gotify", method: "gotify" },
    { kind: "push", id: "", name: "Web push", method: "push" },
  ],
  retention: { days: 30, max_events: 5000 },
};

function routes(extra: Record<string, unknown> = {}) {
  return {
    ...baseRoutes(),
    "GET /api/v1/notifications/channels": {
      channels: [
        {
          id: "c-discord",
          kind: "discord",
          name: "Discord main",
          enabled: true,
          events: ["job.failed", "job.added"],
          config: { fields: { webhook_url: "********" } },
          last: { at: at(14, 44), ok: true },
        },
      ],
      events,
      types,
    },
    "GET /api/v1/notifications/log": logPage,
    ...extra,
  };
}

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi(routes(extra));
  vi.stubGlobal("fetch", api.fetch);
  render(<Settings route="settings" param="notifications" />);
  return api;
}

const body = (
  api: ReturnType<typeof mockApi>,
  method: string,
  path: string,
) => {
  const c = api.calls.filter((x) => x.method === method && x.path === path);
  return c.length ? JSON.parse(String(c[c.length - 1]!.body)) : undefined;
};

describe("notification log helpers", () => {
  it("builds the query of the filters and splits the channel choice", () => {
    expect(targetParams("channel:abc")).toBe("kind=channel&target=abc");
    expect(targetParams("push:")).toBe("kind=push");
    expect(targetParams("")).toBe("");
    expect(
      logQuery(
        { event: "job.failed", target: "webhook:h1", result: "failed" },
        7,
      ),
    ).toBe("?kind=webhook&target=h1&event=job.failed&result=failed&before=7");
    expect(logQuery({ event: "", target: "", result: "" })).toBe("");
    expect(methodLabel("googlechat")).toBe("Google Chat");
    expect(methodLabel("discord")).toBe("Discord");
  });
});

describe("Notification channels", () => {
  it("lists every kind in groups in the Add channel menu", async () => {
    setup();
    await userEvent.click(
      await screen.findByRole("button", { name: /Add channel/ }),
    );
    const dlg = await screen.findByRole("dialog", { name: "Add a channel" });
    const names = (within(dlg).getAllByRole("listitem") as HTMLElement[]).map(
      (li) => li.querySelector("strong")?.textContent,
    );
    expect(names).toEqual([
      "Discord",
      "Telegram",
      "ntfy",
      "Pushover",
      "Email (SMTP)",
      "Plex library refresh",
      "Webhook",
      "Apprise",
    ]);
    // Search narrows the list; a group chip filters it.
    await userEvent.type(
      within(dlg).getByLabelText("Search providers"),
      "tele",
    );
    expect(within(dlg).getAllByRole("listitem")).toHaveLength(1);
    await userEvent.clear(within(dlg).getByLabelText("Search providers"));
    await userEvent.click(within(dlg).getByRole("button", { name: "Push" }));
    expect(within(dlg).getAllByRole("listitem")).toHaveLength(2);
  });

  it("builds the form of a provider from its schema and keeps secrets masked", async () => {
    const api = setup({
      "PUT /api/v1/notifications/channels": ({
        init,
      }: {
        init?: RequestInit;
      }) => ({
        channels: JSON.parse(String(init?.body)).channels.map(
          (c: Record<string, unknown>, i: number) => ({ id: `c${i}`, ...c }),
        ),
        events,
        types,
      }),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: /Add channel/ }),
    );
    await userEvent.click(
      await screen.findByRole("button", { name: /^Telegram/ }),
    );
    const dlg = await screen.findByRole("dialog", {
      name: "Add Telegram channel",
    });
    const token = within(dlg).getByLabelText("Bot token") as HTMLInputElement;
    expect(token.type).toBe("password");
    expect(within(dlg).getByLabelText("Chat ID")).toBeTruthy();
    expect(
      within(dlg).getByLabelText("Notification sound (optional)"),
    ).toBeTruthy();
    // Every event of the list is offered, job added included.
    expect(
      within(dlg).getByRole("checkbox", { name: "Job added" }),
    ).toBeTruthy();
    // The held-job event (GONZBD-256) is listed and off for a new channel; web push has it on.
    const held = within(dlg).getByRole("checkbox", { name: "Job held" });
    expect((held as HTMLInputElement).checked).toBe(false);
    await userEvent.type(token, "123:abc");
    await userEvent.type(within(dlg).getByLabelText("Chat ID"), "-100");
    await userEvent.click(within(dlg).getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(body(api, "PUT", "/api/v1/notifications/channels")).toBeTruthy(),
    );
    const sent = body(api, "PUT", "/api/v1/notifications/channels");
    expect(sent.channels).toHaveLength(2);
    expect(sent.channels[1]).toMatchObject({
      kind: "telegram",
      config: {
        fields: { bot_token: "123:abc", chat_id: "-100", silent: "on" },
      },
    });
    // The stored Discord channel travels with its mask, which keeps the secret.
    expect(sent.channels[0].config.fields.webhook_url).toBe("********");
  });

  it("shows a stored secret as stored and a field the server refuses", async () => {
    setup({
      "PUT /api/v1/notifications/channels": () =>
        new Response(
          JSON.stringify({
            error: "invalid channel",
            detail: "the scheme must be http or https",
            field: "channels[0].config.fields.webhook_url",
          }),
          { status: 400 },
        ),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Configure Discord main" }),
    );
    const dlg = await screen.findByRole("dialog", {
      name: "Edit Discord channel",
    });
    expect(
      within(dlg).getByText("Stored. Type a new value to replace it."),
    ).toBeTruthy();
    expect(
      within(dlg)
        .getByRole("link", { name: "Discord documentation" })
        .getAttribute("href"),
    ).toBe("https://discord.com/developers/docs/resource" + "s/webhook");
    const url = within(dlg).getByLabelText("Webhook URL") as HTMLInputElement;
    await userEvent.clear(url);
    await userEvent.type(url, "ftp://x");
    await userEvent.click(within(dlg).getByRole("button", { name: "Save" }));
    expect(
      await within(dlg).findByText("the scheme must be http or https"),
    ).toBeTruthy();
  });

  it("sends a test through the channel", async () => {
    const api = setup({
      "POST /api/v1/notifications/channels/c-discord/test": {
        ok: true,
        at: at(15, 0),
      },
    });
    await userEvent.click(
      await screen.findByRole("button", {
        name: "Send a test through Discord main",
      }),
    );
    expect(
      await screen.findByText("Test notification sent through Discord main."),
    ).toBeTruthy();
    expect(
      api.calls.some(
        (c) => c.method === "POST" && c.path.endsWith("/c-discord/test"),
      ),
    ).toBe(true);
  });
});

describe("Notification log", () => {
  it("lists events newest first with each delivery, its channel, type and result", async () => {
    setup();
    const list = await screen.findByRole("list", { name: "Notification log" });
    const events = within(list)
      .getAllByRole("listitem", {})
      .filter((li) => li.classList.contains("gz-nlog__event"));
    expect(events).toHaveLength(2);
    expect(
      within(events[0]!).getByText("Intake paused: downloads is low on space"),
    ).toBeTruthy();
    expect(
      within(events[0]!).getByText("No channel was subscribed to this event."),
    ).toBeTruthy();
    const failed = events[1]!;
    expect(within(failed).getByText("Elephants.Dream")).toBeTruthy();
    // GONZBD-274: an event about a job names the job's protocol; one about no job names none.
    expect(within(failed).getByText("Debrid")).toBeTruthy();
    expect(events[0]!.querySelector("[data-protocol]")).toBeNull();
    expect(within(failed).getByText("Sent")).toBeTruthy();
    expect(within(failed).getByText("Discord main")).toBeTruthy();
    expect(
      within(failed).getByText(/Discord · attempt 1 · POST discord.com/),
    ).toBeTruthy();
    expect(within(failed).getByText("Failed")).toBeTruthy();
    expect(
      within(failed).getByText(
        "the endpoint answered 500 Internal Server Error",
      ),
    ).toBeTruthy();
    expect(within(failed).getByText("Skipped: quiet hours")).toBeTruthy();
    expect(within(failed).getAllByText(/Web push/).length).toBeGreaterThan(0);
    // Only the failed delivery can be sent again.
    expect(
      within(failed).getAllByRole("button", { name: /Re-send/ }),
    ).toHaveLength(1);
  });

  it("sends a failed delivery again", async () => {
    const api = setup({
      "POST /api/v1/notifications/log/deliveries/2/resend": { ok: true },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Re-send to Gotify" }),
    );
    expect(await screen.findByText("Queued to send again.")).toBeTruthy();
    expect(
      api.calls.some(
        (c) => c.method === "POST" && c.path.endsWith("/deliveries/2/resend"),
      ),
    ).toBe(true);
  });

  it("filters by event, channel and result on the server", async () => {
    const api = setup();
    await screen.findByRole("list", { name: "Notification log" });
    await userEvent.selectOptions(screen.getByLabelText("Event"), "job.failed");
    await userEvent.selectOptions(
      screen.getByLabelText("Channel"),
      "channel:c-gotify",
    );
    await userEvent.selectOptions(screen.getByLabelText("Result"), "failed");
    await waitFor(() => {
      const last = api.calls
        .filter((c) => c.path === "/api/v1/notifications/log")
        .pop()!;
      const q = new URLSearchParams(last.search);
      expect(Object.fromEntries(q)).toEqual({
        kind: "channel",
        target: "c-gotify",
        event: "job.failed",
        result: "failed",
      });
    });
  });

  it("pages with Load more and sets how long the log is kept", async () => {
    const api = setup({
      "GET /api/v1/notifications/log": ({ url }: { url: URL }) =>
        url.searchParams.get("before")
          ? {
              ...logPage,
              events: [
                {
                  id: 5,
                  at: at(9, 0),
                  type: "queue.finished",
                  level: "success",
                  subject: "Queue finished",
                  deliveries: [],
                },
              ],
            }
          : { ...logPage, next: 10 },
      "PUT /api/v1/notifications/log/retention": { days: 90, max_events: 5000 },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Load more" }),
    );
    expect(
      await within(
        await screen.findByRole("list", { name: "Notification log" }),
      ).findAllByText("Queue finished"),
    ).toHaveLength(2);
    expect(screen.queryByRole("button", { name: "Load more" })).toBeNull();
    await userEvent.selectOptions(screen.getByLabelText("Keep for"), "90");
    await waitFor(() =>
      expect(body(api, "PUT", "/api/v1/notifications/log/retention")).toEqual({
        days: 90,
        max_events: 5000,
      }),
    );
  });

  it("says so when nothing fired", async () => {
    setup({ "GET /api/v1/notifications/log": { ...logPage, events: [] } });
    expect(
      await screen.findByText(
        "Nothing has fired yet. Events show up here as they happen.",
      ),
    ).toBeTruthy();
  });
});

describe("Quota alerts", () => {
  it("offers the Server quota event to a channel", async () => {
    setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Configure Discord main" }),
    );
    const dlg = await screen.findByRole("dialog", {
      name: "Edit Discord channel",
    });
    expect(
      within(dlg).getByRole("checkbox", { name: "Server quota" }),
    ).toBeTruthy();
  });

  it("shows the thresholds and changes them", async () => {
    const api = setup({
      "PUT /api/v1/notifications/quota-alerts": ({
        init,
      }: {
        init?: RequestInit;
      }) => JSON.parse(String(init?.body)),
    });
    const field = (await screen.findByLabelText(
      "Alert percentages",
    )) as HTMLInputElement;
    expect(field.value).toBe("75, 90, 100");
    const save = screen.getByRole("button", { name: "Save" });
    expect((save as HTMLButtonElement).disabled).toBe(true);
    await userEvent.clear(field);
    await userEvent.type(field, "100, 50 ,80");
    await userEvent.click(save);
    await waitFor(() =>
      expect(body(api, "PUT", "/api/v1/notifications/quota-alerts")).toEqual({
        enabled: true,
        thresholds: [50, 80, 100],
      }),
    );
    expect(field.value).toBe("50, 80, 100");
    expect(
      await screen.findByText("Quota alert percentages saved."),
    ).toBeTruthy();
  });

  it("refuses a percentage outside 1 to 100", async () => {
    setup();
    const field = await screen.findByLabelText("Alert percentages");
    await userEvent.clear(field);
    await userEvent.type(field, "75, 120");
    expect(
      await screen.findByText("Enter whole percentages from 1 to 100"),
    ).toBeTruthy();
    expect(
      (screen.getByRole("button", { name: "Save" }) as HTMLButtonElement)
        .disabled,
    ).toBe(true);
  });

  it("turns the alerts off and on again", async () => {
    const api = setup({
      "PUT /api/v1/notifications/quota-alerts": ({
        init,
      }: {
        init?: RequestInit;
      }) => JSON.parse(String(init?.body)),
    });
    const sw = await screen.findByRole("switch", {
      name: "Quota alerts enabled",
    });
    await userEvent.click(sw);
    await waitFor(() =>
      expect(body(api, "PUT", "/api/v1/notifications/quota-alerts")).toEqual({
        enabled: false,
        thresholds: [75, 90, 100],
      }),
    );
    expect(await screen.findByText("Quota alerts are off.")).toBeTruthy();
    expect(
      (screen.getByLabelText("Alert percentages") as HTMLInputElement).disabled,
    ).toBe(true);
  });
});
