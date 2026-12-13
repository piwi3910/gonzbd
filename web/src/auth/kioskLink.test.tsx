import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import { FakeEventSource, mockApi } from "../test/helpers.ts";
import App from "../App.tsx";
import { resetSignInToken, signInLink, takeSignInToken } from "./kioskLink.ts";

beforeEach(() => resetSignInToken());
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

const signedOut = {
  authenticated: false,
  setupRequired: false,
  username: "",
  csrfToken: "",
};
const kioskSession = {
  authenticated: true,
  setupRequired: false,
  username: "Kiosk",
  csrfToken: "t",
  role: "viewer",
  tokenOnly: true,
};

describe("kiosk sign-in link", () => {
  it("takes the token out of the address at once, once", () => {
    window.history.replaceState(null, "", "/login?token=3.abc");
    expect(takeSignInToken()).toBe("3.abc");
    expect(window.location.search).toBe("");
    expect(window.location.pathname).toBe("/");
    expect(takeSignInToken()).toBeNull();
  });

  it("also takes a token from the fragment, which is never sent", () => {
    window.history.replaceState(null, "", "/login#token=3.abc");
    expect(takeSignInToken()).toBe("3.abc");
    expect(window.location.hash).toBe("");
  });

  it("builds the link from the page's own address", () => {
    expect(
      signInLink("/login?token=3.abc", {
        origin: "https://dl.example",
        pathname: "/gonzbd/",
      } as Location),
    ).toBe("https://dl.example/gonzbd/login?token=3.abc");
  });

  // The token must travel in a POST body, never in a GET URL.
  it("exchanges the token with a POST and signs in", async () => {
    window.history.replaceState(null, "", "/login?token=3.abc");
    let signedIn = false;
    const api = mockApi({
      "POST /api/v1/auth/token": () => {
        signedIn = true;
        return kioskSession;
      },
      "GET /api/v1/auth/session": () => (signedIn ? kioskSession : signedOut),
    });
    vi.stubGlobal("fetch", api.fetch);
    vi.stubGlobal("EventSource", FakeEventSource);
    render(<App />);
    await waitFor(() =>
      expect(api.calls.some((c) => c.path === "/api/v1/auth/session")).toBe(
        true,
      ),
    );
    await waitFor(() =>
      expect(screen.queryByText("Sign in to gonzbd")).toBeNull(),
    );
    const post = api.calls.find((c) => c.path === "/api/v1/auth/token")!;
    expect(post.method).toBe("POST");
    expect(JSON.parse(String(post.body))).toEqual({ token: "3.abc" });
    expect(api.calls.every((c) => !c.search.includes("abc"))).toBe(true);
    expect(window.location.search).toBe("");
  });

  it("says so on the sign-in page when the link is no good", async () => {
    window.history.replaceState(null, "", "/login?token=3.bad");
    const api = mockApi({
      "POST /api/v1/auth/token": () =>
        new Response(
          JSON.stringify({ error: "that sign-in link is not valid" }),
          { status: 401 },
        ),
      "GET /api/v1/auth/session": signedOut,
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<App />);
    expect((await screen.findByRole("alert")).textContent).toBe(
      "that sign-in link is not valid",
    );
    expect(screen.getByText("Sign in to gonzbd")).toBeTruthy();
  });
});
