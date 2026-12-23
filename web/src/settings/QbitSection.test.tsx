import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { QbitSection, type QbitSettings } from "./QbitSection.tsx";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

function setup(role: "admin" | "viewer" = "admin", passwordSet = false) {
  let state: QbitSettings = {
    enabled: true,
    username: "",
    password_set: passwordSet,
    path: "/gonzbd",
    version: "v5.1.0",
    webapi_version: "2.11.4",
  };
  const api = mockApi({
    "GET /api/v1/auth/session": { authenticated: true, totp: false, role },
    "GET /api/v1/settings/qbittorrent": () => state,
    "PUT /api/v1/settings/qbittorrent": ({ init }: { init?: RequestInit }) => {
      const b = JSON.parse(String(init?.body));
      state = {
        ...state,
        ...(b.enabled !== undefined && { enabled: b.enabled }),
        ...(b.username !== undefined && { username: b.username }),
        ...(b.password !== undefined && { password_set: b.password !== "" }),
      };
      return state;
    },
  });
  vi.stubGlobal("fetch", api.fetch);
  const push = vi.fn();
  render(<QbitSection push={push} />);
  return { api, push };
}

const puts = (api: ReturnType<typeof setup>["api"]) =>
  api.calls.filter((c) => c.method === "PUT");

describe("QbitSection", () => {
  it("shows what to enter in the arr applications", async () => {
    setup();
    expect((await screen.findByTestId("qbit-host")).textContent).toBe(
      window.location.hostname,
    );
    expect(screen.getByTestId("qbit-base").textContent).toBe("/gonzbd");
    expect(screen.getByTestId("qbit-port").textContent).not.toBe("");
  });

  it("switches off and on", async () => {
    const { api, push } = setup();
    const sw = (await screen.findByRole("switch", {
      name: "Enable the qBittorrent-compatible API",
    })) as HTMLInputElement;
    await waitFor(() => expect(sw.disabled).toBe(false));
    expect(sw.checked).toBe(true);
    await userEvent.click(sw);
    await waitFor(() =>
      expect(JSON.parse(String(puts(api)[0]?.body))).toEqual({
        enabled: false,
      }),
    );
    expect(push).toHaveBeenCalledWith(
      expect.objectContaining({ tone: "good" }),
    );
    expect(screen.queryByTestId("qbit-address")).toBeNull();
  });

  it("saves the credentials and never echoes the password", async () => {
    const { api } = setup();
    const user = await screen.findByLabelText("User name");
    await waitFor(() =>
      expect((user as HTMLInputElement).disabled).toBe(false),
    );
    await userEvent.type(user, "arr");
    await userEvent.type(screen.getByLabelText("Password"), "hunter2hunter2");
    await userEvent.click(screen.getByRole("button", { name: "Save sign-in" }));
    await waitFor(() => expect(puts(api)).toHaveLength(1));
    expect(JSON.parse(String(puts(api)[0].body))).toEqual({
      username: "arr",
      password: "hunter2hunter2",
    });
    await waitFor(() =>
      expect(
        (screen.getByLabelText("Password") as HTMLInputElement).value,
      ).toBe(""),
    );
    expect(document.body.textContent).not.toContain("hunter2");
    expect(
      (screen.getByLabelText("Password") as HTMLInputElement).placeholder,
    ).toBe("A password is set");
  });

  it("removes the password", async () => {
    const { api } = setup("admin", true);
    const btn = await screen.findByRole("button", {
      name: "Remove the password",
    });
    await waitFor(() =>
      expect((btn as HTMLButtonElement).disabled).toBe(false),
    );
    await userEvent.click(btn);
    await waitFor(() =>
      expect(JSON.parse(String(puts(api)[0]?.body))).toEqual({ password: "" }),
    );
    await waitFor(() =>
      expect(
        screen.queryByRole("button", { name: "Remove the password" }),
      ).toBeNull(),
    );
  });

  it("leaves the controls to an admin", async () => {
    setup("viewer");
    const sw = (await screen.findByRole("switch", {
      name: "Enable the qBittorrent-compatible API",
    })) as HTMLInputElement;
    await waitFor(() => expect(sw.disabled).toBe(true));
    expect(
      (
        screen.getByRole("button", {
          name: "Save sign-in",
        }) as HTMLButtonElement
      ).disabled,
    ).toBe(true);
  });

  it.each([403, 404, 501])("hides itself on HTTP %i", async (status) => {
    const api = mockApi({
      "GET /api/v1/auth/session": { authenticated: true, totp: false },
      "GET /api/v1/settings/qbittorrent": () =>
        new Response(JSON.stringify({ error: "no" }), { status }),
    });
    vi.stubGlobal("fetch", api.fetch);
    const { container } = render(<QbitSection push={vi.fn()} />);
    await waitFor(() =>
      expect(
        api.calls.some((c) => c.path === "/api/v1/settings/qbittorrent"),
      ).toBe(true),
    );
    await waitFor(() => expect(container.textContent).toBe(""));
  });
});
