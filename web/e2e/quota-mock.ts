// Fixtures for the download allowance per user and the queue order between users
// (GONZBD-242, GONZBD-253), used by mock.ts. State is kept per test: mock.ts calls
// resetQuotaMock() when it installs its routes.

interface Q {
  user_id: number;
  username: string;
  role: string;
  period: "day" | "week" | "month";
  bytes: number;
  max_jobs: number;
  weight: number;
  used: number;
  remaining: number | null;
  period_start: string;
  resets_at: string;
  lifted: boolean;
  held: boolean;
}

const GB = 1_000_000_000;
const day = new Date();
day.setHours(0, 0, 0, 0);
const start = day.toISOString();
const resets = new Date(day.getTime() + 86_400_000).toISOString();

const base = (
  id: number,
  username: string,
  role: string,
  over: Partial<Q> = {},
): Q => ({
  user_id: id,
  username,
  role,
  period: "day",
  bytes: 0,
  max_jobs: 0,
  weight: 1,
  used: 0,
  remaining: null,
  period_start: start,
  resets_at: resets,
  lifted: false,
  held: false,
  ...over,
});

let quotas: Q[] = [];
let ownerOrder: "position" | "users" = "position";

export function resetQuotaMock(): void {
  quotas = [
    base(1, "Pascal", "admin"),
    base(2, "Lhams", "viewer"),
    base(3, "Alice", "user", {
      bytes: 50 * GB,
      used: 50 * GB,
      remaining: 0,
      held: true,
      max_jobs: 2,
      weight: 3,
    }),
  ];
  ownerOrder = "position";
}
resetQuotaMock();

const ok = (body: unknown, status = 200) => ({ body, status });

function recompute(q: Q): Q {
  q.remaining = q.bytes > 0 ? Math.max(q.bytes - q.used, 0) : null;
  q.held = q.bytes > 0 && q.used >= q.bytes && !q.lifted;
  return q;
}

export function quotaRoute(
  method: string,
  path: string,
  body: string | null,
): { body: unknown; status: number } | null {
  const key = `${method} ${path}`;
  if (key === "GET /api/v1/quotas")
    return ok({ timezone: "Europe/Brussels", users: quotas });
  if (key === "GET /api/v1/me/quota")
    return ok({
      ...quotas[2],
      days: [
        { day: "2026-12-13", bytes: 20 * GB },
        { day: "2026-12-14", bytes: 35 * GB },
        { day: "2026-12-15", bytes: 50 * GB },
      ],
    });
  if (key === "GET /api/v1/stats/users")
    return ok({
      from: "2026-11-16",
      to: "2026-12-15",
      users: quotas.map((q) => ({
        user_id: q.user_id,
        username: q.username,
        bytes: q.used,
        period: q.bytes > 0 ? q.period : "",
        allowance: q.bytes,
        completed: 4,
        failed: 1,
      })),
    });
  const found = /^\/api\/v1\/quotas\/(\d+)(\/lift)?$/.exec(path);
  if (!found) return null;
  const q = quotas.find((x) => x.user_id === Number(found[1]));
  if (!q) return ok({ error: "no such user" }, 404);
  if (found[2]) {
    q.lifted = method === "POST";
    return ok(recompute(q));
  }
  if (method === "DELETE") {
    Object.assign(q, { bytes: 0, max_jobs: 0, weight: 1, lifted: false });
    return ok(recompute(q));
  }
  if (method === "PUT") {
    const b = JSON.parse(body ?? "{}") as Partial<Q>;
    if (b.weight !== undefined && (b.weight < 1 || b.weight > 100))
      return ok({ error: "invalid quota", detail: "use 1 to 100" }, 400);
    Object.assign(q, b);
    return ok(recompute(q));
  }
  return null;
}

export function ownerOrderState(): "position" | "users" {
  return ownerOrder;
}

export function setOwnerOrder(v: unknown): void {
  if (v === "position" || v === "users") ownerOrder = v;
}
