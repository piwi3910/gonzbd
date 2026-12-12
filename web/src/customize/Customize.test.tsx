import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  cleanup,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { DEFAULT_CARDS, type CardPlacement } from "../prefs/prefs.tsx";
import { Shell } from "../shell/Shell.tsx";
import { queueList, queueSummary } from "../test/fixtures.ts";
import { FakeEventSource, mockApi, session } from "../test/helpers.ts";

const prefs = (cards: CardPlacement[] = DEFAULT_CARDS) => ({
  theme: "system",
  density: "comfortable",
  time_range: "1h",
  quiet_hours: { enabled: false, start: "22:00", end: "07:00", timezone: "" },
  dashboard: { cards },
});

function setup(cards?: CardPlacement[], extra: Record<string, unknown> = {}) {
  const api = mockApi({
    "GET /api/v1/me/preferences": prefs(cards),
    "PUT /api/v1/me/preferences": ({ init }: { init?: RequestInit }) => ({
      ...prefs(),
      ...JSON.parse(String(init?.body)),
    }),
    "GET /api/v1/queue": queueList([]),
    "GET /api/v1/queue/summary": queueSummary({ total: 0 }),
    "GET /api/v1/status": {
      downloads_paused: false,
      postprocessing_paused: false,
      bandwidth_limit: 0,
    },
    "GET /api/v1/servers": [],
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Shell session={session} onLogout={() => undefined} />);
  return api;
}

const saved = (api: ReturnType<typeof mockApi>) =>
  api.calls
    .filter((c) => c.method === "PUT" && c.path === "/api/v1/me/preferences")
    .map((c) => JSON.parse(String(c.body)));

/** An in-memory Storage: the test runtime has no usable localStorage. */
function fakeStorage(): Storage {
  const m = new Map<string, string>();
  return {
    get length() {
      return m.size;
    },
    clear: () => m.clear(),
    getItem: (k: string) => m.get(k) ?? null,
    key: (i: number) => [...m.keys()][i] ?? null,
    removeItem: (k: string) => void m.delete(k),
    setItem: (k: string, v: string) => void m.set(k, String(v)),
  };
}

beforeEach(() => {
  Object.defineProperty(window, "localStorage", {
    value: fakeStorage(),
    configurable: true,
  });
  FakeEventSource.reset();
  vi.stubGlobal("EventSource", FakeEventSource);
  window.localStorage.clear();
  setCsrfToken("tok");
  window.location.hash = "#/customize";
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const order = () =>
  [...document.querySelectorAll<HTMLElement>(".gz-cust__card")].map(
    (e) => e.dataset.card,
  );

describe("Customize", () => {
  // Customize.dc.html: nine cards with their widths, and the cards that can be added.
  it("lists the cards of the layout and the ones to add", async () => {
    setup();
    await screen.findByText(/Customizing the dashboard/);
    expect(order()).toEqual([
      "speed",
      "remaining",
      "connections",
      "throughput",
      "servers",
      "queue",
      "postprocessing",
      "recent",
      "storage",
    ]);
    const queue = screen.getByRole("radiogroup", { name: "Width of Queue" });
    expect(
      within(queue)
        .getByRole("radio", { name: "L" })
        .getAttribute("aria-checked"),
    ).toBe("true");
    const speed = screen.getByRole("radiogroup", {
      name: "Width of Download speed",
    });
    expect(
      within(speed)
        .getByRole("radio", { name: "S" })
        .getAttribute("aria-checked"),
    ).toBe("true");
    const add = screen.getByRole("region", { name: "Add cards" });
    for (const name of [
      "Schedule now",
      "Today by category",
      "Activity",
      "Bottleneck",
      "Block quota",
    ])
      expect(within(add).getByText(name)).toBeTruthy();
  });

  // Done saves order, width and visibility, including a card added from the list.
  it("saves the order, widths, hidden cards and added cards with Done", async () => {
    const api = setup();
    await screen.findByText(/Customizing the dashboard/);
    await screen.findByRole("radiogroup", { name: "Width of Queue" });

    // Width: Download speed becomes M.
    await userEvent.click(
      within(
        screen.getByRole("radiogroup", { name: "Width of Download speed" }),
      ).getByRole("radio", { name: "M" }),
    );
    // Visibility: Servers is hidden, Recently finished stays.
    await userEvent.click(screen.getByRole("button", { name: "Hide Servers" }));
    expect(screen.getByRole("button", { name: "Show Servers" })).toBeTruthy();
    // Order: the keyboard moves the handle's card one place down.
    const grip = screen.getByRole("button", { name: "Move Download speed" });
    grip.focus();
    await userEvent.keyboard("{ArrowDown}");
    expect(order().slice(0, 3)).toEqual(["remaining", "speed", "connections"]);
    // Add: Bottleneck joins the end.
    await userEvent.click(
      screen.getByRole("button", { name: "Add Bottleneck" }),
    );
    expect(order().at(-1)).toBe("bottleneck");
    expect(screen.queryByRole("button", { name: "Add Bottleneck" })).toBeNull();

    await userEvent.click(screen.getByRole("button", { name: "Done" }));
    await waitFor(() => expect(saved(api)).toHaveLength(1));
    const cards = saved(api)[0].dashboard.cards as CardPlacement[];
    expect(cards.map((c) => c.id)).toEqual([
      "remaining",
      "speed",
      "connections",
      "throughput",
      "servers",
      "queue",
      "postprocessing",
      "recent",
      "storage",
      "bottleneck",
    ]);
    expect(cards.find((c) => c.id === "speed")).toEqual({
      id: "speed",
      width: "m",
      hidden: false,
    });
    expect(cards.find((c) => c.id === "servers")?.hidden).toBe(true);
    expect(cards.find((c) => c.id === "bottleneck")).toEqual({
      id: "bottleneck",
      width: "s",
      hidden: false,
    });
    await waitFor(() => expect(window.location.hash).toBe("#/dashboard"));
  });

  it("leaves the layout alone on Cancel and restores the default on Reset", async () => {
    const api = setup([
      { id: "queue", width: "l", hidden: false },
      { id: "speed", width: "m", hidden: true },
    ]);
    await screen.findByText(/Customizing the dashboard/);
    await waitFor(() => expect(order()).toEqual(["queue", "speed"]));
    await userEvent.click(
      screen.getByRole("button", { name: "Reset to default" }),
    );
    expect(order()).toHaveLength(9);
    await userEvent.click(screen.getByRole("button", { name: "Cancel" }));
    expect(saved(api)).toHaveLength(0);
    await waitFor(() => expect(window.location.hash).toBe("#/dashboard"));
  });

  it("shows the error and stays when saving fails", async () => {
    setup(undefined, {
      "PUT /api/v1/me/preferences": new Response(
        JSON.stringify({ error: "nope" }),
        { status: 400 },
      ),
    });
    await screen.findByText(/Customizing the dashboard/);
    await userEvent.click(screen.getByRole("button", { name: "Done" }));
    expect(await screen.findByText("nope")).toBeTruthy();
    expect(window.location.hash).toBe("#/customize");
  });
});

describe("Dashboard cards from the preferences", () => {
  // The dashboard shows what the layout says: order, no hidden card, no card left out.
  it("renders the saved cards in order and skips hidden ones", async () => {
    window.location.hash = "#/dashboard";
    setup([
      { id: "queue", width: "l", hidden: false },
      { id: "speed", width: "m", hidden: false },
      { id: "servers", width: "s", hidden: true },
      { id: "bottleneck", width: "s", hidden: false },
    ]);
    await screen.findByRole("heading", { name: "Queue" });
    const cards = [...document.querySelectorAll<HTMLElement>(".gz-card")];
    expect(cards.map((c) => c.dataset.card)).toEqual([
      "queue",
      "speed",
      "bottleneck",
    ]);
    expect(cards.map((c) => c.className)).toEqual([
      "gz-card gz-card--l",
      "gz-card gz-card--m",
      "gz-card gz-card--s",
    ]);
    expect(screen.queryByRole("heading", { name: "Servers" })).toBeNull();
    expect(screen.queryByRole("heading", { name: "Throughput" })).toBeNull();
  });
});

describe("Theme from the preferences", () => {
  it("applies the saved theme and keeps a copy for the next load", async () => {
    document.documentElement.dataset.theme = "dark";
    window.location.hash = "#/dashboard";
    const api = mockApi({
      "GET /api/v1/me/preferences": { ...prefs(), theme: "light" },
      "PUT /api/v1/me/preferences": ({ init }: { init?: RequestInit }) => ({
        ...prefs(),
        ...JSON.parse(String(init?.body)),
      }),
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<Shell session={session} onLogout={() => undefined} />);
    await waitFor(() =>
      expect(document.documentElement.dataset.theme).toBe("light"),
    );
    expect(window.localStorage.getItem("gonzbd.theme")).toBe("light");
    // Toggling saves the choice.
    await userEvent.click(screen.getByRole("button", { name: "Switch theme" }));
    await waitFor(() => expect(saved(api)).toEqual([{ theme: "dark" }]));
    expect(document.documentElement.dataset.theme).toBe("dark");
  });
});
