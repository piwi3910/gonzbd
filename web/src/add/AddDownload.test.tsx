import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { AddNzb } from "./AddNzb.tsx";
import { linkLines, type LinkListResult } from "./actions.ts";

const categories = [
  { name: "*", dir: "", priority: 0, post_process: 3 },
  { name: "tv", dir: "tv", priority: 0, post_process: 3 },
];

const answer: LinkListResult = {
  added: 1,
  duplicates: 2,
  invalid: 1,
  unsupported: 1,
  ids: ["nzo_1", "nzo_2"],
  max: 100,
  items: [
    {
      line: 1,
      url: "https://x.test/a.nzb",
      status: "added",
      id: "nzo_1",
      name: "Show.S01E01",
    },
    {
      line: 2,
      url: "https://x.test/b.nzb",
      status: "duplicate",
      existing_id: "nzo_0",
      existing_name: "Show.S01E02",
      duplicate_action: "refuse",
    },
    {
      line: 3,
      url: "https://x.test/c.nzb",
      status: "duplicate",
      id: "nzo_2",
      name: "Show.S01E03",
      existing_id: "nzo_0",
      existing_name: "Show.S01E03.old",
      duplicate_action: "pause",
    },
    {
      line: 4,
      url: "magnet:?xt=urn:btih:abc",
      status: "unsupported",
      reason: "not supported yet",
    },
    {
      line: 5,
      url: "https://x.test/gone",
      status: "invalid",
      reason: "the server answered 404 Not Found",
    },
  ],
};

