import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import {
  claudeCodeCommand,
  genericConfig,
  McpSection,
  mcpServersConfig,
  mcpUrl,
  type McpSettings,
} from "./McpSection.tsx";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const tools = ["get_server_status", "list_queue", "list_history"];

function setup(role: "admin" | "viewer" = "admin") {
  let state: McpSettings = {
    enabled: false,
    path: "/gonzbd/mcp",
    protocol_versions: ["2026-07-28"],
    tools,
  };
  const api = mockApi({
    "GET /api/v1/auth/session": { authenticated: true, totp: false, role },
    "GET /api/v1/settings/mcp": () => state,
    "PUT /api/v1/settings/mcp": ({ init }: { init?: RequestInit }) => {
      state = { ...state, ...JSON.parse(String(init?.body)) };
      return state;
    },
  });
  vi.stubGlobal("fetch", api.fetch);
  const push = vi.fn();
  render(<McpSection push={push} />);
  return { api, push };
}

describe("McpSection", () => {
  it("is off until switched on, then shows the address and the client configurations", async () => {
    const { api, push } = setup();
    const sw = (await screen.findByRole("switch", {
      name: "Enable the MCP server",
    })) as HTMLInputElement;
    await waitFor(() => expect(sw.disabled).toBe(false));
    expect(sw.checked).toBe(false);
    expect(screen.queryByTestId("mcp-url")).toBeNull();

    await userEvent.click(sw);
    await waitFor(() => {
      const put = api.calls.find((c) => c.method === "PUT");
      expect(JSON.parse(String(put?.body))).toEqual({ enabled: true });
    });
    const url = `${window.location.origin}/gonzbd/mcp`;
    expect((await screen.findByTestId("mcp-url")).textContent).toBe(url);
    expect(push).toHaveBeenCalledWith(
      expect.objectContaining({ tone: "good", title: "The MCP server is on" }),
    );
    // The configurations carry the address and a Bearer header, never a query-string key.
    const text = document.body.textContent ?? "";
    expect(text).toContain('"Authorization": "Bearer YOUR_KEY_OR_TOKEN"');
    expect(text).toContain('"mcpServers"');
    expect(text).toContain(`claude mcp add --transport http gonzbd ${url}`);
    expect(text).not.toMatch(/\?(api)?key=/i);
    expect(text).toContain("list_history");
  });

  it("leaves the switch to an admin", async () => {
    setup("viewer");
    const sw = (await screen.findByRole("switch", {
      name: "Enable the MCP server",
    })) as HTMLInputElement;
    await waitFor(() => expect(sw.disabled).toBe(true));
  });

  it("hides itself when the server has no MCP settings", async () => {
    const api = mockApi({
      "GET /api/v1/auth/session": { authenticated: true, totp: false },
    });
    vi.stubGlobal("fetch", api.fetch);
    const { container } = render(<McpSection push={vi.fn()} />);
    await waitFor(() =>
      expect(api.calls.some((c) => c.path === "/api/v1/settings/mcp")).toBe(
        true,
      ),
    );
    await waitFor(() => expect(container.textContent).toBe(""));
  });

  it("builds the configurations from the address", () => {
    const url = mcpUrl("/mcp", "https://nas.lan");
    expect(url).toBe("https://nas.lan/mcp");
    expect(JSON.parse(genericConfig(url))).toEqual({
      url,
      headers: { Authorization: "Bearer YOUR_KEY_OR_TOKEN" },
    });
    expect(JSON.parse(mcpServersConfig(url)).mcpServers.gonzbd).toEqual({
      type: "http",
      url,
      headers: { Authorization: "Bearer YOUR_KEY_OR_TOKEN" },
    });
    expect(claudeCodeCommand(url)).toBe(
      'claude mcp add --transport http gonzbd https://nas.lan/mcp --header "Authorization: Bearer YOUR_KEY_OR_TOKEN"',
    );
  });
});
