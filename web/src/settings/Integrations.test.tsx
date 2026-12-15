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
import { rulesSummary, type IntegrationApp } from "./thirdparty.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const at = (h: number, m: number) => new Date(2026, 11, 12, h, m).toISOString();

const arrFields = [
  {
    name: "url",
    label: "Sonarr address",
    type: "url",
    required: true,
    placeholder: "http://sonarr.local:8989",
  },
  {
    name: "api_key",
    label: "API key",
    type: "secret",
    secret: true,
    required: true,
  },
  { name: "path_from", label: "gonzbd's path", type: "path" },
  { name: "path_to", label: "The app's path", type: "text" },
];

const apps: IntegrationApp[] = [
  {
    kind: "homeassistant",
    label: "Home Assistant",
    group: "Home automation",
    summary: "Triggers an automation with the job's details",
    fields: [{ name: "url", label: "Home Assistant address", type: "url" }],
    actions: [
      {
        key: "webhook",
        label: "Trigger a webhook",
        triggers: ["job.completed", "job.failed"],
        call: "POST /api/webhook/{webhook_id}",
      },
    ],
  },
  {
    kind: "plex",
    label: "Plex",
    group: "Media servers",
    summary: "Scans the Plex library for new files",
    fields: [],
    actions: [
      {
        key: "refresh",
        label: "Scan the library",
        triggers: ["job.completed"],
        call: "GET /library/sections/{section|all}/refresh",
      },
    ],
  },
  {
    kind: "sonarr",
    label: "Sonarr",
    group: "*arr apps",
    summary: "Imports finished downloads of shows",
    status_call: "GET /api/v3/system/status",
    docs: "https://sonarr.tv/docs/api/",
    fields: arrFields as IntegrationApp["fields"],
    actions: [
      {
        key: "rescan",
        label: "Scan the finished download",
        help: "Hands the folder over.",
        triggers: ["job.completed"],
        call: "POST /api/v3/command {name: DownloadedEpisodesScan, path}",
      },
      {
        key: "refresh",
        label: "Refresh monitored downloads",
        triggers: ["job.completed", "job.failed", "queue.finished"],
        call: "POST /api/v3/command {name: RefreshMonitoredDownloads}",
      },
    ],
  },
  {
    kind: "custom",
    label: "Custom webhook",
    group: "Custom",
    summary: "Calls any URL",
    fields: [],
    actions: [
      {
        key: "request",
        label: "Send the request",
        triggers: ["job.completed", "job.failed"],
        call: "the URL, method, headers and body you set",
      },
    ],
  },
];

const triggers = [
  { key: "job.added", label: "Job added" },
  { key: "job.completed", label: "Job completed" },
  { key: "job.failed", label: "Job failed" },
  { key: "queue.finished", label: "Queue finished" },
  { key: "disk.low", label: "Disk low" },
  { key: "server.down", label: "Server down" },
];

const integrations = [
  {
    id: "sn",
    kind: "sonarr",
    name: "Sonarr shows",
    enabled: true,
    fields: { url: "http://sonarr.lan:8989", api_key: "********" },
    categories: ["tv"],
    rules: [{ trigger: "job.completed", action: "rescan" }],
    last: { at: at(14, 44), status: "ok", ok: true, code: 201 },
  },
  {
    id: "wh",
    kind: "custom",
    name: "Node-RED",
    enabled: true,
    fields: {},
    custom: {
      url: "https://nr.lan/hook",
      method: "POST",
      headers: { "X-Token": "{{secret:tok}}" },
      payload_template: "",
      signing_secret: "********",
    },
    categories: [],
    rules: [
      { trigger: "job.completed", action: "request" },
      { trigger: "job.failed", action: "request" },
    ],
    last: { at: at(15, 6), status: "retrying", ok: false, code: 500 },
  },
];

