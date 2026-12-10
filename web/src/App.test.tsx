import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import App from "./App";

const json = (body: object, status = 200) =>
  new Response(JSON.stringify(body), { status });
const signedOut = {
  authenticated: false,
  setupRequired: false,
  username: "",
  csrfToken: "",
};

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
    expect(screen.queryByRole("heading", { name: "gonzbd" })).toBeNull();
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
    expect(screen.queryByRole("heading", { name: "gonzbd" })).toBeNull();
  });

  // Showing login for an authenticated session would break this.
  it("authenticated renders home", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () =>
        json({
          authenticated: true,
          setupRequired: false,
          username: "admin",
          csrfToken: "tok",
        }),
      ),
    );
    render(<App />);
    expect(await screen.findByRole("heading", { name: "gonzbd" })).toBeTruthy();
    expect(screen.queryByLabelText("Password")).toBeNull();
  });

  // Not sending the CSRF token and credentials on state changes would break this.
  it("sends the CSRF token and credentials on state-changing requests", async () => {
    const fetchMock = vi.fn(async (_url: string, init?: RequestInit) =>
      init?.method === "POST"
        ? json({ ok: true })
        : json({
            authenticated: true,
            setupRequired: false,
            username: "admin",
            csrfToken: "tok-1",
          }),
    );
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
