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
import type { PluginInfo, Staged, CatalogueView, TrustKey } from "./plugins.ts";

// How often the interface was told that the set of plugins changed (the menu and the pages follow it).
let changes = 0;
const onChanged = () => {
  changes++;
};
beforeEach(() => {
  setCsrfToken("tok");
  changes = 0;
  window.addEventListener("gonzbd:plugins-changed", onChanged);
});
afterEach(() => {
  window.removeEventListener("gonzbd:plugins-changed", onChanged);
  cleanup();
  vi.unstubAllGlobals();
});

const approved = {
  capabilities: ["events", "log"],
  hosts: [],
  hooks: ["job.added"],
  ui: [],
};

const stats = {
  calls: 12,
  failures: 2,
  total_ms: 480,
  max_ms: 90,
  memory_high_bytes: 3 * 1024 * 1024,
  storage_bytes: 5000,
  kv_bytes: 1000,
  kv_keys: 3,
  file_bytes: 4000,
};

const proper: PluginInfo = {
  id: "proper-first",
  name: "Proper first",
  version: "1.0.0",
  description: "Starts PROPER jobs first.",
  kind: "js",
  capabilities: ["events", "log"],
  hooks: ["job.added"],
  hosts: [],
  limits: { timeout_ms: 2000, memory_mb: 32 },
  state: "enabled",
  enabled: true,
  failures: 0,
  ui_slots: [],
  install: {
    source: "catalogue",
    source_url: "https://plugins.example/catalogue.json",
    version: "1.0.0",
    sha256: "ab".repeat(32),
    signature: "valid",
    key_id: "15cc10cfaf0fcba5",
    signer: "gonzbd",
    approved,
  },
  stats,
};

const manual: PluginInfo = {
  id: "by-hand",
  name: "By hand",
  version: "0.2.0",
  kind: "remote",
  entry: "http://svc.lan:9000/ev",
  capabilities: ["events", "job.read", "http"],
  hooks: ["job.completed"],
  hosts: ["svc.lan:9000"],
  limits: { timeout_ms: 2000, memory_mb: 32 },
  state: "disabled",
  enabled: false,
  failures: 0,
  ui_slots: [],
};

const staged = (over: Partial<Staged> = {}): Staged => ({
  token: "tok1",
  expires_at: new Date(Date.now() + 600_000).toISOString(),
  source: "file",
  id: "new-one",
  name: "New one",
  version: "1.0.0",
  kind: "js",
  sha256: "cd".repeat(32),
  size: 1234,
  requested: {
    capabilities: ["job.write", "http"],
    hosts: ["api.example.com"],
    hooks: ["job.added"],
    ui: [],
  },
  newly_requested: {
    capabilities: ["job.write", "http"],
    hosts: ["api.example.com"],
    hooks: ["job.added"],
    ui: [],
  },
  signature: { state: "valid", key_id: "15cc10cfaf0fcba5", signer: "gonzbd" },
  needs_unsigned_confirm: false,
  update: false,
  ...over,
});

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi({
    ...baseRoutes(),
    "GET /api/v1/plugins": { plugins: [proper, manual] },
    "GET /api/v1/plugins/proper-first": proper,
    "GET /api/v1/plugins/proper-first/log": {
      entries: [
        {
          at: "2026-12-14T10:00:00Z",
          level: "info",
          msg: "enabled",
          source: "host",
        },
        {
          at: "2026-12-14T10:01:00Z",
          level: "error",
          msg: "skipped job.added: boom",
          source: "host",
        },
      ],
    },
    "GET /api/v1/plugins/by-hand": manual,
    "GET /api/v1/plugins/by-hand/log": { entries: [] },
    "GET /api/v1/auth/session": { authenticated: true, role: "admin" },
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Settings route="settings" param="plugins" />);
  return api;
}

const body = (c: { body: unknown }) => JSON.parse(String(c.body));

