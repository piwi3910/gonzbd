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
import { baseRoutes } from "./testFixtures.ts";
import {
  localizeField,
  mqttActionLabel,
  rulesSummary,
  type IntegrationApp,
} from "./thirdparty.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const at = (h: number, m: number) => new Date(2026, 11, 12, h, m).toISOString();

const yesNo = [
  { value: "yes", label: "Yes" },
  { value: "no", label: "No" },
];

const mqtt: IntegrationApp = {
  kind: "mqtt",
  label: "MQTT",
  group: "Home automation",
  summary: "Publishes the state to an MQTT broker",
  fields: [
    {
      name: "url",
      label: "Broker address",
      type: "broker",
      required: true,
      placeholder: "mqtt://broker.local:1883",
    },
    { name: "username", label: "Username", type: "text" },
    {
      name: "password",
      label: "Password",
      type: "secret",
      secret: true,
    },
    { name: "client_id", label: "Client ID", type: "text", default: "gonzbd" },
    {
      name: "base_topic",
      label: "Base topic",
      type: "text",
      default: "gonzbd",
    },
    {
      name: "discovery",
      label: "Home Assistant discovery",
      type: "select",
      default: "yes",
      options: yesNo,
    },
    {
      name: "interval",
      label: "Publish every",
      type: "select",
      default: "5",
      options: [
        { value: "5", label: "5 seconds" },
        { value: "10", label: "10 seconds" },
      ],
    },
    { name: "tls_ca_file", label: "CA certificate file", type: "path" },
  ],
  actions: [],
};

const triggers = [{ key: "job.completed", label: "Job completed" }];

const integrations = [
  {
    id: "mq",
    kind: "mqtt",
    name: "Home broker",
    enabled: true,
    fields: { url: "mqtt://broker.lan:1883", password: "********" },
    categories: [],
    rules: [],
    last: { at: at(14, 44), status: "ok", ok: true },
  },
];

const runs = [
  {
    id: 2,
    integration_id: "mq",
    integration_name: "Home broker",
    kind: "mqtt",
    trigger: "command",
    action: "limit",
    at: at(14, 50),
    attempt: 1,
    status: "failed",
    duration_ms: 0,
    target: "broker.lan:1883",
    request: "abc",
    error: "the speed limit must be a whole number",
  },
  {
    id: 1,
    integration_id: "mq",
    integration_name: "Home broker",
    kind: "mqtt",
    trigger: "connection",
    action: "connected",
    at: at(14, 44),
    attempt: 1,
    status: "ok",
    duration_ms: 0,
    target: "broker.lan:1883",
  },
];

function setup(list = integrations) {
  const api = mockApi({
    ...baseRoutes(),
    "GET /api/v1/integrations": { integrations: list, apps: [mqtt], triggers },
    "GET /api/v1/integrations/secrets": { secrets: [] },
    "GET /api/v1/integrations/runs": {
      runs,
      integrations: [{ id: "mq", name: "Home broker", kind: "mqtt" }],
    },
    "POST /api/v1/integrations": { id: "new" },
    "POST /api/v1/integrations/test": {
      ok: true,
      read: true,
      info: "broker.lan:1883",
      run: { id: 3, status: "ok", duration_ms: 12 },
    },
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Settings route="settings" param="webhooks" />);
  return api;
}

describe("MQTT integration", () => {
  it("is listed with the connection state, not rules", async () => {
    setup();
    const table = await screen.findByRole("table", { name: "Integrations" });
    const row = within(table).getAllByRole("row")[1]!;
    expect(within(row).getByText("Home broker")).toBeTruthy();
    expect(within(row).getByText("MQTT")).toBeTruthy();
    expect(within(row).getByText("mqtt://broker.lan:1883")).toBeTruthy();
    expect(
      within(row).getByText("Publishes the state, takes commands"),
    ).toBeTruthy();
    expect(within(row).getByText(/^Connected /)).toBeTruthy();
    expect(rulesSummary(mqtt, [])).toBe("Publishes the state, takes commands");
  });

  it("shows connection changes and commands in the history, in words", async () => {
    setup();
    const table = await screen.findByRole("table", { name: /history|runs/i });
    expect(within(table).getByText("Connection")).toBeTruthy();
    expect(within(table).getByText("Command")).toBeTruthy();
    expect(within(table).getByText("Speed limit (KiB/s)")).toBeTruthy();
    // A connection or a command cannot be run again.
    expect(screen.queryByRole("button", { name: /Run .* again/ })).toBeNull();
    expect(mqttActionLabel("pause")).toBe("Pause (button)");
  });

  it("adds a connection: a broker address, sealed password, no rules or categories", async () => {
    const user = userEvent.setup();
    const api = setup([]);
    await user.click(
      await screen.findByRole("button", { name: "Add integration" }),
    );
    const dlg = await screen.findByRole("dialog", {
      name: "Add an integration",
    });
    await user.click(within(dlg).getByRole("button", { name: /MQTT/ }));

    expect(screen.queryByLabelText(/Categories/)).toBeNull();
    expect(screen.queryByRole("button", { name: "Add a trigger" })).toBeNull();
    expect(screen.getByText(/keeps one connection to the broker/)).toBeTruthy();
    // The labels come from the catalogue, so the form is not left in English in another language.
    expect(screen.getByLabelText("Discovery messages")).toBeTruthy();
    expect(
      (screen.getByLabelText("Base topic") as HTMLInputElement).value,
    ).toBe("gonzbd");

    await user.type(
      screen.getByLabelText("Broker address"),
      "mqtts://broker.lan",
    );
    await user.type(screen.getByLabelText("Password"), "s3cret");
    await user.click(screen.getByRole("button", { name: "Test connection" }));
    expect(await screen.findByText("Connected · broker.lan:1883")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.method === "POST" && c.path === "/api/v1/integrations",
        ),
      ).toBe(true),
    );
    const body = JSON.parse(
      String(
        api.calls.filter(
          (c) => c.method === "POST" && c.path === "/api/v1/integrations",
        )[0]!.body,
      ),
    );
    expect(body).toMatchObject({
      kind: "mqtt",
      enabled: true,
      fields: {
        url: "mqtts://broker.lan",
        password: "s3cret",
        client_id: "gonzbd",
        base_topic: "gonzbd",
        discovery: "yes",
        interval: "5",
      },
      rules: [],
    });
  });

  it("translates the schema's texts", () => {
    const f = localizeField("mqtt", mqtt.fields[6]!);
    expect(f.label).toBe("Publish every");
    expect(f.options?.map((o) => o.label)).toEqual(["5 seconds", "10 seconds"]);
    // Another app's field is left as the server sent it.
    expect(localizeField("sonarr", mqtt.fields[0]!)).toBe(mqtt.fields[0]);
  });
});
