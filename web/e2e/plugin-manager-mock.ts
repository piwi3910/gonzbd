// Fixtures for the Plugins pane, the plugin manager (GONZBD-199), used by
// mock.ts: a signed plugin from a catalogue that runs, one put in the folder by
// hand, an unsigned remote one that is off, the trusted keys, and the install
// steps. State is per test: mockApi calls resetPluginsMock().

interface Reply {
  body: unknown;
  status: number;
}

const ok = (body: unknown, status = 200): Reply => ({ body, status });

const minutesAgo = (m: number): string =>
  new Date(Date.now() - m * 60_000).toISOString();

const approved = {
  capabilities: ["events", "job.write", "log"],
  hosts: [],
  hooks: ["job.added"],
  ui: [],
};

const initial = () => [
  {
    id: "proper-first",
    name: "Proper and repack first",
    version: "1.2.0",
    description: "Starts jobs named PROPER or REPACK with high priority.",
    kind: "js",
    capabilities: ["events", "job.write", "log"],
    hooks: ["job.added"],
    hosts: [],
    limits: { timeout_ms: 2000, memory_mb: 32 },
    state: "enabled",
    enabled: true,
    failures: 0,
    last_call_at: minutesAgo(4),
    ui_slots: [],
    install: {
      source: "catalogue",
      source_url: "https://plugins.example/catalogue.json",
      version: "1.2.0",
      sha256: "9f".repeat(32),
      signature: "valid",
      key_id: "15cc10cfaf0fcba5",
      signer: "gonzbd",
      approved,
      installed_at: minutesAgo(3000),
      updated_at: minutesAgo(3000),
    },
  },
  {
    id: "chat-notify",
    name: "Chat notifier",
    version: "0.3.1",
    description: "Tells a chat when a job is done.",
    kind: "remote",
    entry: "https://chat-hook.lan:9443/events",
    capabilities: ["events", "job.read", "http"],
    hooks: ["job.completed", "job.failed"],
    hosts: ["chat-hook.lan:9443"],
    limits: { timeout_ms: 2000, memory_mb: 32 },
    state: "disabled",
    enabled: false,
    failures: 0,
    ui_slots: [],
    install: {
      source: "url",
      source_url: "https://chat-hook.lan:9443/gonzbd-plugin.json",
      version: "0.3.1",
      signature: "unsigned",
      approved: {
        capabilities: ["events", "job.read", "http"],
        hosts: ["chat-hook.lan:9443"],
        hooks: ["job.completed", "job.failed"],
        ui: [],
      },
    },
  },
  {
    id: "legacy-rule",
    name: "Legacy rule",
    version: "0.1.0",
    kind: "wasm",
    capabilities: ["events", "kv"],
    hooks: ["job.added"],
    hosts: [],
    limits: { timeout_ms: 2000, memory_mb: 16 },
    state: "disabled",
    enabled: false,
    disabled_reason:
      "5 failures in a row, the last at job.added: the module exited with code 2",
    failures: 5,
    last_error: "the module exited with code 2",
    ui_slots: [],
  },
];

const stats = {
  calls: 128,
  failures: 3,
  total_ms: 2210,
  max_ms: 140,
  memory_high_bytes: 6 * 1024 * 1024,
  storage_bytes: 9300,
  kv_bytes: 1200,
  kv_keys: 4,
  file_bytes: 8100,
};

const logEntries = [
  { at: minutesAgo(180), level: "info", msg: "enabled", source: "host" },
  {
    at: minutesAgo(40),
    level: "info",
    msg: "boosted Show.S01E02.PROPER",
    source: "plugin",
  },
  {
    at: minutesAgo(8),
    level: "error",
    msg: "skipped job.added: the call ran past its time limit",
    source: "host",
  },
];

const staged = (over: Record<string, unknown> = {}) => ({
  token: "stage-1",
  expires_at: new Date(Date.now() + 900_000).toISOString(),
  source: "file",
  id: "tagger",
  name: "Release tagger",
  version: "1.0.0",
  kind: "js",
  description: "Adds a tag to jobs by release group.",
  sha256: "c4".repeat(32),
  size: 18_432,
  requested: {
    capabilities: ["events", "job.read", "job.write", "http", "kv", "log"],
    hosts: ["api.tagger.example", "*.cdn.example"],
    hooks: ["job.added", "job.completed"],
    ui: ["panel:release-tags"],
  },
  newly_requested: {
    capabilities: ["events", "job.read", "job.write", "http", "kv", "log"],
    hosts: ["api.tagger.example", "*.cdn.example"],
    hooks: ["job.added", "job.completed"],
    ui: ["panel:release-tags"],
  },
  signature: { state: "unsigned" },
  needs_unsigned_confirm: true,
  update: false,
  ...over,
});

let plugins = initial();

export function resetPluginsMock(): void {
  plugins = initial();
}

export function pluginsRoute(method: string, path: string): Reply | undefined {
  if (!/^\/api\/v1\/plugin(s|-)/.test(path)) return undefined;
  const key = `${method} ${path}`;
  if (key === "GET /api/v1/plugins") return ok({ plugins });
  if (key === "POST /api/v1/plugins/rescan") return ok({ plugins });
  if (key === "GET /api/v1/plugin-trust-keys")
    return ok({
      keys: [
        {
          id: "15cc10cfaf0fcba5",
          label: "gonzbd",
          public_key: "tIJ5u7uow9l+z/hPsXCCd/Qpiz+TtsnrEd7qqr+wE3w=",
          first_party: true,
        },
      ],
    });
  if (key === "POST /api/v1/plugin-installs") return ok(staged(), 201);
  if (key === "POST /api/v1/plugins/proper-first/update")
    return ok(
      staged({
        id: "proper-first",
        name: "Proper and repack first",
        version: "2.0.0",
        source: "catalogue",
        update: true,
        previous_version: "1.2.0",
        was_enabled: true,
        signature: {
          state: "valid",
          key_id: "15cc10cfaf0fcba5",
          signer: "gonzbd",
        },
        needs_unsigned_confirm: false,
        requested: {
          capabilities: ["events", "job.write", "log", "http"],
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
      201,
    );
  const one = /^\/api\/v1\/plugins\/([a-z0-9-]+)(\/log)?$/.exec(path);
  if (one && method === "GET") {
    const p = plugins.find((x) => x.id === one[1]);
    if (!p) return ok({ error: "no such plugin" }, 404);
    if (one[2]) return ok({ entries: logEntries });
    return ok({ ...p, stats });
  }
  return undefined;
}
