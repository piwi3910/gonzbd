// Fetch wrapper for the gonzbd API: sends the session cookie, adds the CSRF
// token to state-changing requests and routes the app to login on 401.

export interface SessionState {
  authenticated: boolean;
  setupRequired: boolean;
  username: string;
  csrfToken: string;
}

export class ApiError extends Error {
  readonly status: number;
  constructor(status: number, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

let csrfToken = "";
let unauthorizedHandler: (() => void) | null = null;

/** Registers the callback invoked when a request is answered with 401. */
export function onUnauthorized(handler: (() => void) | null): void {
  unauthorizedHandler = handler;
}

export function setCsrfToken(token: string): void {
  csrfToken = token;
}

const SAFE_METHODS = new Set(["GET", "HEAD", "OPTIONS"]);

export async function api<T = unknown>(
  path: string,
  init: { method?: string; body?: unknown } = {},
): Promise<T> {
  const method = (init.method ?? "GET").toUpperCase();
  const headers: Record<string, string> = { Accept: "application/json" };
  if (init.body !== undefined) headers["Content-Type"] = "application/json";
  if (!SAFE_METHODS.has(method) && csrfToken) headers["X-CSRF-Token"] = csrfToken;

  const res = await fetch(path, {
    method,
    headers,
    credentials: "include",
    body: init.body === undefined ? undefined : JSON.stringify(init.body),
  });
  const data: unknown = await res.json().catch(() => null);
  if (!res.ok) {
    // The auth endpoints answer 401 for bad credentials; only other routes mean the session ended.
    if (res.status === 401 && !path.startsWith("/api/v1/auth/")) unauthorizedHandler?.();
    const msg =
      data && typeof data === "object" && "error" in data && typeof data.error === "string"
        ? data.error
        : `request failed (${res.status})`;
    throw new ApiError(res.status, msg);
  }
  return data as T;
}

/** Loads the session and remembers its CSRF token. */
export async function fetchSession(): Promise<SessionState> {
  const s = await api<SessionState>("/api/v1/auth/session");
  setCsrfToken(s.csrfToken);
  return s;
}

async function authenticate(path: string, username: string, password: string): Promise<SessionState> {
  const s = await api<SessionState>(path, { method: "POST", body: { username, password } });
  setCsrfToken(s.csrfToken);
  return s;
}

export const setup = (u: string, p: string) => authenticate("/api/v1/auth/setup", u, p);
export const login = (u: string, p: string) => authenticate("/api/v1/auth/login", u, p);

export async function logout(): Promise<void> {
  await api("/api/v1/auth/logout", { method: "POST" });
  setCsrfToken("");
}