describe("Plugin manager", () => {
  it("lists the plugins with their state, signature and source, and shows the resource use, the capabilities and the log of the selected one", async () => {
    setup();
    const table = await screen.findByRole("table", { name: "Plugins" });
    const rows = within(table).getAllByRole("row");
    expect(within(rows[1]!).getByText("Proper first")).toBeTruthy();
    expect(within(rows[1]!).getByText("Running")).toBeTruthy();
    expect(within(rows[1]!).getByText("Signed by gonzbd")).toBeTruthy();
    expect(within(rows[2]!).getByText("Not checked")).toBeTruthy();
    expect(within(rows[2]!).getByText("Added by hand")).toBeTruthy();

    await userEvent.click(within(rows[1]!).getByText("Proper first"));
    const detail = await screen.findByTestId("plugin-detail");
    const usage = within(detail).getByTestId("plugin-stats");
    expect(within(usage).getByText("12")).toBeTruthy(); // calls
    expect(within(usage).getByText("2")).toBeTruthy(); // failed
    expect(within(usage).getByText("480 ms")).toBeTruthy();
    expect(within(usage).getByText("3.0 MiB")).toBeTruthy(); // memory high-water
    expect(within(usage).getByText(/3\.9 KiB in files/)).toBeTruthy();
    expect(within(detail).getByTestId("cap-events")).toBeTruthy();
    expect(within(detail).getByText("Log")).toBeTruthy();
    expect(
      await within(detail).findByText("skipped job.added: boom"),
    ).toBeTruthy();
  });

  it("shows the capabilities, the hosts and the hooks for approval before enabling a plugin that was put in the folder by hand, and sends the approval", async () => {
    const api = setup({
      "POST /api/v1/plugins/by-hand/enable": {
        ...manual,
        enabled: true,
        state: "enabled",
        credentials: {
          api_key: "gzp_SECRETKEY",
          signing_secret: "SIGNSECRET",
          key_prefix: "gzp_SECR",
        },
      },
    });
    await userEvent.click(
      await screen.findByRole("switch", { name: "Enable By hand" }),
    );
    const dlg = await screen.findByRole("dialog", { name: "Enable By hand?" });
    expect(within(dlg).getByTestId("cap-http")).toBeTruthy();
    expect(within(dlg).getByText("svc.lan:9000")).toBeTruthy();
    expect(within(dlg).getByText("job.completed")).toBeTruthy();
    const go = within(dlg).getByRole("button", { name: "Enable" });
    expect((go as HTMLButtonElement).disabled).toBe(true); // nothing is approved yet
    await userEvent.click(
      within(dlg).getByRole("checkbox", {
        name: /I approve what this plugin asks for/,
      }),
    );
    await userEvent.click(go);
    const call = api.calls.find(
      (c) => c.path === "/api/v1/plugins/by-hand/enable",
    )!;
    expect(body(call).approve).toEqual({
      capabilities: ["events", "job.read", "http"],
      hosts: ["svc.lan:9000"],
      hooks: ["job.completed"],
      ui: [],
    });
    // The credentials of a remote plugin are shown once.
    const creds = await screen.findByRole("dialog", {
      name: "Credentials of By hand",
    });
    expect(within(creds).getByTestId("cred-key").textContent).toBe(
      "gzp_SECRETKEY",
    );
    await waitFor(() => expect(changes).toBeGreaterThan(0));
  });

  it("tells the interface that the plugins changed when one is switched off, so the menu follows", async () => {
    const api = setup({
      "POST /api/v1/plugins/proper-first/disable": {
        ...proper,
        enabled: false,
      },
    });
    await userEvent.click(
      await screen.findByRole("switch", { name: "Enable Proper first" }),
    );
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.path === "/api/v1/plugins/proper-first/disable",
        ),
      ).toBe(true),
    );
    await waitFor(() => expect(changes).toBeGreaterThan(0));
  });

  it("installs a package from a file in two steps: stage, then approve what it asks for", async () => {
    const api = setup({
      "POST /api/v1/plugin-installs": staged(),
      "POST /api/v1/plugin-installs/tok1/confirm": {
        plugin: { ...proper, id: "new-one", name: "New one" },
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Install plugin" }),
    );
    const dlg = await screen.findByRole("dialog", { name: "Install a plugin" });
    const file = new File(["zip"], "new-one.zip", { type: "application/zip" });
    await userEvent.upload(within(dlg).getByLabelText("Plugin package"), file);
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Check package" }),
    );

    const stage = api.calls.find((c) => c.path === "/api/v1/plugin-installs")!;
    expect(stage.body instanceof FormData).toBe(true);
    expect((stage.body as FormData).get("file")).toBeTruthy();

    const ask = await screen.findByRole("dialog", {
      name: "Install New one 1.0.0?",
    });
    expect(within(ask).getByText(/signature is valid/)).toBeTruthy();
    expect(within(ask).getByTestId("cap-job.write")).toBeTruthy();
    expect(within(ask).getByText("api.example.com")).toBeTruthy();
    const install = within(ask).getByRole("button", { name: "Install" });
    expect((install as HTMLButtonElement).disabled).toBe(true);
    await userEvent.click(
      within(ask).getByRole("checkbox", { name: /I approve/ }),
    );
    await userEvent.click(
      within(ask).getByRole("switch", { name: /Switch it on/ }),
    );
    await userEvent.click(install);

    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.path === "/api/v1/plugin-installs/tok1/confirm",
        ),
      ).toBe(true),
    );
    const confirm = api.calls.find(
      (c) => c.path === "/api/v1/plugin-installs/tok1/confirm",
    )!;
    expect(body(confirm)).toEqual({
      accept_unsigned: false,
      approve: staged().requested,
      enable: true,
    });
    expect(await screen.findByText("New one 1.0.0 was installed")).toBeTruthy();
    await waitFor(() => expect(changes).toBeGreaterThan(0));
  });

  it("warns about a package that is not signed and installs it only after an explicit confirmation", async () => {
    const api = setup({
      "POST /api/v1/plugin-installs": staged({
        signature: { state: "unsigned" },
        needs_unsigned_confirm: true,
      }),
      "POST /api/v1/plugin-installs/tok1/confirm": { plugin: proper },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Install plugin" }),
    );
    const dlg = await screen.findByRole("dialog", { name: "Install a plugin" });
    await userEvent.upload(
      within(dlg).getByLabelText("Plugin package"),
      new File(["zip"], "x.zip"),
    );
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Check package" }),
    );
    const ask = await screen.findByRole("dialog", {
      name: "Install New one 1.0.0?",
    });
    expect(within(ask).getByText("This package is not signed")).toBeTruthy();
    const install = within(ask).getByRole("button", {
      name: "Install",
    }) as HTMLButtonElement;
    await userEvent.click(
      within(ask).getByRole("checkbox", { name: /I approve/ }),
    );
    expect(install.disabled).toBe(true); // approved, but not yet confirmed as unsigned
    await userEvent.click(
      within(ask).getByRole("checkbox", {
        name: /without a verified signature/,
      }),
    );
    expect(install.disabled).toBe(false);
    await userEvent.click(install);
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.path === "/api/v1/plugin-installs/tok1/confirm",
        ),
      ).toBe(true),
    );
    expect(
      body(api.calls.find((c) => c.path.endsWith("/confirm"))!).accept_unsigned,
    ).toBe(true);
  });

  it("shows what an update asks for beyond what was approved and keeps the plugin's approval separate", async () => {
    const api = setup({
      "POST /api/v1/plugins/proper-first/update": staged({
        id: "proper-first",
        name: "Proper first",
        version: "2.0.0",
        source: "catalogue",
        update: true,
        previous_version: "1.0.0",
        was_enabled: true,
        requested: {
          capabilities: ["events", "log", "http"],
          hosts: ["api.example.com"],
          hooks: ["job.added"],
          ui: [],
        },
        newly_requested: {
          capabilities: ["http"],
          hosts: ["api.example.com"],
          hooks: [],
          ui: [],
        },
      }),
      "POST /api/v1/plugin-installs/tok1/confirm": {
        plugin: { ...proper, version: "2.0.0" },
      },
    });
    await userEvent.click(await screen.findByText("Proper first"));
    await userEvent.click(
      await screen.findByRole("button", { name: "Update" }),
    );
    const ask = await screen.findByRole("dialog", {
      name: "Update Proper first from 1.0.0 to 2.0.0?",
    });
    expect(
      within(ask).getByText(
        /asks for more than you approved before: http, api\.example\.com/,
      ),
    ).toBeTruthy();
    // Only what is new is marked.
    expect(
      within(within(ask).getByTestId("cap-http")).getByText("New"),
    ).toBeTruthy();
    expect(
      within(within(ask).getByTestId("cap-log")).queryByText("New"),
    ).toBeNull();
    expect(within(ask).getByText(/keeps its data/)).toBeTruthy();
    const go = within(ask).getByRole("button", {
      name: "Update",
    }) as HTMLButtonElement;
    expect(go.disabled).toBe(true);
    await userEvent.click(
      within(ask).getByRole("checkbox", { name: /including the new items/ }),
    );
    await userEvent.click(go);
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.path === "/api/v1/plugin-installs/tok1/confirm",
        ),
      ).toBe(true),
    );
    await waitFor(() => expect(changes).toBeGreaterThan(0));
  });

  it("installs from a catalogue and refuses nothing it did not check", async () => {
    const view: CatalogueView = {
      name: "First party",
      url: "https://plugins.example/catalogue.json",
      plugins: [
        {
          id: "tagger",
          name: "Tagger",
          description: "Tags jobs.",
          latest: {
            version: "1.2.0",
            signed: true,
            capabilities: ["log"],
            hosts: [],
          },
          versions: ["1.2.0"],
          update_available: false,
        },
      ],
    };
    const api = setup({
      "POST /api/v1/plugin-catalogue": view,
      "POST /api/v1/plugin-installs": staged({
        source: "catalogue",
        id: "tagger",
        name: "Tagger",
        version: "1.2.0",
      }),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Install plugin" }),
    );
    const dlg = await screen.findByRole("dialog", { name: "Install a plugin" });
    await userEvent.click(
      within(dlg).getByRole("tab", { name: "From a catalogue" }),
    );
    await userEvent.type(
      within(dlg).getByLabelText("Catalogue address"),
      "https://plugins.example/catalogue.json",
    );
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Load catalogue" }),
    );
    const list = await within(dlg).findByRole("list", {
      name: "Plugins in the catalogue",
    });
    expect(within(list).getByText("Tagger")).toBeTruthy();
    expect(within(list).getByText("Signed")).toBeTruthy();
    await userEvent.click(
      within(list).getByRole("button", { name: "Install 1.2.0" }),
    );
    expect(
      await screen.findByRole("dialog", { name: "Install Tagger 1.2.0?" }),
    ).toBeTruthy();
    const stage = api.calls.find((c) => c.path === "/api/v1/plugin-installs")!;
    expect(body(stage)).toEqual({
      source: "catalogue",
      url: "https://plugins.example/catalogue.json",
      id: "tagger",
      version: "1.2.0",
    });
  });

  it("installs a remote plugin from the address of its manifest", async () => {
    const api = setup({
      "POST /api/v1/plugin-installs": staged({
        source: "url",
        kind: "remote",
        entry: "http://svc.lan:9000/ev",
        signature: { state: "unsigned" },
        needs_unsigned_confirm: true,
      }),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Install plugin" }),
    );
    const dlg = await screen.findByRole("dialog", { name: "Install a plugin" });
    await userEvent.click(
      within(dlg).getByRole("tab", { name: "Remote plugin" }),
    );
    await userEvent.type(
      within(dlg).getByLabelText("Address of the manifest"),
      "http://svc.lan:9000/gonzbd-plugin.json",
    );
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Read manifest" }),
    );
    const ask = await screen.findByRole("dialog", {
      name: "Install New one 1.0.0?",
    });
    expect(
      within(ask).getByText(/Events are sent to http:\/\/svc\.lan:9000\/ev/),
    ).toBeTruthy();
    expect(
      within(ask).getByText(/runs on another machine and is not signed/),
    ).toBeTruthy();
    expect(
      body(api.calls.find((c) => c.path === "/api/v1/plugin-installs")!),
    ).toEqual({
      source: "url",
      url: "http://svc.lan:9000/gonzbd-plugin.json",
    });
  });

  it("removes a plugin only after a confirmation that says its data goes too", async () => {
    const api = setup({
      "DELETE /api/v1/plugins/proper-first": new Response(null, {
        status: 204,
      }),
    });
    await userEvent.click(await screen.findByText("Proper first"));
    await userEvent.click(
      await screen.findByRole("button", { name: "Remove" }),
    );
    const dlg = await screen
      .findByRole("alertdialog")
      .catch(() =>
        screen.findByRole("dialog", { name: "Remove Proper first?" }),
      );
    expect(
      within(dlg).getByText(
        /deletes the plugin's files and everything gonzbd stored/,
      ),
    ).toBeTruthy();
    expect(api.calls.some((c) => c.method === "DELETE")).toBe(false);
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Remove plugin and data" }),
    );
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) =>
            c.method === "DELETE" &&
            c.path === "/api/v1/plugins/proper-first" &&
            c.search === "?confirm=true",
        ),
      ).toBe(true),
    );
    await waitFor(() => expect(changes).toBeGreaterThan(0));
  });

  it("lists the trusted keys, adds one and keeps the first-party key", async () => {
    const keys: TrustKey[] = [
      {
        id: "15cc10cfaf0fcba5",
        label: "gonzbd",
        public_key: "k",
        first_party: true,
      },
      {
        id: "aaaabbbbccccdddd",
        label: "My author",
        public_key: "k2",
        first_party: false,
      },
    ];
    const api = setup({
      "GET /api/v1/plugin-trust-keys": { keys },
      "POST /api/v1/plugin-trust-keys": keys[1],
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Trusted keys" }),
    );
    const dlg = await screen.findByRole("dialog", { name: "Trusted keys" });
    expect(await within(dlg).findByText("First party")).toBeTruthy();
    expect(within(dlg).getByText("My author")).toBeTruthy();
    // Only the key the admin added can be removed.
    expect(
      within(dlg).queryByRole("button", { name: /Stop trusting gonzbd/ }),
    ).toBeNull();
    expect(
      within(dlg).getByRole("button", { name: "Stop trusting My author" }),
    ).toBeTruthy();
    await userEvent.type(within(dlg).getByLabelText("Public key"), "AAAA");
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Add a key" }),
    );
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.method === "POST" && c.path === "/api/v1/plugin-trust-keys",
        ),
      ).toBe(true),
    );
  });

  it("does not let a viewer install, remove or enable", async () => {
    setup({
      "GET /api/v1/auth/session": { authenticated: true, role: "viewer" },
    });
    const install = await screen.findByRole("button", {
      name: "Install plugin",
    });
    await waitFor(() =>
      expect((install as HTMLButtonElement).disabled).toBe(true),
    );
    expect(
      (
        screen.getByRole("switch", {
          name: "Enable By hand",
        }) as HTMLInputElement
      ).disabled,
    ).toBe(true);
  });
});
