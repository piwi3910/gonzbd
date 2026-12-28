import {
  cleanup,
  fireEvent,
  render,
  screen,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { setCsrfToken } from "../api/client.ts";
import { queueJob, queueList } from "../test/fixtures.ts";
import { FakeEventSource, mockApi, session } from "../test/helpers.ts";
import { mergeGroups } from "./search.ts";
import { Shell } from "./Shell.tsx";

const status = {
  downloads_paused: false,
  postprocessing_paused: false,
  bandwidth_limit: 0,
};

const hits = [
  {
    kind: "setting",
    id: "setting:users:Password and sign-in",
    title: "Password and sign-in",
    hint: "Users",
    icon: "key",
    href: "#/settings/users",
    score: 1,
  },
  {
    kind: "history",
    id: "job:h1",
    title: "Pause.Menu.Sounds.Pack",
    hint: "Completed · 2.5 GB",
    icon: "history",
    source_kind: "torrent",
    href: "#/job/h1",
    score: 1,
  },
  {
    kind: "server",
    id: "server:s1",
    title: "Pause Provider EU",
    hint: "Primary",
    icon: "server",
    href: "#/servers",
    score: 1,
  },
  {
    kind: "action",
    id: "action:pause_1h",
    title: "Pause for 1 hour",
    icon: "timer",
    score: 1,
  },
  {
    kind: "action",
    id: "action:pause_all",
    title: "Pause all downloads",
    hint: "P",
    icon: "pause",
    score: 0,
  },
];

function setup(search = true) {
  const api = mockApi({
    "GET /api/v1/queue": queueList([
      queueJob("1", { name: "Podcast.Archive" }),
    ]),
    "GET /api/v1/status": status,
    "GET /api/v1/servers": [],
    "PUT /api/v1/status": status,
    ...(search
      ? {
          "GET /api/v1/search": ({ url }: { url: URL }) => ({
            q: url.searchParams.get("q"),
            results: hits.filter((h) =>
              h.title
                .toLowerCase()
                .replaceAll(".", " ")
                .includes(url.searchParams.get("q")!.toLowerCase()),
            ),
          }),
        }
      : {}),
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Shell session={session} onLogout={() => undefined} />);
  return api;
}

beforeEach(() => {
  FakeEventSource.reset();
  vi.stubGlobal("EventSource", FakeEventSource);
  window.location.hash = "#/dashboard";
  setCsrfToken("tok");
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("mergeGroups", () => {
  it("keeps each group together and does not repeat what the client has", () => {
    const client = [
      { id: "a", label: "Pause all", group: "Actions" },
      { id: "p", label: "Queue", group: "Pages" },
    ];
    const server = [
      { id: "s", label: "Alpha", group: "Servers" },
      { id: "x", label: "pause all", group: "Actions" },
      { id: "n", label: "Pause 1h", group: "Actions" },
    ];
    expect(mergeGroups(client, server).map((i) => i.label)).toEqual([
      "Pause all",
      "Pause 1h",
      "Queue",
      "Alpha",
    ]);
  });
});

describe("palette server results", () => {
  // The palette merges the server's ranked results with its own items.
  it("adds history, servers, settings and actions from the server", async () => {
    const api = setup();
    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    const dlg = await screen.findByRole("dialog", { name: "Command palette" });
    await userEvent.type(within(dlg).getByRole("textbox"), "pause");
    const hit = await within(dlg).findByText("Pause.Menu.Sounds.Pack");
    // GONZBD-274: a job found by the server names its protocol.
    expect(
      hit.closest("button")?.querySelector("[data-protocol=torrent]")
        ?.textContent,
    ).toBe("BitTorrent");
    expect(
      [...dlg.querySelectorAll(".az-cmdk__group")].map((g) => g.textContent),
    ).toEqual(["Actions", "History", "Servers"]);
    // The action the client already lists is not repeated; the new one is added.
    expect(within(dlg).getAllByText("Pause all downloads")).toHaveLength(1);
    expect(within(dlg).getByText("Pause for 1 hour")).toBeTruthy();
    const asked = api.calls.filter((c) => c.path === "/api/v1/search");
    expect(asked.at(-1)!.search).toContain("q=pause");

    // A settings pane only the server knows; Enter opens it.
    await userEvent.clear(within(dlg).getByRole("textbox"));
    await userEvent.type(within(dlg).getByRole("textbox"), "password");
    await within(dlg).findByText("Password and sign-in");
    await userEvent.keyboard("{Enter}");
    expect(window.location.hash).toBe("#/settings/users");
  });

  it("opens a history job found by the server", async () => {
    setup();
    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    const dlg = await screen.findByRole("dialog", { name: "Command palette" });
    await userEvent.type(within(dlg).getByRole("textbox"), "pause menu");
    await userEvent.click(
      await within(dlg).findByText("Pause.Menu.Sounds.Pack"),
    );
    expect(window.location.hash).toBe("#/job/h1");
  });

  it("runs a server action: pause for one hour", async () => {
    const api = setup();
    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    const dlg = await screen.findByRole("dialog", { name: "Command palette" });
    await userEvent.type(within(dlg).getByRole("textbox"), "pause");
    await userEvent.click(await within(dlg).findByText("Pause for 1 hour"));
    const put = api.calls.find(
      (c) => c.method === "PUT" && c.path === "/api/v1/status",
    )!;
    expect(JSON.parse(String(put.body))).toMatchObject({
      downloads_paused: true,
    });
  });

  it("keeps the client items when the server cannot search", async () => {
    setup(false); // /api/v1/search answers 404
    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    const dlg = await screen.findByRole("dialog", { name: "Command palette" });
    await userEvent.type(within(dlg).getByRole("textbox"), "history");
    expect(await within(dlg).findByText("History")).toBeTruthy();
  });
});
