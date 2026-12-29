import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  cleanup,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { PeerCountries } from "../api/types.ts";
import { setCsrfToken } from "../api/client.ts";
import { t } from "../i18n/index.ts";
import { Shell } from "../shell/Shell.tsx";
import { queueList, queueSummary } from "../test/fixtures.ts";
import { FakeEventSource, mockApi, session } from "../test/helpers.ts";
import {
  countryName,
  PeersMapCard,
  usePeerCountries,
} from "./PeersMapCard.tsx";

// The Peers by country card (GONZBD-335): a ranked list with counts, an empty state, the DB-IP credit, and a
// table as the alternative.

const data = (over: Partial<PeerCountries> = {}): PeerCountries => ({
  countries: [
    { country: "BE", peers: 12, up_bps: 2048, down_bps: 4096 },
    { country: "DE", peers: 5, up_bps: 0, down_bps: 1024 },
    { country: "", peers: 2, up_bps: 0, down_bps: 0 },
  ],
  attribution: {
    available: true,
    source: "DB-IP",
    source_url: "https://db-ip.com",
    licence: "CC BY 4.0",
    built: "2026-12",
  },
  ...over,
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("PeersMapCard", () => {
  // Fails if a country is shown by its code, a count is missing, the unknown entry has no label, or the credit is gone.
  it("ranks the countries with their counts, names them in the language and credits DB-IP", () => {
    render(
      <PeersMapCard
        state={{ status: "ready", data: data() }}
        onRetry={vi.fn()}
      />,
    );
    const list = screen.getByRole("list", {
      name: t("dashboard.peersMap.listAria"),
    });
    const items = within(list).getAllByRole("listitem");
    expect(items).toHaveLength(3);
    expect(items[0]!.textContent).toContain(countryName("BE", "en"));
    expect(items[0]!.textContent).toContain("Belgium");
    expect(items[0]!.textContent).toContain("12");
    expect(items[1]!.textContent).toContain("Germany");
    expect(items[2]!.textContent).toContain(t("dashboard.peersMap.unknown"));
    const link = screen.getByRole("link", { name: "DB-IP" });
    expect(link.getAttribute("href")).toBe("https://db-ip.com");
    expect(screen.getByText(/CC BY 4\.0/)).toBeTruthy();
  });

  it("names a country in the language asked for and falls back to the code", () => {
    expect(countryName("DE", "de")).toBe("Deutschland");
    expect(countryName("ZZ", "en")).toBeTruthy();
    expect(countryName("not a code!", "en")).toBe("not a code!");
  });

  // Fails if an empty answer shows a list or no explanation.
  it("says so while no torrent runs", () => {
    render(
      <PeersMapCard
        state={{ status: "ready", data: data({ countries: [] }) }}
        onRetry={vi.fn()}
      />,
    );
    expect(screen.getByText(t("dashboard.peersMap.empty"))).toBeTruthy();
    expect(screen.queryByRole("list")).toBeNull();
    expect(screen.queryByRole("button")).toBeNull();
  });

  // Fails if the table alternative is missing, is not a real table with headers, or the button does not return to the list.
  it("offers the same data as a table with headers, reachable by keyboard", async () => {
    const user = userEvent.setup();
    render(
      <PeersMapCard
        state={{ status: "ready", data: data() }}
        onRetry={vi.fn()}
      />,
    );
    const toggle = screen.getByRole("button", {
      name: t("dashboard.peersMap.asTable"),
    });
    expect(toggle.getAttribute("aria-pressed")).toBe("false");
    toggle.focus();
    await user.keyboard("{Enter}");
    const table = screen.getByRole("table");
    expect(
      within(table)
        .getAllByRole("columnheader")
        .map((h) => h.textContent),
    ).toEqual([
      t("dashboard.peersMap.colCountry"),
      t("dashboard.peersMap.colPeers"),
      t("dashboard.peersMap.colUp"),
      t("dashboard.peersMap.colDown"),
    ]);
    expect(within(table).getAllByRole("row")).toHaveLength(4);
    expect(
      within(table).getByRole("rowheader", { name: "Belgium" }),
    ).toBeTruthy();
    expect(screen.queryByRole("list")).toBeNull();
    await user.click(
      screen.getByRole("button", { name: t("dashboard.peersMap.asList") }),
    );
    expect(screen.getByRole("list")).toBeTruthy();
  });

  it("shows a loading and an error state, and retries", async () => {
    const onRetry = vi.fn();
    const { rerender } = render(
      <PeersMapCard state={{ status: "loading" }} onRetry={onRetry} />,
    );
    expect(screen.getByRole("status").textContent).toBe(t("common.loading"));
    rerender(<PeersMapCard state={{ status: "error" }} onRetry={onRetry} />);
    await userEvent.click(
      screen.getByRole("button", { name: t("common.retry") }),
    );
    expect(onRetry).toHaveBeenCalled();
  });

  it("says when the build has no country data", () => {
    render(
      <PeersMapCard
        state={{
          status: "ready",
          data: data({
            countries: [{ country: "", peers: 3, up_bps: 0, down_bps: 0 }],
            attribution: {
              available: false,
              source: "DB-IP",
              source_url: "https://db-ip.com",
              licence: "CC BY 4.0",
            },
          }),
        }}
        onRetry={vi.fn()}
      />,
    );
    expect(screen.getByText(t("dashboard.peersMap.noData"))).toBeTruthy();
  });
});

describe("usePeerCountries", () => {
  function Probe({ enabled }: { enabled: boolean }) {
    const { state } = usePeerCountries(enabled);
    return <p>{state.status}</p>;
  }

  it("ends in the error state when the call fails", async () => {
    vi.stubGlobal(
      "fetch",
      mockApi({
        "GET /api/v1/torrents/peers/countries": new Response("{}", {
          status: 500,
        }),
      }).fetch,
    );
    render(<Probe enabled />);
    await waitFor(() => expect(screen.getByText("error")).toBeTruthy());
  });

  it("asks nothing while the layout does not hold the card", () => {
    const api = mockApi({});
    vi.stubGlobal("fetch", api.fetch);
    render(<Probe enabled={false} />);
    expect(api.calls).toHaveLength(0);
  });
});

describe("the card on the dashboard", () => {
  const setup = (cards: unknown[]) =>
    mockApi({
      "GET /api/v1/me/preferences": {
        theme: "system",
        density: "comfortable",
        time_range: "1h",
        dashboard: { cards },
      },
      "GET /api/v1/torrents/peers/countries": data(),
      "GET /api/v1/queue": queueList([]),
      "GET /api/v1/queue/summary": queueSummary({ total: 0 }),
      "GET /api/v1/status": {
        downloads_paused: false,
        postprocessing_paused: false,
        bandwidth_limit: 0,
      },
      "GET /api/v1/servers": [],
    });
  beforeEach(() => {
    FakeEventSource.reset();
    vi.stubGlobal("EventSource", FakeEventSource);
    setCsrfToken("tok");
    window.location.hash = "#/dashboard";
  });

  // Fails if the card is asked for or drawn without being in the layout, or is missing once it is.
  it("is drawn only when the layout holds it, and only then asks the server", async () => {
    const off = setup([{ id: "speed", width: "s", hidden: false }]);
    vi.stubGlobal("fetch", off.fetch);
    render(<Shell session={session} onLogout={() => undefined} />);
    await waitFor(() =>
      expect(
        document.querySelector('.gz-card[data-card="speed"]'),
      ).toBeTruthy(),
    );
    expect(
      document.querySelector('.gz-card[data-card="peers-map"]'),
    ).toBeNull();
    expect(
      off.calls.some((c) => c.path === "/api/v1/torrents/peers/countries"),
    ).toBe(false);
    cleanup();
    const on = setup([
      { id: "speed", width: "s", hidden: false },
      { id: "peers-map", width: "m", hidden: false },
    ]);
    vi.stubGlobal("fetch", on.fetch);
    render(<Shell session={session} onLogout={() => undefined} />);
    await screen.findByText("Belgium");
  });
});
