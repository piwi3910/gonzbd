import { afterEach, describe, expect, it, vi } from "vitest";
import { api, apiDownload, setCsrfToken } from "./client";

// The reveal endpoints (main key, backup key, job password, feed address) answer a secret over GET
// only when the request carries the session's CSRF token (auth.RequireSession). Fails if: a GET is
// sent without X-CSRF-Token, so every reveal in the app answers "invalid CSRF token".
describe("api client CSRF header", () => {
  afterEach(() => {
    setCsrfToken("");
    vi.unstubAllGlobals();
  });

  function stubFetch() {
    const calls: { url: string; headers: Record<string, string> }[] = [];
    vi.stubGlobal(
      "fetch",
      vi.fn(async (url: string, init: { headers: Record<string, string> }) => {
        calls.push({ url, headers: init.headers });
        return new Response(JSON.stringify({ key: "k" }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        });
      }),
    );
    return calls;
  }

  it("sends the token on a GET reveal", async () => {
    const calls = stubFetch();
    setCsrfToken("tok");
    await api("/api/v1/apikeys/main/reveal");
    expect(calls[0].headers["X-CSRF-Token"]).toBe("tok");
  });

  it("sends the token on a POST", async () => {
    const calls = stubFetch();
    setCsrfToken("tok");
    await api("/api/v1/apikeys/main/regenerate", { method: "POST" });
    expect(calls[0].headers["X-CSRF-Token"]).toBe("tok");
  });

  it("sends the token on a GET download", async () => {
    const calls = stubFetch();
    setCsrfToken("tok");
    await apiDownload("/api/v1/backups/x", "GET").catch(() => undefined);
    expect(calls[0].headers["X-CSRF-Token"]).toBe("tok");
  });

  it("sends no header before a session is known", async () => {
    const calls = stubFetch();
    await api("/api/v1/session");
    expect(calls[0].headers["X-CSRF-Token"]).toBeUndefined();
  });
});
