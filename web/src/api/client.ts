// Fetch wrapper for the Gonzo API: sends the session cookie, adds the CSRF
// token to state-changing requests and routes the app to login on 401.

import { t } from "../i18n/index.ts";

export interface SessionState {
  authenticated: boolean;
  setupRequired: boolean;
  username: string;
  csrfToken: string;
  role?: "admin" | "user" | "viewer" | "";
  userId?: number;
  totp?: boolean;
  /** How many passkeys the signed-in user has registered. */
  passkeys?: number;
  /** False when the server has no public URL, so passkeys cannot be offered. */
  passkeysAvailable?: boolean;
  /** RFC 3339, or "" when the password was never changed. */
  passwordChangedAt?: string;
  /** The user is a token-only kiosk: no password, passkeys or two-factor codes. */
  tokenOnly?: boolean;
}

export class ApiError extends Error {
  readonly status: number;
  /** The request field a 400 response blames, when it names one. */
  readonly field: string;
  /** The response's longer explanation ("detail"), when it has one. */
  readonly detail: string;
  /** Machine-readable cause of a refusal (a 409 of /jobs/{id}/force), when given. */
  readonly reason: string;
  /** The code of a refusal the app words itself (the speed tests), with its parameters. */
  code = "";
  params: Record<string, string> = {};
  /** True when a sign-in was refused only because a two-factor code is needed. */
  totpRequired = false;
  constructor(
    status: number,
    message: string,
    field = "",
    detail = "",
    reason = "",
  ) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.field = field;
    this.detail = detail;
    this.reason = reason;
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

/** Fired on window after every state-changing request that succeeded, so a view can refresh what it derived. */
export const CHANGED_EVENT = "gz:api-changed";

const SAFE_METHODS = new Set(["GET", "HEAD", "OPTIONS"]);

export async function api<T = unknown>(
  path: string,
  init: { method?: string; body?: unknown; signal?: AbortSignal } = {},
): Promise<T> {
  const method = (init.method ?? "GET").toUpperCase();
  const headers: Record<string, string> = { Accept: "application/json" };
  const isForm = init.body instanceof FormData;
  if (init.body !== undefined && !isForm)
    headers["Content-Type"] = "application/json";
  // Every request carries the token, GET included: the reveal endpoints answer a secret over GET only
  // to a session that proves its token (auth.RequireSession). A header is not sent cross-site.
  if (csrfToken) headers["X-CSRF-Token"] = csrfToken;

  let body: BodyInit | undefined;
  if (init.body !== undefined)
    body = isForm ? (init.body as FormData) : JSON.stringify(init.body);
  const res = await fetch(apiUrl(path), {
    method,
    headers,
    credentials: "include",
    body,
    signal: init.signal,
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
        : t("api.client.requestFailed", { status: res.status });
    const err = new ApiError(
      res.status,
      msg,
      typeof obj.field === "string" ? obj.field : "",
      typeof obj.detail === "string" ? obj.detail : "",
      typeof obj.reason === "string" ? obj.reason : "",
    );
    if (typeof obj.code === "string") err.code = obj.code;
    if (obj.params && typeof obj.params === "object")
      err.params = obj.params as Record<string, string>;
    err.totpRequired = obj.totpRequired === true;
    throw err;
  }
  if (!SAFE_METHODS.has(method)) window.dispatchEvent(new Event(CHANGED_EVENT));
  return data as T;
}

/** A request whose successful answer is a file, such as a backup archive. */
export async function apiDownload(
  path: string,
  method = "POST",
): Promise<{ blob: Blob; filename: string }> {
  const headers: Record<string, string> = {};
  // Every request carries the token, GET included: the reveal endpoints answer a secret over GET only
  // to a session that proves its token (auth.RequireSession). A header is not sent cross-site.
  if (csrfToken) headers["X-CSRF-Token"] = csrfToken;
  const res = await fetch(apiUrl(path), {
    method,
    headers,
    credentials: "include",
  });
  if (!res.ok) {
    if (res.status === 401) unauthorizedHandler?.();
    const data: unknown = await res.json().catch(() => null);
    const obj =
      data && typeof data === "object" ? (data as Record<string, unknown>) : {};
    throw new ApiError(
      res.status,
      typeof obj.error === "string"
        ? obj.error
        : t("api.client.requestFailed", { status: res.status }),
      typeof obj.field === "string" ? obj.field : "",
      typeof obj.detail === "string" ? obj.detail : "",
    );
  }
  const disposition = res.headers.get("Content-Disposition") ?? "";
  const match = /filename="?([^";]+)"?/.exec(disposition);
  return { blob: await res.blob(), filename: match?.[1] ?? "gonzo-backup" };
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
export interface LoginOptions {
  totp?: string;
  recoveryCode?: string;
  remember?: boolean;
}

export async function login(
  username: string,
  password: string,
  opts: LoginOptions = {},
): Promise<SessionState> {
  const s = await api<SessionState>("/api/v1/auth/login", {
    method: "POST",
    body: { username, password, ...opts },
  });
  setCsrfToken(s.csrfToken);
  return s;
}

/** Exchanges a kiosk sign-in token for a session. */
export async function tokenLogin(token: string): Promise<SessionState> {
  const s = await api<SessionState>("/api/v1/auth/token", {
    method: "POST",
    body: { token },
  });
  setCsrfToken(s.csrfToken);
  return s;
}

/** Records the session a passkey sign-in returned. */
export function adoptSession(s: SessionState): SessionState {
  setCsrfToken(s.csrfToken);
  return s;
}

export async function logout(): Promise<void> {
  await api("/api/v1/auth/logout", { method: "POST" });
  setCsrfToken("");
}
