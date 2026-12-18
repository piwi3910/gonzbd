// Fixtures shared by the Settings*.test.tsx files.

const MIB = 1024 * 1024;
const GIB = 1024 * MIB;

export const categories = [
  {
    name: "*",
    dir: "",
    priority: 0,
    post_process: 3,
    order: 0,
    speed_cap: 0,
    direct_unpack: null,
    match_patterns: [],
    start_before_lower: false,
  },
  {
    name: "movies",
    dir: "movies",
    priority: 1,
    post_process: 3,
    order: 1,
    speed_cap: 0,
    direct_unpack: true,
    match_patterns: [],
    start_before_lower: false,
  },
  {
    name: "software",
    dir: "software",
    priority: 0,
    post_process: 2,
    order: 2,
    speed_cap: 50 * MIB,
    direct_unpack: false,
    match_patterns: ["iso", "dvd"],
    start_before_lower: true,
  },
  {
    name: "audio",
    dir: "audio",
    priority: -1,
    post_process: 2,
    order: 3,
    speed_cap: 20 * MIB,
    direct_unpack: null,
    match_patterns: [],
    start_before_lower: false,
  },
];

export const storage = {
  dirs: [
    { role: "state", path: "/config", min_free_bytes: 0, free_bytes: 20 * GIB },
    {
      role: "temp",
      path: "/tmp/gonzbd",
      min_free_bytes: 0,
      free_bytes: 8 * GIB,
    },
    {
      role: "incomplete",
      path: "/downloads/incomplete",
      min_free_bytes: GIB,
      free_bytes: GIB / 2,
    },
    {
      role: "complete",
      path: "/downloads/complete",
      min_free_bytes: GIB,
      free_bytes: 1024 * GIB,
    },
  ],
};

export const check = (path: string) => ({
  path,
  resolved: path,
  exists: true,
  is_dir: true,
  writable: !path.includes("readonly"),
  owner: "1000:1000",
  free_bytes: 3 * 1024 * GIB,
  total_bytes: 4 * 1024 * GIB,
  same_filesystem_as_incomplete: !path.includes("incomplete"),
  same_filesystem_as_complete: true,
});

export const postprocess = {
  health_check_on_intake: true,
  sample_rate: 0.02,
  sample_min: 50,
  fail_early_threshold: 0.9,
  incomplete_action: "fail",
  direct_unpack: true,
  deobfuscate: true,
  deobfuscate_skip_ext: "",
  remove_samples: false,
  hardlink: false,
  hardlink_possible: true,
  hardlink_reason: "",
  password_count: 2,
  password_attempts: 10,
  unwanted_mode: "block",
  unwanted_extensions: ["exe", "scr"],
  unwanted_action: "pause",
  encrypted_action: "fail",
  duplicate_action: "refuse",
};

export const watch = {
  path: "/watch",
  source: "settings",
  interval_seconds: 10,
  category_from_subfolder: true,
  enabled: true,
  last_scan: { at: "2026-12-12T14:31:00Z", added: 2, failed: 0 },
};

export const backups = [
  {
    name: "gonzbd-2026-12-12.tar.gz",
    kind: "nightly",
    size: 2.1 * MIB,
    created_at: "2026-12-12T11:00:00Z",
    app_version: "0.8.4",
    schema_version: 137,
  },
  {
    name: "pre-import-sabnzbd.tar.gz",
    kind: "before_import",
    size: 1.6 * MIB,
    created_at: "2026-12-09T20:40:00Z",
    app_version: "0.8.4",
    schema_version: 137,
  },
];

/** Remote backup destinations (GONZBD-213); a credential reads as the mask. */
export const destinations = {
  kinds: ["folder", "sftp", "ftp", "smb", "s3", "webdav"],
  destinations: [
    {
      id: "dst_a1",
      name: "Offsite bucket",
      kind: "s3",
      enabled: true,
      before_upgrade: true,
      keep_count: 14,
      keep_days: 0,
      config: {
        endpoint: "s3.us-west-004.backblazeb2.com",
        region: "us-west-004",
        bucket: "gonzbd-backups",
        path: "kw",
        path_style: true,
        access_key: "004abc",
      },
      secrets: {
        password: "",
        private_key: "",
        key_passphrase: "",
        secret_key: "********",
      },
      location: "s3://gonzbd-backups/kw",
      created_at: "2026-12-01T10:00:00Z",
      uses_proxy: true,
      last: {
        status: "ok",
        at: "2026-12-12T11:00:40Z",
        file: "nightly-20261212T110000Z.tar.gz",
        bytes: 2202009,
        millis: 3100,
      },
    },
    {
      id: "dst_b2",
      name: "NAS",
      kind: "sftp",
      enabled: true,
      before_upgrade: false,
      keep_count: 0,
      keep_days: 30,
      config: {
        host: "nas.lan",
        username: "gonzbd",
        path: "/volume1/backups",
        host_key: "SHA256:nThbg6kXUpJWGl7E1IGOCspRomTxdCARLviKw6E5SY8",
      },
      secrets: {
        password: "********",
        private_key: "",
        key_passphrase: "",
        secret_key: "",
      },
      location: "sftp://nas.lan:22/volume1/backups",
      created_at: "2026-12-02T10:00:00Z",
      last: {
        status: "failed",
        at: "2026-12-12T11:00:12Z",
        file: "nightly-20261212T110000Z.tar.gz",
        error: "dial tcp 192.168.1.20:22: connect: no route to host",
      },
    },
  ],
};

