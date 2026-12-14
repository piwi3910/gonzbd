// Backup destinations (GONZBD-213) for the Backup and import pane: two
// destinations (one worked, one failed), the backups on one of them, and a
// connection test. Nothing here is stateful, so tests do not leak into each
// other. A credential reads as the mask, as the API returns it.

const hoursAgo = (h: number) =>
  new Date(Date.now() - h * 3_600_000).toISOString();

const none = {
  password: "",
  private_key: "",
  key_passphrase: "",
  secret_key: "",
};

const destinations = [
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
    secrets: { ...none, secret_key: "********" },
    location: "s3://gonzbd-backups/kw",
    created_at: hoursAgo(300),
    uses_proxy: true,
    last: {
      status: "ok",
      at: hoursAgo(3),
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
    secrets: { ...none, password: "********" },
    location: "sftp://nas.lan:22/volume1/backups",
    created_at: hoursAgo(280),
    last: {
      status: "failed",
      at: hoursAgo(3),
      file: "nightly-20261212T110000Z.tar.gz",
      error: "dial tcp 192.168.1.20:22: connect: no route to host",
    },
  },
];

const remoteBackups = [
  {
    name: "nightly-20261212T110000Z.tar.gz",
    kind: "nightly",
    size: 2202009,
    created_at: "2026-12-12T11:00:00Z",
    local: true,
  },
  {
    name: "nightly-20261211T110000Z.tar.gz",
    kind: "nightly",
    size: 2200000,
    created_at: "2026-12-11T11:00:00Z",
    local: false,
  },
  {
    name: "pre-import-20261209T204000Z.tar.gz",
    kind: "before_import",
    size: 1677721,
    created_at: "2026-12-09T20:40:00Z",
    local: false,
  },
];

export function destinationsRoute(
  method: string,
  path: string,
  body: string | null,
): { body: unknown; status?: number } | null {
  if (!path.startsWith("/api/v1/backup-destinations")) return null;
  const ok = (b: unknown, status = 200) => ({ body: b, status });
  const key = `${method} ${path}`;
  if (key === "GET /api/v1/backup-destinations")
    return ok({
      kinds: ["folder", "sftp", "ftp", "smb", "s3", "webdav"],
      destinations,
    });
  if (key === "POST /api/v1/backup-destinations/test") {
    const sent = JSON.parse(body ?? "{}");
    return ok({
      ok: true,
      steps: [
        { name: "connect", ok: true },
        { name: "write", ok: true },
        { name: "read", ok: true },
        { name: "delete", ok: true },
      ],
      ...(sent.kind === "sftp"
        ? {
            host_key: "SHA256:nThbg6kXUpJWGl7E1IGOCspRomTxdCARLviKw6E5SY8",
            host_key_matches_pin: true,
          }
        : {}),
    });
  }
  if (key === "POST /api/v1/backup-destinations")
    return ok({ ...destinations[0], id: "dst_new" }, 201);
  if (method === "PUT") return ok(destinations[0]);
  if (method === "DELETE") return ok({ deleted: path.split("/")[4] });
  if (/^POST \/api\/v1\/backup-destinations\/[^/]+\/upload$/.test(key))
    return ok({ queued: true }, 202);
  if (/^GET \/api\/v1\/backup-destinations\/[^/]+\/backups$/.test(key))
    return ok({ backups: remoteBackups });
  if (/\/backups\/[^/]+\/fetch$/.test(path))
    return ok({
      name: decodeURIComponent(path.split("/")[6]!),
      kind: "nightly",
      size: 2200000,
      created_at: "2026-12-11T11:00:00Z",
      app_version: "0.8.4",
      schema_version: 137,
    });
  return null;
}
