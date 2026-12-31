import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { heldText } from "../queue/QueueTable.tsx";
import { WithToasts } from "./testHarness.tsx";
import { SeedingSection } from "./SeedingSection.tsx";
import { TorrentNetworkSection } from "./TorrentNetworkSection.tsx";
import { baseRoutes } from "./testFixtures.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.location.hash = "";
});

const net = (over: Record<string, unknown> = {}) => ({
  mode: "direct",
  interface: "",
  proxy: "",
  port_mapping: false,
  port: 51413,
  port_check_url: "https://ifconfig.co/port/{port}",
  port_check_host: "ifconfig.co",
  port_check_confirmed: false,
  interfaces: [{ name: "wg0", up: true, addresses: ["10.2.0.2"] }],
  status: { state: "direct", running: false },
  ...over,
});

function setup(state: Record<string, unknown> = net(), extra = {}) {
  const api = mockApi({
    ...baseRoutes(),
    "GET /api/v1/settings/downloads": { cancel_policy: "retain" },
    "GET /api/v1/settings/http-sites": { sites: [] },
    "GET /api/v1/settings/torrent-network": () => state,
    "PUT /api/v1/settings/torrent-network": () => state,
    "POST /api/v1/settings/torrent-network/check": {
      port: 51413,
      result: "free",
      listening: false,
      inbound_seen: 3,
      external: "not_checked",
    },
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(
    <WithToasts>
      {(push) => (
        <>
          <TorrentNetworkSection push={push} />
          <SeedingSection push={push} />
        </>
      )}
    </WithToasts>,
  );
  return api;
}

describe("Torrent network on its page", () => {
  it("shows the port read-only with the note when the container environment sets it", async () => {
    // Fails if the field stays editable, the note is missing, or a save still sends the port.
    const api = setup(net({ port: 50000, port_provisioned: true }));
    const field = (await screen.findByLabelText(
      "Listening port",
    )) as HTMLInputElement;
    await waitFor(() => expect(field.value).toBe("50000"));
    expect(field.readOnly).toBe(true);
    expect(screen.getByText(/Set by GONZO_TORRENT_PORT/)).toBeTruthy();
    expect(screen.queryByText(/Map it on your router/)).toBeNull();
    await userEvent.click(
      screen.getByRole("button", { name: "Save torrent network" }),
    );
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.method === "PUT" && c.path.endsWith("torrent-network"),
        ),
      ).toBe(true),
    );
    const put = api.calls.find((c) => c.method === "PUT")!;
    expect(JSON.parse(String(put.body))).not.toHaveProperty("port");
  });

  it("warns that the default route exposes the address, and saves an interface", async () => {
    // Fails if the exposure is not stated in direct mode, or the body of a save is not the form.
    const api = setup();
    expect(await screen.findByText(/exposes its address/)).toBeTruthy();
    expect(
      screen.getByText(
        "Torrent traffic uses the default route (address exposed).",
      ),
    ).toBeTruthy();
    await userEvent.selectOptions(screen.getByLabelText("Route"), "interface");
    await userEvent.selectOptions(screen.getByLabelText("Interface"), "wg0");
    await userEvent.click(
      screen.getByRole("button", { name: "Save torrent network" }),
    );
    await waitFor(() =>
      expect(
        api.calls.find(
          (c) => c.method === "PUT" && c.path.endsWith("torrent-network"),
        )?.body,
      ).toBe(
        JSON.stringify({
          mode: "interface",
          interface: "wg0",
          proxy: "",
          port_mapping: false,
          port: 51413,
          port_check_url: "https://ifconfig.co/port/{port}",
        }),
      ),
    );
  });

  it("keeps the masked proxy password as it is and shows the kill switch", async () => {
    // Fails if the mask is changed on the way back, or a down path is not shown with its reason.
    const api = setup(
      net({
        mode: "socks5",
        proxy: "socks5://me:********@p.lan:1080",
        status: {
          state: "down",
          reason: "the SOCKS5 proxy does not answer",
          running: false,
        },
      }),
    );
    expect(
      await screen.findByText(
        "Kill switch active: torrents are paused. the SOCKS5 proxy does not answer. They continue by themselves when the path is back.",
      ),
    ).toBeTruthy();
    await userEvent.click(
      screen.getByRole("button", { name: "Save torrent network" }),
    );
    await waitFor(() =>
      expect(
        api.calls.find(
          (c) => c.method === "PUT" && c.path.endsWith("torrent-network"),
        )?.body,
      ).toContain('"proxy":"socks5://me:********@p.lan:1080"'),
    );
  });

  it("checks the port locally and says no outside service is called", async () => {
    setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Check port" }),
    );
    expect(await screen.findByText(/Port 51413 is free/)).toBeTruthy();
    expect(screen.getByText(/calls no outside service/)).toBeTruthy();
    expect(
      screen.getByText("3 incoming peer connections have been seen."),
    ).toBeTruthy();
  });
});

describe("a torrent job held by the network", () => {
  it("shows the reason", () => {
    expect(
      heldText({ kind: "network", message: "interface wg0 is down" }),
    ).toBe("Paused: VPN or proxy down (interface wg0 is down)");
  });
});
