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
  /** The request field a 400 response blames, when it names one. */
  readonly field: string;
  /** The response's longer explanation ("detail"), when it has one. */
  readonly detail: string;
  constructor(status: number, message: string, field = "", detail = "") {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.field = field;
    this.detail = detail;
  }
}

/**
 * Resolves an API path against the app's base so the UI also works below a
 * URL prefix. The build uses a relative base ("./"), so the result stays
 * relative to the page.
 */
export function apiUrl(path: string): string {
  const base = import.meta.env.BASE_URL;
  return (base.endsWith("/") ? base : base + "/") + path.replace(/^\//, "");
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
  const isForm = init.body instanceof FormData;
  if (init.body !== undefined && !isForm)
    headers["Content-Type"] = "application/json";
  if (!SAFE_METHODS.has(method) && csrfToken)
    headers["X-CSRF-Token"] = csrfToken;

  let body: BodyInit | undefined;
  if (init.body !== undefined)
    body = isForm ? (init.body as FormData) : JSON.stringify(init.body);
  const res = await fetch(apiUrl(path), {
    method,
    headers,
    credentials: "include",
    body,
  });
  const data: unknown = await res.json().catch(() => null);
  if (!res.ok) {
    // The auth endpoints answer 401 for bad credentials; only other routes mean the session ended.
    if (res.status === 401 && !path.startsWith("/api/v1/auth/"))
      unauthorizedHandler?.();
    const obj =
      data && typeof data === "object" ? (data as Record<string, unknown>) : {};
    const msg =
      typeof obj.error === "string"
        ? obj.error
        : `request failed (${res.status})`;
    throw new ApiError(
      res.status,
      msg,
      typeof obj.field === "string" ? obj.field : "",
      typeof obj.detail === "string" ? obj.detail : "",
    );
  }
  return data as T;
}

/** Loads the session and remembers its CSRF token. */
export async function fetchSession(): Promise<SessionState> {
  const s = await api<SessionState>("/api/v1/auth/session");
  setCsrfToken(s.csrfToken);
  return s;
}

async function authenticate(
  path: string,
  username: string,
  password: string,
): Promise<SessionState> {
  const s = await api<SessionState>(path, {
    method: "POST",
    body: { username, password },
  });
  setCsrfToken(s.csrfToken);
  return s;
}

export const setup = (u: string, p: string) =>
  authenticate("/api/v1/auth/setup", u, p);
export const login = (u: string, p: string) =>
  authenticate("/api/v1/auth/login", u, p);

export async function logout(): Promise<void> {
  await api("/api/v1/auth/logout", { method: "POST" });
  setCsrfToken("");
}