const runs = [
  {
    id: 2,
    integration_id: "wh",
    integration_name: "Node-RED",
    kind: "custom",
    trigger: "job.failed",
    action: "request",
    at: at(15, 6),
    attempt: 1,
    status: "failed",
    duration_ms: 12,
    http_method: "POST",
    target: "nr.lan/hook",
    signed: true,
    request: '{"event":"job.failed"}',
    response_code: 502,
    response_body: "bad gateway",
    error: "the app answered 502 Bad Gateway",
    job_name: "Cosmos.Laundromat",
  },
  {
    id: 1,
    integration_id: "sn",
    integration_name: "Sonarr shows",
    kind: "sonarr",
    trigger: "job.completed",
    action: "rescan",
    at: at(14, 44),
    attempt: 1,
    status: "ok",
    duration_ms: 41,
    http_method: "POST",
    target: "sonarr.lan/api/v3/command",
    response_code: 201,
    job_name: "Show.S01E01",
  },
];

function routes(extra: Record<string, unknown> = {}) {
  return {
    ...baseRoutes(),
    "GET /api/v1/integrations": { integrations, apps, triggers },
    "GET /api/v1/integrations/secrets": {
      secrets: [{ name: "tok", updated_at: at(9, 0), used_by: 1 }],
    },
    "GET /api/v1/integrations/runs": {
      runs,
      integrations: [
        { id: "sn", name: "Sonarr shows", kind: "sonarr" },
        { id: "wh", name: "Node-RED", kind: "custom" },
      ],
    },
    "POST /api/v1/integrations/preview": {
      payload: '{"event":"job.completed"}',
    },
    ...extra,
  };
}

function setup(extra: Record<string, unknown> = {}, pane = "webhooks") {
  const api = mockApi(routes(extra));
  vi.stubGlobal("fetch", api.fetch);
  render(<Settings route="settings" param={pane} />);
  return api;
}

const sent = (
  api: ReturnType<typeof mockApi>,
  method: string,
  path: string,
) => {
  const c = api.calls.filter((x) => x.method === method && x.path === path);
  return c.length ? JSON.parse(String(c[c.length - 1]!.body)) : undefined;
};

