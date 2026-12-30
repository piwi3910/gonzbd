import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { act, cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import type { CardPlacement } from "../prefs/prefs.tsx";
import { Shell } from "../shell/Shell.tsx";
import { queueList, queueSummary } from "../test/fixtures.ts";
import { FakeEventSource, mockApi, session } from "../test/helpers.ts";

// The dashboard keeps a layout for each screen size (GONZBD-330): it shows the layout of the size of the
// window and switches when the window is resized, without a reload.

const card = (id: string): CardPlacement => ({ id, width: "s", hidden: false });

/** A window whose width the test sets: matchMedia answers the two queries of the size classes. */
function windowOfWidth(initial: number) {
  let width = initial;
  const listeners = new Set<() => void>();
  const matches = (q: string) => {
    const n = Number(/(\d+)px/.exec(q)?.[1]);
    return q.includes("max-width") ? width <= n : width >= n;
  };
  vi.stubGlobal("matchMedia", (q: string) => ({
    media: q,
    get matches() {
      return matches(q);
    },
    addEventListener: (_: string, fn: () => void) => listeners.add(fn),
    removeEventListener: (_: string, fn: () => void) => listeners.delete(fn),
  }));
  return (w: number) => {
    width = w;
    act(() => listeners.forEach((fn) => fn()));
  };
}

function setup() {
  const layouts = {
    compact: [card("speed")],
    regular: [card("queue"), card("remaining")],
    wide: [card("recent"), card("queue")],
  };
  return mockApi({
    "GET /api/v1/me/preferences": {
      theme: "system",
      density: "comfortable",
      time_range: "1h",
      dashboard: { cards: layouts.regular, layouts },
    },
    "PUT /api/v1/me/preferences": ({ init }: { init?: RequestInit }) => ({
      theme: "system",
      density: "comfortable",
      time_range: "1h",
      dashboard: {
        cards: layouts.regular,
        layouts,
        ...JSON.parse(String(init?.body)).dashboard,
      },
    }),
    "GET /api/v1/queue": queueList([]),
    "GET /api/v1/queue/summary": queueSummary({ total: 0 }),
    "GET /api/v1/status": {
      downloads_paused: false,
      postprocessing_paused: false,
      bandwidth_limit: 0,
    },
    "GET /api/v1/servers": [],
  });
}

const order = () =>
  [...document.querySelectorAll<HTMLElement>(".gz-card")].map(
    (e) => e.dataset.card,
  );

beforeEach(() => {
  FakeEventSource.reset();
  vi.stubGlobal("EventSource", FakeEventSource);
  setCsrfToken("tok");
  window.location.hash = "#/dashboard";
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("dashboard layout per size", () => {
  // Fails if the dashboard ignores the size, or needs a reload (a new preferences request) to switch.
  it("shows the layout of the current size and switches on a resize without a reload", async () => {
    const resize = windowOfWidth(1400);
    const api = setup();
    vi.stubGlobal("fetch", api.fetch);
    render(<Shell session={session} onLogout={() => undefined} />);
    await waitFor(() => expect(order()).toEqual(["queue", "remaining"]));
    resize(900);
    await waitFor(() => expect(order()).toEqual(["speed"]));
    resize(1800);
    await waitFor(() => expect(order()).toEqual(["recent", "queue"]));
    const reads = api.calls.filter(
      (c) => c.method === "GET" && c.path === "/api/v1/me/preferences",
    );
    expect(reads).toHaveLength(1);
  });

  // Fails if Done saves the shared list or every size, instead of the size that was edited.
  it("saves an edit to the layout of the size being edited only", async () => {
    windowOfWidth(1800);
    const api = setup();
    vi.stubGlobal("fetch", api.fetch);
    render(<Shell session={session} onLogout={() => undefined} />);
    await userEvent.click(
      await screen.findByRole("button", { name: "Customize" }),
    );
    await screen.findByRole("region", { name: "Customize the dashboard" });
    await userEvent.click(
      screen.getAllByRole("button", { name: /^Hide / })[0]!,
    );
    await userEvent.click(screen.getByRole("button", { name: "Done" }));
    await waitFor(() =>
      expect(api.calls.some((c) => c.method === "PUT")).toBe(true),
    );
    const body = JSON.parse(
      String(api.calls.find((c) => c.method === "PUT")!.body),
    );
    expect(Object.keys(body.dashboard)).toEqual(["layouts"]);
    expect(Object.keys(body.dashboard.layouts)).toEqual(["wide"]);
    expect(
      body.dashboard.layouts.wide.map((c: CardPlacement) => [c.id, c.hidden]),
    ).toEqual([
      ["recent", true],
      ["queue", false],
    ]);
  });
});
