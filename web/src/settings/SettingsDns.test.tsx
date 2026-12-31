import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { Settings } from "./Settings.tsx";
import { baseRoutes } from "./testFixtures.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const network = {
  trusted_proxies: [],
  public_url: "https://gonzo.example.com",
  outbound_proxy: "",
  news_proxy: "",
  dns_servers: ["1.1.1.1"],
  ipv6: "prefer_ipv4",
  dns_status: [
    { server: "1.1.1.1", at: "2026-12-12T10:00:00Z" },
    { server: "9.9.9.9", code: "dns_timeout", at: "2026-12-12T10:00:00Z" },
  ],
  verify_tls: { indexers: true, webhooks: true, remote: true },
  unverified_tls: [],
  listen: ":8080",
  running: { trusted_proxies: [], public_url: "" },
  provisioned: [],
  restart_required: false,
};

describe("Network and proxy: DNS and IPv6", () => {
  it("shows the state, the last lookups and saves both settings", async () => {
    const api = mockApi({
      ...baseRoutes(),
      "GET /api/v1/settings/network": network,
      "PUT /api/v1/settings/network": ({ init }: { init?: RequestInit }) => ({
        ...network,
        ...JSON.parse(String(init?.body)),
      }),
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<Settings route="settings" param="network" />);
    expect(await screen.findByText("1 servers")).toBeTruthy();
    expect(screen.getByText("Did not answer in time")).toBeTruthy();
    const box = (await screen.findByLabelText(
      "DNS servers",
    )) as HTMLTextAreaElement;
    expect(box.value).toBe("1.1.1.1");
    await userEvent.type(box, "{Enter}9.9.9.9:5353");
    await userEvent.selectOptions(screen.getByLabelText("IPv6"), "disabled");
    await userEvent.click(
      screen.getByRole("button", { name: "Save DNS and IPv6" }),
    );
    await waitFor(() => {
      const put = api.calls.find(
        (c) => c.method === "PUT" && c.path === "/api/v1/settings/network",
      );
      expect(JSON.parse(String(put?.body))).toEqual({
        dns_servers: ["1.1.1.1", "9.9.9.9:5353"],
        ipv6: "disabled",
      });
    });
  });
});