describe("3rd-party integrations", () => {
  it("replaces Webhooks in the navigation and opens on the old pane id", async () => {
    setup();
    expect(
      await screen.findByRole("heading", { name: "3rd-party integrations" }),
    ).toBeTruthy();
    expect(
      screen.getAllByRole("button", { name: /3rd-party integrations/ }).length,
    ).toBeGreaterThan(0);
    expect(screen.queryByRole("button", { name: /^Webhooks$/ })).toBeNull();
  });

  it("lists each integration with its app, what it does and the last run", async () => {
    setup();
    const table = await screen.findByRole("table", { name: "Integrations" });
    const rows = within(table).getAllByRole("row");
    expect(within(rows[1]!).getByText("Sonarr shows")).toBeTruthy();
    expect(within(rows[1]!).getByText("Sonarr")).toBeTruthy();
    expect(
      within(rows[1]!).getByText(
        /Scan the finished download when job completed: tv/,
      ),
    ).toBeTruthy();
    // An existing webhook is a custom integration, unchanged.
    expect(within(rows[2]!).getByText("Node-RED")).toBeTruthy();
    expect(within(rows[2]!).getByText("Custom webhook")).toBeTruthy();
    expect(within(rows[2]!).getByText("https://nr.lan/hook")).toBeTruthy();
    expect(within(rows[2]!).getByText(/retrying/)).toBeTruthy();
  });

  it("summarises the rules of an app", () => {
    expect(rulesSummary(apps[2]!, integrations[0]!.rules)).toBe(
      "Scan the finished download when job completed",
    );
    expect(rulesSummary(apps[2]!, [])).toBe("No triggers");
  });

  it("offers the apps grouped, with a line each, and adds one with its fields and rules", async () => {
    const user = userEvent.setup();
    const api = setup({
      "POST /api/v1/integrations": { id: "new" },
    });
    await user.click(
      await screen.findByRole("button", { name: "Add integration" }),
    );
    const dlg = await screen.findByRole("dialog", {
      name: "Add an integration",
    });
    for (const g of ["Media servers", "*arr apps", "Home automation", "Custom"])
      expect(within(dlg).getByRole("region", { name: g })).toBeTruthy();
    expect(
      within(dlg).getByText("Imports finished downloads of shows"),
    ).toBeTruthy();
    await user.click(within(dlg).getByRole("button", { name: /Sonarr/ }));

    await user.type(
      await screen.findByLabelText("Sonarr address"),
      "http://sonarr.lan:8989",
    );
    await user.type(screen.getByLabelText("API key"), "the-key");
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(sent(api, "POST", "/api/v1/integrations")).toBeDefined(),
    );
    expect(sent(api, "POST", "/api/v1/integrations")).toMatchObject({
      kind: "sonarr",
      name: "Sonarr",
      enabled: true,
      fields: { url: "http://sonarr.lan:8989", api_key: "the-key" },
      rules: [{ trigger: "job.completed", action: "rescan" }],
    });
  });

  it("edits a rule's action and trigger, shows the exact call and keeps a stored key masked", async () => {
    const user = userEvent.setup();
    const api = setup({ "PUT /api/v1/integrations/sn": { id: "sn" } });
    await user.click(
      await screen.findByRole("button", { name: "Edit Sonarr shows" }),
    );
    expect(
      ((await screen.findByLabelText("API key")) as HTMLInputElement).value,
    ).toBe("********");
    expect(
      screen.getByText(
        /POST \/api\/v3\/command \{name: DownloadedEpisodesScan, path\}/,
      ),
    ).toBeTruthy();
    await user.selectOptions(screen.getByLabelText("Action 1"), "refresh");
    await user.selectOptions(screen.getByLabelText("Trigger 1"), "job.failed");
    await user.click(screen.getByRole("button", { name: "Add a trigger" }));
    expect(screen.getByLabelText("Action 2")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Remove rule 2" }));
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(sent(api, "PUT", "/api/v1/integrations/sn")).toBeDefined(),
    );
    expect(sent(api, "PUT", "/api/v1/integrations/sn")).toMatchObject({
      fields: { api_key: "********" },
      categories: ["tv"],
      rules: [{ trigger: "job.failed", action: "refresh" }],
    });
  });

  it("tests the connection from the form and shows what the app said", async () => {
    const user = userEvent.setup();
    const api = setup({
      "POST /api/v1/integrations/test": {
        ok: true,
        read: true,
        info: "Sonarr 4.0.9",
        run: { ...runs[1], trigger: "test", action: "status" },
      },
    });
    await user.click(
      await screen.findByRole("button", { name: "Edit Sonarr shows" }),
    );
    await user.click(
      await screen.findByRole("button", { name: "Test connection" }),
    );
    expect(await screen.findByText("Connected · Sonarr 4.0.9")).toBeTruthy();
    expect(sent(api, "POST", "/api/v1/integrations/test")).toMatchObject({
      id: "sn",
      kind: "sonarr",
    });
  });

  it("tests from the list and reports a refusal", async () => {
    const user = userEvent.setup();
    setup({
      "POST /api/v1/integrations/wh/test": {
        ok: false,
        read: false,
        run: { ...runs[0], error: "the app answered 401 Unauthorized" },
      },
    });
    await user.click(
      await screen.findByRole("button", { name: "Test Node-RED" }),
    );
    expect(await screen.findByText("Test of Node-RED failed")).toBeTruthy();
  });

  it("switches an integration off without sending its id, result or a changed secret", async () => {
    const user = userEvent.setup();
    const api = setup({ "PUT /api/v1/integrations/sn": { id: "sn" } });
    await user.click(
      await screen.findByRole("switch", { name: "Enable Sonarr shows" }),
    );
    await waitFor(() =>
      expect(sent(api, "PUT", "/api/v1/integrations/sn")).toBeDefined(),
    );
    const body = sent(api, "PUT", "/api/v1/integrations/sn");
    expect(body.enabled).toBe(false);
    expect(body.last).toBeUndefined();
    expect(body.id).toBeUndefined();
    expect(body.fields.api_key).toBe("********");
  });

  it("edits a custom webhook as before: headers parsed, secret masked", async () => {
    const user = userEvent.setup();
    const api = setup({ "PUT /api/v1/integrations/wh": { id: "wh" } });
    await user.click(
      await screen.findByRole("button", { name: "Edit Node-RED" }),
    );
    expect(
      ((await screen.findByLabelText("URL")) as HTMLInputElement).value,
    ).toBe("https://nr.lan/hook");
    expect(
      (
        screen.getByLabelText(
          "Signing secret (HMAC-SHA256)",
        ) as HTMLInputElement
      ).value,
    ).toBe("********");
    expect((screen.getByLabelText("Headers") as HTMLInputElement).value).toBe(
      "X-Token: {{secret:tok}}",
    );
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(sent(api, "PUT", "/api/v1/integrations/wh")).toBeDefined(),
    );
    expect(sent(api, "PUT", "/api/v1/integrations/wh")).toMatchObject({
      kind: "custom",
      custom: {
        url: "https://nr.lan/hook",
        headers: { "X-Token": "{{secret:tok}}" },
        signing_secret: "********",
      },
      rules: [
        { trigger: "job.completed", action: "request" },
        { trigger: "job.failed", action: "request" },
      ],
    });
  });

  it("shows the field the server refuses", async () => {
    const user = userEvent.setup();
    setup({
      "POST /api/v1/integrations": () =>
        new Response(
          JSON.stringify({
            title: "invalid integration",
            detail: "API key is required",
            field: "fields.api_key",
          }),
          { status: 400 },
        ),
    });
    await user.click(
      await screen.findByRole("button", { name: "Add integration" }),
    );
    await user.click(
      within(
        await screen.findByRole("dialog", { name: "Add an integration" }),
      ).getByRole("button", { name: /Sonarr/ }),
    );
    await user.click(await screen.findByRole("button", { name: "Save" }));
    expect(await screen.findByText("API key is required")).toBeTruthy();
  });
});

