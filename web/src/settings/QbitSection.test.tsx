import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { QbitRows, type QbitSettings } from "./QbitSection.tsx";
import type { KeysState } from "./keys.tsx";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

function setup(role: "admin" | "viewer" = "admin") {
  let state: QbitSettings = {
    enabled: true,
    path: "/gonzo",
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
      };
      return state;
    },
  });
  vi.stubGlobal("fetch", api.fetch);
  const push = vi.fn();
  const copy = vi.fn(() => Promise.resolve());
  const keys = { copy } as unknown as KeysState;
  render(<QbitRows push={push} keys={keys} />);
  return { api, push, copy };
}

const puts = (api: ReturnType<typeof setup>["api"]) =>
  api.calls.filter((c) => c.method === "PUT");

describe("QbitRows (the qBittorrent API in the API access section)", () => {
  it("shows what to enter in the arr applications", async () => {
    setup();
    expect((await screen.findByTestId("qbit-host")).textContent).toBe(
      window.location.hostname,
    );
    expect(screen.getByTestId("qbit-base").textContent).toBe("/gonzo");
    expect(screen.getByTestId("qbit-port").textContent).not.toBe("");
  });

  it("has the switch, the address and the API key instruction, and no sign-in form", async () => {
    setup();
    await screen.findByTestId("qbit-address");
    expect(
      screen.getByRole("switch", {
        name: "Enable the qBittorrent-compatible API",
      }),
    ).toBeTruthy();
    expect(
      screen.getByText(
        "User name: anything. Password: an API key (main or per-app; its scope limits what the app may do).",
      ),
    ).toBeTruthy();
    // Not a user name or password field, nor a save button for them.
    expect(screen.queryByLabelText("User name")).toBeNull();
    expect(screen.queryByLabelText("Password")).toBeNull();
    expect(screen.queryByRole("textbox")).toBeNull();
    expect(screen.queryByRole("button", { name: "Save sign-in" })).toBeNull();
    expect(
      screen.queryByRole("heading", { name: "qBittorrent-compatible API" }),
    ).toBeNull();
  });

  it("copies the main key", async () => {
    const { copy } = setup();
    const btn = await screen.findByRole("button", {
      name: "Copy Full API key",
    });
    await userEvent.click(btn);
    expect(copy).toHaveBeenCalledWith("main");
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

  it("leaves the controls to an admin", async () => {
    setup("viewer");
    const sw = (await screen.findByRole("switch", {
      name: "Enable the qBittorrent-compatible API",
    })) as HTMLInputElement;
    await waitFor(() => expect(sw.disabled).toBe(true));
    expect(
      screen.queryByRole("button", { name: "Copy Full API key" }),
    ).toBeNull();
  });

  it.each([403, 404, 501])("hides itself on HTTP %i", async (status) => {
    const api = mockApi({
      "GET /api/v1/auth/session": { authenticated: true, totp: false },
      "GET /api/v1/settings/qbittorrent": () =>
        new Response(JSON.stringify({ error: "no" }), { status }),
    });
    vi.stubGlobal("fetch", api.fetch);
    const { container } = render(
      <QbitRows push={vi.fn()} keys={{} as unknown as KeysState} />,
    );
    await waitFor(() =>
      expect(
        api.calls.some((c) => c.path === "/api/v1/settings/qbittorrent"),
      ).toBe(true),
    );
    await waitFor(() => expect(container.textContent).toBe(""));
  });
});
