// The sign-in link of a token-only kiosk (GONZBD-151): /login?token=...
//
// The token must not stay in the address bar, the browser history or a
// request log. The page reads it, replaces the address at once (so the
// history entry no longer holds it) and exchanges it for a session with a
// POST. The link is also accepted as /login#token=..., which a browser never
// sends to the server.

let taken = false;

/**
 * Returns the sign-in token the page was opened with, and removes it from the
 * address. It answers only once per page load, so a second call (React runs
 * effects twice in development) cannot sign in twice.
 */
export function takeSignInToken(
  loc: Location = window.location,
): string | null {
  if (taken) return null;
  const fromQuery = new URLSearchParams(loc.search).get("token");
  const fromHash = new URLSearchParams(loc.hash.replace(/^#/, "")).get("token");
  const token = (fromQuery ?? fromHash ?? "").trim();
  if (!token) return null;
  taken = true;
  // Back to the app's own address: the path of /login is only the link's.
  const path = loc.pathname.replace(/login\/?$/, "");
  window.history.replaceState(window.history.state, "", path || "/");
  return token;
}

/** Forgets that a token was taken; for tests. */
export function resetSignInToken(): void {
  taken = false;
}

/** The full sign-in link for a path the server returned. */
export function signInLink(
  signInPath: string,
  loc: Location = window.location,
): string {
  const dir = loc.pathname.replace(/[^/]*$/, "");
  return `${loc.origin}${dir}${signInPath.replace(/^\//, "")}`;
}