describe("Delivery history", () => {
  it("lists every run with the app, trigger, action, request and result", async () => {
    setup();
    const table = await screen.findByRole("table", {
      name: "Integration runs",
    });
    const rows = within(table).getAllByRole("row");
    expect(rows).toHaveLength(3);
    expect(within(rows[1]!).getByText("Node-RED")).toBeTruthy();
    expect(within(rows[1]!).getByText("Custom webhook")).toBeTruthy();
    expect(within(rows[1]!).getByText("Job failed")).toBeTruthy();
    expect(within(rows[1]!).getByText("POST nr.lan/hook")).toBeTruthy();
    expect(within(rows[1]!).getByText("signed")).toBeTruthy();
    expect(within(rows[2]!).getByText("Sonarr")).toBeTruthy();
    expect(
      within(rows[2]!).getByText("Scan the finished download"),
    ).toBeTruthy();
    expect(within(rows[2]!).getByText("Show.S01E01")).toBeTruthy();
  });

  it("shows the request body and the response of a run", async () => {
    const user = userEvent.setup();
    setup();
    const buttons = await screen.findAllByRole("button", {
      name: /Details of the .* run/,
    });
    await user.click(buttons[0]!);
    expect(await screen.findByText('{"event":"job.failed"}')).toBeTruthy();
    expect(screen.getByText(/HTTP 502/)).toBeTruthy();
  });

  it("filters by integration, trigger and result on the server", async () => {
    const user = userEvent.setup();
    const api = setup();
    await screen.findByRole("table", { name: "Integration runs" });
    await user.selectOptions(screen.getByLabelText("Integration"), "wh");
    await user.selectOptions(screen.getByLabelText("Result"), "failed");
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) =>
            c.path === "/api/v1/integrations/runs" &&
            c.search.includes("integration=wh") &&
            c.search.includes("result=failed"),
        ),
      ).toBe(true),
    );
  });

  it("runs a failed run again", async () => {
    const user = userEvent.setup();
    const api = setup({
      "POST /api/v1/integrations/runs/2/rerun": { ok: true },
    });
    await user.click(
      await screen.findByRole("button", { name: "Run again for Node-RED" }),
    );
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) =>
            c.method === "POST" &&
            c.path === "/api/v1/integrations/runs/2/rerun",
        ),
      ).toBe(true),
    );
    expect(await screen.findByText("Queued to run again.")).toBeTruthy();
  });
});

// ---- Prowlarr (GONZBD-245) ----

