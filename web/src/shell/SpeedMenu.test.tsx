import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { SpeedLimits, Status } from "../api/types.ts";
import { ProtocolVolume } from "../dashboard/ProtocolVolume.tsx";
import { mockApi } from "../test/helpers.ts";
import { SpeedMenu } from "./SpeedMenu.tsx";

const MIB = 1024 * 1024;

const speed: SpeedLimits = {
  limits: {
    global: 50 * MIB,
    usenet: 20 * MIB,
    direct: 0,
    http: 0,
    remote: 0,
    debrid: 0,
    torrent: 8 * MIB,
    torrent_up: 2 * MIB,
  },
  alt: {
    global: 5 * MIB,
    usenet: 0,
    direct: 0,
    http: 0,
    remote: 0,
    debrid: 0,
    torrent: MIB,
    torrent_up: 0,
  },
  alt_active: false,
  effective: {
    global: 50 * MIB,
    usenet: 20 * MIB,
    direct: 50 * MIB,
    http: 50 * MIB,
    remote: 50 * MIB,
    debrid: 50 * MIB,
    torrent: 8 * MIB,
    torrent_up: 2 * MIB,
  },
};

const status: Status = {
  downloads_paused: false,
  postprocessing_paused: false,
  bandwidth_limit: 50 * MIB,
  speed,
};

/** Holds the status the way the shell does, so a change comes back through onStatus. */
function Host({
  initial,
  seen,
}: {
  initial: Status;
  seen: (s: Status) => void;
}) {
  const [s, setS] = useState(initial);
  return (
    <SpeedMenu
      status={s}
      setLimit={() => undefined}
      onStatus={(n) => {
        seen(n);
        setS(n);
      }}
      onError={() => undefined}
    />
  );
}

function setup(put: unknown = speed, initial: Status = status) {
  const api = mockApi({ "PUT /api/v1/settings/speed-limits": put });
  vi.stubGlobal("fetch", api.fetch);
  const seen = vi.fn();
  render(<Host initial={initial} seen={seen} />);
  return { ...api, seen };
}

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("SpeedMenu", () => {
  // GONZBD-251: the header menu lists the limit of every protocol next to the global one.
  // Fails if a protocol is missing, shows the stored value instead of the effective one, or
  // hides that the alternative speeds are on.
  it("shows the limit of each protocol from the status", async () => {
    setup();
    await userEvent.click(
      screen.getByRole("button", { name: /Limit 50\.0 MiB\/s/ }),
    );
    expect(
      screen.getByRole("menuitem", { name: "Usenet: 20.0 MiB/s" }),
    ).toBeTruthy();
    // No limit of its own: the global limit is what holds it.
    expect(
      screen.getByRole("menuitem", {
        name: "Web, remote and debrid: 50.0 MiB/s",
      }),
    ).toBeTruthy();
    expect(
      screen.getByRole("menuitem", { name: "BitTorrent download: 8.0 MiB/s" }),
    ).toBeTruthy();
    expect(
      screen.getByRole("menuitem", { name: "BitTorrent upload: 2.0 MiB/s" }),
    ).toBeTruthy();
    expect(
      screen.getByRole("menuitem", { name: "Switch alternative speeds on" }),
    ).toBeTruthy();
  });

  it("marks the alternative values while the alternative speeds are on", async () => {
    setup(speed, {
      ...status,
      speed: {
        ...speed,
        alt_active: true,
        effective: { ...speed.effective, torrent: MIB },
      },
    });
    await userEvent.click(screen.getByRole("button", { name: /Limit/ }));
    expect(
      screen.getByRole("menuitem", {
        name: "BitTorrent download: 1.0 MiB/s (alternative)",
      }),
    ).toBeTruthy();
    expect(
      screen.getByRole("menuitem", { name: "Switch alternative speeds off" }),
    ).toBeTruthy();
  });

  // Fails if the limit goes to the status instead of the speed limits, carries more than the one
  // target, or the shell does not get the new document.
  it("sets the limit of one protocol", async () => {
    const answer = {
      ...speed,
      limits: { ...speed.limits, usenet: 30 * MIB },
      effective: { ...speed.effective, usenet: 30 * MIB },
    };
    const { calls, seen } = setup(answer);
    await userEvent.click(screen.getByRole("button", { name: /Limit/ }));
    await userEvent.click(
      screen.getByRole("menuitem", { name: "Usenet: 20.0 MiB/s" }),
    );
    const dialog = await screen.findByRole("dialog");
    await userEvent.type(within(dialog).getByLabelText("Limit"), "30");
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Set limit" }),
    );
    const put = calls.find((c) => c.method === "PUT")!;
    expect(put.path).toBe("/api/v1/settings/speed-limits");
    expect(JSON.parse(put.body as string)).toEqual({
      limits: { usenet: 30 * MIB },
    });
    await vi.waitFor(() => expect(seen).toHaveBeenCalled());
    expect(seen.mock.calls[0]![0].speed.effective.usenet).toBe(30 * MIB);
    expect(seen.mock.calls[0]![0].bandwidth_limit).toBe(50 * MIB);
  });

  it("turns the alternative speeds on", async () => {
    const { calls } = setup({ ...speed, alt_active: true });
    await userEvent.click(screen.getByRole("button", { name: /Limit/ }));
    await userEvent.click(
      screen.getByRole("menuitem", { name: "Switch alternative speeds on" }),
    );
    const put = calls.find((c) => c.method === "PUT")!;
    expect(JSON.parse(put.body as string)).toEqual({ alt_active: true });
  });

  it("offers no protocol limits when the server does not send them", async () => {
    setup(speed, { ...status, speed: undefined });
    await userEvent.click(screen.getByRole("button", { name: /Limit/ }));
    expect(screen.queryByRole("menuitem", { name: /Usenet/ })).toBeNull();
    expect(screen.getByRole("menuitem", { name: "No limit" })).toBeTruthy();
  });
});

// GONZBD-251: the statistics split the speed by protocol (GONZBD-223), so the limits of the menu
// can be read against what each protocol runs at.
// Fails if a protocol's own mean speed is missing from the table or mixed with another's.
describe("speed per protocol", () => {
  it("shows the speed of every protocol", async () => {
    const api = mockApi({
      "GET /api/v1/metrics/series/protocols": {
        start: "2026-01-01T11:00:00Z",
        window_seconds: 3600,
        step_seconds: 60,
        points: 2,
        protocols: [
          {
            protocol: "nzb",
            network_bytes_per_sec: [1, 1],
            decoded_bytes_per_sec: [40 * MIB, 60 * MIB],
            decoded_bytes: [1, 1],
            network_bytes: [1, 1],
            decoded_bytes_total: 4 * MIB,
            network_bytes_total: 4 * MIB,
          },
          {
            protocol: "torrent",
            network_bytes_per_sec: [null, 1],
            decoded_bytes_per_sec: [null, 10 * MIB],
            decoded_bytes: [null, 1],
            network_bytes: [null, 1],
            decoded_bytes_total: MIB,
            network_bytes_total: MIB,
          },
        ],
      },
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<ProtocolVolume range="1h" />);
    const table = await screen.findByRole("table", {
      name: "Speed and volume per protocol",
    });
    const usenet = within(table).getAllByText("Usenet")[0]!.closest("tr")!;
    const torrent = within(table).getAllByText("BitTorrent")[0]!.closest("tr")!;
    expect(within(usenet).getByText(/50\.0 MiB\/s/)).toBeTruthy();
    expect(within(torrent).getByText(/10\.0 MiB\/s/)).toBeTruthy();
  });
});
