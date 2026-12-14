// Fixtures for the Settings panes and the SABnzbd import (GONZBD-137), used by mock.ts.
// They answer before the older settings fixtures so the panes get the newer shapes.

const MIB = 1024 * 1024;
const GIB = 1024 * MIB;
const hoursAgo = (h: number) =>
  new Date(Date.now() - h * 3_600_000).toISOString();

const categories = [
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
    name: "tv",
    dir: "tv",
    priority: 1,
    post_process: 3,
    order: 2,
    speed_cap: 0,
    direct_unpack: true,
    match_patterns: [],
    aliases: ["tv*", "5030"],
    start_before_lower: false,
  },
  {
    name: "software",
    dir: "software",
    priority: 0,
    post_process: 2,
    order: 3,
    speed_cap: 50 * MIB,
    direct_unpack: false,
    match_patterns: ["iso", "dvd", "x86_64", "amd64"],
    start_before_lower: true,
  },
  {
    name: "audio",
    dir: "audio",
    priority: -1,
    post_process: 2,
    order: 4,
    speed_cap: 20 * MIB,
    direct_unpack: false,
    match_patterns: [],
    start_before_lower: false,
  },
  {
    name: "documentary",
    dir: "docs",
    priority: 0,
    post_process: 3,
    order: 5,
    speed_cap: 0,
    direct_unpack: false,
    match_patterns: [],
    start_before_lower: false,
  },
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
];