const prowlarrApp: IntegrationApp = {
  kind: "prowlarr",
  label: "Prowlarr",
  group: "Indexers",
  summary: "Keeps gonzbd's indexers in step with Prowlarr's",
  status_call: "GET /api/v1/system/status, GET /api/v1/indexer",
  fields: [
    {
      name: "url",
      label: "Prowlarr address",
      type: "url",
      required: true,
      placeholder: "http://prowlarr:9696",
    },
    {
      name: "api_key",
      label: "API key",
      type: "secret",
      secret: true,
      required: true,
    },
    {
      name: "mode",
      label: "Mode",
      type: "select",
      default: "sync",
      options: [
        { value: "sync", label: "Sync indexers" },
        { value: "search", label: "Search through Prowlarr" },
      ],
    },
    {
      name: "sync_every",
      label: "Sync every",
      type: "select",
      default: "60",
      options: [
        { value: "15", label: "15 minutes" },
        { value: "60", label: "1 hour" },
      ],
    },
  ],
  actions: [],
};

const prowlarr = {
  id: "pr",
  kind: "prowlarr",
  name: "Prowlarr",
  enabled: true,
  fields: {
    url: "http://prowlarr:9696",
    api_key: "********",
    mode: "sync",
    sync_every: "60",
  },
  categories: [],
  rules: [],
  last: { at: at(14, 0), status: "ok", ok: true },
};

const syncState = {
  mode: "sync",
  at: at(14, 0),
  ok: true,
  last_ok_at: at(14, 0),
  added: 2,
  updated: 1,
  disabled: 0,
  unchanged: 5,
  skipped_torrent: 3,
  skipped_manual: 0,
};

function prowlarrSetup(extra: Record<string, unknown> = {}) {
  return setup({
    "GET /api/v1/integrations": {
      integrations: [prowlarr],
      apps: [...apps, prowlarrApp],
      triggers,
    },
    "GET /api/v1/integrations/pr/sync": syncState,
    ...extra,
  });
}