export const remoteBackups = {
  backups: [
    {
      name: "nightly-20261212T110000Z.tar.gz",
      kind: "nightly",
      size: 2202009,
      created_at: "2026-12-12T11:00:00Z",
      local: true,
    },
    {
      name: "nightly-20261201T110000Z.tar.gz",
      kind: "nightly",
      size: 2097152,
      created_at: "2026-12-01T11:00:00Z",
      local: false,
    },
  ],
};

export const restorePreview = {
  name: "pre-import-sabnzbd.tar.gz",
  kind: "before_import",
  created_at: "2026-12-09T20:40:00Z",
  app_version: "0.8.4",
  schema_version: 137,
  contains_secrets: false,
  secrets: "none",
  comparison: {
    servers: { backup: 3, now: 4, only_now: ["Delta"], only_backup: [] },
    categories: { backup: 6, now: 6, changed: 2 },
    api_keys: { backup: 2, now: 5, changed: 3 },
    history: { backup: 1102, now: 1284 },
  },
  pause_seconds_estimate: 20,
  warnings: [],
};

export const clients = {
  window_hours: 24,
  clients: [
    {
      name: "Sonarr",
      version: "4.0.11",
      scope: "main",
      first_seen: "2026-12-01T10:00:00Z",
      last_seen: new Date(Date.now() - 3_600_000).toISOString(),
      calls: 900,
    },
    {
      name: "Radarr",
      version: "5.14",
      scope: "nzb",
      first_seen: "2026-12-01T10:00:00Z",
      last_seen: new Date(Date.now() - 2 * 3_600_000).toISOString(),
      calls: 40,
    },
    {
      name: "Lidarr",
      version: "",
      scope: "main",
      first_seen: "2026-11-01T10:00:00Z",
      last_seen: "2026-11-20T10:00:00Z",
      calls: 3,
    },
  ],
};

export const keys = {
  keys: [
    { scope: "main", masked: "************abcd" },
    { scope: "nzb", masked: "************wxyz" },
  ],
};

export const importPreview = {
  token: "tok-1",
  servers: [
    {
      key: "servers/a",
      name: "Alpha EU",
      host: "news.alpha.example",
      port: 563,
      tls: true,
      username: "pascal",
      max_conns: 60,
      priority: 0,
      role: "primary",
      importable: true,
      duplicate: false,
      selected: true,
      status: "new",
    },
    {
      key: "servers/b",
      name: "Bravo",
      host: "news.bravo.example",
      port: 443,
      tls: true,
      username: "pascal",
      max_conns: 50,
      priority: 0,
      role: "primary",
      importable: true,
      duplicate: true,
      duplicate_of: "Bravo US",
      existing_name: "Bravo US",
      selected: false,
      status: "duplicate",
    },
    {
      key: "servers/c",
      name: "Broken",
      host: "",
      port: 119,
      tls: false,
      username: "",
      importable: false,
      problem: "the server has no host name",
      duplicate: false,
      selected: false,
      status: "new",
    },
  ],
  categories: [
    {
      name: "movies",
      dir: "movies",
      exists: true,
      selected: true,
      status: "same",
      changes: [],
    },
    {
      name: "tv",
      dir: "tv",
      exists: true,
      selected: true,
      status: "changes",
      changes: ["priority to High"],
    },
    {
      name: "anime",
      dir: "anime",
      exists: false,
      selected: true,
      status: "new",
    },
  ],
  api_keys: [
    {
      scope: "main",
      value: "9c1f…",
      present: true,
      conflict: true,
      selected: false,
      status: "changes",
    },
    {
      scope: "nzb",
      value: "4be7…",
      present: true,
      conflict: false,
      selected: true,
      status: "new",
    },
  ],
  feeds: [
    {
      key: "tv",
      name: "tv",
      url: "https://indexer.example/rss?apikey=REDACTED&t=REDACTED",
      interval_minutes: 30,
      category: "tv",
      priority: 1,
      enabled: true,
      rules: [
        { action: "reject", title: "*cam*" },
        { action: "accept", title: "*1080p*" },
      ],
      not_imported: [
        "filter5: a minimum age has no counterpart; rules only set a maximum age",
      ],
      selected: true,
      status: "new",
    },
    {
      key: "movies",
      name: "movies",
      url: "https://movies.example/rss?r=REDACTED",
      interval_minutes: 60,
      category: "",
      priority: null,
      enabled: false,
      rules: [{ action: "accept", title: "*" }],
      not_imported: [],
      selected: false,
      status: "duplicate",
      existing_name: "Old movies",
    },
  ],
  paths: [],
  bandwidth: undefined,
  items: [
    {
      area: "script",
      setting: "script_dir",
      status: "unsupported",
      reason: "scripts are never run",
    },
  ],
  conflicts: [],
  warnings: [],
  counts: { supported: 5, unsupported: 1, changed: 1 },
  unsupported_groups: [
    {
      label: "Post-processing scripts",
      count: 3,
      reason: "Never run; use webhooks instead",
    },
    {
      label: "RSS feed settings",
      count: 1,
      reason: "Filters and options with no counterpart",
    },
  ],
  path_suggestions: [
    {
      from: "/mnt/user/downloads/incomplete",
      role: "incomplete",
      suggested: "/downloads/incomplete",
      reason: "SABnzbd's incomplete folder",
    },
    {
      from: "/mnt/user/watch",
      role: "watch",
      suggested: "",
      reason: "SABnzbd's watched folder",
    },
  ],
};

