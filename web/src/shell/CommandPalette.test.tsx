import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Job } from "../api/types.ts";
import { FakeEventSource, mockApi, session } from "../test/helpers.ts";
import { setCsrfToken } from "../api/client.ts";
import { matchScore, rankItems } from "./rank.ts";
import { Shell } from "./Shell.tsx";
import { SHORTCUT_GROUPS } from "./Shortcuts.tsx";

const job = (id: string, name: string, over: Partial<Job> = {}): Job => ({
  id,
  name,
  category: "tv",
  priority: 0,
  state: "queued",
  bytes: 2048,
  created_at: "2026-01-01T00:00:00Z",
  updated_at: "2026-01-01T00:00:00Z",
  ...over,
});

const queue = {
  total: 2,
  limit: 100,
  offset: 0,
  jobs: [
    job("1", "Podcast.Archive.2026.W49", { state: "paused" }),
    job("2", "Ubuntu.24.04.Desktop", { source_kind: "debrid" }),
  ],
};
const status = {
  downloads_paused: false,
  postprocessing_paused: false,
  bandwidth_limit: 0,
};

function setup() {
  const api = mockApi({
    "GET /api/v1/queue": queue,
    "GET /api/v1/history": { total: 0, limit: 5, offset: 0, jobs: [] },
    "GET /api/v1/status": status,
    "GET /api/v1/servers": [],
    "PUT /api/v1/status": { ...status, downloads_paused: true },
    "GET /api/v1/jobs/1": { job: queue.jobs[0], transitions: [] },
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Shell session={session} onLogout={() => undefined} />);
  return api;
}

beforeEach(() => {
  FakeEventSource.reset();
  vi.stubGlobal("EventSource", FakeEventSource);
  window.location.hash = "#/overview";
  setCsrfToken("tok");
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("ranking", () => {
  // Prefix beats word prefix beats substring beats subsequence; a non-match is dropped.
  it("orders matches by how closely they fit", () => {
    const s = (t: string) => matchScore(t, "que");
    expect(s("Queue")).toBe(1);
    expect(s("Open queue now")!).toBeLessThan(s("Unqueued")!);
    expect(s("Unqueued")!).toBeLessThan(matchScore("quick end", "que")!);
    expect(matchScore("History", "que")).toBeNull();
    expect(matchScore("Pause all downloads", "pau all")).not.toBeNull();
  });

  it("ranks label matches above hint or keyword matches and keeps groups together", () => {
    const items = [
      { group: "Pages", label: "Settings", keywords: "pause policy" },
      { group: "Actions", label: "Pause all downloads" },
      { group: "Pages", label: "Pause history" },
      { group: "Jobs", label: "Nothing" },
    ];
    const out = rankItems(items, "pause").map((i) => i.label);
    expect(out).toEqual(["Pause all downloads", "Pause history", "Settings"]);
    expect(rankItems(items, "")).toBe(items);
  });
});

describe("command palette", () => {
  // Ctrl/Cmd-K must open it even though the browser binds that key.
  it("opens with Ctrl+K and with the search button, and closes with Escape", async () => {
    setup();
    expect(
      screen.queryByRole("dialog", { name: "Command palette" }),
    ).toBeNull();
    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    const dlg = await screen.findByRole("dialog", { name: "Command palette" });
    expect(within(dlg).getByRole("textbox")).toBe(document.activeElement);
    await userEvent.keyboard("{Escape}");
    expect(
      screen.queryByRole("dialog", { name: "Command palette" }),
    ).toBeNull();
    fireEvent.keyDown(window, { key: "k", metaKey: true });
    expect(
      await screen.findByRole("dialog", { name: "Command palette" }),
    ).toBeTruthy();
  });

  // The design's groups: actions, jobs, pages (artboard: Actions, Jobs, Settings/Pages).
  it("lists actions, current queue jobs and pages in groups", async () => {
    setup();
    await userEvent.click(screen.getByRole("button", { name: "Search (⌘K)" }));
    const dlg = await screen.findByRole("dialog", { name: "Command palette" });
    await within(dlg).findByText("Podcast.Archive.2026.W49");
    expect(
      [...dlg.querySelectorAll(".az-cmdk__group")].map((g) => g.textContent),
    ).toEqual(["Actions", "Jobs", "Pages"]);
    expect(within(dlg).getByText("Pause all downloads")).toBeTruthy();
    expect(within(dlg).getByText("Paused · 2.0 KiB")).toBeTruthy();
    // GONZBD-274: each job names its protocol; a job without a kind is an NZB.
    const protocolOf = (name: string) =>
      within(dlg)
        .getByText(name)
        .closest("button")
        ?.querySelector("[data-protocol]")?.textContent;
    expect(protocolOf("Ubuntu.24.04.Desktop")).toBe("Debrid");
    expect(protocolOf("Podcast.Archive.2026.W49")).toBe("Usenet");
  });

  // Navigation: choosing a page changes the route and closes the palette.
  it("runs navigation: typing a page and pressing Enter goes there", async () => {
    setup();
    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    await userEvent.keyboard("histo{Enter}");
    expect(window.location.hash).toBe("#/history");
    expect(
      screen.queryByRole("dialog", { name: "Command palette" }),
    ).toBeNull();
  });

  // GONZBD-283: the action is found by what a person types for any kind of download, not only "nzb".
  it.each(["nzb", "torrent", "magnet", "metalink"])(
    "finds Add download by %s",
    async (word) => {
      setup();
      fireEvent.keyDown(window, { key: "k", ctrlKey: true });
      const dlg = await screen.findByRole("dialog", {
        name: "Command palette",
      });
      await userEvent.keyboard(word);
      expect(within(dlg).getByText("Add download")).toBeTruthy();
    },
  );

  // Queue action: a job in the palette opens that job.
  it("opens a queue job from the palette", async () => {
    setup();
    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    const dlg = await screen.findByRole("dialog", { name: "Command palette" });
    await within(dlg).findByText("Podcast.Archive.2026.W49");
    await userEvent.keyboard("podcast{Enter}");
    expect(window.location.hash).toBe("#/job/1");
    expect(
      await screen.findByRole("heading", {
        name: "Podcast.Archive.2026.W49",
        level: 1,
      }),
    ).toBeTruthy();
  });

  // Queue action: the pause entry calls the status API and flips its own label.
  it("runs the pause action against the API", async () => {
    const { calls } = setup();
    await screen.findByRole("button", { name: "Pause all" });
    await act(async () => {
      await Promise.resolve();
    });
    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    await userEvent.keyboard("pause all{Enter}");
    await screen.findByRole("button", { name: "Resume all" });
    expect(
      calls.some((c) => c.method === "PUT" && c.path === "/api/v1/status"),
    ).toBe(true);
  });

  it("runs the theme action", async () => {
    setup();
    const before = document.documentElement.dataset.theme;
    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    await userEvent.keyboard("theme{Enter}");
    expect(document.documentElement.dataset.theme).not.toBe(before);
  });
});

describe("shortcuts", () => {
  // The sheet lists only shortcuts that work; each listed navigation chord must really navigate.
  it("opens the shortcuts sheet with ? and lists the groups", async () => {
    setup();
    await userEvent.keyboard("?");
    const dlg = await screen.findByRole("dialog", {
      name: "Keyboard shortcuts",
    });
    expect(
      within(dlg).getByText("Shortcuts never fire while you type in a field"),
    ).toBeTruthy();
    expect(
      [...dlg.querySelectorAll(".az-eyebrow")].map((e) => e.textContent),
    ).toEqual(["Anywhere", "Downloads and history", "Go to"]);
    expect(within(dlg).getByText("Command palette")).toBeTruthy();
    await userEvent.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("every listed go-to chord navigates", async () => {
    setup();
    const go = SHORTCUT_GROUPS.find((g) => g.title === "Go to")!;
    const hashes: Record<string, string> = {
      Overview: "#/overview",
      Downloads: "#/downloads",
      History: "#/history",
      Discover: "#/discover",
      Sources: "#/sources",
      Settings: "#/settings",
    };
    for (const row of go.rows) {
      window.location.hash = "#/states";
      await userEvent.keyboard(row.keys.map((k) => k.toLowerCase()).join(""));
      expect(window.location.hash).toBe(hashes[row.label]);
    }
  });

  it("N opens the Add download dialog over the page and P toggles pause", async () => {
    const { calls } = setup();
    await screen.findByRole("button", { name: "Pause all" });
    await act(async () => {
      await Promise.resolve();
    });
    await userEvent.keyboard("n");
    expect(window.location.hash).toBe("#/add");
    await screen.findByRole("dialog", { name: "Add download" });
    // Shortcuts wait while the dialog is open; Escape closes it and returns to the page behind.
    await userEvent.keyboard("p");
    expect(calls.some((c) => c.method === "PUT")).toBe(false);
    await userEvent.keyboard("{Escape}");
    expect(window.location.hash).toBe("#/overview");
    expect(screen.queryByRole("dialog", { name: "Add download" })).toBeNull();
    await userEvent.keyboard("p");
    await screen.findByRole("button", { name: "Resume all" });
    expect(calls.some((c) => c.method === "PUT")).toBe(true);
  });

  // Typing in a field must never trigger a shortcut.
  it("ignores shortcuts while typing in a field", async () => {
    setup();
    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    const box = await screen.findByRole("textbox");
    await userEvent.type(box, "n");
    expect(window.location.hash).toBe("#/overview");
  });
});