describe("TestProwlarrIntegration: Prowlarr among the 3rd-party integrations", () => {
  it("is offered under Indexers and adds with an address, a key and a mode, without rules", async () => {
    const user = userEvent.setup();
    const api = prowlarrSetup({
      "GET /api/v1/integrations": {
        integrations: [],
        apps: [...apps, prowlarrApp],
        triggers,
      },
      "POST /api/v1/integrations": { id: "new" },
    });
    await user.click(
      await screen.findByRole("button", { name: "Add integration" }),
    );
    const dlg = await screen.findByRole("dialog", {
      name: "Add an integration",
    });
    const group = within(dlg).getByRole("region", { name: "Indexers" });
    await user.click(within(group).getByRole("button", { name: /Prowlarr/ }));

    await user.type(
      await screen.findByLabelText("Prowlarr address"),
      "http://prowlarr:9696",
    );
    await user.type(screen.getByLabelText("API key"), "the-key");
    const mode = screen.getByLabelText("Mode") as HTMLSelectElement;
    expect(mode.value).toBe("sync");
    expect(
      within(mode)
        .getAllByRole("option")
        .map((o) => o.textContent),
    ).toEqual(["Sync indexers", "Search through Prowlarr"]);
    // No rules and no category filter: a connection, like MQTT.
    expect(screen.queryByRole("button", { name: "Add a trigger" })).toBeNull();
    await user.selectOptions(mode, "search");
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(sent(api, "POST", "/api/v1/integrations")).toBeDefined(),
    );
    expect(sent(api, "POST", "/api/v1/integrations")).toMatchObject({
      kind: "prowlarr",
      name: "Prowlarr",
      fields: {
        url: "http://prowlarr:9696",
        api_key: "the-key",
        mode: "search",
        sync_every: "60",
      },
      rules: [],
    });
  });

  it("lists it with what it does and how its last sync went, and keeps the key masked", async () => {
    const user = userEvent.setup();
    const api = prowlarrSetup({
      "PUT /api/v1/integrations/pr": { id: "pr" },
    });
    const table = await screen.findByRole("table", { name: "Integrations" });
    const row = within(table).getAllByRole("row")[1]!;
    expect(
      within(row).getByText("Keeps the indexers in step with Prowlarr"),
    ).toBeTruthy();
    expect(within(row).getByText(/OK at/)).toBeTruthy();

    await user.click(
      await screen.findByRole("button", { name: "Edit Prowlarr" }),
    );
    expect(
      ((await screen.findByLabelText("API key")) as HTMLInputElement).value,
    ).toBe("********");
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(sent(api, "PUT", "/api/v1/integrations/pr")).toBeDefined(),
    );
    expect(sent(api, "PUT", "/api/v1/integrations/pr")).toMatchObject({
      fields: { api_key: "********", mode: "sync" },
    });
  });

  it("tests by reading Prowlarr's status and indexer list and shows what it found", async () => {
    const user = userEvent.setup();
    const api = prowlarrSetup({
      "POST /api/v1/integrations/test": {
        ok: true,
        read: true,
        info: "Prowlarr 3.1.0.5799, 7 usenet indexers (2 torrent indexers skipped)",
        run: { ...runs[1], trigger: "test", action: "status" },
      },
    });
    await user.click(
      await screen.findByRole("button", { name: "Edit Prowlarr" }),
    );
    expect(
      await screen.findByText(
        /Reads Prowlarr's system status and its indexer list/,
      ),
    ).toBeTruthy();
    await user.click(
      await screen.findByRole("button", { name: "Test connection" }),
    );
    expect(
      await screen.findByText(
        "Connected · Prowlarr 3.1.0.5799, 7 usenet indexers (2 torrent indexers skipped)",
      ),
    ).toBeTruthy();
    expect(sent(api, "POST", "/api/v1/integrations/test")).toMatchObject({
      id: "pr",
      kind: "prowlarr",
    });
  });

  it("shows the last sync and runs one on Sync now", async () => {
    const user = userEvent.setup();
    const api = prowlarrSetup({
      "POST /api/v1/integrations/pr/sync": {
        ...syncState,
        at: at(14, 30),
        added: 1,
        result: { added: 1, updated: 0, disabled: 0, unchanged: 7 },
      },
    });
    await user.click(
      await screen.findByRole("button", { name: "Edit Prowlarr" }),
    );
    expect(
      await screen.findByText(
        /Last sync .*: 2 added, 1 updated, 0 switched off, 5 unchanged, 3 torrent indexers skipped/,
      ),
    ).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Sync now" }));
    expect(
      await screen.findByText(/Last sync .*: 1 added, 1 updated/),
    ).toBeTruthy();
    expect(
      api.calls.some(
        (c) => c.method === "POST" && c.path === "/api/v1/integrations/pr/sync",
      ),
    ).toBe(true);
  });

  it("says why a sync failed and that the indexers stay as they were", async () => {
    const user = userEvent.setup();
    prowlarrSetup({
      "GET /api/v1/integrations/pr/sync": {
        ...syncState,
        ok: false,
        at: at(15, 0),
        error: "Prowlarr refused the API key",
      },
    });
    await user.click(
      await screen.findByRole("button", { name: "Edit Prowlarr" }),
    );
    expect(
      await screen.findByText("Prowlarr could not be synced"),
    ).toBeTruthy();
    expect(screen.getByText(/Prowlarr refused the API key/)).toBeTruthy();
    expect(screen.getByText(/stay as the sync of .* left them/)).toBeTruthy();
  });

  it("has no Sync now in the search mode and says what that mode does", async () => {
    const user = userEvent.setup();
    prowlarrSetup({
      "GET /api/v1/integrations": {
        integrations: [
          { ...prowlarr, fields: { ...prowlarr.fields, mode: "search" } },
        ],
        apps: [...apps, prowlarrApp],
        triggers,
      },
    });
    const table = await screen.findByRole("table", { name: "Integrations" });
    expect(within(table).getByText("Searches through Prowlarr")).toBeTruthy();
    await user.click(
      await screen.findByRole("button", { name: "Edit Prowlarr" }),
    );
    expect(
      await screen.findByText(/The Search page asks Prowlarr in one request/),
    ).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Sync now" })).toBeNull();
  });
});
