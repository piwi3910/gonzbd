import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  cleanup,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import App from "./App";
import { FakeEventSource } from "./test/helpers";

const json = (body: object, status = 200) =>
  new Response(JSON.stringify(body), { status });
const signedOut = {
  authenticated: false,
  setupRequired: false,
  username: "",
  csrfToken: "",
};

beforeEach(() => {
  FakeEventSource.reset();
  vi.stubGlobal("EventSource", FakeEventSource);
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("App gate", () => {
  // Rendering Login or Home while setupRequired would break this.
  it("setup required renders only the setup page", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => json({ ...signedOut, setupRequired: true })),
    );
    render(<App />);
    expect(
      await screen.findByRole("heading", { name: "Set up gonzbd" }),
    ).toBeTruthy();
    expect(screen.getByLabelText("Confirm password")).toBeTruthy();
    expect(
      screen.queryByRole("heading", { name: "Sign in to gonzbd" }),
    ).toBeNull();
    expect(screen.queryByRole("navigation")).toBeNull();
  });

  // Skipping the authenticated check would render home here.
  it("unauthenticated renders login", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => json(signedOut)),
    );
    render(<App />);
    expect(
      await screen.findByRole("heading", { name: "Sign in to gonzbd" }),
    ).toBeTruthy();
    expect(screen.queryByRole("navigation")).toBeNull();
  });

  // Showing login for an authenticated session would break this.
  it("authenticated renders the shell with navigation and the dashboard", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (url: string) => {
        if (url.endsWith("/api/v1/auth/session"))
          return json({
            authenticated: true,
            setupRequired: false,
            username: "admin",
            csrfToken: "tok",
          });
        if (url.includes("/api/v1/status"))
          return json({
            downloads_paused: false,
            postprocessing_paused: false,
            bandwidth_limit: 0,
          });
        return json({ total: 0, limit: 50, offset: 0, jobs: [] });
      }),
    );
    render(<App />);
    expect(
      await screen.findByRole("heading", { name: "Dashboard", level: 1 }),
    ).toBeTruthy();
    const nav = screen.getByRole("navigation", { name: "Primary" });
    expect(
      ["Dashboard", "Queue", "History", "Servers", "Settings"].every((n) =>
        within(nav).getByRole("link", { name: n }),
      ),
    ).toBe(true);
    expect(screen.queryByLabelText("Password")).toBeNull();
  });

  // Not sending the CSRF token and credentials on state changes would break this.
  it("sends the CSRF token and credentials on state-changing requests", async () => {
    const fetchMock = vi.fn(async (url: string, init?: RequestInit) => {
      if (init?.method === "POST") return json({ ok: true });
      if (String(url).endsWith("/api/v1/auth/session"))
        return json({
          authenticated: true,
          setupRequired: false,
          username: "admin",
          csrfToken: "tok-1",
        });
      return json({ total: 0, limit: 50, offset: 0, jobs: [] });
    });
    vi.stubGlobal("fetch", fetchMock);
    render(<App />);
    await userEvent.click(
      await screen.findByRole("button", { name: /sign out/i }),
    );
    await waitFor(() =>
      expect(fetchMock.mock.calls.some(([, i]) => i?.method === "POST")).toBe(
        true,
      ),
    );
    const post = fetchMock.mock.calls.find(([, i]) => i?.method === "POST")!;
    expect(post[0]).toBe("/api/v1/auth/logout");
    expect((post[1]!.headers as Record<string, string>)["X-CSRF-Token"]).toBe(
      "tok-1",
    );
    expect(post[1]!.credentials).toBe("include");
  });

  // Dropping role=alert would make login errors silent for screen readers.
  it("announces a failed login", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (_url: string, init?: RequestInit) =>
        init?.method === "POST"
          ? json({ error: "invalid username or password" }, 401)
          : json(signedOut),
      ),
    );
    render(<App />);
    await userEvent.type(await screen.findByLabelText("Username"), "admin");
    await userEvent.type(
      screen.getByLabelText("Password"),
      "wrong-password{Enter}",
    );
    expect((await screen.findByRole("alert")).textContent).toBe(
      "invalid username or password",
    );
  });
});
