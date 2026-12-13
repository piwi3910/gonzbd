// Fixtures for Users, API keys per app and sign-in (GONZBD-138), used by mock.ts.
// They answer before the older fixtures so the pane gets the newer shapes.

const ago = (ms: number) => new Date(Date.now() - ms).toISOString();
const MIN = 60_000;
const HOUR = 60 * MIN;
const DAY = 24 * HOUR;

const ok = (body: unknown, status = 200) => ({ body, status });

const users = [
  {
    id: 1,
    username: "Pascal",
    email: "pascal@watteel.com",
    role: "admin",
    totp: true,
    passkeys: 2,
    createdAt: ago(90 * DAY),
    lastSeenAt: ago(10_000),
  },
  {
    id: 2,
    username: "Lhams",
    email: "lhams@watteel.com",
    role: "viewer",
    totp: true,
    passkeys: 0,
    createdAt: ago(60 * DAY),
    lastSeenAt: ago(2 * DAY),
  },
  {
    id: 3,
    username: "Kiosk",
    email: "",
    role: "viewer",
    totp: false,
    passkeys: 0,
    createdAt: ago(30 * DAY),
    lastSeenAt: ago(3 * HOUR),
    tokenOnly: true,
    hasToken: true,
    lastSignInAt: ago(3 * HOUR),
  },
];

const kioskToken = {
  token: "3.mock-kiosk-token-shown-once",
  signInPath: "/login?token=3.mock-kiosk-token-shown-once",
};

const client = (
  id: string,
  name: string,
  scope: string,
  prefix: string,
  lastClient: string,
  usedMsAgo: number | null,
  enabled = true,
) => ({
  id,
  name,
  scope,
  prefix,
  createdAt: ago(40 * DAY),
  lastUsedAt: usedMsAgo === null ? null : ago(usedMsAgo),
  lastClient,
  enabled,
});

const clients = [
  client("k1", "Sonarr", "full", "sonarr-4f1c", "Sonarr v4.0.11", 5 * MIN),
  client("k2", "Radarr", "full", "radarr-a92e", "Radarr v5.14", 20 * MIN),
  client("k3", "Lidarr", "own_jobs_only", "lidarr-07bd", "", null, false),
  client("k4", "NZB browser extension", "add_only", "nzb-1d88", "Firefox", DAY),
  client("k5", "Home Assistant", "read_only", "ha-6c20", "", MIN),
];

const sessions = [
  {
    id: "s1",
    device: "Firefox on macOS",
    ip: "10.0.4.21",
    createdAt: ago(DAY),
    lastSeenAt: ago(5000),
    current: true,
    remember: true,
  },
  {
    id: "s2",
    device: "Claude desktop browser",
    ip: "10.0.4.21",
    createdAt: ago(2 * DAY),
    lastSeenAt: ago(2 * HOUR),
    current: false,
    remember: false,
  },
  {
    id: "s3",
    device: "Safari on iPhone",
    ip: "10.0.4.55",
    createdAt: ago(5 * DAY),
    lastSeenAt: ago(DAY),
    current: false,
    remember: true,
  },
];

const passkeys = [
  { id: "p1", name: "MacBook Pro", createdAt: ago(30 * DAY), lastUsedAt: null },
  { id: "p2", name: "iPhone", createdAt: ago(20 * DAY), lastUsedAt: null },
];

/** The signed-in user the session endpoint describes. */
export const sessionUser = {
  role: "admin",
  userId: 1,
  totp: true,
  passkeys: 2,
  passkeysAvailable: true,
  passwordChangedAt: ago(41 * DAY),
};

export function usersRoute(
  method: string,
  path: string,
): { body: unknown; status: number } | null {
  switch (`${method} ${path}`) {
    case "GET /api/v1/users":
      return ok({ users });
    case "POST /api/v1/users":
      return ok({ ...users[2], ...kioskToken }, 201);
    case "POST /api/v1/users/3/token":
      return ok({ ...users[2], ...kioskToken });
    case "DELETE /api/v1/users/3/token":
      return ok({ ...users[2], hasToken: false });
    case "PATCH /api/v1/users/1":
      return ok({ error: "the last admin cannot be demoted" }, 409);
    case "PATCH /api/v1/users/2":
      return ok(users[1]);
    case "DELETE /api/v1/users/3":
      return ok({ ok: true });
    case "GET /api/v1/apikeys":
      return ok({
        keys: [
          { scope: "main", masked: "************abcd" },
          { scope: "nzb", masked: "************wxyz" },
        ],
        clients,
      });
    case "POST /api/v1/apikeys":
      return ok(
        { ...clients[0], id: "k9", key: "mock-new-key-shown-once" },
        201,
      );
    case "POST /api/v1/apikeys/k1/rotate":
      return ok({ ...clients[0], key: "mock-rotated-key-shown-once" });
    case "POST /api/v1/apikeys/k1/revoke":
      return ok({ ok: true });
    case "PATCH /api/v1/apikeys/k3":
      return ok({ ...clients[2], enabled: true });
    case "GET /api/v1/auth/passkeys":
      return ok({ passkeys });
    case "DELETE /api/v1/auth/passkeys/p2":
      return ok({ ok: true });
    case "GET /api/v1/auth/idle-timeout":
    case "PUT /api/v1/auth/idle-timeout":
      return ok({ idleTimeout: "1d" });
    case "GET /api/v1/sessions":
      return ok({ sessions });
    case "DELETE /api/v1/sessions/s2":
    case "DELETE /api/v1/sessions/s3":
      return ok({ ok: true });
    case "POST /api/v1/auth/password":
    case "POST /api/v1/auth/totp/disable":
      return ok({ ok: true });
    case "POST /api/v1/auth/totp/enrol":
      return ok({
        secret: "JBSWY3DPEHPK3PXP",
        otpauthUrl:
          "otpauth://totp/gonzbd:Pascal?secret=JBSWY3DPEHPK3PXP&issuer=gonzbd",
      });
    case "POST /api/v1/auth/totp/confirm":
      return ok({
        recoveryCodes: Array.from(
          { length: 10 },
          (_, i) => `rc${i}k-4f1c-9d3a`,
        ),
      });
  }
  return null;
}
