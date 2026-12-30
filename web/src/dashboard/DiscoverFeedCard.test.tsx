import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { DiscoverFeed } from "../api/types.ts";
import { t } from "../i18n/index.ts";
import { Shell } from "../shell/Shell.tsx";
import { setCsrfToken } from "../api/client.ts";
import { queueList, queueSummary } from "../test/fixtures.ts";
import { FakeEventSource, mockApi, session } from "../test/helpers.ts";
import {
  DiscoverFeedCard,
  discoverShown,
  useDiscoverFeed,
} from "./DiscoverFeedCard.tsx";

// The Discover feed card of the dashboard (GONZBD-331): a loading, an empty and an error state, each worded
// by the catalogue, and the list of what the feeds offered.

const feed = (over: Partial<DiscoverFeed> = {}): DiscoverFeed => ({
  available: true,
  limit: 8,
  items: [],
  ...over,
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("DiscoverFeedCard", () => {
  it("says it is loading", () => {
    render(
      <DiscoverFeedCard state={{ status: "loading" }} onRetry={vi.fn()} />,
    );
    expect(screen.getByText(t("common.loading"))).toBeTruthy();
    expect(
      screen.getByRole("heading", { name: t("dashboard.discover.title") }),
    ).toBeTruthy();
  });

  it("says nothing matched when the list is empty", () => {
    render(
      <DiscoverFeedCard
        state={{ status: "ready", feed: feed() }}
        onRetry={vi.fn()}
      />,
    );
    expect(screen.getByText(t("dashboard.discover.empty"))).toBeTruthy();
  });

  it("shows the error and retries", async () => {
    const retry = vi.fn();
    render(<DiscoverFeedCard state={{ status: "error" }} onRetry={retry} />);
    expect(screen.getByText(t("dashboard.discover.error"))).toBeTruthy();
    await userEvent.click(
      screen.getByRole("button", { name: t("common.retry") }),
    );
    expect(retry).toHaveBeenCalledOnce();
  });

  it("lists title, kind, size, feed and age", () => {
    const at = new Date(Date.now() - 3 * 3600_000).toISOString();
    render(
      <DiscoverFeedCard
        state={{
          status: "ready",
          feed: feed({
            items: [
              {
                kind: "torrent",
                title: "Show.S01E01.1080p",
                size: 1073741824,
                indexer: "My indexer",
                feed_id: "f1",
                at,
                age_seconds: 10800,
              },
            ],
          }),
        }}
        onRetry={vi.fn()}
      />,
    );
    expect(screen.getByText("Show.S01E01.1080p")).toBeTruthy();
    expect(screen.getByText(t("add.kind.torrent"))).toBeTruthy();
    expect(screen.getByText(/My indexer/)).toBeTruthy();
    expect(screen.getByText(/1\.0 GiB/)).toBeTruthy();
  });

  it("is ignored while no indexer or feed exists", () => {
    expect(discoverShown({ status: "loading" })).toBe(true);
    expect(discoverShown({ status: "ready", feed: feed() })).toBe(true);
    expect(
      discoverShown({ status: "ready", feed: feed({ available: false }) }),
    ).toBe(false);
  });
});

describe("useDiscoverFeed", () => {
  beforeEach(() => vi.useRealTimers());

  function Probe({ enabled }: { enabled: boolean }) {
    const { state } = useDiscoverFeed(enabled);
    return <p>{state.status}</p>;
  }

  it("asks for a bounded list and ends in the error state when the call fails", async () => {
    const api = mockApi({
      "GET /api/v1/dashboard/discover": new Response("{}", { status: 500 }),
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<Probe enabled />);
    await waitFor(() => expect(screen.getByText("error")).toBeTruthy());
    expect(api.calls[0]?.search).toBe("?limit=8");
  });

  it("asks nothing while the layout does not hold the card", () => {
    const api = mockApi({});
    vi.stubGlobal("fetch", api.fetch);
    render(<Probe enabled={false} />);
    expect(api.calls).toHaveLength(0);
  });
});

describe("the card on the dashboard", () => {
  const setup = (available: boolean) =>
    mockApi({
      "GET /api/v1/me/preferences": {
        theme: "system",
        density: "comfortable",
        time_range: "1h",
        dashboard: {
          cards: [
            { id: "speed", width: "s", hidden: false },
            { id: "discover-feed", width: "m", hidden: false },
          ],
        },
      },
      "GET /api/v1/dashboard/discover": feed({ available }),
      "GET /api/v1/queue": queueList([]),
      "GET /api/v1/queue/summary": queueSummary({ total: 0 }),
      "GET /api/v1/status": {
        downloads_paused: false,
        postprocessing_paused: false,
        bandwidth_limit: 0,
      },
      "GET /api/v1/servers": [],
    });
  const ids = () =>
    [...document.querySelectorAll<HTMLElement>(".gz-card")].map(
      (e) => e.dataset.card,
    );
  beforeEach(() => {
    FakeEventSource.reset();
    vi.stubGlobal("EventSource", FakeEventSource);
    setCsrfToken("tok");
    window.location.hash = "#/overview";
  });

  // Fails if the card shows while the server says no indexer and no feed exists, or is missing when one does.
  it("shows when a feed exists and is ignored when none does", async () => {
    vi.stubGlobal("fetch", setup(true).fetch);
    render(<Shell session={session} onLogout={() => undefined} />);
    await waitFor(() => expect(ids()).toEqual(["speed", "discover-feed"]));
    await screen.findByText(t("dashboard.discover.empty"));
    cleanup();
    vi.stubGlobal("fetch", setup(false).fetch);
    render(<Shell session={session} onLogout={() => undefined} />);
    await waitFor(() => expect(ids()).toEqual(["speed"]));
  });
});