function setup(
  reply: (body: Record<string, unknown>) => unknown = () => answer,
) {
  const onAdded = vi.fn();
  const onClose = vi.fn();
  const api = mockApi({
    "GET /api/v1/categories": { categories },
    "GET /api/v1/storage": { dirs: [] },
    "POST /api/v1/jobs/links": ({ init }: { init: RequestInit | undefined }) =>
      reply(JSON.parse(String(init?.body))),
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<AddNzb open onClose={onClose} onAdded={onAdded} />);
  return { ...api, onAdded, onClose };
}

const posts = (calls: { method: string; path: string; body: unknown }[]) =>
  calls.filter((c) => c.method === "POST" && c.path === "/api/v1/jobs/links");

async function openLinks() {
  await userEvent.click(screen.getByRole("tab", { name: "Link list" }));
}

async function paste(text: string) {
  await userEvent.click(screen.getByLabelText("Links"));
  await userEvent.paste(text);
}

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("linkLines", () => {
  it("keeps one link per line and drops blank and # lines", () => {
    expect(
      linkLines("﻿# list\r\nhttp://a/1\r\n\r\n  http://b/2  \n#x\n"),
    ).toEqual(["http://a/1", "http://b/2"]);
  });
});

describe("Add download: link list", () => {
  it("counts the links, sends one request with the shared options and lists every line", async () => {
    const { calls, onAdded } = setup();
    await screen.findByRole("option", { name: "tv" });
    await openLinks();
    expect(
      (screen.getByRole("button", { name: "Add 0 links" }) as HTMLButtonElement)
        .disabled,
    ).toBe(true);
    await paste(
      "# my season\nhttps://x.test/a.nzb\n\nhttps://x.test/b.nzb\nmagnet:?xt=urn:btih:abc\n",
    );
    expect(screen.getByText("3 links")).toBeTruthy();
    await userEvent.selectOptions(screen.getByLabelText("Category"), "tv");
    await userEvent.click(screen.getByRole("radio", { name: "High" }));
    await userEvent.click(screen.getByRole("button", { name: "Add 3 links" }));

    const list = await screen.findByRole("list", { name: "Result per link" });
    const sent = JSON.parse(String(posts(calls)[0]!.body)) as Record<
      string,
      unknown
    >;
    expect(sent.category).toBe("tv");
    expect(sent.priority).toBe(1);
    expect(sent.text).toContain("magnet:");
    expect(sent.start_paused).toBeUndefined();

    const rows = within(list).getAllByRole("listitem");
    expect(rows).toHaveLength(5);
    expect(within(rows[0]!).getByText("Added")).toBeTruthy();
    expect(
      within(rows[0]!).getByRole("link", { name: "Show.S01E01" }),
    ).toBeTruthy();
    expect(within(rows[1]!).getByText("Skipped, duplicate")).toBeTruthy();
    expect(
      within(rows[1]!).getByText("Skipped: a copy of Show.S01E02"),
    ).toBeTruthy();
    expect(within(rows[2]!).getByText("Added, duplicate")).toBeTruthy();
    expect(
      within(rows[2]!).getByText(/Added paused: a copy of Show.S01E03.old/),
    ).toBeTruthy();
    expect(within(rows[3]!).getByText("Not supported yet")).toBeTruthy();
    expect(within(rows[4]!).getByText("Invalid")).toBeTruthy();
    expect(
      within(rows[4]!).getByText("the server answered 404 Not Found"),
    ).toBeTruthy();
    expect(screen.getByRole("status").textContent).toContain("2 jobs added");
    expect(screen.getByRole("status").textContent).toContain("3 lines skipped");
    // Only the jobs that exist are announced, once.
    expect(onAdded).toHaveBeenCalledTimes(1);
    expect(onAdded).toHaveBeenCalledWith(2, false);
    // The dialog stays open on the result until the user is done.
    expect(screen.getByRole("button", { name: "Done" })).toBeTruthy();
    await userEvent.click(
      screen.getByRole("button", { name: "Back to the list" }),
    );
    expect(
      (screen.getByLabelText("Links") as HTMLTextAreaElement).value,
    ).toContain("https://x.test/a.nzb");
  });

  it("reads a .txt file into the list and adds it paused", async () => {
    const { calls, onAdded } = setup(() => ({
      ...answer,
      ids: ["nzo_1"],
      items: [answer.items[0]!],
    }));
    await openLinks();
    const file = new File(
      ["https://x.test/a.nzb\nhttps://x.test/b.nzb\n"],
      "season.txt",
      { type: "text/plain" },
    );
    fireEvent.change(screen.getByLabelText("Text file with links"), {
      target: { files: [file] },
    });
    await screen.findByText("2 links");
    await userEvent.click(screen.getByRole("button", { name: "Add paused" }));
    await screen.findByRole("list", { name: "Result per link" });
    const sent = JSON.parse(String(posts(calls)[0]!.body)) as Record<
      string,
      unknown
    >;
    expect(sent.start_paused).toBe(true);
    expect(String(sent.text)).toContain("b.nzb");
    expect(onAdded).toHaveBeenCalledWith(1, true);
  });

  it("refuses a list over the limit before sending it", async () => {
    const { calls } = setup();
    await openLinks();
    await paste(
      Array.from({ length: 101 }, (_, i) => `https://x.test/${i}.nzb`).join(
        "\n",
      ),
    );
    expect(
      screen.getByText(/101 links; a list takes at most 100/),
    ).toBeTruthy();
    expect(
      (
        screen.getByRole("button", {
          name: "Add 101 links",
        }) as HTMLButtonElement
      ).disabled,
    ).toBe(true);
    expect(posts(calls)).toHaveLength(0);
  });

  it("shows the server's refusal and keeps the list", async () => {
    setup(
      () =>
        new Response(JSON.stringify({ error: "no links" }), { status: 400 }),
    );
    await openLinks();
    await paste("https://x.test/a.nzb");
    await userEvent.click(screen.getByRole("button", { name: "Add 1 link" }));
    await waitFor(() =>
      expect(screen.getByText("Could not add the NZBs")).toBeTruthy(),
    );
    expect(
      (screen.getByLabelText("Links") as HTMLTextAreaElement).value,
    ).toContain("a.nzb");
  });
});
