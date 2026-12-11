import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import type { ServerEntry, ServerStats } from "../api/types.ts";
import { mockApi } from "../test/helpers.ts";
import { Servers } from "./Servers.tsx";

const server: ServerEntry = {
  id: "s1",
  name: "Main",
  host: "news.example.com",
  port: 563,
  tls: true,
  username: "me",
  password: "********",
  max_conns: 20,
  pipeline_depth: 2,
  priority: 0,
  role: "primary",
  enabled: true,
  retention_days: 3000,
  account: "",
  account_max_conns: 0,
  quota_bytes: 0,
  quota_period: "none",
  quota_reset_day: 0,
};
const stats: ServerStats = {
  server_id: "s1",
  bytes: 2048,
  articles_ok: 90,
  articles_missing: 4,
  articles_failed: 1,
  active_connections: 7,
  throughput_bytes_per_sec: 1048576,
  quota_used: 0,
  quota_bytes: 0,
  next_reset: "0001-01-01T00:00:00Z",
};

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi({
    "GET /api/v1/servers": [server],
    "GET /api/v1/servers/s1/stats": stats,
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Servers />);
  return api;
}

const putBody = (calls: { method: string; body: unknown }[]) =>
  JSON.parse(calls.find((c) => c.method === "PUT")!.body as string);

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("Servers view", () => {
  // Leaving the password field alone must keep the stored one: the request carries "".
  it("saving an edit without touching the password sends an empty password", async () => {
    const { calls } = setup({ "PUT /api/v1/servers/s1": server });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Main" }),
    );
    await userEvent.clear(screen.getByLabelText("Max connections"));
    await userEvent.type(screen.getByLabelText("Max connections"), "8");
    await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
    await waitFor(() =>
      expect(calls.some((c) => c.method === "PUT")).toBe(true),
    );
    expect(putBody(calls)).toMatchObject({
      password: "",
      max_conns: 8,
      host: "news.example.com",
    });
  });

  // Typing a new password must send exactly the typed text, without the mask.
  it("typing a new password replaces the stored one", async () => {
    const { calls } = setup({ "PUT /api/v1/servers/s1": server });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Main" }),
    );
    const pw = screen.getByLabelText("Password") as HTMLInputElement;
    expect(pw.type).toBe("password");
    await userEvent.type(pw, "hunter2");
    expect(pw.value).toBe("hunter2");
    await userEvent.click(screen.getByRole("button", { name: "Show" }));
    expect(pw.type).toBe("text");
    await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
    await waitFor(() =>
      expect(calls.some((c) => c.method === "PUT")).toBe(true),
    );
    expect(putBody(calls).password).toBe("hunter2");
  });

  // The stored password must never be revealable: Show stays off until the user types.
  it("cannot reveal a stored password", async () => {
    setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Main" }),
    );
    expect(
      (screen.getByRole("button", { name: "Show" }) as HTMLButtonElement)
        .disabled,
    ).toBe(true);
    expect(screen.getByText(/cannot be shown again/)).toBeTruthy();
  });

  // Client validation must block the request and name the field, like the server would.
  it("blocks an invalid form and shows the error next to the field", async () => {
    const { calls } = setup({ "POST /api/v1/servers": server });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add server" }),
    );
    await userEvent.click(screen.getByRole("button", { name: "Save server" }));
    const host = screen.getByLabelText("Host");
    expect(host.getAttribute("aria-invalid")).toBe("true");
    expect(host.getAttribute("aria-describedby")).toBeTruthy();
    expect(screen.getByText("The host name is required")).toBeTruthy();
    expect(calls.some((c) => c.method === "POST")).toBe(false);
  });

  // A server-side 400 {error, field} must land next to that field, not in a generic banner.
  it("shows a server 400 next to its field", async () => {
    setup({
      "POST /api/v1/servers": new Response(
        JSON.stringify({
          error: "the port must be between 1 and 65535",
          field: "port",
        }),
        {
          status: 400,
        },
      ),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add server" }),
    );
    await userEvent.type(screen.getByLabelText("Host"), "h.example");
    await userEvent.click(screen.getByRole("button", { name: "Save server" }));
    const err = await screen.findByText("the port must be between 1 and 65535");
    expect(err.id).toBe(
      screen
        .getByLabelText("Port")
        .getAttribute("aria-describedby")
        ?.split(" ")
        .find((i) => i.endsWith("-err")),
    );
  });

  // The inline test must post the form's values (with the stored-password marker) and show stage and message.
  it("tests the connection with the form values and shows the stage", async () => {
    const { calls } = setup({
      "POST /api/v1/servers/test": {
        ok: false,
        stage: "auth",
        message: "The server rejected the username or password",
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Main" }),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Test connection" }),
    );
    expect(
      await screen.findByText(
        /Signing in: The server rejected the username or password/,
      ),
    ).toBeTruthy();
    const body = JSON.parse(
      calls.find((c) => c.path === "/api/v1/servers/test")!.body as string,
    );
    expect(body).toMatchObject({
      id: "s1",
      password: "",
      host: "news.example.com",
    });
  });

  // Counters must come from the stats endpoint, so a broken poll leaves the card empty.
  it("shows live counters from the stats endpoint", async () => {
    setup();
    expect(await screen.findByText("1.0 MiB/s")).toBeTruthy();
    expect(screen.getByText("90")).toBeTruthy();
    expect(screen.getByText("7")).toBeTruthy();
  });

  // Deleting must go through an in-page confirmation and then DELETE the right id.
  it("delete confirms in a dialog then DELETEs", async () => {
    const { calls } = setup({
      "DELETE /api/v1/servers/s1": new Response(null, { status: 204 }),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Delete Main" }),
    );
    expect(calls.some((c) => c.method === "DELETE")).toBe(false);
    await userEvent.click(
      screen.getByRole("button", { name: "Delete server" }),
    );
    await waitFor(() =>
      expect(
        calls.some(
          (c) => c.method === "DELETE" && c.path === "/api/v1/servers/s1",
        ),
      ).toBe(true),
    );
  });

  // A down server shows a badge with the reason and the retry time; the
  // badge disappears when the next poll reports it up again.
  it("shows a Down badge with the reason and clears it when up", async () => {
    let down: ServerStats["down"] = {
      since: new Date(Date.now() - 30_000).toISOString(),
      next_retry: new Date(Date.now() + 20_000).toISOString(),
      last_error: "dial tcp: connection refused",
      consecutive_failures: 5,
    };
    const api = mockApi({
      "GET /api/v1/servers": [server],
      "GET /api/v1/servers/s1/stats": () => ({ ...stats, down }),
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<Servers />);
    expect(await screen.findByText("Down")).toBeTruthy();
    expect(screen.getByText(/connection refused/)).toBeTruthy();
    expect(screen.getByText(/retrying in/)).toBeTruthy();
    down = undefined;
    await waitFor(() => expect(screen.queryByText("Down")).toBeNull(), {
      timeout: 4000,
    });
    expect(screen.queryByText(/connection refused/)).toBeNull();
  });
});
