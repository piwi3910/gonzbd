import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { TorrentNetworkSection } from "./TorrentNetworkSection.tsx";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const EXTERNAL = "/api/v1/settings/torrent-network/check-external";

const net = (over: Record<string, unknown> = {}) => ({
  mode: "direct",
  interface: "",
  proxy: "",
  port_mapping: false,
  port: 51413,
  port_check_url: "https://ifconfig.co/port/{port}",
  port_check_host: "ifconfig.co",
  port_check_confirmed: false,
  interfaces: [],
  status: { state: "direct", running: true },
  ...over,
});

function setup(state = net(), answer: unknown = {}) {
  const api = mockApi({
    "GET /api/v1/settings/torrent-network": () => state,
    "PUT /api/v1/settings/torrent-network": () => state,
    [`POST ${EXTERNAL}`]: () => answer,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<TorrentNetworkSection push={vi.fn()} />);
  return api;
}

const asked = (api: ReturnType<typeof mockApi>) =>
  api.calls.filter((c) => c.path === EXTERNAL);

describe("the test from the internet", () => {
  it("names the service and what it learns, and sends nothing before the confirmation", async () => {
    // Fails if the button reaches the service (or the API) without the user confirming it first.
    const api = setup(net(), {
      port: 51413,
      result: "open",
      address: "203.0.113.7",
      host: "ifconfig.co",
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Test from the internet" }),
    );
    const dialog = await screen.findByRole("dialog");
    expect(dialog.textContent).toContain("ifconfig.co");
    expect(dialog.textContent).toContain("learns your public address");
    expect(dialog.textContent).toContain("port 51413");
    expect(asked(api)).toHaveLength(0);

    // Cancel: still nothing was sent.
    await userEvent.click(screen.getByRole("button", { name: "Cancel" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(asked(api)).toHaveLength(0);

    // Confirm: one request that carries the confirmation, and the result names the tested address.
    await userEvent.click(
      screen.getByRole("button", { name: "Test from the internet" }),
    );
    await userEvent.click(
      await screen.findByRole("button", { name: "Test with ifconfig.co" }),
    );
    expect(
      await screen.findByText(
        "Port 51413 is open from the internet. Tested address: 203.0.113.7.",
      ),
    ).toBeTruthy();
    expect(asked(api)).toHaveLength(1);
    expect(asked(api)[0]?.body).toBe('{"confirm":true}');
  });

  it("does not ask again once the host is confirmed, and shows closed and not-tested results", async () => {
    // Fails if a remembered confirmation still opens the dialog, or an unreadable answer shows as open or closed.
    const api = setup(net({ port_check_confirmed: true }), {
      port: 51413,
      result: "closed",
      address: "203.0.113.7",
      host: "ifconfig.co",
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Test from the internet" }),
    );
    expect(
      await screen.findByText(/Port 51413 is closed from the internet/),
    ).toBeTruthy();
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(asked(api)[0]?.body).toBe("{}");
    cleanup();

    const api2 = setup(net({ port_check_confirmed: true }), {
      port: 51413,
      result: "not_tested",
      reason: "path_down",
      detail: "the VPN is gone",
      host: "ifconfig.co",
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Test from the internet" }),
    );
    expect(
      await screen.findByText(
        "Could not be tested: the network path is down (the VPN is gone).",
      ),
    ).toBeTruthy();
    expect(screen.queryByText(/is open from the internet/)).toBeNull();
    expect(asked(api2)).toHaveLength(1);
  });

  it("is off in SOCKS5 mode and sends the service address with the form", async () => {
    // Fails if the button works while nothing listens, or the service setting is not saved.
    const api = setup(net({ mode: "socks5", proxy: "socks5://p:1" }));
    const btn = await screen.findByRole("button", {
      name: "Test from the internet",
    });
    expect(btn.hasAttribute("disabled")).toBe(true);
    expect(
      screen.getByText("Not available in SOCKS5 mode: nothing listens."),
    ).toBeTruthy();
    const field = screen.getByLabelText("Port test service");
    await userEvent.clear(field);
    await userEvent.type(field, "https://ports.example.org/t/x");
    await userEvent.click(
      screen.getByRole("button", { name: "Save torrent network" }),
    );
    await waitFor(() =>
      expect(api.calls.find((c) => c.method === "PUT")?.body).toContain(
        '"port_check_url":"https://ports.example.org/t/x"',
      ),
    );
    expect(asked(api)).toHaveLength(0);
  });
});