const backups = [
  {
    name: "gonzbd-2026-12-12.tar.gz",
    kind: "nightly",
    size: 2.1 * MIB,
    created_at: "2026-12-12T11:00:00Z",
    app_version: "0.8.4",
    schema_version: 137,
  },
  {
    name: "gonzbd-2026-12-11.tar.gz",
    kind: "nightly",
    size: 2.1 * MIB,
    created_at: "2026-12-11T11:00:00Z",
    app_version: "0.8.4",
    schema_version: 137,
  },
  {
    name: "pre-upgrade-v0.9.0.tar.gz",
    kind: "before_upgrade",
    size: 2.0 * MIB,
    created_at: "2026-12-10T08:14:00Z",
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

const restorePreview = {
  name: "pre-import-sabnzbd.tar.gz",
  kind: "before_import",
  created_at: "2026-12-09T20:40:00Z",
  app_version: "0.8.4",
  schema_version: 137,
  contains_secrets: false,
  secrets: "encrypted",
  // Made by another instance's backup key: the restore dialog asks for it.
  sealing: "key",
  key_id: "f00dfacecafe0001",
  secrets_open: false,
  comparison: {
    servers: { backup: 3, now: 4, only_now: ["Delta"], only_backup: [] },
    categories: { backup: 6, now: 6, changed: 2 },
    api_keys: { backup: 2, now: 5, changed: 3 },
    history: { backup: 1102, now: 1284 },
  },
  pause_seconds_estimate: 20,
  warnings: [],
};

const importPreview = {
  token: "preview-token",
  servers: [
    {
      key: "servers/a",
      name: "Alpha EU",
      host: "news.alpha.example",
      port: 563,
      tls: true,
      username: "pascal",
      password: "********",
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
      password: "********",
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
      name: "Charlie",
      host: "eu.charlie.example",
      port: 563,
      tls: true,
      username: "pascal",
      password: "********",
      max_conns: 40,
      priority: 1,
      role: "fallback",
      importable: true,
      duplicate: false,
      selected: true,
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
  sorters: [
    {
      key: "TV",
      name: "TV",
      format: "%sn/Season %s/%sn - S%0sE%0e.%ext",
      categories: ["tv"],
      types: ["tv", "date"],
      min_size: 52428800,
      multipart_label: "",
      enabled: true,
      not_imported: [],
      selected: true,
      status: "new",
      importable: true,
    },
    {
      key: "Absolute",
      name: "Absolute",
      format: "/media/%sn/%fn",
      categories: ["tv"],
      types: ["tv"],
      min_size: 52428800,
      multipart_label: "",
      enabled: true,
      not_imported: [],
      selected: false,
      status: "new",
      importable: false,
      problem:
        "an absolute format can lead outside the complete folder; sorted paths stay inside the category's folder here",
    },
  ],
  paths: [],
  items: [
    {
      area: "script",
      setting: "script_dir",
      status: "unsupported",
      reason: "scripts are never run",
    },
    {
      area: "server",
      name: "Alpha EU",
      setting: "host",
      status: "supported",
      value: "news.alpha.example",
    },
  ],
  conflicts: [],
  warnings: [],
  counts: { supported: 14, unsupported: 5, changed: 3 },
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
    {
      label: "Sorting rules",
      count: 1,
      reason:
        "Sorters with an absolute or %GI<property> format, or no format, are not imported",
    },
    { label: "Skin and language", count: 0, reason: "Not applicable" },
  ],
  path_suggestions: [
    {
      from: "/mnt/user/downloads/incomplete",
      role: "incomplete",
      suggested: "/downloads/incomplete",
      reason: "",
    },
    {
      from: "/mnt/user/downloads/complete",
      role: "complete",
      suggested: "/downloads/complete",
      reason: "",
    },
    { from: "/mnt/user/watch", role: "watch", suggested: "", reason: "" },
  ],
};

const importResult = {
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

const ok = (body: unknown, status = 200) => ({ body, status });

/** Answers the endpoints of the new Settings panes; null for any other route. */
export function settings137Route(
  method: string,
  path: string,
  body: string | null,
): { body: unknown; status: number } | null {
  switch (`${method} ${path}`) {
    case "GET /api/v1/categories":
      return ok({ categories });
    case "PUT /api/v1/categories/software":
      return ok(categories[2]);
    case "POST /api/v1/categories/reorder":
      return ok({ categories });
    case "POST /api/v1/storage/check": {
      const p = String(JSON.parse(body ?? "{}").path ?? "");
      return ok({
        path: p,
        resolved: p,
        exists: true,
        is_dir: true,
        writable: true,
        owner: "1000:1000",
        free_bytes: p.includes("incomplete") ? 61 * GIB : 3.1 * 1024 * GIB,
        total_bytes: 4 * 1024 * GIB,
        same_filesystem_as_incomplete:
          !p.includes("complete") || p.includes("incomplete"),
        same_filesystem_as_complete: true,
      });
    }
    case "GET /api/v1/settings/postprocess":
    case "PUT /api/v1/settings/postprocess":
      return ok({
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
        unwanted_extensions: ["exe", "scr", "bat"],
        unwanted_action: "pause",
        encrypted_action: "fail",
        duplicate_action: "refuse",
      });
    case "GET /api/v1/settings/postprocess/passwords":
      return ok({ passwords: ["Summer2019", "p4ssw0rd!"] });
    case "GET /api/v1/settings/watch":
    case "PUT /api/v1/settings/watch":
      return ok({
        path: "/watch",
        source: "settings",
        interval_seconds: 10,
        category_from_subfolder: true,
        enabled: true,
        last_scan: { at: "2026-12-12T14:31:00Z", added: 2, failed: 0 },
      });
    case "POST /api/v1/watch/scan":
      return ok({ at: "2026-12-12T14:35:00Z", added: 1, failed: 0 });
    case "GET /api/v1/integrations/clients":
      return ok({
        window_hours: 24,
        clients: [
          {
            name: "Sonarr",
            version: "4.0.11",
            scope: "main",
            first_seen: hoursAgo(500),
            last_seen: hoursAgo(1),
            calls: 900,
          },
          {
            name: "Radarr",
            version: "5.14",
            scope: "main",
            first_seen: hoursAgo(500),
            last_seen: hoursAgo(2),
            calls: 400,
          },
          {
            name: "Lidarr",
            version: "",
            scope: "nzb",
            first_seen: hoursAgo(900),
            last_seen: hoursAgo(300),
            calls: 3,
          },
        ],
      });
    case "GET /api/v1/backups":
      return ok({ backups });
    case "POST /api/v1/backups":
      return ok(backups[0], 201);
    case "GET /api/v1/settings/backup":
    case "PUT /api/v1/settings/backup":
      return ok({
        nightly_at: "12:00",
        keep_days: 14,
        folder: "/config/backups",
        default_folder: "/config/backups",
        key_id: "a1b2c3d4e5f60718",
      });
    case "POST /api/v1/backups/key":
      // The password of the e2e user is "fake-password-0001".
      return JSON.parse(body ?? "{}").password === "fake-password-0001"
        ? ok({ key_id: "a1b2c3d4e5f60718", key: "ab".repeat(32) })
        : ok({ error: "current password is incorrect" }, 403);
    case "POST /api/v1/import/sabnzbd/preview":
      return ok(importPreview);
    case "POST /api/v1/import/sabnzbd/apply":
      return ok(importResult);
    case "POST /api/v1/import/sabnzbd/cancel":
      return ok({ cancelled: true });
  }
  if (method === "POST" && /^\/api\/v1\/backups\/[^/]+\/restore$/.test(path)) {
    const dry = JSON.parse(body ?? "{}").dry_run;
    return ok(
      dry
        ? restorePreview
        : {
            restored: true,
            name: "pre-import-sabnzbd.tar.gz",
            previous_backup: "pre-restore-20261212.tar.gz",
            was_paused: false,
            resumed: true,
            requeued: 4,
          },
    );
  }
  return null;
}
