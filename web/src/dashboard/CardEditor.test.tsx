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

// Edit mode of the dashboard (GONZBD-140): the live dashboard with its cards movable, at #/customize.
// The test window is 1024 px wide, the compact size class (GONZBD-330), so a save names layouts.compact.

const prefs = (cards: CardPlacement[] = DEFAULT_CARDS) => ({
  theme: "system",
  density: "comfortable",
  time_range: "1h",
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
  window.location.hash = "#/overview";
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const order = () =>
  [...document.querySelectorAll<HTMLElement>(".gz-card")].map(
    (e) => e.dataset.card,
  );
const live = () => document.querySelector(".gz-editlive")!.textContent;
const neutral = () =>
  [
    ...document.querySelectorAll<HTMLElement>(
      '[data-group="neutral"] > .gz-card',
    ),
  ].map((e) => e.dataset.card);

async function enter() {
  await userEvent.click(
    await screen.findByRole("button", { name: "Customize" }),
  );
  await screen.findByRole("region", { name: "Customize the overview" });
  expect(window.location.hash).toBe("#/customize");
}

describe("dashboard edit mode", () => {
  it("edits the real dashboard in place: the same cards, in the same order, each with its controls", async () => {
    setup();
    await screen.findByRole("heading", { name: "Downloads" });
    const before = order();
    await enter();
    expect(order()).toEqual(before);
    // The cards are the live ones, not a placeholder: the queue card still has its table area.
    expect(screen.getByRole("heading", { name: "Downloads" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Customize" })).toBeNull();
    const queue = screen.getByRole("toolbar", { name: "Edit Downloads" });
    expect(
      within(queue)
        .getByRole("radio", { name: "L" })
        .getAttribute("aria-checked"),
    ).toBe("true");
    expect(
      within(queue).getByRole("button", { name: "Move Downloads" }),
    ).toBeTruthy();
    expect(
      within(queue).getByRole("button", { name: "Hide Downloads" }),
    ).toBeTruthy();
    // The card itself cannot be used while editing: a click must not follow its links.
    expect(
      document
        .querySelector('[data-card="queue"] .gz-card__body')!
        .hasAttribute("inert"),
    ).toBe(true);
  });

  it("opens in edit mode from the old customize address", async () => {
    window.location.hash = "#/customize";
    setup();
    await screen.findByRole("region", { name: "Customize the overview" });
    expect(order().length).toBeGreaterThan(5);
  });

  it("moves a card with the arrow keys on its handle, announces it and keeps focus on the handle", async () => {
    setup();
    await screen.findByRole("heading", { name: "Downloads" });
    await enter();
    const first = neutral().slice(0, 3);
    const grip = screen.getByRole("button", { name: "Move Download speed" });
    grip.focus();
    await userEvent.keyboard("{ArrowRight}");
    expect(neutral().slice(0, 3)).toEqual([first[1], first[0], first[2]]);
    expect(live()).toMatch(/Download speed moved to position 2 of \d+/);
    await waitFor(() =>
      expect(document.activeElement).toBe(
        screen.getByRole("button", { name: "Move Download speed" }),
      ),
    );
    await userEvent.keyboard("{ArrowLeft}");
    expect(neutral().slice(0, 3)).toEqual(first);
  });

  it("moves a card with the move buttons", async () => {
    setup();
    await enter();
    const first = neutral().slice(0, 2);
    await userEvent.click(
      screen.getByRole("button", { name: "Move Download speed later" }),
    );
    expect(neutral().slice(0, 2)).toEqual([first[1], first[0]]);
    await userEvent.click(
      screen.getByRole("button", { name: "Move Download speed earlier" }),
    );
    expect(neutral().slice(0, 2)).toEqual(first);
  });

  it("keeps a card in its own grid: a section card moves among the cards of its section only", async () => {
    setup();
    await enter();
    const usenet = () =>
      [
        ...document.querySelectorAll<HTMLElement>(
          '[data-group="usenet"] > .gz-card',
        ),
      ].map((e) => e.dataset.card);
    const before = usenet();
    expect(before.length).toBeGreaterThan(1);
    const all = order();
    await userEvent.click(
      screen.getByRole("button", { name: `Move ${labelOf(before[0]!)} later` }),
    );
    expect(usenet().slice(0, 2)).toEqual([before[1], before[0]]);
    expect(neutral().length).toBe(all.length - before.length);
  });

  it("hides a card and offers it in Add card, then puts it back with its description", async () => {
    setup();
    await enter();
    await userEvent.click(
      screen.getByRole("button", { name: "Hide Recently finished" }),
    );
    expect(order()).not.toContain("recent");
    await userEvent.click(screen.getByRole("button", { name: /^Add card \(/ }));
    const list = document.getElementById("gz-editbar-add")!;
    // The description of the card is in the list, with the cards the layout never held.
    expect(within(list).getByText("The last five jobs")).toBeTruthy();
    for (const name of [
      "Schedule now",
      "Activity",
      "Bottleneck",
      "Block quota",
    ])
      expect(within(list).getByText(name)).toBeTruthy();
    await userEvent.click(
      within(list).getByRole("button", { name: "Add Recently finished" }),
    );
    expect(neutral().at(-1)).toBe("recent");
    expect(live()).toBe("Recently finished added");
    await userEvent.click(
      within(list).getByRole("button", { name: "Add Bottleneck" }),
    );
    expect(neutral().at(-1)).toBe("bottleneck");
  });

  it("lists the cards of a protocol that is not in use and says when they show", async () => {
    setup([
      { id: "speed", width: "s", hidden: false },
      { id: "torrent-peers", width: "s", hidden: true },
    ]);
    await enter();
    await userEvent.click(screen.getByRole("button", { name: /^Add card \(/ }));
    const list = document.getElementById("gz-editbar-add")!;
    const item = within(list)
      .getByRole("button", { name: /^Add Torrent peers/ })
      .closest(".gz-editbar__item") as HTMLElement;
    expect(
      within(item).getByText("Shown once this protocol is in use"),
    ).toBeTruthy();
  });

  it("changes the width of a card", async () => {
    setup();
    await enter();
    const speed = screen.getByRole("toolbar", { name: "Edit Download speed" });
    await userEvent.click(within(speed).getByRole("radio", { name: "L" }));
    expect(document.querySelector('[data-card="speed"]')!.className).toContain(
      "gz-card--l",
    );
  });

  it("saves the layout with Done and returns to the dashboard", async () => {
    const api = setup();
    await enter();
    await userEvent.click(screen.getByRole("button", { name: "Hide Servers" }));
    await userEvent.click(
      screen.getByRole("button", { name: "Move Download speed later" }),
    );
    await userEvent.click(screen.getByRole("button", { name: "Done" }));
    await waitFor(() => expect(saved(api)).toHaveLength(1));
    const cards = saved(api)[0].dashboard.layouts.compact as CardPlacement[];
    expect(cards.map((c) => c.id).slice(0, 2)).toEqual(["remaining", "speed"]);
    expect(cards.find((c) => c.id === "servers")?.hidden).toBe(true);
    await waitFor(() => expect(window.location.hash).toBe("#/overview"));
    expect(screen.queryByRole("toolbar")).toBeNull();
    expect(order()).not.toContain("servers");
    expect(order()[0]).toBe("remaining");
  });

  it("restores the layout from before on Cancel and saves nothing", async () => {
    const api = setup();
    await screen.findByRole("heading", { name: "Downloads" });
    const before = order();
    await enter();
    await userEvent.click(screen.getByRole("button", { name: "Hide Servers" }));
    await userEvent.click(
      screen.getByRole("button", { name: "Move Download speed later" }),
    );
    expect(order()).not.toEqual(before);
    await userEvent.click(screen.getByRole("button", { name: "Cancel" }));
    await waitFor(() => expect(window.location.hash).toBe("#/overview"));
    expect(saved(api)).toHaveLength(0);
    expect(order()).toEqual(before);
    // Entering again starts from the saved layout, not from the dropped draft.
    await enter();
    expect(order()).toEqual(before);
  });

  it("resets to the default layout, saved only with Done", async () => {
    const api = setup([
      { id: "queue", width: "l", hidden: false },
      { id: "speed", width: "m", hidden: true },
    ]);
    await screen.findByRole("heading", { name: "Downloads" });
    await enter();
    expect(order()).toEqual(["queue"]);
    await userEvent.click(
      screen.getByRole("button", { name: "Reset to default" }),
    );
    expect(neutral()).toEqual(
      DEFAULT_CARDS.map((c) => c.id).filter((id) =>
        [
          "speed",
          "remaining",
          "downloads",
          "throughput",
          "storage",
          "protocol-volume",
          "postprocessing",
          "queue",
          "recent",
        ].includes(id),
      ),
    );
    expect(saved(api)).toHaveLength(0);
    await userEvent.click(screen.getByRole("button", { name: "Done" }));
    await waitFor(() => expect(saved(api)).toHaveLength(1));
    expect(saved(api)[0].dashboard.layouts.compact).toEqual(DEFAULT_CARDS);
  });

  it("shows the error and stays in edit mode when saving fails", async () => {
    setup(undefined, {
      "PUT /api/v1/me/preferences": new Response(
        JSON.stringify({ error: "nope" }),
        { status: 400 },
      ),
    });
    await enter();
    await userEvent.click(screen.getByRole("button", { name: "Done" }));
    expect(await screen.findByText("nope")).toBeTruthy();
    expect(window.location.hash).toBe("#/customize");
  });

  // A layout saved before edit mode has the same format: the cards of the list, each with a width
  // and a hidden flag. A card a newer version saved is dropped; a card the layout lacks can be added.
  it("loads a layout saved by the previous customize screen", async () => {
    const api = setup([
      { id: "queue", width: "l", hidden: false },
      { id: "speed", width: "m", hidden: false },
      { id: "servers", width: "s", hidden: true },
      { id: "from-the-future", width: "s", hidden: false },
      { id: "bottleneck", width: "s", hidden: false },
    ]);
    await screen.findByRole("heading", { name: "Downloads" });
    expect(order()).toEqual(["queue", "speed", "bottleneck"]);
    await enter();
    expect(order()).toEqual(["queue", "speed", "bottleneck"]);
    expect(document.querySelector('[data-card="speed"]')!.className).toContain(
      "gz-card--m",
    );
    await userEvent.click(screen.getByRole("button", { name: /^Add card \(/ }));
    const list = document.getElementById("gz-editbar-add")!;
    expect(
      within(list).getByRole("button", { name: "Add Servers" }),
    ).toBeTruthy();
    expect(
      within(list).getByRole("button", { name: "Add Recently finished" }),
    ).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Done" }));
    await waitFor(() => expect(saved(api)).toHaveLength(1));
    expect(
      (saved(api)[0].dashboard.layouts.compact as CardPlacement[]).map(
        (c) => c.id,
      ),
    ).toEqual(["queue", "speed", "servers", "bottleneck"]);
  });
});

describe("dashboard cards from the preferences", () => {
  // The dashboard shows what the layout says: order, no hidden card, no card left out.
  it("renders the saved cards in order and skips hidden ones", async () => {
    setup([
      { id: "queue", width: "l", hidden: false },
      { id: "speed", width: "m", hidden: false },
      { id: "servers", width: "s", hidden: true },
      { id: "bottleneck", width: "s", hidden: false },
    ]);
    await screen.findByRole("heading", { name: "Downloads" });
    const cards = [...document.querySelectorAll<HTMLElement>(".gz-card")];
    expect(cards.map((c) => c.dataset.card)).toEqual([
      "queue",
      "speed",
      "bottleneck",
    ]);
    expect(cards.map((c) => c.className)).toEqual([
      "gz-card gz-card--l",
      "gz-card gz-card--m gz-card--stat",
      "gz-card gz-card--s",
    ]);
    expect(screen.queryByRole("heading", { name: "Servers" })).toBeNull();
    expect(screen.queryByRole("heading", { name: "Throughput" })).toBeNull();
  });
});

describe("theme from the preferences", () => {
  it("applies the saved theme and keeps a copy for the next load", async () => {
    document.documentElement.dataset.theme = "dark";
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
    expect(window.localStorage.getItem("gonzo.theme")).toBe("light");
    // Toggling saves the choice.
    await userEvent.click(screen.getByRole("button", { name: "Switch theme" }));
    await waitFor(() => expect(saved(api)).toEqual([{ theme: "dark" }]));
    expect(document.documentElement.dataset.theme).toBe("dark");
  });
});

import { cardDef } from "../prefs/cards.ts";
const labelOf = (id: string) => cardDef(id)!.label;
