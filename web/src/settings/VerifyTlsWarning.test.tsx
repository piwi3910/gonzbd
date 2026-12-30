import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { NetworkPane } from "./NetworkPane.tsx";
import type { NetworkSettings, TlsClass } from "./instance.ts";
import { VerifyTlsWarning } from "./VerifyTlsWarning.tsx";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const net = (off: TlsClass[] = []): NetworkSettings => ({
  trusted_proxies: [],
  public_url: "",
  outbound_proxy: "",
  news_proxy: "",
  dns_servers: [],
  dns_status: [],
  ipv6: "enabled",
  verify_tls: {
    indexers: !off.includes("indexers"),
    webhooks: !off.includes("webhooks"),
    remote: !off.includes("remote"),
  },
  unverified_tls: off,
  listen: ":8080",
  running: { trusted_proxies: [], public_url: "" },
  provisioned: [],
  restart_required: false,
});

describe("VerifyTlsWarning", () => {
  it("shows nothing while everything verifies and names the classes while one is off", () => {
    const { rerender } = render(<VerifyTlsWarning off={[]} />);
    expect(screen.queryByTestId("verify-tls-warning")).toBeNull();
    rerender(<VerifyTlsWarning off={["webhooks", "remote"]} />);
    const w = screen.getByTestId("verify-tls-warning");
    expect(w.textContent).toContain("Webhooks, Remote sources");
  });

  it("stays in Settings, Network while a class is off, and the save needs the confirmation", async () => {
    let state = net(["indexers"]);
    const bodies: unknown[] = [];
    const api = mockApi({
      "GET /api/v1/settings/network": () => state,
      "GET /api/v1/settings/network/dscp": () => ({
        enabled: false,
        classes: [],
      }),
      "PUT /api/v1/settings/network": ({ init }: { init?: RequestInit }) => {
        const b = JSON.parse(String(init?.body)) as {
          verify_tls: Record<TlsClass, boolean>;
        };
        bodies.push(b);
        state = net(
          (Object.keys(b.verify_tls) as TlsClass[]).filter(
            (c) => !b.verify_tls[c],
          ),
        );
        return state;
      },
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<NetworkPane push={() => undefined} />);
    expect(await screen.findByTestId("verify-tls-warning")).toBeTruthy();

    // Turning another class off asks for the confirmation before it can be saved.
    await userEvent.click(screen.getByRole("switch", { name: "Webhooks" }));
    const save = screen.getByRole("button", {
      name: "Save certificate checks",
    });
    expect((save as HTMLButtonElement).disabled).toBe(true);
    await userEvent.click(
      screen.getByRole("switch", { name: "I understand the risk" }),
    );
    expect((save as HTMLButtonElement).disabled).toBe(false);
    await userEvent.click(save);
    await waitFor(() => expect(bodies).toHaveLength(1));
    expect(bodies[0]).toMatchObject({
      verify_tls: { indexers: false, webhooks: false, remote: true },
      confirm_unverified_tls: true,
    });

    // Turning everything back on needs no confirmation and removes the warning.
    await userEvent.click(screen.getByRole("switch", { name: "Indexers" }));
    await userEvent.click(screen.getByRole("switch", { name: "Webhooks" }));
    await userEvent.click(save);
    await waitFor(() => expect(bodies).toHaveLength(2));
    expect(bodies[1]).toEqual({
      verify_tls: { indexers: true, webhooks: true, remote: true },
    });
    await waitFor(() =>
      expect(screen.queryByTestId("verify-tls-warning")).toBeNull(),
    );
  });
});