export const importResult = {
  import_id: "imp-1",
  backup: "pre-import-sabnzbd.tar.gz",
  servers: [{ name: "Alpha EU", action: "created" }],
  categories: [{ name: "tv", action: "updated" }],
  api_keys: [
    { name: "main", action: "skipped", reason: "kept the key in use" },
  ],
  feeds: [
    {
      name: "tv",
      action: "created",
      reason: "Its first fetch marks what the feed lists as seen",
    },
  ],
  server_checks: [],
  path_checks: [],
  rollback_available: true,
  warnings: [],
};

/** GET /api/v1/storage/settings. */
export const storageSettings = {
  settings: {
    incomplete_dir: "/downloads/incomplete",
    complete_dir: "/downloads/complete",
    min_free_bytes: 0,
    min_free_percent: 8,
    min_free_complete_bytes: GIB,
    reserve_factor: 1.1,
    orphan_scan: true,
    orphan_cleanup: false,
    file_owner: "1000:1000",
    file_mode: "0664",
    unimported_after_minutes: 120,
  },
  defaults: {
    incomplete_dir: "/downloads/incomplete",
    complete_dir: "/downloads/complete",
    min_free_bytes: GIB,
    min_free_percent: 0,
    min_free_complete_bytes: GIB,
    reserve_factor: 1.1,
    orphan_scan: false,
    orphan_cleanup: false,
    file_owner: "",
    file_mode: "",
    unimported_after_minutes: 120,
  },
  previous_incomplete: [],
  ownership: { can_change_owner: true, runs_as: "1000:1000" },
  orphans: { found: 0, bytes: 0 },
};

/** The endpoints every pane may touch, for tests that do not care about them. */
export function baseRoutes(): Record<string, unknown> {
  return {
    "GET /api/v1/categories": { categories },
    "GET /api/v1/notifications/quota-alerts": {
      enabled: true,
      thresholds: [75, 90, 100],
    },
    "GET /api/v1/storage": storage,
    "GET /api/v1/storage/settings": storageSettings,
    "POST /api/v1/storage/check": ({ init }: { init?: RequestInit }) =>
      check(String(JSON.parse(String(init?.body)).path)),
    "GET /api/v1/settings/postprocess": postprocess,
    "GET /api/v1/settings/postprocess/password-sources": {
      sources: [],
      retry_encrypted: false,
      config_dir: "/config",
      max_entries: 10000,
      max_bytes: 1048576,
    },
    "GET /api/v1/settings/watch": watch,
    "GET /api/v1/settings/backup": {
      nightly_at: "12:00",
      keep_days: 14,
      folder: "/config/backups",
      default_folder: "/config/backups",
      key_id: "a1b2c3d4e5f60718",
    },
    "GET /api/v1/auth/session": { authenticated: true, totp: false },
    "GET /api/v1/backups": { backups },
    "GET /api/v1/backup-destinations": {
      kinds: destinations.kinds,
      destinations: [],
    },
    "GET /api/v1/integrations/clients": clients,
    "GET /api/v1/settings/integrations": {
      report_failures: true,
      path_mappings: [],
      local_folders: [],
    },
    "GET /api/v1/apikeys": keys,
    "GET /api/v1/status": { bandwidth_limit: 0 },
    "GET /api/v1/settings/downloads": { cancel_policy: "retain" },
    "GET /api/v1/history/retention": {
      history_retention_days: 30,
      history_retention_count: 0,
    },
    "GET /api/v1/import/sabnzbd": { last: null, rollback_available: false },
  };
}
